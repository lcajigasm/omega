// Package cleaner provides deep cleanup tools: multi-language build artifact
// discovery and pruning (node_modules, target, .venv), duplicate file detection
// and deep app uninstallation.
package cleaner

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/macpath"
	"github.com/lcajigasm/omega/internal/quarantine"
	"github.com/lcajigasm/omega/internal/runner"
)

var goos = runtime.GOOS

// ArtifactDir represents an identified build or dependency artifact folder.
type ArtifactDir struct {
	Project   string `json:"project"`
	Version   string `json:"version,omitempty"`
	Protected bool   `json:"protected,omitempty"`

	Path    string    `json:"path"`
	Type    string    `json:"type"` // "node_modules", "target", ".venv", etc.
	Size    int64     `json:"size"` // bytes
	ModTime time.Time `json:"mod_time"`
	DaysOld int       `json:"days_old"`
	// Usage is the allocated and reclaimable size of this folder alone:
	// files hard-linked from elsewhere (a pnpm store, another checkout)
	// are not reclaimable by removing it.
	Usage *VolumeUsage `json:"usage,omitempty"`
}

// DuplicateGroup represents a group of identical files sharing the same SHA-256 hash.
type DuplicateGroup struct {
	Hash  string   `json:"hash"`
	Size  int64    `json:"size"` // bytes, of each file
	Paths []string `json:"paths"`
}

// AppArtifacts holds all files and directories discovered for an application.
type AppArtifacts struct {
	AppName   string   `json:"app_name"`
	AppBundle string   `json:"app_bundle,omitempty"`
	DataPaths []string `json:"data_paths"`
	// Manual are leftovers omega can detect but will not trash automatically
	// (Dock tiles, Login Items). Shown so the user can clean them by hand.
	Manual []string `json:"manual,omitempty"`
	// Similar are installed applications whose name contains the one asked
	// for. They are not selected.
	Similar     []string `json:"similar,omitempty"`
	TotalSizeMB float64  `json:"total_size_mb"`
}

// LargeFile holds details for a large file.
type LargeFile struct {
	Path string `json:"path"`
	Size int64  `json:"size"` // bytes
}

// artifactRule says what a folder name is taken for, and what has to be true
// before it is: a name alone is not enough to delete a folder. "build" and
// "target" are ordinary words (a branch build/x is the folder
// .git/refs/heads/build, and plenty of projects keep sources under build/).
type artifactRule struct {
	kind string
	// beside lists files of which one must sit next to the folder, in the
	// project that produces it. inside lists files of which one must be in
	// it. With both empty the name is specific enough.
	beside []string
	inside []string
}

var artifactRules = map[string]artifactRule{
	".gocache":      {kind: "Go", beside: []string{"go.mod"}},
	"obj":           {kind: ".NET", inside: []string{"project.assets.json"}},
	"node_modules":  {kind: "Node.js", beside: []string{"package.json"}},
	"target":        {kind: "Rust/Java", beside: []string{"Cargo.toml", "pom.xml", "build.sbt"}},
	".venv":         {kind: "Python", inside: []string{"pyvenv.cfg"}},
	"venv":          {kind: "Python", inside: []string{"pyvenv.cfg"}},
	".pytest_cache": {kind: "Python Test"},
	".ruff_cache":   {kind: "Python Ruff"},
	".mypy_cache":   {kind: "Python Mypy"},
	"__pycache__":   {kind: "Python Bytecode"},
	".gradle":       {kind: "Gradle", beside: []string{"build.gradle", "build.gradle.kts", "settings.gradle", "settings.gradle.kts", "gradlew"}},
	"build":         {kind: "Build Output", beside: []string{"build.gradle", "build.gradle.kts"}, inside: []string{"CMakeCache.txt"}},
	"DerivedData":   {kind: "Xcode", inside: []string{"info.plist", "ModuleCache.noindex"}},
	".next":         {kind: "Next.js", beside: []string{"package.json"}},
	".nuxt":         {kind: "Nuxt.js", beside: []string{"package.json"}},
	".turbo":        {kind: "Turborepo", beside: []string{"package.json"}},
}

// matches reports whether the folder at path is what the rule describes.
func (r artifactRule) matches(path string) bool {
	if len(r.beside) == 0 && len(r.inside) == 0 {
		return true
	}
	for _, f := range r.beside {
		if fi, err := os.Stat(filepath.Join(filepath.Dir(path), f)); err == nil && !fi.IsDir() {
			return true
		}
	}
	for _, f := range r.inside {
		if _, err := os.Stat(filepath.Join(path, f)); err == nil {
			return true
		}
	}
	return false
}

// tracked reports whether git keeps files of the folder: then it is part of
// the project, not something a build can make again.
func tracked(path string) bool {
	if _, err := exec.LookPath("git"); err != nil {
		return false
	}
	if runner.UntrustedGitConfig(filepath.Dir(path)) {
		return true // not looked into: taken for part of the project, so kept
	}
	cmd := exec.Command("git", "-C", filepath.Dir(path), "ls-files", "--", filepath.Base(path))
	cmd.Env = append(os.Environ(), runner.GitEnv()...)
	cmd.Stderr = nil
	out, err := cmd.Output()
	return err == nil && len(strings.TrimSpace(string(out))) > 0
}

// activityCap is how many entries of a project are read to date it. A
// project with more is taken for active: the walk goes in name order, and
// stopping early would miss src/ after a large assets/.
var activityCap = 20000

// gitOutput runs git in dir and returns what it printed. ok is false when
// git is missing, dir is not in a repository or git took too long.
func gitOutput(dir string, args ...string) (out []byte, ok bool) {
	if runner.UntrustedGitConfig(dir) {
		return nil, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	// Looking must not write: git status refreshes .git/index otherwise,
	// and the next scan would take that for work on the project.
	// Nor run anything: the folder may be one the user only unpacked, with
	// a .git/config of its own that names a program for git status to call.
	cmd.Env = append(append(os.Environ(), "GIT_OPTIONAL_LOCKS=0"), runner.GitEnv()...)
	out, err := cmd.Output()
	return out, err == nil
}

// lastActivity is when the project that owns an artifact folder was last
// worked on. The folder's own date does not say: installing a dependency
// months ago and editing sources today leaves node_modules old. So it is
// the newest date among the folder, the project's files and folders (other
// artifact folders left out), what git touches on every commit, checkout
// or fetch, the last commit of the project and the files git reports as
// changed. When that cannot be established the answer is now: the project
// counts as active.
func lastActivity(artifact string, info os.FileInfo) time.Time {
	newest := info.ModTime()
	see := func(t time.Time) {
		if t.After(newest) {
			newest = t
		}
	}
	project := filepath.Dir(artifact)
	for _, f := range []string{".git/index", ".git/HEAD", ".git/logs/HEAD", ".git/FETCH_HEAD"} {
		if fi, err := os.Stat(filepath.Join(project, f)); err == nil {
			see(fi.ModTime())
		}
	}
	if top, ok := gitOutput(project, "rev-parse", "--show-toplevel"); ok {
		root := strings.TrimSpace(string(top))
		if out, ok := gitOutput(project, "log", "-1", "--format=%ct", "--", "."); ok {
			if sec, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64); err == nil {
				see(time.Unix(sec, 0))
			}
		}
		out, ok := gitOutput(project, "status", "--porcelain", "-z", "--", ".")
		if !ok {
			return time.Now()
		}
		// Each entry is "XY path"; a rename is followed by the old path
		// alone. A changed file counts by its date, a deleted one by the
		// date of the folder it was in.
		for _, entry := range bytes.Split(out, []byte{0}) {
			name := string(entry)
			if len(name) > 3 && name[2] == ' ' {
				name = name[3:]
			}
			if name == "" {
				continue
			}
			path := filepath.Join(root, filepath.FromSlash(name))
			if _, isArtifact := artifactRules[filepath.Base(path)]; isArtifact {
				continue // the artifact folder itself, not ignored by git
			}
			if fi, err := os.Lstat(path); err == nil {
				see(fi.ModTime())
			} else if fi, err := os.Lstat(filepath.Dir(path)); err == nil {
				see(fi.ModTime())
			}
		}
	}
	seen := 0
	capped := false
	_ = filepath.Walk(project, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if seen++; seen > activityCap {
			capped = true
			return filepath.SkipAll
		}
		if fi.IsDir() && path != project {
			if _, ok := artifactRules[fi.Name()]; ok || fi.Name() == ".git" {
				return filepath.SkipDir
			}
		}
		see(fi.ModTime())
		return nil
	})
	if capped {
		return time.Now()
	}
	return newest
}

// FindArtifacts scans given roots for build and dependency folders of
// projects that have not been worked on for daysOld days. A folder counts
// only when its project is recognisable (see artifactRules), git does not
// track its files, and it is not inside a .git folder.
func FindArtifacts(roots []string, daysOld int) []ArtifactDir {
	found, _ := FindArtifactsUsage(roots, daysOld)
	return found
}

// FindArtifactsUsage is FindArtifacts with the per-volume usage of every
// artifact together, each inode counted once.
func FindArtifactsUsage(roots []string, daysOld int) ([]ArtifactDir, map[string]*VolumeUsage) {
	cutoff := time.Now().AddDate(0, 0, -daysOld)
	type candidate struct {
		path    string
		shown   string
		kind    string
		modTime time.Time
	}
	var cands []candidate

	for _, root := range roots {
		// WalkDir does not follow a link, and ~/Dev is often one. What is
		// found is still reported under the root as it was given.
		real, err := filepath.EvalSymlinks(root)
		if err != nil {
			real = root
		}
		_ = filepath.WalkDir(real, func(path string, d fs.DirEntry, err error) error {
			if err != nil || !d.IsDir() {
				return nil
			}
			name := d.Name()
			if name == ".git" {
				return filepath.SkipDir
			}
			rule, ok := artifactRules[name]
			if !ok || path == real {
				return nil
			}
			if !rule.matches(path) {
				// A folder that only shares the name: look inside it like
				// any other, there may be projects below.
				return nil
			}
			if tracked(path) {
				return filepath.SkipDir
			}
			info, ierr := d.Info()
			if ierr != nil {
				return filepath.SkipDir
			}
			if active := lastActivity(path, info); active.Before(cutoff) {
				shown := path
				if rel, err := filepath.Rel(real, path); err == nil {
					shown = filepath.Join(root, rel)
				}
				cands = append(cands, candidate{
					path:    path,
					shown:   shown,
					kind:    rule.kind + " (" + name + ")",
					modTime: active,
				})
			}
			return filepath.SkipDir // Do not descend inside artifact directory
		})
	}

	if len(cands) == 0 {
		return nil, nil
	}

	// Measure matched artifact folders concurrently.
	var shared Meter
	results := make([]ArtifactDir, len(cands))
	workers := min(max(runtime.NumCPU(), 2), 6, len(cands))
	jobs := make(chan int, len(cands))
	for i := range cands {
		jobs <- i
	}
	close(jobs)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				c := cands[idx]
				var own Meter
				size := own.MeasureAlso(context.Background(), c.path, &shared)
				usage := own.Combined()
				results[idx] = ArtifactDir{
					Project: filepath.Dir(c.shown), Version: projectVersion(filepath.Dir(c.path)), Protected: protectedArtifact(c.path),
					Path:    c.shown,
					Type:    c.kind,
					Size:    size,
					ModTime: c.modTime,
					DaysOld: int(time.Since(c.modTime).Hours() / 24),
					Usage:   &usage,
				}
			}
		}()
	}
	wg.Wait()

	// Sort largest first
	sort.Slice(results, func(i, j int) bool {
		return results[i].Size > results[j].Size
	})

	return results, shared.Volumes
}

// PruneArtifact removes the specified artifact directory.
func PruneArtifact(path string) error {
	if e := checkArtifact(path); e != nil {
		return e
	}
	if err := macpath.CheckTree(path); err != nil {
		return err
	}
	return os.RemoveAll(path)
}

// OpenCleanupJournal checks access before accepting a batch of moves.
func OpenCleanupJournal() (*quarantine.Journal, error) {
	j, err := quarantine.OpenDefault()
	if err == nil {
		err = checkJournalAccess(j.Path())
	}
	if err != nil {
		return nil, journalError(quarantine.DefaultPath(), err)
	}
	return j, nil
}

func journalError(path string, err error) error {
	return fmt.Errorf("%s: %w", i18n.T("cleanup.repair", path), err)
}

func checkJournalAccess(path string) error {
	// Never truncate an existing journal. Also check the directory used for
	// atomic replacement, including when there is no journal yet.
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() || info.Mode().Perm()&0222 == 0 {
			return os.ErrPermission
		}
		if info.Size() == 0 {
			return io.ErrUnexpectedEOF
		}
		f, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err != nil {
			return err
		}
		if err = f.Close(); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".journal-check-*")
	if err != nil {
		return err
	}
	return errors.Join(f.Close(), os.Remove(f.Name()))
}

// RemoveJournaled requires a journal even for explicit permanent deletion on Windows.
func RemoveJournaled(journal *quarantine.Journal, path, category string) (string, error) {
	if journal == nil || journal.Path() == "" {
		return "", journalError(quarantine.DefaultPath(), errors.New("nil journal"))
	}
	e, err := quarantine.Move(journal, path, category)
	if err != nil {
		if runtime.GOOS == "windows" && errors.Is(err, quarantine.ErrNoRestoreAvailable) {
			return Remove(path)
		}
		return "", err
	}
	return e.Moved, nil
}

// PruneArtifactQuarantine uses the same safeguards as uninstall.
func PruneArtifactQuarantine(journal *quarantine.Journal, path string) error {
	if e := checkArtifact(path); e != nil {
		return e
	}
	_, err := RemoveJournaled(journal, path, "disk")
	return err
}

// ScanOptions say how FindDuplicates and FindLargeFiles walk a folder.
type ScanOptions struct {
	MinBytes int64 // files smaller than this are left out
	// Skip lists folders not to go into (absolute paths). A folder that is
	// the scanned one, or holds it, is gone into all the same.
	Skip []string
	// Progress, when set, is called now and then with the folders and
	// files seen so far.
	Progress func(dirs, files int)
}

// ScanStats say what a walk saw and what it could not.
type ScanStats struct {
	Dirs       int      `json:"dirs"`
	Files      int      `json:"files"`
	Unreadable []string `json:"unreadable,omitempty"` // folders that could not be read
	Skipped    []string `json:"skipped,omitempty"`    // folders left out on purpose
	// Interrupted is a walk stopped by its context: what was found up to
	// then is returned.
	Interrupted bool `json:"interrupted,omitempty"`
}

// walk visits the files of dir. A dir that cannot be read at all is an
// error; a folder inside it that cannot be read (macOS privacy settings,
// another user's) is counted in Unreadable and passed over.
func walk(ctx context.Context, dir string, opts ScanOptions, visit func(path string, info fs.FileInfo)) (ScanStats, error) {
	var st ScanStats
	fi, err := os.Stat(dir)
	if err != nil {
		return st, err
	}
	if !fi.IsDir() {
		return st, fmt.Errorf("%s is not a folder", dir)
	}
	if fi, e := os.Stat(dir); e == nil {
		if err := macpath.Local(dir, fi); err != nil {
			return st, err
		}
	}
	if _, err := os.ReadDir(dir); err != nil {
		return st, err
	}
	root, _ := filepath.Abs(dir)
	skip := map[string]bool{}
	for _, p := range opts.Skip {
		p = filepath.Clean(p)
		if p != root && !strings.HasPrefix(root, p+string(filepath.Separator)) {
			skip[p] = true
		}
	}
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			st.Interrupted = true
			return filepath.SkipAll
		}
		if err != nil {
			if d != nil && d.IsDir() || path == dir {
				st.Unreadable = append(st.Unreadable, path)
			}
			return nil
		}
		if d.IsDir() {
			if runtime.GOOS == "darwin" {
				if fi, e := d.Info(); e != nil || macpath.Local(path, fi) != nil {
					st.Skipped = append(st.Skipped, path)
					return filepath.SkipDir
				}
			}
			if abs, aerr := filepath.Abs(path); aerr == nil && skip[abs] {
				st.Skipped = append(st.Skipped, path)
				return filepath.SkipDir
			}
			st.Dirs++
		} else if d.Type().IsRegular() {
			st.Files++
			if info, ierr := d.Info(); ierr == nil {
				if macpath.Local(path, info) != nil {
					st.Skipped = append(st.Skipped, path)
					return nil
				}
				visit(path, info)
			}
		}
		if opts.Progress != nil && (st.Dirs+st.Files)%500 == 0 {
			opts.Progress(st.Dirs, st.Files)
		}
		return nil
	})
	return st, err
}

// FindDuplicates finds identical files in dir: same size first, then same
// 4 KB prefix hash (to reject distinct large files without reading them in
// full), then full SHA-256 computed in parallel. Files under opts.MinBytes
// (1 MB when 0) are left out.
func FindDuplicates(ctx context.Context, dir string, opts ScanOptions) ([]DuplicateGroup, ScanStats, error) {
	if opts.MinBytes <= 0 {
		opts.MinBytes = 1 << 20 // hashing tiny files says little and takes long
	}
	bySize := make(map[int64][]string)
	st, err := walk(ctx, dir, opts, func(path string, info fs.FileInfo) {
		if info.Size() >= opts.MinBytes {
			bySize[info.Size()] = append(bySize[info.Size()], path)
		}
	})
	if err != nil {
		return nil, st, err
	}

	// Stage 1: fast 4 KB prefix hash for size collisions.
	type fullJob struct {
		size int64
		path string
	}
	var toFullHash []fullJob
	for size, files := range bySize {
		if len(files) < 2 {
			continue
		}
		byPrefix := make(map[[32]byte][]string)
		for _, f := range files {
			if ctx.Err() != nil {
				st.Interrupted = true
				break
			}
			if ph, herr := hashFilePrefix(f, 4096); herr == nil {
				byPrefix[ph] = append(byPrefix[ph], f)
			}
		}
		if ctx.Err() != nil {
			break
		}
		for _, matching := range byPrefix {
			if len(matching) < 2 {
				continue
			}
			for _, f := range matching {
				toFullHash = append(toFullHash, fullJob{size: size, path: f})
			}
		}
	}

	// Stage 2: parallel full SHA-256 for prefix collisions.
	type fullRes struct {
		size int64
		path string
		hash string
		ok   bool
	}
	res := make([]fullRes, len(toFullHash))
	if len(toFullHash) > 0 && ctx.Err() == nil {
		workers := min(max(runtime.NumCPU(), 2), 6, len(toFullHash))
		jobs := make(chan int, len(toFullHash))
		for i := range toFullHash {
			jobs <- i
		}
		close(jobs)
		var wg sync.WaitGroup
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for idx := range jobs {
					if ctx.Err() != nil {
						return
					}
					j := toFullHash[idx]
					if h, herr := hashFile(j.path); herr == nil {
						res[idx] = fullRes{size: j.size, path: j.path, hash: h, ok: true}
					}
				}
			}()
		}
		wg.Wait()
		if ctx.Err() != nil {
			st.Interrupted = true
		}
	}

	type groupKey struct {
		size int64
		hash string
	}
	byGroup := make(map[groupKey][]string)
	for _, r := range res {
		if r.ok {
			k := groupKey{size: r.size, hash: r.hash}
			byGroup[k] = append(byGroup[k], r.path)
		}
	}

	var duplicates []DuplicateGroup
	for k, matching := range byGroup {
		if len(matching) > 1 {
			sort.Strings(matching)
			duplicates = append(duplicates, DuplicateGroup{Hash: k.hash, Size: k.size, Paths: matching})
		}
	}

	sort.Slice(duplicates, func(i, j int) bool {
		wi := duplicates[i].Size * int64(len(duplicates[i].Paths)-1)
		wj := duplicates[j].Size * int64(len(duplicates[j].Paths)-1)
		if wi != wj {
			return wi > wj
		}
		return duplicates[i].Paths[0] < duplicates[j].Paths[0]
	})
	return duplicates, st, nil
}

func hashFilePrefix(path string, n int64) ([32]byte, error) {
	var zero [32]byte
	f, err := macpath.OpenLocal(path)
	if err != nil {
		return zero, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.CopyN(h, f, n); err != nil && !errors.Is(err, io.EOF) {
		return zero, err
	}
	var sum [32]byte
	h.Sum(sum[:0])
	return sum, nil
}

func hashFile(path string) (string, error) {
	f, err := macpath.OpenLocal(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// FindLargeFiles returns the files of dir of opts.MinBytes or more (100 MB
// when 0), largest first, all of them: the caller decides how many to show.
func FindLargeFiles(ctx context.Context, dir string, opts ScanOptions) ([]LargeFile, ScanStats, error) {
	if opts.MinBytes <= 0 {
		opts.MinBytes = 100 << 20
	}
	var files []LargeFile
	st, err := walk(ctx, dir, opts, func(path string, info fs.FileInfo) {
		if info.Size() >= opts.MinBytes {
			files = append(files, LargeFile{Path: path, Size: info.Size()})
		}
	})
	if err != nil {
		return nil, st, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Size > files[j].Size })
	return files, st, nil
}

// ErrAppName is returned for a name too short to stand for one application.
var ErrAppName = errors.New("the application name needs at least two characters")

// ErrSystemApp is returned for an application that is part of macOS.
var ErrSystemApp = errors.New("is part of macOS and cannot be uninstalled")

// bundleID reads CFBundleIdentifier from an app bundle.
var bundleID = func(bundle string) string {
	out, err := exec.Command("/usr/bin/defaults", "read", filepath.Join(bundle, "Contents", "Info"), "CFBundleIdentifier").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// bundleNames are the names an app goes by inside its bundle: the program
// it runs and its short name. Visual Studio Code runs "Code" and keeps its
// data in a folder called Code.
var bundleNames = func(bundle string) []string {
	var out []string
	for _, key := range []string{"CFBundleExecutable", "CFBundleName"} {
		b, err := exec.Command("/usr/bin/defaults", "read", filepath.Join(bundle, "Contents", "Info"), key).Output()
		if err == nil && strings.TrimSpace(string(b)) != "" {
			out = append(out, strings.TrimSpace(string(b)))
		}
	}
	return out
}

// ErrOtherApp is returned for a name that no app has, but that an installed
// app uses inside: its data folders would be taken for the leftovers of an
// app that is not there.
var ErrOtherApp = errors.New("is not an installed app, but the internal name of one")

// appDirs are where applications the user installed are looked up on a Mac.
var appDirs = func(home string) []string {
	return []string{"/Applications", filepath.Join(home, "Applications")}
}

// systemAppDirs are where the applications that come with macOS are.
var systemAppDirs = []string{"/System/Applications", "/System/Applications/Utilities"}

// appleID reports whether an identifier (or a file named after one) is
// Apple's.
func appleID(s string) bool { return strings.HasPrefix(strings.ToLower(s), "com.apple.") }

// looksLikeID reports whether a name is written as a bundle identifier.
func looksLikeID(s string) bool { return strings.Count(s, ".") >= 2 }

// ownedBy reports whether an entry of a Library (or config) folder belongs
// to the application. The whole name has to be the application's name or
// its bundle identifier, optionally followed by a dot and more
// ("com.foo.Bar.plist", "com.foo.Bar.helper"). Part of a name is not
// enough: "Code" is not "Xcode", and "Arc" is not "Search".
//
// id is read from the installed bundle. Without one (the app is already
// gone) only what the user wrote counts, a folder name or a whole
// identifier: taking any identifier that ends in the name gave Mail the
// data of com.apple.mail and Desktop that of com.figma.Desktop. Apple's
// identifiers are matched only through an installed bundle.
func ownedBy(entry, appName, id string) bool {
	lower := strings.ToLower(entry)
	stem := lower
	for _, ext := range []string{".plist", ".savedstate", ".binarycookies"} {
		stem = strings.TrimSuffix(stem, ext)
	}
	name := strings.ToLower(appName)
	if id == "" && looksLikeID(name) {
		id = name
		if appleID(id) {
			return false
		}
	}
	if id != "" {
		id = strings.ToLower(id)
		if stem == id || strings.HasPrefix(lower, id+".") {
			return true
		}
	}
	return stem == name && !appleID(stem)
}

// FindAppArtifacts locates one application and what it left in the user's
// folders. The application is found by its exact name (case does not
// matter); Similar lists the installed ones that only contain the name, and
// nothing of those is selected.
func FindAppArtifacts(appName string) (*AppArtifacts, error) {
	appName = strings.TrimSuffix(strings.TrimSpace(appName), ".app")
	if len([]rune(appName)) < 2 || strings.ContainsAny(appName, `/\`) {
		return nil, ErrAppName
	}
	home, _ := os.UserHomeDir()
	app := &AppArtifacts{AppName: appName}
	appNameLower := strings.ToLower(appName)
	id := ""

	var searchDirs []string
	switch goos {
	case "darwin":
		for _, dir := range systemAppDirs {
			entries, _ := os.ReadDir(dir)
			for _, e := range entries {
				if strings.EqualFold(e.Name(), appName+".app") {
					return nil, fmt.Errorf("%s %w", strings.TrimSuffix(e.Name(), ".app"), ErrSystemApp)
				}
			}
		}
		for _, dir := range appDirs(home) {
			entries, _ := os.ReadDir(dir)
			for _, e := range entries {
				if !strings.HasSuffix(e.Name(), ".app") {
					continue
				}
				base := strings.TrimSuffix(e.Name(), ".app")
				switch {
				case strings.EqualFold(base, appName):
					if app.AppBundle == "" {
						app.AppBundle = filepath.Join(dir, e.Name())
					}
				case strings.Contains(strings.ToLower(base), appNameLower):
					app.Similar = append(app.Similar, base)
				}
			}
		}
		if app.AppBundle == "" && !looksLikeID(appName) {
			for _, dir := range appDirs(home) {
				entries, _ := os.ReadDir(dir)
				for _, e := range entries {
					if !strings.HasSuffix(e.Name(), ".app") {
						continue
					}
					for _, n := range bundleNames(filepath.Join(dir, e.Name())) {
						if strings.EqualFold(n, appName) {
							return nil, fmt.Errorf("%s %w (%s); give that app's name to uninstall it", appName, ErrOtherApp, strings.TrimSuffix(e.Name(), ".app"))
						}
					}
				}
			}
		}
		if app.AppBundle != "" {
			id = bundleID(app.AppBundle)
			// Safari is the one system app kept in /Applications.
			if strings.EqualFold(id, "com.apple.Safari") {
				return nil, fmt.Errorf("%s %w", appName, ErrSystemApp)
			}
			app.TotalSizeMB += float64(dirSizeMB(app.AppBundle))
		}
		// Mole-level leftovers: cover the Library dirs apps commonly litter.
		// Ambiguous shared dirs are still filtered by ownedBy / relatives.
		for _, d := range []string{
			"Application Support", "Caches", "Preferences", "Saved Application State",
			"Logs", "Containers", "Group Containers", "HTTPStorages", "WebKit",
			"LaunchAgents", "Input Methods", "Cookies", "Application Scripts",
			"Email Assistants", "PDF Services", "Internet Plug-Ins", "QuickLook",
			"Services", "Spell", "SyncedPreferences",
		} {
			searchDirs = append(searchDirs, filepath.Join(home, "Library", d))
		}
		searchDirs = append(searchDirs,
			filepath.Join("/Library", "LaunchAgents"),
			filepath.Join("/Library", "LaunchDaemons"),
		)
	case "windows":
		searchDirs = []string{
			filepath.Join(home, "AppData/Roaming"),
			filepath.Join(home, "AppData/Local"),
		}
	default:
		searchDirs = []string{
			filepath.Join(home, ".config"),
			filepath.Join(home, ".local/share"),
			filepath.Join(home, ".cache"),
		}
	}

	// An identifier read from a bundle is taken as one only when it is
	// written as one: an app that calls itself "com" would own every
	// com.* file of the Library.
	if id != "" && !looksLikeID(id) {
		id = ""
	}
	// Other installed apps whose identifier starts with this one
	// (com.google.Chrome and com.google.Chrome.canary): their data is
	// theirs, though its name starts with this app's identifier.
	var relatives []string
	if id != "" && goos == "darwin" {
		for _, dir := range appDirs(home) {
			entries, _ := os.ReadDir(dir)
			for _, e := range entries {
				bundle := filepath.Join(dir, e.Name())
				if !strings.HasSuffix(e.Name(), ".app") || bundle == app.AppBundle {
					continue
				}
				if other := strings.ToLower(bundleID(bundle)); strings.HasPrefix(other, strings.ToLower(id)+".") {
					relatives = append(relatives, other)
				}
			}
		}
	}
	anothers := func(entry string) bool {
		for _, other := range relatives {
			if ownedBy(entry, "", other) {
				return true
			}
		}
		return false
	}

	for _, sDir := range searchDirs {
		entries, _ := os.ReadDir(sDir)
		for _, e := range entries {
			if ownedBy(e.Name(), appName, id) && !anothers(e.Name()) {
				p := filepath.Join(sDir, e.Name())
				app.DataPaths = append(app.DataPaths, p)
				app.TotalSizeMB += float64(dirSizeMB(p))
			}
		}
	}

	if goos == "darwin" && app.AppBundle != "" {
		app.Manual = append(app.Manual, dockAndLoginHints(app.AppName, app.AppBundle)...)
	}

	return app, nil
}

// trashDir is where removed things go, or "" where there is no such place.
func trashDir() string {
	home, _ := os.UserHomeDir()
	switch goos {
	case "darwin":
		return filepath.Join(home, ".Trash")
	case "windows":
		return ""
	}
	// The trash of the desktop, where its specification puts it.
	data := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(data) {
		data = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(data, "Trash", "files")
}

// Remove takes a file or a folder away without deleting it where the system
// has a place for that: the Trash on a Mac, the trash folder of the desktop
// on Linux. It returns where it went, or "" when it was deleted (Windows,
// where the Recycle Bin cannot be reached from here).
func Remove(path string) (string, error) {
	if err := macpath.CheckTree(path); err != nil {
		return "", err
	}
	dir := trashDir()
	if dir == "" {
		return "", os.RemoveAll(path)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	// Never copy and delete: when the Trash is on another volume the move
	// fails and the files stay where they are.
	dest, err := moveUnique(path, dir)
	if err != nil {
		return "", err
	}
	if goos != "darwin" {
		info := filepath.Join(filepath.Dir(dir), "info")
		if os.MkdirAll(info, 0o700) == nil {
			abs, err := filepath.Abs(path)
			if err != nil {
				abs = path
			}
			// The specification wants the path escaped as in a URL.
			body := "[Trash Info]\nPath=" + (&url.URL{Path: filepath.ToSlash(abs)}).EscapedPath() +
				"\nDeletionDate=" + time.Now().Format("2006-01-02T15:04:05") + "\n"
			_ = os.WriteFile(filepath.Join(info, filepath.Base(dest)+".trashinfo"), []byte(body), 0o600)
		}
	}
	return dest, nil
}

// moveUnique moves path into dir under a name nothing there has: its own,
// or with " 2", " 3"… added. It never replaces what is in dir. os.Rename
// alone would: it puts a file over a file of the same name without a word.
func moveUnique(path, dir string) (string, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	base := filepath.Base(path)
	stem, ext := base, ""
	// The number goes before the extension of a file and of an app bundle;
	// other folders have dots in their names that are not extensions.
	if !fi.IsDir() || strings.HasSuffix(base, ".app") {
		ext = filepath.Ext(base)
		stem = strings.TrimSuffix(base, ext)
		if stem == "" {
			stem, ext = base, ""
		}
	}
	for n := 1; n < 100000; n++ {
		dest := filepath.Join(dir, base)
		if n > 1 {
			dest = filepath.Join(dir, fmt.Sprintf("%s %d%s", stem, n, ext))
		}
		if fi.IsDir() {
			// A folder cannot be moved over a file or a folder with
			// something in it: the move fails and the next name is tried.
			if _, err := os.Lstat(dest); err == nil {
				continue
			}
			err := os.Rename(path, dest)
			if err == nil {
				return dest, nil
			}
			if _, statErr := os.Lstat(path); statErr != nil {
				return "", err
			}
			if _, statErr := os.Lstat(dest); statErr == nil {
				continue // taken in the meantime
			}
			return "", err
		}
		// A file: hold the name with an empty file made by this call, which
		// fails when the name is taken, and move over that.
		hold, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		hold.Close()
		if err := os.Rename(path, dest); err != nil {
			os.Remove(dest)
			return "", err
		}
		return dest, nil
	}
	return "", fmt.Errorf("no free name for %s in %s", base, dir)
}

func dirSize(path string) int64 {
	return new(Meter).Measure(context.Background(), path)
}

func dirSizeMB(path string) int64 { return dirSize(path) / (1024 * 1024) }
