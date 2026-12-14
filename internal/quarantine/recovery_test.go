package quarantine

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func testJournal(t *testing.T, dir string) *Journal {
	t.Helper()
	j, err := Open(filepath.Join(dir, "journal.json"))
	if err != nil {
		t.Fatal(err)
	}
	return j
}
func put(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}
func expectFile(t *testing.T, path, data string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != data {
		t.Fatalf("%s = %q, %v; want %q", path, got, err, data)
	}
}
func record(t *testing.T, j *Journal, original, moved string) Entry {
	t.Helper()
	put(t, moved, "saved")
	e, err := MoveRecord(j, original, moved, "test", 0)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestRestoreConflict(t *testing.T) {
	for _, kind := range []string{"file", "directory", "broken symlink"} {
		for _, method := range []string{"path", "id", "all"} {
			t.Run(kind+"/"+method, func(t *testing.T) {
				d := t.TempDir()
				j := testJournal(t, d)
				e := record(t, j, filepath.Join(d, "target"), filepath.Join(d, "trash"))
				switch kind {
				case "file":
					put(t, e.Original, "current")
				case "directory":
					if err := os.Mkdir(e.Original, 0700); err != nil {
						t.Fatal(err)
					}
				default:
					if err := os.Symlink("missing", e.Original); err != nil {
						t.Skip(err)
					}
				}
				before, err := os.Lstat(e.Original)
				if err != nil {
					t.Fatal(err)
				}
				switch method {
				case "id":
					err = RestoreID(j, e.ID)
				case "all":
					err = RestoreAll(j)
				default:
					err = Restore(j, e.Original)
				}
				if err == nil {
					t.Fatal("overwrote destination")
				}
				after, err := os.Lstat(e.Original)
				if err != nil || !os.SameFile(before, after) {
					t.Fatal("destination changed")
				}
				expectFile(t, e.Moved, "saved")
				if _, ok := testJournal(t, d).FindByID(e.ID); !ok {
					t.Fatal("entry lost")
				}
			})
		}
	}
}

func TestExpiryBoundary(t *testing.T) {
	const day = 24 * time.Hour
	now := time.Now()
	for _, ttl := range []time.Duration{0, 7 * day, 60 * day} {
		e := Entry{MovedAt: now, TTL: ttl}
		age := ttl
		if age == 0 {
			age = 30 * day
		}
		at := now.Add(age)
		if !at.Equal(e.ExpiresAt()) || e.ExpiredAt(at.Add(-1)) || !e.ExpiredAt(at) {
			t.Fatalf("ttl %s", ttl)
		}
	}
	j := testJournal(t, t.TempDir())
	if err := j.Add(Entry{MovedAt: now.Add(-31 * day), TTL: 60 * day}); err != nil {
		t.Fatal(err)
	}
	if len(j.Expired()) != 0 || len(j.Pending()) != 1 {
		t.Fatal("explicit TTL overridden")
	}
}

func TestLegacyMigrationAndGenerationSelection(t *testing.T) {
	d := t.TempDir()
	put(t, filepath.Join(d, "journal.json"), `[{"original":"a"},{"id":"old","original":"b"},{"id":"old","original":"c"}]`)
	j := testJournal(t, d)
	reopened := testJournal(t, d)
	for _, e := range j.Entries() {
		other, ok := reopened.FindByID(e.ID)
		if !ok || e.ID == "" || other.Original != e.Original {
			t.Fatalf("unstable migration: %+v", e)
		}
	}
	if runtime.GOOS == "windows" {
		return
	}
	t.Setenv("HOME", d)
	t.Setenv("XDG_DATA_HOME", d)
	path := filepath.Join(d, "version")
	put(t, path, "first")
	a, err := Move(j, path, "test")
	if err != nil {
		t.Fatal(err)
	}
	put(t, path, "second")
	b, err := Move(j, path, "test")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID == b.ID {
		t.Fatal("reused ID")
	}
	if err := RestoreID(j, a.ID); err != nil {
		t.Fatal(err)
	}
	expectFile(t, path, "first")
	expectFile(t, b.Moved, "second")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := RestoreID(j, b.ID); err != nil {
		t.Fatal(err)
	}
	expectFile(t, path, "second")
}

func TestInterruptedCommit(t *testing.T) {
	for _, op := range []string{"move", "restore", "delete"} {
		for _, failAt := range []int{1, 2} {
			t.Run(fmt.Sprintf("%s/write%d", op, failAt), func(t *testing.T) {
				d := t.TempDir()
				j := testJournal(t, d)
				path := filepath.Join(d, "original")
				var e Entry
				if op == "move" {
					if runtime.GOOS == "windows" {
						t.Skip("no system trash")
					}
					t.Setenv("HOME", d)
					t.Setenv("XDG_DATA_HOME", d)
					put(t, path, "saved")
				} else {
					e = record(t, j, path, filepath.Join(d, "moved"))
				}
				writes := 0
				j.write = func(p string, data []byte) error {
					writes++
					if writes >= failAt {
						return syscall.ENOSPC
					}
					return atomicWrite(p, data)
				}
				var err error
				switch op {
				case "move":
					e, err = Move(j, path, "test")
				case "restore":
					err = RestoreID(j, e.ID)
				case "delete":
					err = DeleteID(j, e.ID)
				}
				if !errors.Is(err, syscall.ENOSPC) {
					t.Fatal(err)
				}
				for range 2 {
					fresh := testJournal(t, d)
					_, found := fresh.FindByID(e.ID)
					inTrash := (op == "move") == (failAt == 2)
					if found != inTrash {
						t.Fatalf("unexpected journal state: %+v", fresh.Entries())
					}
					if inTrash {
						expectFile(t, e.Moved, "saved")
					} else if op != "delete" {
						expectFile(t, path, "saved")
					} else if _, err := os.Lstat(e.Moved); !errors.Is(err, os.ErrNotExist) {
						t.Fatal("delete did not complete")
					}
				}
			})
		}
	}
}

func TestPartialRestoreRetry(t *testing.T) {
	d := t.TempDir()
	j := testJournal(t, d)
	for _, name := range []string{"one", "two", "three"} {
		e := record(t, j, filepath.Join(d, name), filepath.Join(d, name+".trash"))
		if name != "two" {
			put(t, e.Original, "conflict")
		}
	}
	err := RestoreAll(j)
	if err == nil || !strings.Contains(err.Error(), "one") || !strings.Contains(err.Error(), "three") || len(j.Entries()) != 2 {
		t.Fatalf("%v: %+v", err, j.Entries())
	}
	for _, e := range j.Entries() {
		if err := os.Remove(e.Original); err != nil {
			t.Fatal(err)
		}
	}
	if err := RestoreAll(j); err != nil || len(j.Entries()) != 0 {
		t.Fatal(err)
	}
}

func TestConcurrentProcesses(t *testing.T) {
	if dir := os.Getenv("OMEGA_TEST_JOURNAL_DIR"); dir != "" {
		j := testJournal(t, dir)
		a, err := OpenAuditLog(filepath.Join(dir, "audit"))
		if err != nil {
			t.Fatal(err)
		}
		for i := range 5 {
			name := fmt.Sprintf("%d-%d", os.Getpid(), i)
			if err := j.Add(Entry{Original: name}); err != nil {
				t.Fatal(err)
			}
			if _, err := a.Append("test", name, "", ""); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	dir := t.TempDir()
	for range 3 {
		t.Run("writer", func(t *testing.T) {
			t.Parallel()
			cmd := exec.Command(os.Args[0], "-test.run=^TestConcurrentProcesses$")
			cmd.Env = append(os.Environ(), "OMEGA_TEST_JOURNAL_DIR="+dir)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%v: %s", err, out)
			}
		})
	}
	t.Cleanup(func() {
		j := testJournal(t, dir)
		if len(j.Entries()) != 15 {
			t.Errorf("entries: %d", len(j.Entries()))
		}
		a, err := OpenAuditLog(filepath.Join(dir, "audit"))
		if err != nil {
			t.Fatal(err)
		}
		if a.LastSeq() != 15 {
			t.Errorf("sequence: %d", a.LastSeq())
		}
	})
}

func TestAuditReportsCorruptionAndAppendFailures(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_STATE_HOME", d)
	j, err := OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	e := record(t, j, filepath.Join(d, "target"), filepath.Join(d, "trash"))
	put(t, e.Original, "occupied")
	if err := RestoreID(j, e.ID); err == nil {
		t.Fatal("restore succeeded")
	}
	events := j.Audit().Entries()
	if len(events) != 2 || events[0].Action != "quarantine_restore_attempt" || events[1].Action != "quarantine_restore_failed" {
		t.Fatalf("events: %+v", events)
	}
	put(t, DefaultAuditPath(), "broken")
	if err := DeleteID(j, e.ID); err != nil {
		t.Fatal(err)
	}
	if j.AuditError() == "" {
		t.Fatal("append failure not reported")
	}
	if err := CheckAudit(DefaultAuditPath()); err == nil {
		t.Fatal("doctor accepted corrupt audit")
	}
	reopened, err := OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	if reopened.AuditError() == "" || reopened.Audit() != nil {
		t.Fatal("corrupt audit silently ignored")
	}
	expectFile(t, DefaultAuditPath(), "broken")
}

func TestReadOnlyAudit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit")
	a, err := OpenAuditLog(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0400); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(path, 0600)
	if f, err := os.OpenFile(path, os.O_WRONLY, 0); err == nil {
		f.Close()
		t.Skip("user can write read-only files")
	}
	if err := CheckAudit(path); err == nil {
		t.Fatal("doctor accepted read-only audit")
	}
	if _, err := a.Append("test", "", "", ""); err == nil || a.LastSeq() != 0 {
		t.Fatal("read-only audit modified")
	}
}

func TestDeleteFailureKeepsEntry(t *testing.T) {
	if runtime.GOOS == "windows" {
		// RemoveAll of a path under a file is not-exist on Windows and succeeds.
		t.Skip("ENOTDIR delete failure is Unix-specific")
	}
	d := t.TempDir()
	j := testJournal(t, d)
	parent := filepath.Join(d, "file")
	put(t, parent, "data")
	e, err := MoveRecordSingle(j, "original", filepath.Join(parent, "child"), 1, "test", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := DeleteID(j, e.ID); err == nil {
		t.Fatal("delete failure ignored")
	}
	if _, ok := testJournal(t, d).FindByID(e.ID); !ok {
		t.Fatal("lost entry")
	}
}

func TestRecoverMoveAfterOriginalRecreated(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no system trash")
	}
	d := t.TempDir()
	j := testJournal(t, d)
	src, dst := filepath.Join(d, "source"), filepath.Join(d, "trash")
	put(t, src, "saved")
	info, err := os.Lstat(src)
	if err != nil {
		t.Fatal(err)
	}
	j.entries = []Entry{{Original: src, Moved: dst, Intent: "move", SourceID: moveIdentity(info), ID: "saved", MovedAt: time.Now()}}
	if err := j.save(); err != nil {
		t.Fatal(err)
	}
	if err := renameExclusive(src, dst); err != nil {
		t.Fatal(err)
	}
	put(t, src, "replacement")
	fresh := testJournal(t, d)
	if e, ok := fresh.FindByID("saved"); !ok || e.Intent != "" || e.SourceID != "" {
		t.Fatalf("bad recovery: %+v", e)
	}
	expectFile(t, src, "replacement")
	expectFile(t, dst, "saved")
}
