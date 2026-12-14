//go:build darwin

package rescue

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// fill writes until the volume refuses another block.
func fill(t *testing.T, path string) {
	t.Helper()
	f, e := os.Create(path)
	if e != nil {
		if errors.Is(e, syscall.ENOSPC) {
			return
		}
		t.Fatal(e)
	}
	defer f.Close()
	for _, n := range []int{1 << 20, 4096, 512} {
		chunk := make([]byte, n)
		for {
			if _, e = f.Write(chunk); e != nil {
				if !errors.Is(e, syscall.ENOSPC) {
					t.Fatal(e)
				}
				break
			}
		}
	}
	_ = f.Sync()
}

// MAN-02: on a nearly full test volume, rescue reports without removing
// when the journal cannot be written, and recovers space once it can.
func TestMaintenanceNearlyFullVolume(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: mounts a disk image")
	}
	for _, tool := range []string{"hdiutil", "lsof"} {
		if _, e := exec.LookPath(tool); e != nil {
			t.Skip(e)
		}
	}
	dir := t.TempDir()
	img, mnt := filepath.Join(dir, "rescue.dmg"), filepath.Join(dir, "mnt")
	if e := os.Mkdir(mnt, 0700); e != nil {
		t.Fatal(e)
	}
	if b, e := exec.Command("hdiutil", "create", "-quiet", "-size", "24m", "-fs", "HFS+", "-volname", "OmegaRescue", img).CombinedOutput(); e != nil {
		t.Skip("hdiutil create: ", e, string(b))
	}
	if b, e := exec.Command("hdiutil", "attach", "-quiet", "-nobrowse", "-noautoopen", "-mountpoint", mnt, img).CombinedOutput(); e != nil {
		t.Skip("hdiutil attach: ", e, string(b))
	}
	t.Cleanup(func() { _ = exec.Command("hdiutil", "detach", "-quiet", "-force", mnt).Run() })

	root, state := filepath.Join(mnt, "cache"), filepath.Join(mnt, "state")
	now := time.Now()
	old := now.Add(-40 * 24 * time.Hour)
	for i := range 4 {
		p := filepath.Join(root, "go-build", "a"+string(rune('0'+i)), strings.Repeat("b", 64)+"-d")
		if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, make([]byte, 1<<20), 0600); e != nil {
			t.Fatal(e)
		}
		if e := os.Chtimes(p, old, old); e != nil {
			t.Fatal(e)
		}
	}
	if e := os.MkdirAll(state, 0700); e != nil {
		t.Fatal(e)
	}
	// Leave a small reserve to release later, then fill everything else.
	reserve := filepath.Join(mnt, "reserve")
	if e := os.WriteFile(reserve, make([]byte, 256<<10), 0600); e != nil {
		t.Fatal(e)
	}
	fill(t, filepath.Join(mnt, "filler"))

	ctx := context.Background()
	r, e := recoverSpace(ctx, root, state, true, now)
	if e != nil || len(r.Entries) != 4 {
		t.Fatalf("%+v %v", r, e)
	}
	if r.Mode != ModeDiagnostic || r.removed() {
		t.Fatalf("full volume must only diagnose: %+v", r)
	}

	if e := os.Remove(reserve); e != nil {
		t.Fatal(e)
	}
	r, e = recoverSpace(ctx, root, state, true, now)
	if e != nil || r.Mode != ModeApplied || r.Journal == "" {
		t.Fatalf("%+v %v", r, e)
	}
	for _, a := range r.Entries {
		if !a.Removed {
			t.Fatalf("%+v", r)
		}
	}
	// Four 1 MiB entries, less the journal's own blocks.
	if r.FreeDelta == nil || *r.FreeDelta < 3<<20 {
		t.Fatalf("free delta %v", deref(r.FreeDelta))
	}
	t.Logf("recovered %d bytes on a full volume", *r.FreeDelta)
}

func deref(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}
