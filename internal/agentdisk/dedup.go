package agentdisk

import (
	"context"
	"crypto/sha256"
	"fmt"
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
	Roots  []string     `json:"roots"`
	Groups []DedupGroup `json:"groups"`
	Wasted int64        `json:"wasted"`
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
			if d.IsDir() {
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
		if sameInode(keep, p) {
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
			if !underRoots(dup, rep.Roots) {
				return n, fmt.Errorf("path outside model roots: %s", dup)
			}
			if dryRun {
				n++
				continue
			}
			if err := replaceWithLink(g.Keep, dup); err != nil {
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
		if pathWithin(abs, root) {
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
