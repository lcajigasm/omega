package deepclean

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// recentWork is how recent a worktree's last commit may be before it is
// offered only for review: it may still be the one somebody works in.
const recentWork = 48 * time.Hour

// staleWork is when an idle worktree is highlighted as old/stale.
const staleWork = 14 * 24 * time.Hour

// worktree is one entry of `git worktree list --porcelain`.
type worktree struct {
	path     string
	head     string
	branch   string // without refs/heads/; "" when detached
	locked   bool
	prunable bool
}

func parseWorktrees(out string) []worktree {
	var list []worktree
	var cur *worktree
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		switch {
		case strings.HasPrefix(line, "worktree "):
			// git writes C:/x on Windows: the path as the system writes it.
			list = append(list, worktree{path: filepath.Clean(filepath.FromSlash(strings.TrimPrefix(line, "worktree ")))})
			cur = &list[len(list)-1]
		case cur == nil:
		case strings.HasPrefix(line, "HEAD "):
			cur.head = strings.TrimPrefix(line, "HEAD ")
		case strings.HasPrefix(line, "branch "):
			cur.branch = strings.TrimPrefix(strings.TrimPrefix(line, "branch "), "refs/heads/")
		case line == "locked" || strings.HasPrefix(line, "locked "):
			cur.locked = true
		case line == "prunable" || strings.HasPrefix(line, "prunable "):
			cur.prunable = true
		}
	}
	return list
}

// changes is what `git status` says of a worktree, split by whose it is.
type changes struct {
	tracked []string // modified, added, deleted or renamed tracked files
	scratch []string // untracked files an agent's run wrote
	others  []string // other untracked files and folders: possibly the user's
}

func parseStatus(out string) changes {
	var c changes
	for _, entry := range strings.Split(out, "\x00") {
		if len(entry) < 4 {
			continue
		}
		code, path := entry[:2], entry[3:]
		switch code {
		case "??":
			if IsAgentScratch(path) {
				c.scratch = append(c.scratch, path)
			} else {
				c.others = append(c.others, path)
			}
		case "!!":
		default:
			c.tracked = append(c.tracked, path)
		}
	}
	return c
}

// scanWorktrees looks at the linked worktrees of one repository.
func scanWorktrees(ctx context.Context, repo string, busy []string, now time.Time) ([]Finding, error) {
	out, err := command(ctx, repo, "git", "worktree", "list", "--porcelain")
	if err != nil {
		return nil, fmt.Errorf("%s: %v", repo, err)
	}
	list := parseWorktrees(out)
	if len(list) <= 1 {
		return nil, nil
	}
	self := selfDir()
	var active []worktree
	var prunable []string
	needsServer := false
	// The first entry is the main checkout: never offered.
	for _, wt := range list[1:] {
		if wt.prunable {
			prunable = append(prunable, wt.path)
			continue
		}
		active = append(active, wt)
		if !wt.locked && !within(self, wt.path) && !isBusy(wt.path, busy) {
			needsServer = true
		}
	}

	var found []Finding
	if len(active) > 0 {
		def := ""
		var srv server
		if needsServer {
			// Run defaultBranch and askServer (network) concurrently.
			var wg sync.WaitGroup
			wg.Add(2)
			go func() {
				defer wg.Done()
				def = defaultBranch(ctx, repo)
			}()
			go func() {
				defer wg.Done()
				srv = askServer(ctx, repo)
			}()
			wg.Wait()
		}

		res := make([]Finding, len(active))
		workers := min(max(runtime.NumCPU(), 2), 4, len(active))
		jobs := make(chan int, len(active))
		for i := range active {
			jobs <- i
		}
		close(jobs)
		var wg sync.WaitGroup
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for idx := range jobs {
					res[idx] = inspectWorktree(ctx, repo, def, active[idx], busy, self, now, srv)
				}
			}()
		}
		wg.Wait()
		found = append(found, res...)
	}

	if len(prunable) > 0 {
		found = append(found, Finding{
			ID: id(KindWorktreeMeta, repo), Category: CatGit, Kind: KindWorktreeMeta,
			Title: fmt.Sprintf("%d worktree records whose folder is gone", len(prunable)), Path: repo, Repo: repo,
			Verdict: Safe, Reasons: []string{"git still lists them, but their folders were deleted: " + strings.Join(prunable, ", ")},
			Action: "git worktree prune in " + repo,
		})
	}
	return found, nil
}

func isBusy(wtPath string, busy []string) bool {
	for _, d := range busy {
		if within(d, wtPath) {
			return true
		}
	}
	return false
}

func inspectWorktree(ctx context.Context, repo, def string, wt worktree, busy []string, self string, now time.Time, srv server) Finding {
	name := filepath.Base(wt.path)
	f := Finding{
		ID: id(KindWorktree, wt.path), Category: CatAgents, Kind: KindWorktree,
		Path: wt.path, Repo: repo, Ref: wt.branch, Size: sizeOf(wt.path),
		Action: "git worktree remove --force " + wt.path + " (the branch and its commits stay in " + filepath.Base(repo) + ")",
	}
	if wt.branch == "" {
		f.Ref = "detached at " + short(wt.head)
	}
	f.Title = filepath.Base(repo) + " · " + name + " · " + f.Ref

	keep := func(why string) Finding {
		f.Verdict = Keep
		f.Reasons = append(f.Reasons, why)
		f.Action = "nothing: " + why
		return f
	}
	if wt.locked {
		return keep("the worktree is locked (git worktree lock)")
	}
	if within(self, wt.path) {
		return keep("omega is running from inside it")
	}
	for _, d := range busy {
		if within(d, wt.path) {
			return keep("a running process works in it (" + d + "): an agent session or a dev server")
		}
	}

	st, err := command(ctx, wt.path, "git", "status", "--porcelain=v1", "-z", "--no-renames", "--untracked-files=all")
	if err != nil {
		return keep("git could not read its state: " + err.Error())
	}
	f.WorktreeState, err = worktreeState(ctx, wt, st)
	if err != nil {
		return keep("cannot verify local changes: " + err.Error())
	}
	ch := parseStatus(st)
	f.Owner = owner(wt.path, ch.scratch)
	if f.Owner == "" && f.Category == CatAgents {
		f.Category = CatGit
	}

	if t, err := command(ctx, wt.path, "git", "log", "-1", "--format=%ct"); err == nil {
		if sec, err := strconv.ParseInt(strings.TrimSpace(t), 10, 64); err == nil {
			f.LastUsed = time.Unix(sec, 0)
		}
	}
	// The last commit, not the index: git status itself rewrites the index.
	recent := false
	stale := false
	if !f.LastUsed.IsZero() {
		age := now.Sub(f.LastUsed)
		if age >= staleWork {
			stale = true
			f.Reasons = append(f.Reasons, "stale: last commit "+ago(age))
		} else {
			f.Reasons = append(f.Reasons, "last commit "+ago(age))
		}
		recent = age < recentWork
	}

	// Where its commits are: a branch keeps them after the worktree goes.
	reachable := wt.branch != ""
	if !reachable {
		if out, err := command(ctx, repo, "git", "for-each-ref", "--contains", wt.head, "--count=1", "--format=%(refname)", "refs/heads", "refs/remotes"); err == nil && strings.TrimSpace(out) != "" {
			reachable = true
		}
	}
	if !reachable {
		f.Rescue = append(f.Rescue, "commit "+short(wt.head)+" is on no branch: saved as branch omega/rescued/"+name)
	}

	// How much of it is on the remote: the commits, checked with the
	// server, and each uncommitted file, by content.
	rs := remoteState(ctx, wt, ch, def, srv)
	f.Remote = &rs
	where := rs.Remote
	if rs.Branch != "" && rs.Remote != "" {
		where = rs.Remote + "/" + rs.Branch
	}
	switch {
	case rs.Remote == "":
		f.Reasons = append(f.Reasons, "the repository has no remote: nothing in it is anywhere else")
	case rs.OnServer && rs.Unpushed == 0:
		on := rs.Remote + "/" + rs.FoundOn
		if rs.FoundOn == "" {
			on = where
		}
		f.Reasons = append(f.Reasons, "commits pushed: the last one is on "+on+" ("+rs.Server+")")
	case rs.Unpushed > 0:
		f.Reasons = append(f.Reasons, fmt.Sprintf("%d commits are on no remote branch (they stay on the local branch %s) (%s)", rs.Unpushed, f.Ref, rs.Server))
	default:
		f.Reasons = append(f.Reasons, "the last commit is not on the server's "+where+" ("+rs.Server+")")
	}
	if rs.BranchGone {
		f.Reasons = append(f.Reasons, "the server no longer has "+where+": usually merged and deleted (deep_inspect shows the pull request)")
	}
	if def != "" {
		if _, err := command(ctx, repo, "git", "merge-base", "--is-ancestor", wt.head, def); err == nil && wt.head != revOf(ctx, repo, def) {
			f.Reasons = append(f.Reasons, "already merged into "+def)
		}
	}

	if len(ch.scratch) > 0 {
		f.Reasons = append(f.Reasons, fmt.Sprintf("%d agent files (%s)", len(ch.scratch), list(ch.scratch, 4)))
	}
	if len(rs.FilesOnRemote) > 0 {
		f.Reasons = append(f.Reasons, fmt.Sprintf("%d uncommitted files are already on the remote with the same content: %s",
			len(rs.FilesOnRemote), list(rs.FilesOnRemote, 4)))
	}
	if len(rs.FilesOnlyHere) > 0 {
		f.Rescue = append(f.Rescue, fmt.Sprintf("%d files changed or added here and on no remote branch (%s): saved as a patch and copies",
			len(rs.FilesOnlyHere), list(rs.FilesOnlyHere, 4)))
	}

	pushed := rs.Remote != "" && rs.OnServer && rs.Unpushed == 0
	// A stale worktree whose remote branch was deleted on the server (typical
	// after a squash-merged PR) and that has nothing to rescue is safe to
	// remove: its local branch and commits still remain in the main repo.
	goneAndStale := rs.BranchGone && stale && len(f.Rescue) == 0 && wt.branch != ""
	switch {
	case len(f.Rescue) > 0:
		f.Verdict = Review
		f.Action += "; first " + strings.Join(f.Rescue, "; ") + " under " + RescueRoot()
	case goneAndStale:
		f.Verdict = Safe
		f.Reasons = append(f.Reasons, "remote branch was deleted (likely merged) and worktree is old with no uncommitted changes; the local branch stays in "+filepath.Base(repo))
	case !pushed:
		f.Verdict = Review
		f.Reasons = append(f.Reasons, "not everything is on the remote: removing it loses nothing (the branch stays here), but this is the only copy of those commits")
	case recent:
		f.Verdict = Review
		f.Reasons = append(f.Reasons, "everything is on the remote, but it was worked on in the last two days: it may still be in use")
	default:
		f.Verdict = Safe
		f.Reasons = append(f.Reasons, "everything in it is on the remote: nothing is lost")
	}
	return f
}

// defaultBranch is the branch work is merged into, as gitops finds it.
func defaultBranch(ctx context.Context, repo string) string {
	if out, err := command(ctx, repo, "git", "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"); err == nil && strings.TrimSpace(out) != "" {
		return strings.TrimSpace(out)
	}
	for _, ref := range []string{"origin/main", "origin/master", "main", "master"} {
		if _, err := command(ctx, repo, "git", "rev-parse", "--verify", "--quiet", ref+"^{commit}"); err == nil {
			return ref
		}
	}
	return ""
}

// gitDirOf is the private git folder of a linked worktree (its .git file
// points to it).
func gitDirOf(wt string) string {
	data, err := os.ReadFile(filepath.Join(wt, ".git"))
	if err != nil {
		return filepath.Join(wt, ".git")
	}
	d := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(data)), "gitdir:"))
	if !filepath.IsAbs(d) {
		d = filepath.Join(wt, d)
	}
	return d
}

func short(sha string) string {
	if len(sha) > 10 {
		return sha[:10]
	}
	return sha
}

func list(items []string, max int) string {
	if len(items) <= max {
		return strings.Join(items, ", ")
	}
	return strings.Join(items[:max], ", ") + fmt.Sprintf(" and %d more", len(items)-max)
}

func ago(d time.Duration) string {
	switch {
	case d < time.Hour:
		return "less than an hour ago"
	case d < 48*time.Hour:
		return fmt.Sprintf("%d hours ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%d days ago", int(d.Hours()/24))
	}
}

// revOf is the commit a ref points to, or "".
func revOf(ctx context.Context, repo, ref string) string {
	out, err := command(ctx, repo, "git", "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// Include both index and working files so edits to an already dirty file
// invalidate approval even when porcelain status and file size are unchanged.
func worktreeState(ctx context.Context, wt worktree, status string) (string, error) {
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%s\x00%s", wt.head, wt.branch, status)
	if status != "" {
		index, err := command(ctx, wt.path, "git", "diff", "--cached", "--raw", "--no-abbrev", "--no-renames", "-z")
		if err != nil {
			return "", err
		}
		io.WriteString(h, index)
		for _, entry := range strings.Split(status, "\x00") {
			if len(entry) < 4 {
				continue
			}
			path := filepath.Join(wt.path, entry[3:])
			info, err := os.Lstat(path)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return "", err
			}
			fmt.Fprintf(h, "%s:%d:", info.Mode(), info.Size())
			if info.Mode().IsRegular() {
				file, err := os.Open(path)
				if err != nil {
					return "", err
				}
				_, err = io.Copy(h, file)
				file.Close()
				if err != nil {
					return "", err
				}
			} else if info.Mode()&os.ModeSymlink != 0 {
				link, err := os.Readlink(path)
				if err != nil {
					return "", err
				}
				io.WriteString(h, link)
			}
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
