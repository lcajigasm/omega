package cli

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/lcajigasm/omega/internal/agentdisk"
	"github.com/lcajigasm/omega/internal/assist"
	"github.com/lcajigasm/omega/internal/cleaner"
	"github.com/lcajigasm/omega/internal/gitops"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/ui"
)

func diskCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "disk",
		Short: i18n.T("cmd.disk"),
		Long:  i18n.T("cmd.disk_long"),
		Example: "  omega disk large\n" +
			"  omega disk tree\n" +
			"  omega disk large ~/Movies --min 500MB --limit 50\n" +
			"  omega disk duplicates ~/Pictures --min 5MB\n" +
			"  omega disk artifacts 60 --dry-run\n" +
			"  omega disk limits\n" +
			"  omega disk models --dry-run",
	}
	c.AddCommand(diskLimitsCmd(), diskModelsCmd(), diskDuplicatesCmd(), diskLargeCmd(), diskTreeCmd(), diskArtifactsCmd(), diskSystemDataCmd())
	return c
}

// ---- progress on stderr ----

// stderrIsTerminal says whether progress can be drawn. Tests replace it.
var stderrIsTerminal = func() bool { return term.IsTerminal(int(os.Stderr.Fd())) }

// progress is one status line on stderr, rewritten in place and at most
// ten times a second. It is drawn only when stderr is a terminal, so
// pipes, files and --json never see it.
type progress struct {
	mu   sync.Mutex
	w    io.Writer
	on   bool
	last time.Time
	drew bool
}

func newProgress(w io.Writer) *progress {
	return &progress{w: w, on: w == io.Writer(os.Stderr) && stderrIsTerminal()}
}

// Show draws text unless the last line was drawn less than 100 ms ago.
func (p *progress) Show(text string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.on || time.Since(p.last) < 100*time.Millisecond {
		return
	}
	p.draw(text)
}

// Force draws text now.
func (p *progress) Force(text string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.on {
		p.draw(text)
	}
}

func (p *progress) draw(text string) {
	width := 80
	if cols, _, err := term.GetSize(int(os.Stderr.Fd())); err == nil && cols > 10 {
		width = cols
	}
	fmt.Fprint(p.w, "\r\x1b[K"+ansi.Truncate(text, width-1, "…"))
	p.last, p.drew = time.Now(), true
}

// Clear takes the line away.
func (p *progress) Clear() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.on && p.drew {
		fmt.Fprint(p.w, "\r\x1b[K")
		p.drew = false
	}
}

// ---- sizes ----

var bareNumber = regexp.MustCompile(`^\s*[0-9]+(?:[.,][0-9]+)?\s*$`)

// parseMinSize reads --min: 500MB, 2GB, 750k; a bare number is megabytes.
func parseMinSize(s string) (int64, error) {
	if bareNumber.MatchString(s) {
		s += "MB"
	}
	n, err := assist.ParseSize(s)
	if err != nil {
		return 0, fmt.Errorf("%s", i18n.T("disk.bad_size", s))
	}
	return n, nil
}

// diskFolder checks the folder to scan: one that is not there or is not a
// folder is a mistake to report, not a reason to scan something else.
func diskFolder(args []string, fallback string) (string, error) {
	dir := fallback
	if len(args) >= 1 {
		dir = expandHome(args[0])
	}
	fi, err := os.Stat(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("%s", i18n.T("disk.no_folder", dir))
		}
		return "", err
	}
	if !fi.IsDir() {
		return "", fmt.Errorf("%s", i18n.T("disk.not_folder", dir))
	}
	return dir, nil
}

// heavySkips are the folders disk large leaves out unless --all: ~/Library
// (caches and app data that omega's other steps look after) and the cloud
// folders, whose files may not even be on this disk.
func heavySkips() []string {
	home, _ := os.UserHomeDir()
	if home == "" {
		return nil
	}
	return []string{
		filepath.Join(home, "Library"),
		filepath.Join(home, "Library", "CloudStorage"),
		filepath.Join(home, "Library", "Mobile Documents"),
	}
}

// scanProgress shows the folders and files seen so far.
func scanProgress(p *progress) func(dirs, files int) {
	return func(dirs, files int) { p.Show(i18n.T("disk.scanning", files, dirs)) }
}

// writeScanNotes says what a scan could not see.
func writeScanNotes(r *ui.Report, st cleaner.ScanStats) {
	if n := len(st.Unreadable); n > 0 {
		shown := make([]string, 0, 3)
		for _, p := range st.Unreadable[:min(3, n)] {
			shown = append(shown, tildePath(p))
		}
		r.Check(ui.MarkWarn, i18n.N("disk.unreadable", n), 0, strings.Join(shown, ", "))
	}
	if len(st.Skipped) > 0 {
		var shown []string
		for _, p := range st.Skipped {
			shown = append(shown, tildePath(p))
		}
		r.Check(ui.MarkSkip, i18n.T("disk.skipped", strings.Join(shown, ", ")), 0, "")
	}
	if st.Interrupted {
		r.Check(ui.MarkWarn, i18n.T("tools.interrupted"), 0, "")
	}
}

// ---- model weight dedup ----

func diskModelsCmd() *cobra.Command {
	var asJSON, yes, dryRun bool
	c := &cobra.Command{
		Use:     "models",
		Short:   i18n.T("cmd.disk_models"),
		Long:    i18n.T("cmd.disk_models_long"),
		Example: "  omega disk models\n  omega disk models --json\n  omega disk models --yes",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, stop := signalContext()
			defer stop()
			rep, err := agentdisk.ScanDedup(ctx, 1<<20)
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if asJSON {
				type out struct {
					agentdisk.DedupReport
					Applied int `json:"applied,omitempty"`
				}
				o := out{DedupReport: rep}
				if yes && !dryRun && rep.Wasted > 0 {
					o.Applied, err = agentdisk.ApplyDedup(ctx, rep, false)
					if err != nil {
						return err
					}
				}
				return writeJSON(w, o)
			}
			r := ui.NewReport(w)
			r.Title("omega disk models", i18n.T("disk.models_detail"))
			r.Blank()
			if len(rep.Roots) == 0 {
				r.Check(ui.MarkOK, i18n.T("disk.models_no_roots"), 0, "")
				return nil
			}
			for _, root := range rep.Roots {
				r.Line(r.Muted(tildePath(root)))
			}
			r.Blank()
			if len(rep.Groups) == 0 {
				r.Check(ui.MarkOK, i18n.T("disk.models_none"), 0, "")
				return nil
			}
			for i, g := range rep.Groups {
				r.Section(fmt.Sprintf("%d · %s × %d", i+1, ui.Bytes(g.Size), 1+len(g.Remove)), len(g.Remove)+1)
				r.Line(i18n.T("disk.models_keep", tildePath(g.Keep)))
				for _, p := range g.Remove {
					r.Line(tildePath(p))
				}
			}
			r.Blank()
			r.Line(fmt.Sprintf("%s logical · physical savings unknown (clones / snapshots)", ui.Bytes(rep.Wasted)))
			if rep.Wasted == 0 {
				return nil
			}
			if !yes || dryRun {
				r.Hint(i18n.T("disk.models_dry"))
				return nil
			}
			if !stdinIsTerminal() {
				return fmt.Errorf("%s", i18n.T("assist.need_yes"))
			}
			if !askYesNo(i18n.T("disk.models_confirm")) {
				return nil
			}
			n, err := agentdisk.ApplyDedup(ctx, rep, false)
			if err != nil {
				return err
			}
			say(w, ui.MarkOK, i18n.N("disk.models_done", n))
			return nil
		},
	}
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))
	c.Flags().BoolVarP(&yes, "yes", "y", false, i18n.T("flag.tools_yes"))
	c.Flags().BoolVarP(&dryRun, "dry-run", "n", false, i18n.T("flag.tools_dry"))
	return c
}

// ---- duplicates ----

type dupReport struct {
	Folder     string                   `json:"folder"`
	MinBytes   int64                    `json:"min_bytes"`
	Groups     []cleaner.DuplicateGroup `json:"groups"`
	TotalSets  int                      `json:"total_sets"`
	Wasted     int64                    `json:"wasted"` // bytes, of every set found
	Stats      cleaner.ScanStats        `json:"stats"`
	Truncated  bool                     `json:"truncated,omitempty"`
	Unreadable int                      `json:"unreadable"`
}

func diskDuplicatesCmd() *cobra.Command {
	var minSize string
	var limit int
	var asJSON bool
	c := &cobra.Command{
		Use:     "duplicates [folder]",
		Short:   i18n.T("cmd.disk_dups"),
		Long:    i18n.T("cmd.disk_dups_long"),
		Example: "  omega disk duplicates\n  omega disk duplicates ~/Pictures --min 5MB --limit 50",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			home, _ := os.UserHomeDir()
			dir, err := diskFolder(args, filepath.Join(home, "Downloads"))
			if err != nil {
				return err
			}
			min, err := parseMinSize(minSize)
			if err != nil {
				return err
			}
			ctx, stop := signalContext()
			defer stop()
			p := newProgress(cmd.ErrOrStderr())
			groups, st, err := cleaner.FindDuplicates(ctx, dir, cleaner.ScanOptions{MinBytes: min, Progress: scanProgress(p)})
			p.Clear()
			if err != nil {
				return err
			}
			rep := dupReport{Folder: dir, MinBytes: min, Groups: groups, TotalSets: len(groups), Stats: st, Unreadable: len(st.Unreadable)}
			for _, g := range groups {
				rep.Wasted += g.Size * int64(len(g.Paths)-1)
			}
			if limit > 0 && len(rep.Groups) > limit {
				rep.Groups, rep.Truncated = rep.Groups[:limit], true
			}
			if rep.Groups == nil {
				rep.Groups = []cleaner.DuplicateGroup{}
			}
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), rep)
			}
			writeDuplicates(cmd.OutOrStdout(), rep)
			return nil
		},
	}
	c.Flags().StringVar(&minSize, "min", "1MB", i18n.T("flag.disk_min"))
	c.Flags().IntVar(&limit, "limit", 20, i18n.T("flag.disk_limit_sets"))
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))
	return c
}

func writeDuplicates(w io.Writer, rep dupReport) {
	r := ui.NewReport(w)
	r.Title("omega disk duplicates", i18n.T("disk.dups_detail", tildePath(rep.Folder), ui.Bytes(rep.MinBytes)))
	r.Blank()
	writeScanNotes(r, rep.Stats)
	if rep.TotalSets == 0 {
		r.Check(ui.MarkOK, i18n.T("disk.no_dups", rep.Stats.Files), 0, "")
		return
	}
	for i, g := range rep.Groups {
		r.Section(i18n.T("disk.dup_set", i+1, ui.Bytes(g.Size), ui.Bytes(g.Size*int64(len(g.Paths)-1))), len(g.Paths))
		for _, path := range g.Paths {
			r.Line(tildePath(path))
		}
	}
	r.Blank()
	r.Line(i18n.T("disk.dups_total", rep.TotalSets, ui.Bytes(rep.Wasted)))
	if rep.Truncated {
		r.Hint(i18n.T("disk.cut", len(rep.Groups), rep.TotalSets))
	}
}

// ---- large ----

type largeReport struct {
	Folder    string              `json:"folder"`
	MinBytes  int64               `json:"min_bytes"`
	Files     []cleaner.LargeFile `json:"files"`
	Total     int                 `json:"total"`
	Truncated bool                `json:"truncated,omitempty"`
	Stats     cleaner.ScanStats   `json:"stats"`
}

func diskLargeCmd() *cobra.Command {
	var minSize string
	var limit int
	var asJSON, all bool
	c := &cobra.Command{
		Use:     "large [folder]",
		Short:   i18n.T("cmd.disk_large"),
		Long:    i18n.T("cmd.disk_large_long"),
		Example: "  omega disk large\n  omega disk large ~/Movies --min 500MB --limit 50\n  omega disk large --all --json",
		// A second argument, the old way to give the size in MB, still works.
		Args: cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			home, _ := os.UserHomeDir()
			dir, err := diskFolder(args, home)
			if err != nil {
				return err
			}
			if len(args) == 2 && !cmd.Flags().Changed("min") {
				minSize = args[1]
			}
			min, err := parseMinSize(minSize)
			if err != nil {
				return err
			}
			opts := cleaner.ScanOptions{MinBytes: min}
			if !all {
				opts.Skip = heavySkips()
			}
			ctx, stop := signalContext()
			defer stop()
			p := newProgress(cmd.ErrOrStderr())
			opts.Progress = scanProgress(p)
			files, st, err := cleaner.FindLargeFiles(ctx, dir, opts)
			p.Clear()
			if err != nil {
				return err
			}
			rep := largeReport{Folder: dir, MinBytes: min, Files: files, Total: len(files), Stats: st}
			if limit > 0 && len(files) > limit {
				rep.Files, rep.Truncated = files[:limit], true
			}
			if rep.Files == nil {
				rep.Files = []cleaner.LargeFile{}
			}
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), rep)
			}
			writeLarge(cmd.OutOrStdout(), rep)
			return nil
		},
	}
	c.Flags().StringVar(&minSize, "min", "100MB", i18n.T("flag.disk_min"))
	c.Flags().IntVar(&limit, "limit", 25, i18n.T("flag.disk_limit_files"))
	c.Flags().BoolVar(&all, "all", false, i18n.T("flag.disk_all"))
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))
	return c
}

func diskTreeCmd() *cobra.Command {
	var depth, limit int
	var asJSON, all, yes, dryRun bool
	c := &cobra.Command{
		Use:     "tree [folder]",
		Short:   i18n.T("cmd.disk_tree"),
		Long:    i18n.T("cmd.disk_tree_long"),
		Example: "  omega disk tree\n  omega disk tree ~/Library --depth 2\n  omega disk tree --all --json\n  omega disk tree ~/Downloads --yes",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			home, _ := os.UserHomeDir()
			dir, err := diskFolder(args, home)
			if err != nil {
				return err
			}
			opts := cleaner.ScanOptions{}
			if !all {
				opts.Skip = heavySkips()
			}
			ctx, stop := signalContext()
			defer stop()
			p := newProgress(cmd.ErrOrStderr())
			opts.Progress = scanProgress(p)
			tree, st, err := cleaner.BuildDirTree(ctx, dir, opts, depth)
			p.Clear()
			if err != nil {
				return err
			}
			rep := treeReport{Folder: dir, Depth: depth, Limit: limit, Tree: tree, Stats: st}
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), rep)
			}
			w := cmd.OutOrStdout()
			writeTree(w, rep)
			tty := stdinIsTerminal() && w == io.Writer(os.Stdout)
			if !tty || asJSON {
				return nil
			}
			return treeTrash(w, tree, limit, yes, dryRun)
		},
	}
	c.Flags().IntVar(&depth, "depth", 2, i18n.T("flag.disk_tree_depth"))
	c.Flags().IntVar(&limit, "limit", 15, i18n.T("flag.disk_tree_limit"))
	c.Flags().BoolVar(&all, "all", false, i18n.T("flag.disk_all"))
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))
	c.Flags().BoolVarP(&yes, "yes", "y", false, i18n.T("flag.tools_yes"))
	c.Flags().BoolVar(&dryRun, "dry-run", false, i18n.T("flag.disk_tree_dry"))
	return c
}

// treeTrash lets the user pick top-level children of the scanned folder and
// move them to Trash (quarantine journal), matching the treemap "cell → Trash" ask.
func treeTrash(w io.Writer, tree *cleaner.DirNode, limit int, yes, dryRun bool) error {
	if tree == nil || len(tree.Children) == 0 {
		return nil
	}
	kids := tree.Children
	if limit > 0 && len(kids) > limit {
		kids = kids[:limit]
	}
	var opts []ui.Option
	for i, c := range kids {
		if !cleaner.AllowedTrashRoot(c.Path) {
			continue
		}
		opts = append(opts, ui.Option{
			ID:     strconv.Itoa(i),
			Label:  c.Name,
			Detail: tildePath(c.Path),
			Badge:  ui.Bytes(c.Size),
			Risk:   "dangerous",
		})
	}
	if len(opts) == 0 {
		return nil
	}
	fmt.Fprintln(w)
	ids, err := ui.Pick(i18n.T("disk.tree_pick"), i18n.T("disk.tree_pick_hint"), opts, true, true, os.Stdin, w)
	if errors.Is(err, ui.ErrCancelled) || (err == nil && len(ids) == 0) {
		return nil
	}
	if err != nil {
		return err
	}
	var chosen []*cleaner.DirNode
	for _, id := range ids {
		i, err := strconv.Atoi(id)
		if err != nil || i < 0 || i >= len(kids) {
			continue
		}
		chosen = append(chosen, kids[i])
	}
	if len(chosen) == 0 {
		return nil
	}
	if dryRun {
		r := ui.NewReport(w)
		for _, c := range chosen {
			r.Check(ui.MarkSkip, tildePath(c.Path), 0, ui.Bytes(c.Size))
		}
		r.Hint(i18n.T("disk.tree_dry"))
		return nil
	}
	question := cleanupQuestion(w, i18n.N("disk.tree_confirm", len(chosen)))
	if !yes && !askYesNo(question) {
		say(w, ui.MarkSkip, i18n.T("disk.tree_cancelled"))
		return nil
	}
	paths := make([]string, len(chosen))
	for i, c := range chosen {
		paths[i] = c.Path
	}
	results, err := diskTreeMove(paths, false, runtime.GOOS == "windows")
	if err != nil {
		r := ui.NewReport(w)
		for _, res := range results {
			mark := ui.MarkOK
			if !res.OK {
				mark = ui.MarkErr
			}
			r.Check(mark, tildePath(res.Path), 0, res.Detail)
		}
		return err
	}
	r := ui.NewReport(w)
	for _, res := range results {
		mark := ui.MarkOK
		if !res.OK {
			mark = ui.MarkErr
		}
		r.Check(mark, tildePath(res.Path), 0, res.Detail)
	}
	return nil
}

type treeReport struct {
	Folder string            `json:"folder"`
	Depth  int               `json:"depth"`
	Limit  int               `json:"limit"`
	Tree   *cleaner.DirNode  `json:"tree"`
	Stats  cleaner.ScanStats `json:"stats"`
}

func writeTree(w io.Writer, rep treeReport) {
	r := ui.NewReport(w)
	r.Title("omega disk tree", i18n.T("disk.tree_detail", tildePath(rep.Folder), ui.Bytes(rep.Tree.Size)))
	r.Blank()
	writeScanNotes(r, rep.Stats)
	for _, key := range slices.Sorted(maps.Keys(rep.Tree.Volumes)) {
		v := rep.Tree.Volumes[key]
		allocated := "?"
		if v.Allocated != nil {
			allocated = ui.Bytes(*v.Allocated)
		}
		r.Line(fmt.Sprintf("Volume %s · logical %s · allocated %s · reclaimable ?", key, ui.Bytes(v.Logical), allocated))
	}
	if rep.Tree.Size == 0 {
		r.Check(ui.MarkOK, i18n.T("disk.tree_empty"), 0, "")
		return
	}
	writeTreeNode(r, rep.Tree, rep.Tree.Size, "", rep.Limit, rep.Depth)
	r.Blank()
	r.Hint(i18n.T("disk.tree_hint"))
}

func writeTreeNode(r *ui.Report, n *cleaner.DirNode, rootSize int64, indent string, limit, depthLeft int) {
	kids := n.Children
	if limit > 0 && len(kids) > limit {
		kids = kids[:limit]
	}
	barWidth := 24
	for _, c := range kids {
		pct := 0.0
		if rootSize > 0 {
			pct = float64(c.Size) / float64(rootSize) * 100
		}
		bar := treeBar(c.Size, rootSize, barWidth)
		label := indent + c.Name
		r.Line(fmt.Sprintf("%s %7s %5.1f%%  %s", bar, ui.Bytes(c.Size), pct, label))
		if depthLeft > 1 && len(c.Children) > 0 {
			writeTreeNode(r, c, rootSize, indent+"  ", limit, depthLeft-1)
		}
	}
	if limit > 0 && len(n.Children) > limit {
		r.Line(r.Muted(indent + i18n.T("disk.tree_more", len(n.Children)-limit)))
	}
}

func treeBar(part, total int64, width int) string {
	if width < 4 || total <= 0 {
		return ""
	}
	filled := int(float64(part) / float64(total) * float64(width))
	if filled > width {
		filled = width
	}
	if part > 0 && filled == 0 {
		filled = 1
	}
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"
}

func writeLarge(w io.Writer, rep largeReport) {
	r := ui.NewReport(w)
	r.Title("omega disk large", i18n.T("disk.large_detail", tildePath(rep.Folder), ui.Bytes(rep.MinBytes)))
	r.Blank()
	writeScanNotes(r, rep.Stats)
	if rep.Total == 0 {
		r.Check(ui.MarkOK, i18n.T("disk.no_large", ui.Bytes(rep.MinBytes), rep.Stats.Files), 0, "")
		return
	}
	var rows [][]string
	var sum int64
	for _, f := range rep.Files {
		rows = append(rows, []string{ui.Bytes(f.Size), tildePath(f.Path)})
		sum += f.Size
	}
	r.Table([]ui.Column{{Title: i18n.T("disk.col_size"), Right: true}, {Title: i18n.T("disk.col_path"), Wrap: true}}, rows, nil)
	r.Blank()
	r.Line(i18n.N("disk.large_total", len(rep.Files), len(rep.Files), ui.Bytes(sum)))
	if rep.Truncated {
		r.Hint(i18n.T("disk.cut", len(rep.Files), rep.Total))
	}
}

// ---- artifacts ----

type artifactsReport struct {
	Days      int                   `json:"days"`
	Roots     []string              `json:"roots"`
	Artifacts []cleaner.ArtifactDir `json:"artifacts"`
	Total     int64                 `json:"total"` // bytes, each inode once
	// Volumes split Total by volume: logical, allocated and, where the
	// file system cannot share extents, reclaimable.
	Volumes map[string]*cleaner.VolumeUsage `json:"volumes,omitempty"`
}

func diskArtifactsCmd() *cobra.Command {
	var yes, dryRun, asJSON bool
	c := &cobra.Command{
		Use:     "artifacts [days]",
		Short:   i18n.T("cmd.disk_artifacts"),
		Long:    i18n.T("cmd.disk_artifacts_long", strings.Join(gitRootNames(), ", ")),
		Example: "  omega disk artifacts\n  omega disk artifacts 90 --dry-run\n  omega disk artifacts --yes",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			days := 30
			if len(args) == 1 {
				d, err := strconv.Atoi(args[0])
				if err != nil || d <= 0 {
					return fmt.Errorf("%s", i18n.T("disk.bad_days", args[0]))
				}
				days = d
			}
			roots := gitops.DefaultRoots()
			p := newProgress(cmd.ErrOrStderr())
			p.Force(i18n.T("disk.artifacts_scanning"))
			found, volumes := cleaner.FindArtifactsUsage(roots, days)
			p.Clear()
			rep := artifactsReport{Days: days, Roots: roots, Artifacts: found, Volumes: volumes}
			if rep.Artifacts == nil {
				rep.Artifacts = []cleaner.ArtifactDir{}
			}
			for _, v := range volumes {
				rep.Total += v.Logical
			}
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), rep)
			}
			w := cmd.OutOrStdout()
			writeArtifacts(w, rep)
			if len(found) == 0 || dryRun {
				return nil
			}
			// The desktop app only lists; deleting is asked for at a
			// terminal, or given with --yes.
			found = slices.DeleteFunc(found, func(a cleaner.ArtifactDir) bool { return a.Protected })
			if len(found) == 0 {
				return nil
			}
			chosen := found
			if !yes {
				if w != io.Writer(os.Stdout) || !stdinIsTerminal() {
					ui.NewReport(w).Hint(i18n.T("disk.artifacts_need_yes"))
					return nil
				}
				var err error
				chosen, err = pickArtifacts(found)
				if err != nil || len(chosen) == 0 {
					say(w, ui.MarkSkip, i18n.T("tools.nothing_done"))
					return nil
				}
				var size int64
				for _, a := range chosen {
					size += a.Size
				}
				if !askYesNo(cleanupQuestion(w, i18n.N("disk.tree_confirm", len(chosen))+" ("+ui.Bytes(size)+")")) {
					say(w, ui.MarkSkip, i18n.T("tools.nothing_done"))
					return nil
				}
			}
			if yes && runtime.GOOS == "windows" {
				say(w, ui.MarkWarn, i18n.T("cleanup.permanent"))
			}
			return pruneArtifacts(w, chosen)
		},
	}
	c.Flags().BoolVarP(&yes, "yes", "y", false, i18n.T("flag.disk_artifacts_yes"))
	c.Flags().BoolVarP(&dryRun, "dry-run", "n", false, i18n.T("flag.tools_dry"))
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))
	return c
}

func writeArtifacts(w io.Writer, rep artifactsReport) {
	r := ui.NewReport(w)
	r.Title("omega disk artifacts", i18n.T("disk.artifacts_detail", rep.Days))
	r.Blank()
	if len(rep.Artifacts) == 0 {
		r.Check(ui.MarkOK, i18n.T("disk.no_artifacts"), 0, "")
		return
	}
	var rows [][]string
	for _, a := range rep.Artifacts {
		if a.Version != "" {
			a.Type += " " + a.Version
		}
		if a.Protected {
			a.Type += " (protected)"
		}
		rows = append(rows, []string{ui.Bytes(a.Size), a.Type, i18n.T("disk.days_idle", a.DaysOld), tildePath(a.Path)})
	}
	r.Table([]ui.Column{{Title: i18n.T("disk.col_size"), Right: true}, {Title: i18n.T("disk.col_type")},
		{Title: i18n.T("disk.col_idle"), Right: true}, {Title: i18n.T("disk.col_path"), Wrap: true}}, rows, nil)
	r.Blank()
	r.Line(i18n.N("disk.artifacts_total", len(rep.Artifacts), len(rep.Artifacts), ui.Bytes(rep.Total)))
}

// pickArtifacts asks which folders to delete, all ticked to start with.
func pickArtifacts(found []cleaner.ArtifactDir) ([]cleaner.ArtifactDir, error) {
	var opts []ui.Option
	for i, a := range found {
		opts = append(opts, ui.Option{ID: strconv.Itoa(i), Label: tildePath(a.Path),
			Detail: a.Type + " · " + i18n.T("disk.days_idle", a.DaysOld), Badge: ui.Bytes(a.Size), Risk: "normal", Selected: true})
	}
	ids, err := ui.Pick(i18n.T("disk.artifacts_pick"), i18n.T("disk.artifacts_pick_hint"), opts, true, true, os.Stdin, os.Stdout)
	if err != nil {
		return nil, err
	}
	var out []cleaner.ArtifactDir
	for _, id := range ids {
		if i, err := strconv.Atoi(id); err == nil && i < len(found) {
			out = append(out, found[i])
		}
	}
	return out, nil
}

func pruneArtifacts(w io.Writer, chosen []cleaner.ArtifactDir) error {
	journal, err := cleaner.OpenCleanupJournal()
	if err != nil {
		return err
	}
	r := ui.NewReport(w)
	r.Blank()
	failed := 0
	before, ok := artifactFree()
	var selected, moved int64
	for _, a := range chosen {
		selected += a.Size
		if err := cleaner.PruneArtifactQuarantine(journal, a.Path); err != nil {
			failed++
			r.Check(ui.MarkErr, tildePath(a.Path), 0, err.Error())
			continue
		}
		moved += a.Size
		r.Check(ui.MarkOK, tildePath(a.Path), 0, ui.Bytes(a.Size))
	}
	r.Blank()
	after, read := artifactFree()
	r.Line(i18n.T("cleanup.selected", ui.Bytes(selected)))
	if runtime.GOOS == "windows" {
		r.Line(i18n.T("cleanup.deleted", ui.Bytes(moved)))
	} else {
		r.Line(i18n.T("cleanup.trashed", ui.Bytes(moved)))
	}
	change := i18n.T("cleanup.unknown")
	if ok && read {
		switch {
		case after < before:
			change = "-" + ui.Bytes(int64(before-after))
		case after > before:
			change = "+" + ui.Bytes(int64(after-before))
		default:
			change = ui.Bytes(0)
		}
	}
	r.Line(i18n.T("cleanup.delta", change))
	if failed > 0 {
		return fmt.Errorf("%s", i18n.T("disk.artifacts_failed", failed, len(chosen)))
	}
	return nil
}

var artifactFree = systemFree

func cleanupQuestion(w io.Writer, question string) string {
	if runtime.GOOS == "windows" {
		say(w, ui.MarkWarn, i18n.T("cleanup.permanent"))
		return i18n.T("uninstall.ask_delete")
	}
	return question
}
