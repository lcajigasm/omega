package gitops

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// GraveyardRepo is a repository with no commit or working-tree activity in a while.
type GraveyardRepo struct {
	Path            string    `json:"path"`
	Name            string    `json:"name"`
	LastActive      time.Time `json:"last_active"`
	InactiveDays    int       `json:"inactive_days"`
	HasRemote       bool      `json:"has_remote"`
	HasUncommitted  bool      `json:"has_uncommitted"`
	UnpushedCount   int       `json:"unpushed_count"`
	GitSize         int64     `json:"git_size"`
	DefaultBranch   string    `json:"default_branch,omitempty"`
	OnDefaultBranch bool      `json:"on_default_branch"`
}

// Graveyard lists repos under roots whose last commit or edit is older than inactive.
func Graveyard(ctx context.Context, roots []string, inactive time.Duration) ([]GraveyardRepo, error) {
	repos := FindRepos(roots)
	now := time.Now()
	var out []GraveyardRepo
	for _, repo := range repos {
		if ctx.Err() != nil {
			break
		}
		st, err := CheckRepo(ctx, repo)
		if err != nil {
			continue
		}
		active := repoLastActive(ctx, repo)
		if age := now.Sub(active); age < inactive {
			continue
		}
		rem, _ := git(ctx, repo, "remote")
		hasRemote := strings.TrimSpace(rem) != ""
		out = append(out, GraveyardRepo{
			Path: repo, Name: filepath.Base(repo), LastActive: active,
			InactiveDays: int(now.Sub(active).Hours() / 24), HasRemote: hasRemote,
			HasUncommitted: st.HasUncommitted, UnpushedCount: st.UnpushedCount, GitSize: st.GitSize,
			DefaultBranch: st.DefaultBranch, OnDefaultBranch: st.OnDefault,
		})
	}
	return out, nil
}

// repoLastActive is the latest of the last commit and obvious working-tree touches.
func repoLastActive(ctx context.Context, repo string) time.Time {
	newest := time.Time{}
	see := func(t time.Time) {
		if t.After(newest) {
			newest = t
		}
	}
	if fi, err := os.Stat(repo); err == nil {
		see(fi.ModTime())
	}
	for _, f := range []string{".git/index", ".git/FETCH_HEAD", ".git/logs/HEAD"} {
		if fi, err := os.Stat(filepath.Join(repo, f)); err == nil {
			see(fi.ModTime())
		}
	}
	out, err := git(ctx, repo, "log", "-1", "--format=%ct")
	if err == nil {
		if sec, err := strconv.ParseInt(strings.TrimSpace(out), 10, 64); err == nil && sec > 0 {
			see(time.Unix(sec, 0))
		}
	}
	if newest.IsZero() {
		return time.Now()
	}
	return newest
}
