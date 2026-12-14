package agentdisk

import (
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/lcajigasm/omega/internal/cleaner"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// DedupGroup is one set of byte-identical model weight files on disk.
type DedupGroup struct {
	Size      int64    `json:"size"`
	Keep      string   `json:"keep"`
	Remove    []string `json:"remove"`
	SaveBytes int64    `json:"save_bytes"`
}

// DedupReport lists duplicate local model blobs and how much they waste.
type DedupReport struct {
	Reclaimable *int64       `json:"reclaimable"` // Physical savings are unknown even for byte-identical files.
	Roots       []string     `json:"roots"`
	Groups      []DedupGroup `json:"groups"`
	Wasted      int64        `json:"wasted"`
}

// ModelRoots are the usual Ollama and Hugging Face weight directories.
func ModelRoots() []string {
	home, _ := os.UserHomeDir()
	var roots []string
	add := func(p string) {
		if p == "" {
			return
		}
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			roots = append(roots, p)
		}
	}
	if v := os.Getenv("OLLAMA_MODELS"); v != "" {
		add(v)
	} else if home != "" {
		add(filepath.Join(home, ".ollama", "models"))
	}
	if home != "" {
		add(filepath.Join(home, ".cache", "huggingface", "hub"))
		add(filepath.Join(home, ".cache", "lm-studio", "models"))
	}
	return roots
}

type blob struct {
	path string
	size int64
	hash string // sha256 hex; empty when skipped
}

// ScanDedup finds duplicate weight files (same size and SHA-256) under ModelRoots.
// minBytes ignores smaller files (0 → 1 MiB).
func ScanDedup(ctx context.Context, minBytes int64) (DedupReport, error) {
	if minBytes <= 0 {
		minBytes = 1 << 20
	}
	rep := DedupReport{Roots: ModelRoots()}
	bySize := map[int64][]blob{}
	for _, root := range rep.Roots {
		if ctx.Err() != nil {
			break
		}
		filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || ctx.Err() != nil {
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			info, err := d.Info()
			if err != nil || info.Size() < minBytes {
				return nil
			}
			bySize[info.Size()] = append(bySize[info.Size()], blob{path: path, size: info.Size()})
			return nil
		})
	}
	for size, files := range bySize {
		if len(files) < 2 {
			continue
		}
		byPrefix := map[[32]byte][]blob{}
		for _, f := range files {
			if ctx.Err() != nil {
				break
			}
			ph, err := hashPrefix(f.path, 4096)
			if err != nil {
				continue
			}
			byPrefix[ph] = append(byPrefix[ph], f)
		}
		for _, candidates := range byPrefix {
			if len(candidates) < 2 {
				continue
			}
			byHash := map[string][]string{}
			for _, c := range candidates {
				if ctx.Err() != nil {
					break
				}
				h, err := hashFile(c.path)
				if err != nil {
					continue
				}
				byHash[h] = append(byHash[h], c.path)
			}
			for _, paths := range byHash {
				if len(paths) < 2 {
					continue
				}
				g := groupDedup(size, paths)
				if len(g.Remove) == 0 {
					continue
				}
				rep.Groups = append(rep.Groups, g)
				rep.Wasted += g.SaveBytes
			}
		}
	}
	slices.SortFunc(rep.Groups, func(a, b DedupGroup) int {
		if c := cmp(b.SaveBytes, a.SaveBytes); c != 0 {
			return c
		}
		return strings.Compare(a.Keep, b.Keep)
	})
	return rep, nil
}

func groupDedup(size int64, paths []string) DedupGroup {
	sort.Strings(paths)
	keep := paths[0]
	var dupes []string
	for _, p := range paths[1:] {
		if sameInode(keep, p) || slices.ContainsFunc(dupes, func(other string) bool { return sameInode(other, p) }) {
			continue
		}
		dupes = append(dupes, p)
	}
	return DedupGroup{
		Size:      size,
		Keep:      keep,
		Remove:    dupes,
		SaveBytes: size * int64(len(dupes)),
	}
}

// ApplyDedup replaces duplicates with a hardlink or APFS clone to Keep.
// When dryRun is true nothing on disk changes.
func ApplyDedup(ctx context.Context, rep DedupReport, dryRun bool) (int, error) {
	var n int
	for _, g := range rep.Groups {
		if ctx.Err() != nil {
			return n, ctx.Err()
		}
		for _, dup := range g.Remove {
			if !underRoots(dup, rep.Roots) || !underRoots(g.Keep, rep.Roots) {
				return n, fmt.Errorf("path outside model roots: %s", dup)
			}
			if dryRun {
				n++
				continue
			}
			if err := replaceWithLink(ctx, g.Keep, dup, g.Size); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

func underRoots(path string, roots []string) bool {
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	for _, r := range roots {
		root, err := filepath.Abs(r)
		if err != nil {
			continue
		}
		real, e := filepath.EvalSymlinks(abs)
		base, b := filepath.EvalSymlinks(root)
		if e == nil && b == nil && pathWithin(real, base) && pathWithin(abs, root) {
			return true
		}
	}
	return false
}

func pathWithin(child, root string) bool {
	rel, err := filepath.Rel(root, child)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func hashPrefix(path string, n int64) ([32]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return [32]byte{}, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.CopyN(h, f, n); err != nil && err != io.EOF {
		return [32]byte{}, err
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out, nil
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// Stage beside the destination. A failed clone, hash or rename leaves the
// original intact. Never fall back to shared writes on a failed APFS clone.
func replaceWithLink(ctx context.Context, src, dst string, size int64) error {
	paths := []string{src, dst}
	var original []os.FileInfo
	for _, p := range paths {
		i, e := os.Lstat(p)
		if e != nil {
			return e
		}
		if !i.Mode().IsRegular() || i.Size() != size {
			return fmt.Errorf("model changed: %s", p)
		}
		original = append(original, i)
	}
	if os.SameFile(original[0], original[1]) || original[0].Mode() != original[1].Mode() {
		return fmt.Errorf("model identity or permissions changed")
	}
	dir, e := os.MkdirTemp(filepath.Dir(dst), ".omega-link-*")
	if e != nil {
		return e
	}
	defer os.Remove(dir)
	staged := filepath.Join(dir, "model")
	shared, e := linkClone(src, staged)
	if e != nil {
		return e
	}
	defer os.Remove(staged)
	a, e := hashFile(staged)
	if e != nil {
		return e
	}
	b, e := hashFile(dst)
	if e != nil {
		return e
	}
	if a != b {
		return fmt.Errorf("model contents changed: %s", dst)
	}
	for _, p := range paths {
		if e := cleaner.CheckIdle(ctx, p, false); e != nil {
			return e
		}
	}
	for n, p := range paths {
		i, e := os.Lstat(p)
		if e != nil || !os.SameFile(i, original[n]) || !i.ModTime().Equal(original[n].ModTime()) || i.Size() != size {
			return fmt.Errorf("model changed: %s", p)
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if shared {
		// A hard link is one file under two names: drop its write bits so
		// an agent rewriting its copy in place fails loudly instead of
		// silently changing another agent's or project's model.
		if e := os.Chmod(staged, original[0].Mode().Perm()&^0o222); e != nil {
			return e
		}
	}
	if e := os.Rename(staged, dst); e != nil {
		if shared {
			_ = os.Chmod(src, original[0].Mode().Perm())
		}
		return e
	}
	return nil
}
