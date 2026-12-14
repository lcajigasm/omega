package assist

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLimitPlanRejectsNewItems(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "cache")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("a")
	report := Report{Disk: []Check{{ID: "cache", Kind: KindCleanup, Free: 1, selection: &limitSelection{root: root, paths: []string{dir}, contents: true}}}}
	preview := func() LimitPlan {
		p, err := report.PreviewLimits(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	approved := preview()
	var moves []string
	open := func() (func(string) error, error) {
		return func(path string) error { moves = append(moves, path); return nil }, nil
	}
	write("b")
	if _, err := approved.apply(t.Context(), preview(), open); err == nil || len(moves) != 0 {
		t.Fatal("stale plan executed", moves)
	}
	current := preview()
	if _, err := current.apply(t.Context(), preview(), open); err != nil || len(moves) != 2 {
		t.Fatal(moves, err)
	}
}
