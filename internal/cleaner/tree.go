package cleaner

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// DirNode is one folder in a disk tree: its total size and its children.
type DirNode struct {
	Volumes  map[string]*VolumeUsage `json:"volumes,omitempty"`
	Path     string                  `json:"path"`
	Name     string                  `json:"name"`
	Size     int64                   `json:"size"` // subtree total
	Own      int64                   `json:"own,omitempty"`
	Files    int                     `json:"files,omitempty"`
	Children []*DirNode              `json:"children,omitempty"`
}

// BuildDirTree walks dir and returns a tree of folder sizes. Depth 0 keeps
// only the root; depth < 0 means unlimited. Hardlinks count once per device+inode.
func BuildDirTree(ctx context.Context, dir string, opts ScanOptions, depth int) (*DirNode, ScanStats, error) {
	fi, err := os.Stat(dir)
	if err != nil {
		return nil, ScanStats{}, err
	}
	if !fi.IsDir() {
		return nil, ScanStats{}, fmt.Errorf("%s is not a folder", dir)
	}
	rootAbs, err := filepath.Abs(dir)
	if err != nil {
		return nil, ScanStats{}, err
	}
	root := &DirNode{Path: rootAbs, Name: displayName(rootAbs)}
	nodes := map[string]*DirNode{rootAbs: root}
	var meter Meter

	st, err := walk(ctx, dir, opts, func(path string, info fs.FileInfo) {
		if !meter.count(path, info) {
			return
		}
		parent := filepath.Dir(path)
		abs, aerr := filepath.Abs(parent)
		if aerr != nil {
			abs = parent
		}
		if !under(rootAbs, abs) {
			return
		}
		ensureChain(nodes, rootAbs, abs)
		n := nodes[abs]
		n.Own += info.Size()
		n.Files++
	})
	if err != nil {
		return nil, st, err
	}
	root.Volumes = meter.Volumes
	rollUp(root)
	if depth >= 0 {
		trimDepth(root, depth)
	}
	sortChildren(root)
	return root, st, nil
}

func displayName(abs string) string {
	base := filepath.Base(abs)
	if base == "" || base == "." || base == string(filepath.Separator) {
		return abs
	}
	return base
}

func under(root, path string) bool {
	if path == root {
		return true
	}
	return strings.HasPrefix(path, root+string(filepath.Separator))
}

func ensureChain(nodes map[string]*DirNode, rootAbs, abs string) {
	for abs != "" {
		if nodes[abs] != nil {
			return
		}
		if !under(rootAbs, abs) {
			return
		}
		n := &DirNode{Path: abs, Name: displayName(abs)}
		nodes[abs] = n
		if abs == rootAbs {
			return
		}
		parent := filepath.Dir(abs)
		if parent == abs {
			return
		}
		ensureChain(nodes, rootAbs, parent)
		if p := nodes[parent]; p != nil {
			p.Children = append(p.Children, n)
		}
		return
	}
}

func rollUp(n *DirNode) int64 {
	total := n.Own
	for _, c := range n.Children {
		total += rollUp(c)
	}
	n.Size = total
	return total
}

func trimDepth(n *DirNode, depth int) {
	if depth <= 0 {
		n.Children = nil
		return
	}
	for _, c := range n.Children {
		trimDepth(c, depth-1)
	}
}

func sortChildren(n *DirNode) {
	sort.Slice(n.Children, func(i, j int) bool { return n.Children[i].Size > n.Children[j].Size })
	for _, c := range n.Children {
		sortChildren(c)
	}
}

// fileID identifies a hardlink target.
type fileID struct {
	dev, ino uint64
}

// TopChildren returns up to n largest children of root.
func TopChildren(root *DirNode, n int) []*DirNode {
	if root == nil {
		return nil
	}
	if n <= 0 || n >= len(root.Children) {
		out := make([]*DirNode, len(root.Children))
		copy(out, root.Children)
		return out
	}
	out := make([]*DirNode, n)
	copy(out, root.Children[:n])
	return out
}

// RelName returns path relative to root when possible.
func RelName(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return path
	}
	return rel
}
