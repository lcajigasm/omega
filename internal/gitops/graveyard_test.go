package gitops

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRepoLastActiveUsesCommit(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "t@t.com")
	runGit(t, dir, "config", "user.name", "t")
	if err := os.WriteFile(filepath.Join(dir, "f"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "f")
	runGit(t, dir, "commit", "-qm", "init")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	active := repoLastActive(ctx, dir)
	if time.Since(active) > 2*time.Minute {
		t.Fatalf("last active too old: %v", active)
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := git(ctx, dir, args...); err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
}
