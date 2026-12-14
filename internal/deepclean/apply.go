package deepclean

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/cleaner"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/quarantine"
)

// rescueLimit is the most Apply copies out of a worktree before removing it.
// More than that is not a leftover: the user decides by hand.
const rescueLimit = 1 << 30

// RescueRoot is where Apply keeps what it saved from a worktree before
// removing it.
func RescueRoot() string { return filepath.Join(config.StateDir(), "rescued") }

// ErrChanged is a finding that is no longer what the user approved: it was
// looked at again just before acting, and something changed.
var ErrChanged = errors.New("it changed since it was scanned")

// Seams the tests replace.
var (
	trash = cleaner.Remove
	clock = time.Now
	// openJournal is the quarantine journal for Trash moves. Tests set it
	// to return (nil, nil) so the trash seam stays hermetic.
	openJournal = quarantine.OpenDefault
)

// Result is what Apply did.
type Result struct {
	RemovedLogical int64  `json:"removed_logical"`
	FreeDelta      *int64 `json:"observed_free_delta"`

	ID    string `json:"id"`
	Freed int64  `json:"freed"`
	// Rescued is the folder that holds what was saved first, if anything.
	Rescued string `json:"rescued,omitempty"`
	Note    string `json:"note,omitempty"`
}

// Verify looks at a finding again, as Apply does before acting, and says
// whether it is still the same: the same verdict or a safer one, and not
// kept. The second finding is the fresh look.
func Verify(ctx context.Context, f Finding) (Finding, error) {
	switch f.Kind {
	case KindDockerImage, KindDockerContainer, KindDockerBuildCache:
		if _, e := LocalEngine(ctx); e != nil {
			return f, e
		}
	}
	switch f.Kind {
	case KindWorktree:
		out, err := command(ctx, f.Repo, "git", "worktree", "list", "--porcelain")
		if err != nil {
			return f, err
		}
		for i, wt := range parseWorktrees(out) {
			if i == 0 || wt.path != f.Path {
				continue
			}
			now := inspectWorktree(ctx, f.Repo, defaultBranch(ctx, f.Repo), wt, busyDirs(ctx), selfDir(), clock(), askServer(ctx, f.Repo))
			switch {
			case now.Verdict == Keep:
				return now, fmt.Errorf("%w: %s", ErrChanged, strings.Join(now.Reasons, "; "))
			case f.WorktreeState != now.WorktreeState:
				return now, fmt.Errorf("%w: branch, commit or local files changed in %s; scan again", ErrChanged, f.Path)
			case f.Verdict == Safe && now.Verdict != Safe:
				return now, fmt.Errorf("%w: it now has work to rescue (%s); scan again and decide", ErrChanged, strings.Join(now.Rescue, "; "))
			}
			return now, nil
		}
		return f, fmt.Errorf("%w: git no longer lists the worktree", ErrChanged)
	case KindDockerVolume:
		volumes, err := UnusedVolumes(ctx)
		if err != nil {
			return f, fmt.Errorf("cannot verify volume %s: %w", f.Ref, err)
		}
		for _, name := range volumes {
			if name == f.Ref {
				return f, nil
			}
		}
		return f, fmt.Errorf("%w: volume %s is in use or no longer exists", ErrChanged, f.Ref)
	case KindAgentScratch:
		files := scratchFiles(f.Path)
		if len(files) == 0 {
			return f, fmt.Errorf("%w: the files are gone", ErrChanged)
		}
		if f.Verdict == Safe {
			for _, name := range files {
				if fi, err := os.Stat(filepath.Join(f.Path, name)); err == nil && clock().Sub(fi.ModTime()) < scratchFresh {
					return f, fmt.Errorf("%w: %s was written in the last day", ErrChanged, name)
				}
			}
		}
	case KindTempFiles:
		entries := collectTempEntries(f.Path, f.Ref, clock())
		if len(entries) == 0 {
			return f, fmt.Errorf("%w: no stale temporary files remain", ErrChanged)
		}
	}
	return f, nil
}

// Apply removes one finding the user approved. It looks at it again
// first and refuses when it changed; a worktree with work in it has that
// work saved under RescueRoot before it goes. A finding kept is never
// removed.
func Apply(ctx context.Context, f Finding) (res Result, err error) {
	res.ID = f.ID
	if f.Verdict == Keep {
		return res, fmt.Errorf("%s is kept: %s", f.Title, strings.Join(f.Reasons, "; "))
	}
	fresh, err := Verify(ctx, f)
	if err != nil {
		return res, err
	}
	if f.Path != "" {
		probe := f.Path
		if f.Kind == KindWorktree {
			probe = filepath.Dir(probe)
		}
		if before, ok := cleaner.Available(probe); ok {
			defer func() {
				if after, ok := cleaner.Available(probe); ok {
					delta := after - before
					res.FreeDelta = &delta
					if f.Kind == KindWorktree && err == nil {
						res.Freed = max(0, delta)
					}
				}
			}()
		}
	}
	switch f.Kind {
	case KindWorktree:
		if len(fresh.Rescue) > 0 {
			dir, err := rescueWorktree(ctx, fresh)
			if err != nil {
				return res, fmt.Errorf("saving its work first failed, so nothing was removed: %w", err)
			}
			res.Rescued = dir
			// Copying large files can take long enough for work to resume.
			if _, err := Verify(ctx, fresh); err != nil {
				return res, err
			}
		}
		before := fresh.Size
		if before <= 0 {
			before = sizeOf(f.Path)
		}
		if _, err := command(ctx, f.Repo, "git", "worktree", "remove", "--force", f.Path); err != nil {
			return res, err
		}
		if _, err := os.Stat(f.Path); os.IsNotExist(err) {
			res.RemovedLogical = before
		} else {
			res.RemovedLogical = max(0, before-sizeOf(f.Path))
		}
		if f.Ref != "" && !strings.HasPrefix(f.Ref, "detached") {
			res.Note = "branch " + f.Ref + " is still in " + filepath.Base(f.Repo)
		}
	case KindWorktreeMeta:
		if _, err := command(ctx, f.Repo, "git", "worktree", "prune"); err != nil {
			return res, err
		}
	case KindAgentScratch:
		var failed []string
		for _, name := range scratchFiles(f.Path) {
			p := filepath.Join(f.Path, name)
			fi, err := os.Stat(p)
			if err != nil {
				continue
			}
			if _, err := trashTracked(p); err != nil {
				failed = append(failed, name+": "+err.Error())
				continue
			}
			res.RemovedLogical += fi.Size()
		}
		res.Note = "moved to the Trash"
		if len(failed) > 0 {
			return res, fmt.Errorf("not moved: %s", strings.Join(failed, "; "))
		}
	case KindDockerImage:
		if _, err := command(ctx, "", "docker", "image", "rm", f.Ref); err != nil {
			return res, err
		}
		res.RemovedLogical = f.Size
	case KindDockerContainer:
		if _, err := command(ctx, "", "docker", "container", "rm", f.Ref); err != nil {
			return res, err
		}
		res.RemovedLogical = f.Size
	case KindDockerVolume:
		if _, err := command(ctx, "", "docker", "volume", "rm", f.Ref); err != nil {
			return res, err
		}
		res.RemovedLogical = f.Size
	case KindDockerBuildCache:
		filter := f.Ref
		if filter == "" {
			filter = "until=168h"
		}
		out, err := command(ctx, "", "docker", "builder", "prune", "-f", "--filter", filter)
		if err != nil {
			return res, err
		}
		res.RemovedLogical = f.Size
		for _, line := range strings.Split(out, "\n") {
			if value, ok := strings.CutPrefix(strings.TrimSpace(line), "Total:"); ok {
				res.Freed = ParseSize(value)
			}
		}
		res.Note = "pruned stale build cache (" + filter + ")"
	case KindTempFiles:
		var failed []string
		for _, e := range collectTempEntries(f.Path, f.Ref, clock()) {
			if _, err := trashTracked(e.path); err != nil {
				failed = append(failed, e.name+": "+err.Error())
				continue
			}
			res.RemovedLogical += e.size
		}
		res.Note = "moved to the Trash"
		if len(failed) > 0 {
			return res, fmt.Errorf("not moved: %s", strings.Join(failed, "; "))
		}
	default:
		return res, fmt.Errorf("omega does not know how to remove a %s", f.Kind)
	}
	return res, nil
}

// trashTracked moves path to the Trash and records it in the quarantine
// journal when openJournal returns one; otherwise it uses the trash seam.
func trashTracked(path string) (string, error) {
	if j, err := openJournal(); err == nil && j != nil {
		return cleaner.RemoveJournaled(j, path, "deepclean")
	}
	return trash(path)
}

// scratchFiles are the agent files in a folder now.
func scratchFiles(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.Type().IsRegular() && IsAgentScratch(e.Name()) {
			out = append(out, e.Name())
		}
	}
	return out
}

// rescueWorktree saves what removing a worktree would lose: the changes
// to tracked files as a patch, the untracked files as copies, a commit on
// no branch as a branch. It returns the folder it wrote.
func rescueWorktree(ctx context.Context, f Finding) (string, error) {
	name := filepath.Base(f.Path)
	dir := filepath.Join(RescueRoot(), filepath.Base(f.Repo)+"-"+name+"-"+clock().Format("20060102-150405"))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	var readme strings.Builder
	fmt.Fprintf(&readme, "omega ultra removed the worktree %s of %s on %s.\nWhat it held that was not committed is here.\n\n",
		f.Path, f.Repo, clock().Format(time.RFC1123))

	// Changes to tracked files, staged or not, against HEAD.
	patch, err := command(ctx, f.Path, "git", "diff", "--binary", "HEAD")
	if err != nil {
		return dir, err
	}
	if strings.TrimSpace(patch) != "" {
		if err := os.WriteFile(filepath.Join(dir, "changes.patch"), []byte(patch), 0o600); err != nil {
			return dir, err
		}
		readme.WriteString("changes.patch: the changes to tracked files. In a checkout of the same commit: git apply changes.patch\n")
	}

	// Untracked files that are not an agent's own.
	out, err := command(ctx, f.Path, "git", "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return dir, err
	}
	var copied int
	var total int64
	for _, rel := range strings.Split(out, "\x00") {
		if rel == "" || IsAgentScratch(rel) {
			continue
		}
		src := filepath.Join(f.Path, rel)
		fi, err := os.Lstat(src)
		if err != nil || !fi.Mode().IsRegular() {
			continue
		}
		if total += fi.Size(); total > rescueLimit {
			return dir, fmt.Errorf("its untracked files are over %d MB: decide about them by hand", rescueLimit>>20)
		}
		if err := copyFile(src, filepath.Join(dir, "files", rel), fi.Mode()); err != nil {
			return dir, err
		}
		copied++
	}
	if copied > 0 {
		fmt.Fprintf(&readme, "files/: the %d untracked files, at their paths in the worktree\n", copied)
	}

	// A commit no branch holds would be lost to git gc: give it a branch.
	for _, r := range f.Rescue {
		if strings.Contains(r, "is on no branch") {
			head, err := command(ctx, f.Path, "git", "rev-parse", "HEAD")
			if err != nil {
				return dir, err
			}
			branch := "omega/rescued/" + name
			if _, err := command(ctx, f.Repo, "git", "branch", branch, strings.TrimSpace(head)); err != nil {
				return dir, err
			}
			fmt.Fprintf(&readme, "branch %s in %s: the commit that was on no branch\n", branch, f.Repo)
		}
	}
	return dir, os.WriteFile(filepath.Join(dir, "README.txt"), []byte(readme.String()), 0o600)
}

func copyFile(src, dst string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, mode.Perm()|0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
