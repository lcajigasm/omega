package plan

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/lcajigasm/omega/internal/macpath"
)

// Snapshot binds a mutation to a filesystem object and its entire tree.
type Snapshot struct {
	Mode     os.FileMode `json:"mode"`
	Identity string      `json:"identity"`
	SHA256   string      `json:"sha256"`
}

func inspect(ctx context.Context, root string) (*Snapshot, int64, os.FileInfo, error) {
	var snap Snapshot
	var top os.FileInfo
	var total int64
	h := sha256.New()
	buf := make([]byte, 64*1024)
	if err := ctx.Err(); err != nil {
		return nil, 0, nil, err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(root))
	if err != nil {
		return nil, 0, nil, err
	}
	resolved := filepath.Join(parent, filepath.Base(root))
	err = filepath.Walk(root, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		canonical := resolved + path[len(root):]
		if err := macpath.Mutable(canonical); err != nil {
			return err
		}
		if err := macpath.Local(canonical, fi); err != nil {
			return err
		}
		if top != nil {
			if err := macpath.SameVolume(top, fi); err != nil {
				return err
			}
		}
		id, err := identity(path, fi)
		if err != nil {
			return err
		}
		if path == root {
			top = fi
			snap.Mode = fi.Mode()
			snap.Identity = id
		}
		fmt.Fprintf(h, "%q %d %s %d %d\n", path[len(root):], fi.Mode(), id, fi.ModTime().UnixNano(), fi.Size())
		if fi.IsDir() {
			return nil
		}
		total += fi.Size()
		if fi.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			fmt.Fprintf(h, "%q\n", target)
			return err
		}
		if !fi.Mode().IsRegular() {
			return fmt.Errorf("unsupported file type at %q", path)
		}
		f, err := macpath.OpenLocal(path)
		if err != nil {
			return err
		}
		defer f.Close()
		opened, err := f.Stat()
		if err != nil {
			return err
		}
		if !os.SameFile(fi, opened) {
			return fmt.Errorf("file replaced at %q", path)
		}
		var read int64
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			n, err := f.Read(buf)
			h.Write(buf[:n])
			read += int64(n)
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
		}
		if read != fi.Size() {
			return fmt.Errorf("size changed at %q", path)
		}
		return nil
	})
	if err != nil {
		return nil, 0, nil, fmt.Errorf("incomplete scan of %q: %w", root, err)
	}
	snap.SHA256 = hex.EncodeToString(h.Sum(nil))
	return &snap, total, top, nil
}

func (m Mutation) source() string {
	if m.Action == "purge" || m.Action == "restore" {
		return m.Moved
	}
	return m.Original
}

func validatePaths(ms []Mutation) error {
	paths := map[string]bool{}
	lexical := map[string]bool{}
	ids := map[string]bool{}
	for _, m := range ms {
		switch m.Action {
		case "keep", "":
			continue
		case "restore", "purge":
			if !filepath.IsAbs(m.Original) {
				return fmt.Errorf("invalid original for %q", m.ID)
			}
		case "delete", "quarantine":
		default:
			return fmt.Errorf("unknown plan action %q", m.Action)
		}
		if m.ID == "" || ids[m.ID] {
			return fmt.Errorf("missing or duplicate mutation ID %q", m.ID)
		}
		ids[m.ID] = true
		targets := []string{m.source()}
		if m.Action == "restore" {
			targets = append(targets, m.Original)
		}
		for _, path := range targets {
			if !filepath.IsAbs(path) || filepath.Clean(path) != path {
				return fmt.Errorf("invalid plan path %q", path)
			}
			if lexical[path] {
				return fmt.Errorf("duplicate plan path %q", path)
			}
			lexical[path] = true
			// Resolve parent aliases without following the item itself.
			if parent, err := filepath.EvalSymlinks(filepath.Dir(path)); err == nil {
				path = filepath.Join(parent, filepath.Base(path))
			}
			if paths[path] {
				return fmt.Errorf("duplicate plan path %q", path)
			}
			paths[path] = true
		}
	}
	if err := checkAncestors(lexical); err != nil {
		return err
	}
	return checkAncestors(paths)
}

func checkAncestors(paths map[string]bool) error {
	for path := range paths {
		for dir := filepath.Dir(path); dir != path; dir = filepath.Dir(dir) {
			if paths[dir] {
				return fmt.Errorf("overlapping plan paths %q and %q", dir, path)
			}
			if filepath.Dir(dir) == dir {
				break
			}
		}
	}
	return nil
}
