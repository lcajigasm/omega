package plan

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestSnapshotChanges(t *testing.T) {
	for _, kind := range []string{"empty", "replacement", "symlink", "directory", "content"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			file := filepath.Join(root, "a")
			data := []byte("ab")
			if kind == "empty" {
				data = nil
			}
			if err := os.WriteFile(file, data, 0600); err != nil {
				t.Fatal(err)
			}
			target := file
			if kind == "directory" {
				target = root
			}
			p, err := FromPaths([]string{target}, "", "")
			if err != nil {
				t.Fatal(err)
			}
			fi, err := os.Stat(file)
			if err != nil {
				t.Fatal(err)
			}
			if kind == "replacement" || kind == "symlink" {
				if err := os.Rename(file, file+".old"); err != nil {
					t.Fatal(err)
				}
			}
			if kind == "symlink" {
				err = os.Symlink(file+".old", file)
			} else {
				if kind != "replacement" {
					data = []byte("cd")
				}
				err = os.WriteFile(file, data, 0600)
				if err == nil {
					err = os.Chtimes(file, fi.ModTime(), fi.ModTime())
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			if p.Precondition() == nil {
				t.Fatal("change accepted")
			}
		})
	}
}
func TestOverlapAndCancellation(t *testing.T) {
	dir := t.TempDir()
	child := filepath.Join(dir, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	for _, paths := range [][]string{{dir, dir}, {dir, child}, {child, dir}} {
		if _, err := FromPaths(paths, "", ""); err == nil {
			t.Fatal(paths)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := FromPathsContext(ctx, []string{dir}, "", ""); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := FromPaths([]string{child + "missing"}, "", ""); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}
func TestProtectedSave(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	p, _ := Generate(nil, 0)
	if err := p.SaveLatest(); err != nil {
		t.Fatal(err)
	}
	path := DefaultPath()
	if err := p.Save(path); err == nil {
		t.Fatal("overwrote explicit destination")
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && fi.Mode().Perm() != 0600 {
		t.Fatal(fi)
	}
	bad := *p
	bad.WrittenAt = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
	if bad.SaveLatest() == nil {
		t.Fatal("expected encoding failure")
	}
	old, err := Load(path)
	if err != nil || old.Digest != p.Digest {
		t.Fatal(old, err)
	}
	if err := p.SaveLatest(); err != nil {
		t.Fatal(err)
	}
	next, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	// Windows MoveFileEx(REPLACE) may keep the destination's file index.
	if runtime.GOOS != "windows" && os.SameFile(fi, next) {
		t.Fatal("in-place update")
	}
	if runtime.GOOS == "windows" {
		return // creating symlinks needs elevation or developer mode
	}
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path+".old", path); err != nil {
		t.Fatal(err)
	}
	if p.SaveLatest() == nil || p.Save(path) == nil {
		t.Fatal("accepted symlink")
	}
}
func BenchmarkPlanTree(b *testing.B) {
	dir := b.TempDir()
	for i := range 2000 {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprint(i)), []byte("content"), 0600); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := FromPaths([]string{dir}, "", ""); err != nil {
			b.Fatal(err)
		}
	}
}
