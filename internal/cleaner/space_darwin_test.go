package cleaner

import (
	"golang.org/x/sys/unix"
	"os"
	"path/filepath"
	"testing"
)

func TestAPFSCloneAndMove(t *testing.T) {
	root := t.TempDir()
	tree := filepath.Join(root, "input")
	src := filepath.Join(tree, "a")
	writeSized(t, src, 1<<20)
	if err := unix.Clonefile(src, filepath.Join(tree, "clone"), 0); err != nil {
		t.Skip(err)
	}
	if err := os.Link(src, filepath.Join(tree, "link")); err != nil {
		t.Fatal(err)
	}
	var m Meter
	if n := m.Measure(t.Context(), tree); n != 2<<20 {
		t.Fatal(n)
	}
	before := m.FreeSpace()
	if err := os.Rename(tree, filepath.Join(root, "trash")); err != nil {
		t.Fatal(err)
	}
	m.RecordFreed(before)
	for _, v := range m.Volumes {
		if v.Allocated == nil || v.Reclaimable != nil || v.Freed == nil {
			t.Fatalf("%+v", v)
		}
	}
}
