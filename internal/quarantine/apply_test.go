package quarantine

import (
	"os"
	"path/filepath"
	"testing"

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
