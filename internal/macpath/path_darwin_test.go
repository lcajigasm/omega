package macpath

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestLocalProtection(t *testing.T) {
	dir := t.TempDir()
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"Library/CloudStorage/Dropbox/file", "Library/Mobile Documents/a", "x.icloud"} {
		if Local(p, info) == nil {
			t.Fatal(p)
		}
	}
	for _, p := range []string{"DerivedData/active", "Library/Developer/CoreSimulator/Devices", "Library/Keychains/a", "Release.XCARCHIVE", "binary.dSYM/Contents", "Library/Developer/Xcode/iOS DeviceSupport/a"} {
		if Mutable(p) == nil {
			t.Fatal(p)
		}
	}
	other, _ := os.Stat(dir)
	other.Sys().(*syscall.Stat_t).Dev++
	if SameVolume(info, other) == nil {
		t.Fatal("different volume")
	}
	info.Sys().(*syscall.Stat_t).Flags |= dataless
	if Local("placeholder", info) == nil {
		t.Fatal("placeholder")
	}
	remote := filepath.Join(dir, "Library/CloudStorage/files")
	if err := os.MkdirAll(remote, 0700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(remote, alias); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(remote, "a"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if CheckTree(filepath.Join(alias, "a")) == nil {
		t.Fatal("alias")
	}
}
