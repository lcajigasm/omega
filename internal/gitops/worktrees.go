package gitops

import (
	"context"
	"path/filepath"
	"strings"
)

// ListWorktrees returns linked worktree folders except the repository's main
// checkout (the first entry git lists).
func ListWorktrees(ctx context.Context, repo string) ([]string, error) {
	out, err := git(ctx, repo, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, line := range strings.Split(out, "\n") {
		if p, ok := strings.CutPrefix(strings.TrimSpace(line), "worktree "); ok {
			paths = append(paths, filepath.Clean(filepath.FromSlash(p)))
		}
	}
	if len(paths) <= 1 {
		return nil, nil
	}
	return paths[1:], nil
}
