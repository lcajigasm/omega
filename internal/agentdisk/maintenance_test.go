package agentdisk

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMaintenanceModelStale(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "a"), filepath.Join(root, "b")
	for p, v := range map[string]string{a: "111", b: "222"} {
		if e := os.WriteFile(p, []byte(v), 0600); e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	if e := replaceWithLink(ctx, a, b, 3); e == nil {
		t.Fatal("stale accepted")
	}
	if v, e := os.ReadFile(b); e != nil || string(v) != "222" {
		t.Fatal(string(v), e)
	}
	if e := os.WriteFile(b, []byte("111"), 0600); e != nil {
		t.Fatal(e)
	}
	holdOpen(t, b)
	if e := replaceWithLink(ctx, a, b, 3); e == nil {
		t.Fatal("active model replaced")
	}
}
func TestMaintenanceDatabase(t *testing.T) {
	for _, tool := range []string{"sqlite3", "lsof"} {
		if _, e := exec.LookPath(tool); e != nil {
			t.Skip(e)
		}
	}
	root := t.TempDir()
	db := filepath.Join(root, "history.db")
	sql := func(path, q string) string {
		b, e := exec.Command("sqlite3", "-init", os.DevNull, path, q).CombinedOutput()
		if e != nil {
			t.Fatal(e, string(b))
		}
		return strings.TrimSpace(string(b))
	}
	sql(db, "create table history(id integer primary key, note text);insert into history values(1,'saved');")
	release := holdOpen(t, db)
	ctx := context.Background()
	if _, e := VacuumDB(ctx, db, root); e == nil {
		t.Fatal("active database compacted")
	}
	release()
	if _, e := VacuumDB(ctx, db, root); e != nil {
		t.Fatal(e)
	}
	backups, _ := filepath.Glob(filepath.Join(root, "omega-db-*", "*.bak"))
	if len(backups) != 1 {
		t.Fatal(backups)
	}
	for _, p := range []string{db, backups[0]} {
		if s := sql(p, "pragma integrity_check;select * from history;"); s != "ok\n1|saved" {
			t.Fatal(s)
		}
	}
}

// A separate process holds the file until its parent closes stdin.
func TestMaintenanceReader(t *testing.T) {
	path := os.Getenv("OMEGA_TEST_HOLD_OPEN")
	if path == "" {
		return
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	_, _ = os.Stdout.Write([]byte{1})
	_, _ = io.Copy(io.Discard, os.Stdin)
}
func holdOpen(t *testing.T, path string) func() {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMaintenanceReader$")
	cmd.Env = append(os.Environ(), "OMEGA_TEST_HOLD_OPEN="+path, "GORACE=atexit_sleep_ms=0")
	in, e := cmd.StdinPipe()
	if e != nil {
		t.Fatal(e)
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	closed := false
	release := func() {
		if !closed {
			closed = true
			in.Close()
			if e := cmd.Wait(); e != nil {
				t.Error(e)
			}
		}
	}
	t.Cleanup(release)
	var b [1]byte
	if _, e = io.ReadFull(out, b[:]); e != nil || b[0] != 1 {
		t.Fatal("reader failed", e)
	}
	return release
}

// MAN-05: after deduplication, rewriting one project's copy in place never
// changes the other's (a clone diverges; a hard link is sealed read-only).
func TestMaintenanceDedupKeepsProjectsApart(t *testing.T) {
	if _, e := exec.LookPath("lsof"); e != nil {
		t.Skip(e)
	}
	root := t.TempDir()
	a, b := filepath.Join(root, "projA", "model.bin"), filepath.Join(root, "projB", "model.bin")
	for _, p := range []string{a, b} {
		if e := os.MkdirAll(filepath.Dir(p), 0o700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte("weights-v1"), 0o600); e != nil {
			t.Fatal(e)
		}
	}
	if e := replaceWithLink(context.Background(), a, b, int64(len("weights-v1"))); e != nil {
		t.Fatal(e)
	}
	if f, e := os.OpenFile(b, os.O_WRONLY, 0); e == nil {
		_, _ = f.WriteAt([]byte("EVIL"), 0)
		f.Close()
	}
	if got, e := os.ReadFile(a); e != nil || string(got) != "weights-v1" {
		t.Fatalf("other project changed: %q %v", got, e)
	}
}

// MAN-05: a restore keeps the replaced database, so rows written after the
// backup survive, and never touches another project's database.
func TestMaintenanceRestoreKeepsHistory(t *testing.T) {
	for _, tool := range []string{"sqlite3", "lsof"} {
		if _, e := exec.LookPath(tool); e != nil {
			t.Skip(e)
		}
	}
	root := t.TempDir()
	db, other := filepath.Join(root, "a", "state.db"), filepath.Join(root, "b", "state.db")
	sql := func(path, q string) string {
		b, e := exec.Command("sqlite3", "-init", os.DevNull, path, q).CombinedOutput()
		if e != nil {
			t.Fatal(e, string(b))
		}
		return strings.TrimSpace(string(b))
	}
	for _, p := range []string{db, other} {
		if e := os.MkdirAll(filepath.Dir(p), 0o700); e != nil {
			t.Fatal(e)
		}
		sql(p, "create table h(id integer primary key, v text);insert into h values(1,'one');")
	}
	otherBefore, _ := os.ReadFile(other)
	backups := filepath.Join(root, "backups")
	ctx := context.Background()
	if _, e := VacuumDB(ctx, db, backups); e != nil {
		t.Fatal(e)
	}
	found, _ := filepath.Glob(filepath.Join(backups, "omega-db-*", "*.bak"))
	if len(found) != 1 {
		t.Fatal(found)
	}
	sql(db, "insert into h values(2,'after backup');")
	release := holdOpen(t, db)
	if _, e := RestoreDB(ctx, found[0], db); e == nil {
		t.Fatal("restored over an open database")
	}
	release()
	kept, e := RestoreDB(ctx, found[0], db)
	if e != nil || kept == "" {
		t.Fatal(kept, e)
	}
	if s := sql(db, "pragma integrity_check;select count(*) from h;"); s != "ok\n1" {
		t.Fatal(s)
	}
	if s := sql(kept, "select v from h where id=2;"); s != "after backup" {
		t.Fatal("history lost:", s)
	}
	if b, _ := os.ReadFile(other); string(b) != string(otherBefore) {
		t.Fatal("other project modified")
	}
}
