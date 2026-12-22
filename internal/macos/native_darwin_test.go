package macos

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestNativeFixturePreference(t *testing.T) {
	if os.Getenv("OMEGA_NATIVE_FIXTURES") != "1" {
		t.Skip("requires JXA")
	}
	domain := fmt.Sprintf("org.omega.fixture.%d.%d", os.Getpid(), time.Now().UnixNano())
	t.Cleanup(func() {
		if err := exec.Command("/usr/bin/defaults", "delete", domain).Run(); err != nil {
			t.Error(err)
		}
	})
	defaults := func(args ...string) string {
		t.Helper()
		argv := append([]string{args[0], domain}, args[1:]...)
		b, err := exec.Command("/usr/bin/defaults", argv...).CombinedOutput()
		if err != nil {
			t.Fatalf("%v %s", err, b)
		}
		return strings.TrimSpace(string(b))
	}
	base := "/usr/bin/defaults write " + shellQuote(domain) + " sample -int "
	defaults("write", "sample", "-int", "1")
	c := preference(Change{Command: base + "2", Undo: base + "1"}, domain, "sample")
	for _, conflict := range []bool{false, true} {
		if b, err := exec.Command("/bin/sh", "-c", c.Command).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, b)
		}
		guarded, err := protectUndo(c)
		if err != nil {
			t.Fatal(err)
		}
		defaults("write", "other", "-string", "keep")
		want := "1"
		if conflict {
			defaults("write", "sample", "-int", "3")
			want = "3"
		}
		out, err := exec.Command("/bin/sh", "-c", guarded.Undo).CombinedOutput()
		if (err != nil) != conflict || defaults("read", "sample") != want || defaults("read", "other") != "keep" || !strings.Contains(defaults("read-type", "sample"), "integer") {
			t.Fatalf("undo conflict=%t: %v %s", conflict, err, out)
		}
	}
}

func TestPendingJournalNoSpace(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	write := writeJournalRecord
	defer func() { writeJournalRecord = write }()
	full := func(*os.File, []byte) error { return syscall.ENOSPC }
	writeJournalRecord = full
	change := Change{ID: "dock-set:fixture", Undo: "true"}
	if _, err := Begin(change); !errors.Is(err, syscall.ENOSPC) {
		t.Fatal(err)
	}
	writeJournalRecord = write
	e, err := Begin(change)
	if err != nil {
		t.Fatal(err)
	}
	writeJournalRecord = full
	if err = e.Complete(); !errors.Is(err, syscall.ENOSPC) {
		t.Fatal(err)
	}
	if _, err = Begin(change); err == nil {
		t.Fatal("replayed after failed journal confirmation")
	}
	writeJournalRecord = write
	if err = e.Complete(); err != nil {
		t.Fatal(err)
	}
	if err = Journal()[0].BeginUndo(); err != nil {
		t.Fatal(err)
	}
	writeJournalRecord = full
	if err = MarkUndone(map[time.Time]bool{e.Time: true}); !errors.Is(err, syscall.ENOSPC) {
		t.Fatal(err)
	}
	if Journal()[0].Pending != "undo" {
		t.Fatal("lost pending undo")
	}
}

func TestHostedUsers(t *testing.T) {
	if os.Getenv("OMEGA_HOSTED_USERS") != "1" {
		t.Skip("requires two accounts with test agents")
	}
	want := "org.omega.fixture." + uid()
	found := false
	inv, err := StartupReview(t.Context(), &UserPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range inv.Items {
		if !strings.HasPrefix(item.Label, "org.omega.fixture.") {
			continue
		}
		if item.Label != want || item.System || !strings.HasPrefix(item.Plist, Home+"/Library/LaunchAgents/") {
			t.Fatal("unexpected foreign job", item.Label)
		}
		found = true
	}
	if !found {
		t.Fatal("own agent missing", want)
	}
	t.Log("verified own agent", want, "partial BTM", inv.NoBTM)
}
