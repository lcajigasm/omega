package cli

import (
	"context"
	"os"
	"runtime"
	"time"

	"github.com/lcajigasm/omega/internal/cleaner"
	"github.com/lcajigasm/omega/internal/i18n"
)

// DiskTreeEntry is one row the GUI can offer for Trash.
type DiskTreeEntry struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	Trashable bool   `json:"trashable"`
}

// DiskTreeReport matches `omega disk tree --json`, plus GUI pick rows.
type DiskTreeReport struct {
	Folder  string            `json:"folder"`
	Depth   int               `json:"depth"`
	Limit   int               `json:"limit"`
	Tree    *cleaner.DirNode  `json:"tree"`
	Stats   cleaner.ScanStats `json:"stats"`
	Entries []DiskTreeEntry   `json:"entries"`
	More    int               `json:"more,omitempty"`
}

// DiskTreeMoveResult is one folder moved (or skipped) from the GUI disk tree.
type DiskTreeMoveResult struct {
	Path   string `json:"path"`
	Detail string `json:"detail"`
	OK     bool   `json:"ok"`
}

// DiskTreeScan walks folder and returns a treemap snapshot for the desktop app.
// An empty folder scans the home directory.
func DiskTreeScan(folder string, depth, limit int, all bool) (DiskTreeReport, error) {
	home, _ := os.UserHomeDir()
	dir := folder
	if dir == "" {
		dir = home
	} else {
		var err error
		dir, err = diskFolder([]string{dir}, home)
		if err != nil {
			return DiskTreeReport{}, err
		}
	}
	opts := cleaner.ScanOptions{}
	if !all {
		opts.Skip = heavySkips()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	tree, st, err := cleaner.BuildDirTree(ctx, dir, opts, depth)
	if err != nil {
		return DiskTreeReport{}, err
	}
	entries, more := diskTreeEntries(tree, limit)
	return DiskTreeReport{Folder: dir, Depth: depth, Limit: limit, Tree: tree, Stats: st, Entries: entries, More: more}, nil
}

func diskTreeEntries(tree *cleaner.DirNode, limit int) ([]DiskTreeEntry, int) {
	if tree == nil || len(tree.Children) == 0 {
		return nil, 0
	}
	kids := tree.Children
	more := 0
	if limit > 0 && len(kids) > limit {
		more = len(kids) - limit
		kids = kids[:limit]
	}
	out := make([]DiskTreeEntry, 0, len(kids))
	for _, c := range kids {
		out = append(out, DiskTreeEntry{
			Path:      c.Path,
			Name:      c.Name,
			Size:      c.Size,
			Trashable: runtime.GOOS != "windows" && cleaner.AllowedTrashRoot(c.Path),
		})
	}
	return out, more
}

// DiskTreeTrash moves absolute folder paths to the system Trash via the
// quarantine journal. Paths outside the allowlist are rejected.
func DiskTreeTrash(paths []string, dryRun bool) ([]DiskTreeMoveResult, error) {
	return diskTreeMove(paths, dryRun, false)
}

// Only the CLI has a permanent-deletion prompt on Windows.
func diskTreeMove(paths []string, dryRun, permanent bool) ([]DiskTreeMoveResult, error) {
	var out []DiskTreeMoveResult
	if len(paths) == 0 {
		return out, nil
	}
	if dryRun {
		for _, p := range paths {
			out = append(out, DiskTreeMoveResult{Path: p, Detail: i18n.T("disk.tree_dry"), OK: true})
		}
		return out, nil
	}
	journal, err := cleaner.OpenCleanupJournal()
	if err != nil {
		return nil, err
	}
	failed := 0
	for _, p := range paths {
		if !cleaner.AllowedTrashRoot(p) {
			failed++
			out = append(out, DiskTreeMoveResult{Path: p, Detail: i18n.T("disk.tree_denied"), OK: false})
			continue
		}
		if runtime.GOOS == "windows" && !permanent {
			failed++
			out = append(out, DiskTreeMoveResult{Path: p, Detail: i18n.T("cleanup.permanent")})
			continue
		}
		dest, err := cleaner.RemoveJournaled(journal, p, "disk-tree")
		switch {
		case err != nil:
			failed++
			out = append(out, DiskTreeMoveResult{Path: p, Detail: err.Error(), OK: false})
		case dest != "":
			out = append(out, DiskTreeMoveResult{Path: p, Detail: i18n.T("uninstall.moved", tildePath(dest)), OK: true})
		default:
			out = append(out, DiskTreeMoveResult{Path: p, Detail: i18n.T("uninstall.removed"), OK: true})
		}
	}
	if failed > 0 {
		return out, exitCode(1)
	}
	return out, nil
}
