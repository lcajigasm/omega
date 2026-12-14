package quarantine

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestOpenAndSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.json")

	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if j.Path() != path {
		t.Errorf("path = %q, want %q", j.Path(), path)
	}

	// Save creates dir if needed.
	j2, err := Open(filepath.Join(dir, "nested", "journal.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := j2.Clear(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "nested", "journal.json")); err != nil {
		t.Fatal("journal file not created")
	}
}

func TestAddFindRemove(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.json"))
	if err != nil {
		t.Fatal(err)
	}

	e, err := MoveRecordSingle(j, "/tmp/test.txt", "/Trash/test.txt", 1024, "clean", 0)
	if err != nil {
		t.Fatal(err)
	}
	if e.Size != 1024 {
		t.Errorf("size = %d, want 1024", e.Size)
	}

	// Find.
	found, ok := j.Find("/tmp/test.txt")
	if !ok {
		t.Fatal("entry not found")
	}
	if found.Original != "/tmp/test.txt" {
		t.Error("wrong original")
	}

	// TotalSize.
	if s := j.TotalSize(); s != 1024 {
		t.Errorf("total size = %d, want 1024", s)
	}

	// Remove.
	if err := j.Remove("/tmp/test.txt"); err != nil {
		t.Fatal(err)
	}
	if _, ok := j.Find("/tmp/test.txt"); ok {
		t.Error("entry still present after remove")
	}
}

func TestAddPreservesGenerations(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.json"))
	if err != nil {
		t.Fatal(err)
	}

	// Add first entry.
	_, err = MoveRecordSingle(j, "/tmp/x.txt", "/Trash/x1", 100, "clean", 0)
	if err != nil {
		t.Fatal(err)
	}
	// Add second entry with same original.
	_, err = MoveRecordSingle(j, "/tmp/x.txt", "/Trash/x2", 200, "clean", 0)
	if err != nil {
		t.Fatal(err)
	}

	// Both generations survive.
	if len(j.Entries()) != 2 {
		t.Errorf("entries count = %d, want 2", len(j.Entries()))
	}
	e, _ := j.Find("/tmp/x.txt")
	if e.Moved != "/Trash/x2" {
		t.Errorf("moved = %q, want /Trash/x2", e.Moved)
	}
}

func TestEntriesSorted(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.json"))
	if err != nil {
		t.Fatal(err)
	}

	_, _ = MoveRecordSingle(j, "/tmp/a.txt", "/Trash/a", 10, "clean", 0)
	_, _ = MoveRecordSingle(j, "/tmp/b.txt", "/Trash/b", 20, "clean", 0)

	// Set MovedAt manually for older entry.
	entries := j.Entries()
	if len(entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(entries))
	}
	// The newer entry should be first (descending).
	if entries[0].MovedAt.Before(entries[1].MovedAt) {
		t.Error("entries not sorted descending by MovedAt")
	}
}

func TestExpired(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.json"))
	if err != nil {
		t.Fatal(err)
	}

	// Entry with zero TTL uses defaultMaxAge (30 days) — should be pending.
	_, _ = MoveRecordSingle(j, "/tmp/a.txt", "/Trash/a", 10, "clean", 0)
	pending := j.Pending()
	if len(pending) != 1 {
		t.Errorf("pending = %d, want 1", len(pending))
	}
	expired := j.Expired()
	if len(expired) != 0 {
		t.Errorf("expired = %d, want 0", len(expired))
	}
}

func TestShortTTLExpired(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.json"))
	if err != nil {
		t.Fatal(err)
	}

	// We can't easily test this because MoveRecordSingle doesn't let us
	// set a past MovedAt. But we can test filter logic directly.
	e := Entry{
		MovedAt: time.Now().Add(-2 * time.Hour),
		TTL:     time.Hour,
		Size:    100,
	}
	j.mu.Lock()
	j.entries = append(j.entries, e)
	j.mu.Unlock()

	expired := j.Expired()
	if len(expired) != 1 {
		t.Errorf("expired = %d, want 1", len(expired))
	}
}

func TestFilterLogic(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.json"))
	if err != nil {
		t.Fatal(err)
	}

	// Entry with TTL in the past.
	e := Entry{
		MovedAt: time.Now().Add(-2 * time.Hour),
		TTL:     time.Hour,
		Size:    100,
	}
	j.mu.Lock()
	j.entries = append(j.entries, e)
	j.mu.Unlock()

	pending := j.Pending()
	if len(pending) != 0 {
		t.Errorf("pending = %d, want 0", len(pending))
	}
}

func TestRestore(t *testing.T) {
	dir := t.TempDir()
	j, err := Open(filepath.Join(dir, "journal.json"))
	if err != nil {
		t.Fatal(err)
	}

	// Create a file.
	testFile := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(testFile, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}

	trashDir := filepath.Join(dir, "trash")
	if err := os.MkdirAll(trashDir, 0o700); err != nil {
		t.Fatal(err)
	}

	// Move the file (simulating what Move does).
	moved := filepath.Join(trashDir, "test.txt")
	err = renameExclusive(testFile, moved)
	if err != nil {
		t.Fatal(err)
	}

	// Record in journal.
	_, err = MoveRecordSingle(j, testFile, moved, 5, "clean", DefaultTTL)
	if err != nil {
		t.Fatal(err)
	}

	// Restore.
	if err := Restore(j, testFile); err != nil {
		t.Fatal(err)
	}

	// Check restored.
	data, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatal("file not restored:", err)
	}
	if string(data) != "hello" {
		t.Errorf("content = %q, want %q", data, "hello")
	}

	// Check removed from journal.
	if _, ok := j.Find(testFile); ok {
		t.Error("still in journal after restore")
	}
}

func TestDeleteEntry(t *testing.T) {
	dir := t.TempDir()
	j, err := Open(filepath.Join(dir, "journal.json"))
	if err != nil {
		t.Fatal(err)
	}

	trashDir := filepath.Join(dir, "trash")
	if err := os.MkdirAll(trashDir, 0o700); err != nil {
		t.Fatal(err)
	}

	// Create a file in trash.
	trashFile := filepath.Join(trashDir, "deleted.txt")
	os.WriteFile(trashFile, []byte("delete me"), 0o600)

	// Record entry.
	_, err = MoveRecordSingle(j, "/tmp/was.txt", trashFile, 9, "clean", 0)
	if err != nil {
		t.Fatal(err)
	}

	// Delete (permanent).
	if err := Delete(j, "/tmp/was.txt"); err != nil {
		t.Fatal(err)
	}

	// Check gone from journal.
	if _, ok := j.Find("/tmp/was.txt"); ok {
		t.Error("still in journal after delete")
	}

	// Check file deleted.
	if _, err := os.Lstat(trashFile); !os.IsNotExist(err) {
		t.Error("trash file still exists after delete")
	}
}

func TestDeleteNotFound(t *testing.T) {
	j, _ := Open(filepath.Join(t.TempDir(), "journal.json"))
	if err := Delete(j, "/nonexistent"); err == nil {
		t.Error("expected error deleting nonexistent entry")
	}
}

func TestMoveRecord(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.json"))
	if err != nil {
		t.Fatal(err)
	}

	moved := filepath.Join(t.TempDir(), "moved.txt")
	os.WriteFile(moved, []byte("data"), 0o600)

	e, err := MoveRecord(j, "/tmp/original.txt", moved, "test", 0)
	if err != nil {
		t.Fatal(err)
	}
	if e.Original != "/tmp/original.txt" {
		t.Error("wrong original")
	}
	if e.Moved != moved {
		t.Error("wrong moved")
	}
}

func TestDefaultPath(t *testing.T) {
	p := DefaultPath()
	if p == "" {
		t.Error("DefaultPath is empty")
	}
	if !filepath.IsAbs(p) {
		t.Errorf("DefaultPath is relative: %s", p)
	}
}

func TestReadableBytes(t *testing.T) {
	tests := []struct {
		input  int64
		expect string
	}{
		{500, "500 B"},
		{1024, "1.0 KB"},
		{1048576, "1.0 MB"},
		{1073741824, "1.0 GB"},
	}
	for _, tt := range tests {
		got := ReadableBytes(tt.input)
		if got != tt.expect {
			t.Errorf("ReadableBytes(%d) = %q, want %q", tt.input, got, tt.expect)
		}
	}
}

func TestDirSizeMarksIncomplete(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("chmod denial is not reliable on Windows")
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "ok.txt"), []byte("hi"), 0600); err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(root, "blocked")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blocked, "secret"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(blocked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(blocked, 0700) })

	size, incomplete := dirSize(root)
	if !incomplete {
		t.Fatal("expected incomplete size when a child directory is unreadable")
	}
	if size < 2 {
		t.Fatalf("size %d, want at least the readable file", size)
	}
	readable, complete := dirSize(filepath.Join(root, "ok.txt"))
	if complete || readable != 2 {
		t.Fatalf("readable file: size=%d incomplete=%v", readable, complete)
	}
}

func TestMoveMany(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("trash is not reachable from Go on Windows")
	}
	dir := t.TempDir()
	home := filepath.Join(dir, "home")
	os.MkdirAll(home, 0o700)
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	// Intentionally do not create Trash: Move must create it.
	j, err := Open(filepath.Join(dir, "journal.json"))
	if err != nil {
		t.Fatal(err)
	}

	var paths []string
	for i := 0; i < 3; i++ {
		p := filepath.Join(dir, "file"+string(rune('0'+i))+".txt")
		if err := os.WriteFile(p, []byte("content"), 0o600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, p)
	}

	entries := MoveMany(j, paths, "test")
	if len(entries) != 3 {
		t.Fatalf("entries = %d, want 3 (trash=%q)", len(entries), trashDir())
	}
	for _, e := range entries {
		if _, err := os.Lstat(e.Moved); err != nil {
			t.Errorf("moved path missing: %v", err)
		}
		if _, err := os.Lstat(e.Original); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("original still present: %s", e.Original)
		}
	}
}

func TestClear(t *testing.T) {
	j, _ := Open(filepath.Join(t.TempDir(), "journal.json"))
	_, _ = MoveRecordSingle(j, "/tmp/x.txt", "/Trash/x", 10, "test", 0)
	if err := j.Clear(); err != nil {
		t.Fatal(err)
	}
	if s := j.TotalSize(); s != 0 {
		t.Errorf("total size after clear = %d, want 0", s)
	}
}
