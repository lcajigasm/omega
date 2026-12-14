//go:build darwin || linux

package rescue

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMaintenanceRecovery(t *testing.T) {
	if _, e := exec.LookPath("lsof"); e != nil {
		t.Skip(e)
	}
	root := t.TempDir()
	now := time.Now()
	path := filepath.Join(root, "go-build", "aa", strings.Repeat("a", 64)+"-d")
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, []byte(strings.Repeat("payload", 8192)), 0600); e != nil {
		t.Fatal(e)
	}
	old := now.Add(-40 * 24 * time.Hour)
	if e := os.Chtimes(path, old, old); e != nil {
		t.Fatal(e)
	}
	run := func(state string, apply bool) SpaceReport {
		r, e := recoverSpace(context.Background(), root, state, apply, now)
		if e != nil || len(r.Entries) != 1 {
			t.Fatalf("%+v %v", r, e)
		}
		return r
	}
	if r := run(root, false); r.Journal != "" || r.Entries[0].Removed || r.Mode != ModeReport {
		t.Fatal(r)
	}
	if r := run(path, true); len(r.Warnings) == 0 || r.Entries[0].Removed || r.Mode != ModeDiagnostic {
		t.Fatal(r)
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	r := run(root, true)
	f.Close()
	if r.Entries[0].Removed {
		t.Fatal("removed active cache")
	}
	r = run(root, true)
	if !r.Entries[0].Removed || r.FreeDelta == nil {
		t.Fatal(r)
	}
	if b, e := os.ReadFile(r.Journal); e != nil || strings.Count(string(b), "\n") != 2 {
		t.Fatal(string(b), e)
	}
}
