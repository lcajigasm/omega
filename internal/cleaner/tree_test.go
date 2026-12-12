package cleaner

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestBuildDirTreeSizesAndHardlinkOnce(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "a")
	b := filepath.Join(root, "b")
	if err := os.MkdirAll(a, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(b, 0o755); err != nil {
		t.Fatal(err)
	}
	big := make([]byte, 1<<20)
	if err := os.WriteFile(filepath.Join(a, "one.bin"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(b, "two.bin"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(a, "one.bin")
	link := filepath.Join(b, "link.bin")
	if err := os.Link(src, link); err != nil {
		t.Skip("hardlinks not supported:", err)
	}

	tree, st, err := BuildDirTree(context.Background(), root, ScanOptions{}, -1)
	if err != nil {
		t.Fatal(err)
	}
	if st.Files < 2 {
		t.Fatalf("files=%d", st.Files)
	}
	// two unique 1 MiB files (+ hardlink of one) → ~2 MiB total, not 3
	if tree.Size < 2<<20 || tree.Size >= 3<<20 {
		t.Fatalf("root size=%d, want ~2MiB", tree.Size)
	}
	if len(tree.Children) != 2 {
		t.Fatalf("children=%d %+v", len(tree.Children), names(tree))
	}
	if tree.Children[0].Size < tree.Children[1].Size {
		t.Fatalf("children not sorted by size")
	}
}

func TestBuildDirTreeDepth(t *testing.T) {
	root := t.TempDir()
	deep := filepath.Join(root, "x", "y")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(deep, "f"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	tree, _, err := BuildDirTree(context.Background(), root, ScanOptions{}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(tree.Children) != 1 || tree.Children[0].Name != "x" {
		t.Fatalf("depth1 = %+v", names(tree))
	}
	if len(tree.Children[0].Children) != 0 {
		t.Fatalf("depth trimmed: %+v", names(tree.Children[0]))
	}
}

func names(n *DirNode) []string {
	var out []string
	for _, c := range n.Children {
		out = append(out, c.Name)
	}
	return out
}
