package scheduler

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestClaimSimultaneousAndReplay(t *testing.T) {
	fake(t, "linux", nil)
	now := time.Now()
	i := Installation{InstalledAt: now.Add(-time.Hour)}
	start := make(chan struct{})
	result := make(chan error, 2)
	release := make(chan struct{})
	done := make(chan struct{})
	for range 2 {
		go func() {
			<-start
			f, err := Claim(i, now)
			result <- err
			if err == nil {
				<-release
				f.Close()
				close(done)
			}
		}()
	}
	close(start)
	a, b := <-result, <-result
	close(release)
	if !(a == nil && errors.Is(b, ErrBusy) || b == nil && errors.Is(a, ErrBusy)) {
		t.Fatalf("%v %v", a, b)
	}
	<-done
	if f, err := Claim(i, now); !errors.Is(err, ErrDuplicate) {
		if f != nil {
			f.Close()
		}
		t.Fatalf("replayed: %v", err)
	}
	f, err := Claim(i, now.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
}

func TestInstalledPathSurvivesUpgrade(t *testing.T) {
	fake(t, "linux", nil)
	prefix := t.TempDir()
	exe := filepath.Join(prefix, "Cellar", "omega", "1", "bin", "omega")
	link := filepath.Join(prefix, "bin", "omega")
	for _, path := range []string{exe, link} {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(exe, []byte("one"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(exe, link); err != nil {
		t.Skip(err)
	}
	chosen := stablePath(exe)
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(exe); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(link, []byte("two"), 0700); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(chosen); err != nil || string(b) != "two" {
		t.Fatalf("stale executable %s: %v", chosen, err)
	}
}
