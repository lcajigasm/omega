package plan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFromPathsAndPrecondition(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	b := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(a, []byte("aa"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("bbb"), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := FromPaths([]string{a, b}, "clean", "test")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Mutations) != 2 {
		t.Fatalf("mutations = %d", len(p.Mutations))
	}
	if p.Mutations[0].Action != "quarantine" {
		t.Fatalf("action = %s", p.Mutations[0].Action)
	}
	if err := p.Precondition(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(b); err != nil {
		t.Fatal(err)
	}
	if err := p.Precondition(); err == nil {
		t.Fatal("expected missing-path error")
	}
}
