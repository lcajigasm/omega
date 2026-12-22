package quarantine

import (
	"golang.org/x/sys/unix"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeRestoreMetadata(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	j, err := Open(filepath.Join(home, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(home, "Café")
	if err := os.WriteFile(p, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	const attr = "com.omega.test"
	if err := unix.Setxattr(p, attr, []byte("kept"), 0); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("/bin/chmod", "+a", "everyone allow read", p).CombinedOutput(); err != nil {
		t.Fatalf("%s %v", out, err)
	}
	before, _ := os.Stat(p)
	e, err := Move(j, p, "test")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Cafe\u0301", "café", "Café"} {
		other := filepath.Join(home, name)
		if err := os.WriteFile(other, []byte("new"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(p); err == nil {
			if RestoreID(j, e.ID) == nil {
				t.Fatal("collision", name)
			}
			if b, _ := os.ReadFile(other); string(b) != "new" {
				t.Fatal("overwritten")
			}
		}
		if err := os.Remove(other); err != nil {
			t.Fatal(err)
		}
	}
	if err := RestoreID(j, e.ID); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(p)
	if err != nil || !os.SameFile(before, after) {
		t.Fatal("identity changed", err)
	}
	buf := make([]byte, 4)
	if _, err := unix.Getxattr(p, attr, buf); err != nil || string(buf) != "kept" {
		t.Fatal("lost attribute", err)
	}
	if out, err := exec.Command("/bin/ls", "-le", p).Output(); err != nil || !strings.Contains(string(out), "everyone allow read") {
		t.Fatal(string(out), err)
	}
}
func TestNativeRestoreRefusesReplacement(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	j, err := Open(filepath.Join(home, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(home, "file")
	if err := os.WriteFile(p, nil, 0600); err != nil {
		t.Fatal(err)
	}
	e, err := Move(j, p, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(e.Moved, e.Moved+"-kept"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(e.Moved, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if RestoreID(j, e.ID) == nil || DeleteID(j, e.ID) == nil {
		t.Fatal("unreviewed replacement")
	}
}

func TestNativeRestoreMetadataLoss(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	j, err := Open(filepath.Join(home, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(home, "file")
	if err := os.WriteFile(p, nil, 0600); err != nil {
		t.Fatal(err)
	}
	const attr = "com.omega.test"
	if err := unix.Setxattr(p, attr, []byte("expected"), 0); err != nil {
		t.Fatal(err)
	}
	e, err := Move(j, p, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err := unix.Removexattr(e.Moved, attr); err != nil {
		t.Fatal(err)
	}
	if err := RestoreID(j, e.ID); err == nil || !strings.Contains(err.Error(), "metadata") {
		t.Fatal(err)
	}
	if _, err := os.Stat(e.Moved); err != nil {
		t.Fatal(err)
	}
}
