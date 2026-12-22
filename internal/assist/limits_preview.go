package assist

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/lcajigasm/omega/internal/macpath"
	"github.com/lcajigasm/omega/internal/quarantine"
)

// Keep the MCP selection separate from clean callbacks: those may enumerate
// new entries or delegate selection to an external command.
type limitSelection struct {
	root             string
	paths            []string
	contents, oldest bool
	limit            int64
}

type limitTarget struct {
	path   string
	info   os.FileInfo
	digest [32]byte
}

type LimitPlan struct {
	Summary string
	targets []limitTarget
}

func fingerprint(ctx context.Context, path string) (limitTarget, error) {
	t := limitTarget{path: path}
	h := sha256.New()
	err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if err := macpath.Local(p, info); err != nil {
			return err
		}
		if err := macpath.Mutable(p); err != nil {
			return err
		}
		if p == path {
			t.info = info
		}
		fmt.Fprintf(h, "%q %d %d %d\n", p, info.Mode(), info.Size(), info.ModTime().UnixNano())
		return ctx.Err()
	})
	copy(t.digest[:], h.Sum(nil))
	return t, err
}

func (s limitSelection) selectTargets(ctx context.Context) ([]limitTarget, error) {
	var targets []limitTarget
	var total int64
	add := func(p string) error {
		t, err := fingerprint(ctx, p)
		if err != nil {
			return err
		}
		targets = append(targets, t)
		total += onDisk(t.info)
		return nil
	}
	for _, p := range s.paths {
		if !within(p, s.root) {
			return nil, fmt.Errorf("%s outside %s", p, s.root)
		}
		if _, err := os.Lstat(p); os.IsNotExist(err) {
			continue
		} else if err != nil {
			return nil, err
		}
		if !s.contents {
			if err := add(p); err != nil {
				return nil, err
			}
			continue
		}
		if s.oldest {
			err := filepath.Walk(p, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if info.Mode().IsRegular() {
					return add(path)
				}
				return ctx.Err()
			})
			if err != nil {
				return nil, err
			}
			continue
		}
		info, err := os.Lstat(p)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%s is not a directory", p)
		}
		entries, err := os.ReadDir(p)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if err := add(filepath.Join(p, entry.Name())); err != nil {
				return nil, err
			}
		}
	}
	if s.oldest {
		sort.SliceStable(targets, func(i, j int) bool { return targets[i].info.ModTime().Before(targets[j].info.ModTime()) })
		n := 0
		for total > s.limit && n < len(targets) {
			total -= onDisk(targets[n].info)
			n++
		}
		targets = targets[:n]
	}
	return targets, nil
}

func (r Report) PreviewLimits(ctx context.Context) (LimitPlan, error) {
	var plan LimitPlan
	var lines []string
	for _, c := range r.Disk {
		if c.Free <= 0 || !(c.Kind == KindBudget || c.Kind == KindCleanup && !c.OK) {
			continue
		}
		if c.Blocked != "" {
			lines = append(lines, fmt.Sprintf("skip %s: %s", c.ID, c.Blocked))
			continue
		}
		if c.selection == nil {
			lines = append(lines, "skip "+c.ID+": external cleanup requires CLI")
			continue
		}
		targets, err := c.selection.selectTargets(ctx)
		if err != nil {
			return LimitPlan{}, err
		}
		lines = append(lines, fmt.Sprintf("%s: %s (%d items, estimated %s)", c.ID, c.Title, len(targets), Human(c.Free)))
		plan.targets = append(plan.targets, targets...)
	}
	if len(lines) == 0 {
		lines = append(lines, "Nothing to free.")
	}
	plan.Summary = strings.Join(lines, "\n")
	return plan, ctx.Err()
}

func (t limitTarget) matches(other limitTarget) bool {
	return t.path == other.path && t.digest == other.digest && os.SameFile(t.info, other.info)
}

func (p LimitPlan) Apply(ctx context.Context, current LimitPlan) (string, error) {
	return p.apply(ctx, current, func() (func(string) error, error) {
		j, err := quarantine.OpenDefault()
		if err != nil {
			return nil, err
		}
		return func(path string) error { _, err := quarantine.Move(j, path, "limits"); return err }, nil
	})
}

func (p LimitPlan) apply(ctx context.Context, current LimitPlan, open func() (func(string) error, error)) (string, error) {
	changed := fmt.Errorf("cleanup selection changed; preview again and request approval")
	if p.Summary != current.Summary || len(p.targets) != len(current.targets) {
		return "", changed
	}
	for i, t := range p.targets {
		if !t.matches(current.targets[i]) {
			return "", changed
		}
	}
	if len(p.targets) == 0 {
		return p.Summary, nil
	}
	move, err := open()
	if err != nil {
		return "", err
	}
	for i, t := range p.targets {
		now, err := fingerprint(ctx, t.path)
		if err != nil {
			return "", err
		}
		if !t.matches(now) {
			return "", changed
		}
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if err := move(t.path); err != nil {
			return "", fmt.Errorf("after %d moves: %w", i, err)
		}
	}
	return fmt.Sprintf("Moved %d items to Trash.", len(p.targets)), nil
}
