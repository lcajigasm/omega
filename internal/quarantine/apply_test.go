package quarantine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/plan"
)

func TestApplyPlanQuarantineAndAudit(t *testing.T) {
	if trashDir() == "" {
		t.Skip("no trash on this platform")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "share"))

	src := filepath.Join(home, "victim.txt")
	if err := os.WriteFile(src, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}

	j, err := OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	if j.Audit() == nil {
		t.Fatal("expected audit log attached")
	}

	p, err := plan.FromPaths([]string{src}, "test", "unit")
	if err != nil {
		t.Fatal(err)
	}
	n, err := ApplyPlan(j, p)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("applied %d, want 1", n)
	}
	if _, err := os.Lstat(src); !os.IsNotExist(err) {
		t.Fatalf("source still present: %v", err)
	}
	entries := j.Entries()
	if len(entries) != 1 {
		t.Fatalf("journal entries = %d, want 1", len(entries))
	}
	audit := j.Audit().Entries()
	if len(audit) == 0 || audit[len(audit)-1].Action != "quarantine_move" {
		t.Fatalf("audit = %+v, want quarantine_move", audit)
	}

	if err := Restore(j, src); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(src); err != nil {
		t.Fatal(err)
	}
	audit = j.Audit().Entries()
	if audit[len(audit)-1].Action != "quarantine_restore" {
		t.Fatalf("last audit = %s, want quarantine_restore", audit[len(audit)-1].Action)
	}
}

func TestApplyPlanDigestMismatch(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "j.json"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := plan.Generate([]plan.Mutation{{ID: "m1", Action: "keep"}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	p.Digest = "tampered"
	if _, err := ApplyPlan(j, p); err == nil {
		t.Fatal("expected digest error")
	}
}

func TestApplyPlanSizeChanged(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "f.txt")
	if err := os.WriteFile(src, []byte("ab"), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := plan.FromPaths([]string{src}, "test", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, []byte("abcd"), 0o600); err != nil {
		t.Fatal(err)
	}
	j, err := Open(filepath.Join(dir, "j.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyPlan(j, p); err == nil {
		t.Fatal("expected size-change error")
	}
}

func TestApplyReviewedCopy(t *testing.T) {
	dir := t.TempDir()
	j, err := Open(filepath.Join(dir, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	original := filepath.Join(dir, "original")
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	for _, path := range []string{a, b} {
		if err := os.WriteFile(path, []byte("copy"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	first, err := MoveRecord(j, original, a, "test", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	second, err := MoveRecord(j, original, b, "test", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	reviewed := plan.Mutation{Action: "purge", Original: original, Moved: a, ID: first.ID}
	wrong := reviewed
	wrong.ID = second.ID
	p, err := plan.Generate([]plan.Mutation{{Action: "quarantine", Original: b, ID: "move"}, wrong}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := ApplyPlan(j, p); err == nil || n != 0 {
		t.Fatal(n, err)
	}
	p, err = plan.Generate([]plan.Mutation{reviewed}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := ApplyPlan(j, p); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if _, err := os.Stat(a); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if _, err := os.Stat(b); err != nil {
		t.Fatal(err)
	}
}

func TestPlanRetryFailedOnly(t *testing.T) {
	dir := t.TempDir()
	j, err := Open(filepath.Join(dir, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	var ms []plan.Mutation
	for _, name := range []string{"a", "b", "c"} {
		moved := filepath.Join(dir, name)
		parent := moved + ".parent"
		if name != "b" {
			if err := os.Symlink(parent+".missing", parent); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(moved, nil, 0600); err != nil {
			t.Fatal(err)
		}
		e, err := MoveRecord(j, filepath.Join(parent, "file"), moved, "test", time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		ms = append(ms, plan.Mutation{ID: e.ID, Original: e.Original, Moved: moved, Action: "restore"})
	}
	p, err := plan.Generate(ms, 0)
	if err != nil {
		t.Fatal(err)
	}
	results, err := ApplyPlanContext(context.Background(), j, p)
	if err == nil || len(results) != 3 || len(j.Entries()) != 2 {
		t.Fatal(results, err)
	}
	pending := map[string]bool{}
	for _, result := range results {
		if result.Err != nil {
			if !errors.Is(err, result.Err) {
				t.Fatal("lost error")
			}
			pending[result.Mutation.ID] = true
			if err := os.Remove(filepath.Dir(result.Mutation.Original)); err != nil {
				t.Fatal(err)
			}
		}
	}
	retry := p.Pending(pending)
	if retry.WrittenAt != p.WrittenAt || retry.ExpiresAt != p.ExpiresAt {
		t.Fatal("renewed retry plan")
	}
	if n, err := ApplyPlan(j, retry); n != 2 || err != nil {
		t.Fatal(n, err)
	}
}
