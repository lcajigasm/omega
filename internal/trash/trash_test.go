//go:build darwin || linux

package trash

import (
	"os"
	"path/filepath"
	"testing"
)

func put(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("DeletionDate=2025-01-02T03:04:05\n"), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestXDGEmpty(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "Trash")
	outside := filepath.Join(base, "keep")
	put(t, outside)
	put(t, filepath.Join(root, "files/.hidden/.nested"))
	put(t, filepath.Join(root, "info/.hidden.trashinfo"))
	put(t, filepath.Join(root, "info/orphan.trashinfo"))
	put(t, filepath.Join(root, "info/link.trashinfo"))
	if err := os.Symlink(base, filepath.Join(root, "files/link")); err != nil {
		t.Fatal(err)
	}
	p, err := scan(t.Context(), root, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Items) != 2 || !p.Items[0].Deleted || p.Items[0].Bytes == 0 {
		t.Fatal(p.Items)
	}
	if err := p.Empty(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"files", "info"} {
		entries, err := os.ReadDir(filepath.Join(root, name))
		if err != nil || len(entries) != map[string]int{"files": 0, "info": 1}[name] {
			t.Fatal(entries, err)
		}
	}
	for _, path := range []string{outside, filepath.Join(root, "info/orphan.trashinfo")} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestChangedTrash(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, ".hidden")
	put(t, file)
	p, err := scan(t.Context(), root, false)
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(root, "new"))
	if err := p.Empty(t.Context()); err == nil {
		t.Fatal("accepted changed preview")
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatal(err)
	}
}

func TestRejectLinkedDirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "files")); err != nil {
		t.Fatal(err)
	}
	if _, err := scan(t.Context(), root, true); err == nil {
		t.Fatal("accepted symlink")
	}
}

func TestMountBoundary(t *testing.T) {
	root := t.TempDir()
	put(t, filepath.Join(root, "mount", "keep"))
	_, err := scanVolume(t.Context(), root, false, func(path string, fi os.FileInfo) (uint64, error) {
		if filepath.Base(path) == "mount" {
			return 2, nil
		}
		return 1, nil
	})
	if err == nil {
		t.Fatal("crossed mount")
	}
}
