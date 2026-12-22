package plan

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/lcajigasm/omega/internal/macpath"
)

func TestLocalSnapshot(t *testing.T) {
	home := t.TempDir()
	for _, p := range []string{"Library/CloudStorage/Test", "Library/Mobile Documents", "Library/Developer/Xcode/DerivedData", "Library/Keychains"} {
		dir := filepath.Join(home, p)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if _, err := FromPaths([]string{dir}, "", ""); err == nil {
			t.Fatal(p)
		}
	}
}

func TestNativeCloudPlaceholders(t *testing.T) {
	if os.Getenv("OMEGA_NATIVE_CLOUD") != "1" {
		t.Skip("requires iCloud and Dropbox placeholders")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	for label, root := range map[string]string{"iCloud": "Mobile Documents/com~apple~CloudDocs", "Dropbox": "CloudStorage/Dropbox"} {
		t.Run(label, func(t *testing.T) {
			found := false
			err := filepath.WalkDir(filepath.Join(home, "Library", root), func(path string, d os.DirEntry, e error) error {
				if e != nil {
					return nil
				}
				before, e := d.Info()
				if e != nil || before.Sys().(*syscall.Stat_t).Flags&unix.SF_DATALESS == 0 {
					return nil
				}
				if d.IsDir() {
					return filepath.SkipDir
				}
				if !before.Mode().IsRegular() {
					return nil
				}
				found = true
				if macpath.Local(path, before) == nil {
					t.Fatal("placeholder accepted by local guard")
				}
				if _, err := FromPaths([]string{path}, "", ""); err == nil {
					t.Fatal("placeholder accepted by plan")
				}
				after, e := os.Lstat(path)
				if e != nil || !os.SameFile(before, after) || after.Sys().(*syscall.Stat_t).Flags&unix.SF_DATALESS == 0 {
					t.Fatal("placeholder changed")
				}
				return filepath.SkipAll
			})
			if err != nil || !found {
				t.Fatal("no accessible placeholder")
			}
		})
	}
}

func TestNativeUnmount(t *testing.T) {
	if os.Getenv("OMEGA_NATIVE_FIXTURES") != "1" {
		t.Skip("requires hdiutil")
	}
	dir := t.TempDir()
	mount := filepath.Join(dir, "mount")
	image := filepath.Join(dir, "fixture.dmg")
	run := func(args ...string) {
		if out, err := exec.Command("/usr/bin/hdiutil", args...).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	run("create", "-quiet", "-size", "128m", "-fs", "APFS", "-volname", "OmegaFixture", image)
	run("attach", "-nobrowse", "-mountpoint", mount, image)
	mounted := true
	defer func() {
		if mounted {
			run("detach", mount)
		}
	}()
	file := filepath.Join(mount, "test")
	write := func() {
		if err := os.WriteFile(file, []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write()
	p, err := FromPaths([]string{file}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err = p.Precondition(); err != nil {
		t.Fatal(err)
	}
	run("detach", mount)
	mounted = false
	if p.Precondition() == nil {
		t.Fatal("unmounted file accepted")
	}
	if err = os.MkdirAll(mount, 0700); err != nil {
		t.Fatal(err)
	}
	write()
	if p.Precondition() == nil {
		t.Fatal("replacement on different volume accepted")
	}
}
