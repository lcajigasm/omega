// Package trash plans permanent removal from the user's home trash only.
package trash

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type Item struct {
	Name    string
	Bytes   int64
	Date    time.Time
	Deleted bool
}

type node struct {
	path   string
	info   fs.FileInfo
	volume uint64
}

type Plan struct {
	Volume uint64
	Path   string
	Items  []Item
	xdg    bool
	nodes  []node
}

func Preview(ctx context.Context) (*Plan, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	switch runtime.GOOS {
	case "linux":
		data := os.Getenv("XDG_DATA_HOME")
		if !filepath.IsAbs(data) {
			data = filepath.Join(home, ".local", "share")
		}
		return scan(ctx, filepath.Join(data, "Trash"), true)
	case "darwin":
		return scan(ctx, filepath.Join(home, ".Trash"), false)
	default:
		return nil, errors.New("home trash is supported on macOS and Linux only")
	}
}

func scan(ctx context.Context, path string, xdg bool) (*Plan, error) {
	return scanVolume(ctx, path, xdg, volume)
}

func scanVolume(ctx context.Context, path string, xdg bool, vol func(string, fs.FileInfo) (uint64, error)) (*Plan, error) {
	inspect := func(r *os.Root, name string) (node, error) { return inspectVolume(r, name, vol) }
	p := &Plan{Path: path, xdg: xdg}
	if !filepath.IsAbs(path) {
		return nil, errors.New("expected absolute trash path")
	}
	fi, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return nil, err
	}
	if !fi.IsDir() {
		return nil, fmt.Errorf("unsafe trash root %q", path)
	}
	r, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	root, err := inspect(r, ".")
	if err != nil {
		return nil, err
	}
	if !os.SameFile(root.info, fi) {
		return nil, errors.New("trash root changed")
	}
	p.Volume = root.volume
	p.nodes = append(p.nodes, root)
	dir := "."
	if xdg {
		dir = "files"
		for _, name := range []string{"files", "info"} {
			n, err := inspect(r, name)
			if err != nil {
				return nil, err
			}
			if !n.info.IsDir() || n.volume != root.volume {
				return nil, fmt.Errorf("unsafe trash directory %q", name)
			}
			p.nodes = append(p.nodes, n)
		}
	}
	entries, err := fs.ReadDir(r.FS(), dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !xdg && entry.Name() == ".DS_Store" {
			continue
		}
		item := Item{Name: entry.Name()}
		var visit func(string, fs.DirEntry) error
		visit = func(name string, d fs.DirEntry) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			n, err := inspect(r, name)
			if err != nil {
				return err
			}
			if n.volume != root.volume || d.IsDir() != n.info.IsDir() {
				return fmt.Errorf("mount or changed entry %q", name)
			}
			if item.Date.IsZero() {
				item.Date = n.info.ModTime()
			}
			if !n.info.IsDir() {
				item.Bytes += n.info.Size()
			}
			p.nodes = append(p.nodes, n)
			if d.IsDir() {
				children, err := fs.ReadDir(r.FS(), name)
				if err != nil {
					return err
				}
				for _, child := range children {
					if err := visit(filepath.Join(name, child.Name()), child); err != nil {
						return err
					}
				}
			}
			return nil
		}
		err := visit(filepath.Join(dir, item.Name), entry)
		if err != nil {
			return nil, err
		}
		if xdg {
			name := filepath.Join("info", item.Name+".trashinfo")
			meta, err := inspect(r, name)
			if err != nil {
				return nil, err
			}
			if !meta.info.Mode().IsRegular() || meta.info.Size() > 65536 || meta.volume != root.volume {
				return nil, fmt.Errorf("unsafe metadata %q", name)
			}
			data, err := r.ReadFile(name)
			if err != nil {
				return nil, err
			}
			for line := range strings.SplitSeq(string(data), "\n") {
				if s, ok := strings.CutPrefix(strings.TrimSpace(line), "DeletionDate="); ok {
					if t, e := time.ParseInLocation("2006-01-02T15:04:05", s, time.Local); e == nil {
						item.Date = t
						item.Deleted = true
					}
				}
			}
			// Reverse removal order keeps metadata until its payload is gone.
			p.nodes = append(p.nodes, meta)
		}
		p.Items = append(p.Items, item)
	}
	return p, nil
}

func inspect(r *os.Root, name string) (node, error) {
	return inspectVolume(r, name, volume)
}

func inspectVolume(r *os.Root, name string, vol func(string, fs.FileInfo) (uint64, error)) (node, error) {
	fi, err := r.Lstat(name)
	if err != nil {
		return node{}, err
	}
	v, err := vol(filepath.Join(r.Name(), name), fi)
	return node{name, fi, v}, err
}

func (n node) matches(m node, strict bool) bool {
	return n.path == m.path && n.volume == m.volume && os.SameFile(n.info, m.info) && n.info.Mode() == m.info.Mode() &&
		((!strict && n.info.IsDir()) || (n.info.ModTime().Equal(m.info.ModTime()) && n.info.Size() == m.info.Size()))
}

func (p *Plan) Empty(ctx context.Context) error {
	if len(p.Items) == 0 {
		return nil
	}
	changed := errors.New("trash changed, preview again")
	q, err := scan(ctx, p.Path, p.xdg)
	if err != nil {
		return err
	}
	if len(q.nodes) != len(p.nodes) {
		return changed
	}
	for i, n := range p.nodes {
		if !n.matches(q.nodes[i], true) {
			return changed
		}
	}
	r, err := os.OpenRoot(p.Path)
	if err != nil {
		return err
	}
	defer r.Close()
	remove := func(n node) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		current, err := inspect(r, n.path)
		if err != nil {
			return err
		}
		if !n.matches(current, false) {
			return changed
		}
		return r.Remove(n.path)
	}
	root, err := inspect(r, ".")
	if err != nil {
		return err
	}
	if !p.nodes[0].matches(root, true) {
		return changed
	}
	start := 1
	if p.xdg {
		start = 3
	}
	var meta *node
	for i := len(p.nodes) - 1; i >= start; i-- {
		n := p.nodes[i]
		if p.xdg && filepath.Dir(n.path) == "info" {
			meta = &n
			continue
		}
		if err := remove(n); err != nil {
			return err
		}
		if meta != nil && filepath.Dir(n.path) == "files" {
			if err := remove(*meta); err != nil {
				return err
			}
			meta = nil
		}
	}
	return nil
}
