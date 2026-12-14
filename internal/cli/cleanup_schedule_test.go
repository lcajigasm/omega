package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/cleaner"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/quarantine"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/scheduler"
)

func TestArtifactAccounting(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no Trash")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_DATA_HOME", home)
	t.Setenv("XDG_STATE_HOME", home)
	old := artifactFree
	t.Cleanup(func() { artifactFree = old })
	for _, available := range []bool{true, false} {
		artifactFree = func() (uint64, bool) { return 8000, available }
		path := filepath.Join(home, "target")
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		err := pruneArtifacts(&out, []cleaner.ArtifactDir{{Path: path, Size: 123}, {Path: filepath.Join(home, "absent"), Size: 22}})
		if err == nil {
			t.Fatal("missing artifact counted as moved")
		}
		delta := "0 B"
		if !available {
			delta = i18n.T("cleanup.unknown")
		}
		for _, want := range []string{i18n.T("cleanup.selected", "145 B"), i18n.T("cleanup.trashed", "123 B"), i18n.T("cleanup.delta", delta)} {
			if !strings.Contains(out.String(), want) {
				t.Fatalf("missing %q in %s", want, out.String())
			}
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("artifact not moved")
		}
	}
}

func TestCleanupRejectsInvalidJournal(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_DATA_HOME", home)
	t.Setenv("XDG_STATE_HOME", home)
	path := filepath.Join(home, "target")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := cleaner.PruneArtifactQuarantine(nil, path); err == nil {
		t.Fatal("accepted nil journal")
	}
	if _, err := cleaner.RemoveJournaled(nil, path, "uninstall"); err == nil {
		t.Fatal("accepted nil journal")
	}
	j := quarantine.DefaultPath()
	if err := os.MkdirAll(filepath.Dir(j), 0700); err != nil {
		t.Fatal(err)
	}
	for _, data := range []string{"{", "", "[]"} {
		if err := os.WriteFile(j, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if data == "[]" {
			if err := os.Chmod(j, 0400); err != nil {
				t.Fatal(err)
			}
			defer os.Chmod(j, 0600)
		}
		err := pruneArtifacts(&bytes.Buffer{}, []cleaner.ArtifactDir{{Path: path}})
		if err == nil || !strings.Contains(err.Error(), j) {
			t.Fatalf("missing journal diagnostic: %v", err)
		}
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestScheduleDST(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		month time.Month
		day   int
		want  string
	}{{3, 29, "2026-03-30 02:30"}, {10, 25, "2026-10-26 02:30"}} {
		now := time.Date(2026, c.month, c.day, 12, 0, 0, 0, loc)
		if got := nextRun("daily", 2, 30, now).Format("2006-01-02 15:04"); got != c.want {
			t.Fatal(got)
		}
	}
}

func TestScheduleMissedAndFailed(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_STATE_HOME", home)
	old := scheduleRun
	t.Cleanup(func() { scheduleRun = old })
	scheduleRun = func(string) runner.Result { return runner.Result{} }
	st := &scheduler.ScheduleStatus{Installed: true, Platform: "darwin", Target: filepath.Join(home, "job.plist")}
	now := time.Now().Add(-time.Minute)
	installed := now.AddDate(0, 0, -3)
	if err := os.WriteFile(st.Target, []byte("<string>label</string><string>omega</string><string>quick</string><key>Hour</key><integer>3</integer>"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(st.Target, installed, installed); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(scheduler.LogDir(), 0700); err != nil {
		t.Fatal(err)
	}
	for _, data := range []string{"", "success"} {
		if err := os.WriteFile(filepath.Join(scheduler.LogDir(), "schedule.log"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		v := describeSchedule(st, "darwin", now)
		if !v.NextEstimated || !v.Missed || v.LastExit != nil || !v.LastRun.IsZero() {
			t.Fatalf("sleep without confirmed run: %+v", v)
		}
	}
	if err := recordScheduledRun("quick", now.Add(-2*time.Second), exitCode(2)); err != nil {
		t.Fatal(err)
	}
	v := describeSchedule(st, "darwin", now)
	if v.LastExit == nil || *v.LastExit != 2 || v.LastDurationMS == nil || *v.LastDurationMS < 2000 || v.LastResult != "failed" {
		t.Fatalf("failed run: %+v", v)
	}
}
