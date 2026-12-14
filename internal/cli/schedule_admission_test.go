package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/scheduler"
)

func TestSchedulePowerOffWindow(t *testing.T) {
	isolateConfig(t)
	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.Local)
	i := scheduler.Installation{Task: "quick", Interval: "daily", Hour: 3, InstalledAt: now.AddDate(0, 0, -5)}
	b, _ := json.Marshal(i)
	if err := os.MkdirAll(config.StateDir(), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config.StateDir(), "schedule-install.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	err := scheduledAdmission(context.Background(), "quick", now)
	if err != scheduleDelay("outside_window") {
		t.Fatal(err)
	}
	if err := recordScheduledRun("quick", now, err); err != nil {
		t.Fatal(err)
	}
	st := &scheduler.ScheduleStatus{Installed: true, Platform: "windows"}
	v := describeSchedule(st, "windows", now)
	if v.LastResult != "deferred" || v.Deferred != "outside_window" || v.LastExit == nil || *v.LastExit != 75 || v.Next.Day() != 15 {
		t.Fatalf("%+v", v)
	}
}

func TestScheduleConditions(t *testing.T) {
	for _, c := range []struct{ platform, power, cost, want string }{
		{"linux", "discharging", "", "battery"}, {"linux", "charging", "yes (guessed)", "metered"},
		{"darwin", "now drawing from 'battery power'", "", "battery"}, {"darwin", "", "expensive", "metered"},
		{"windows", "offline", "", "battery"}, {"windows", "online", "variable", "metered"}, {"windows", "", "", ""},
	} {
		first := true
		got := conditionReason(c.platform, func(string) string {
			if first {
				first = false
				return c.power
			}
			return c.cost
		})
		if got != c.want {
			t.Errorf("%+v: %s", c, got)
		}
	}
}
func TestScheduleFirstAutumnSlot(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	first := time.Date(2026, 10, 25, 0, 30, 0, 0, time.UTC).In(loc)
	if got := calendarSlot("daily", 2, 30, first, -1); !got.Equal(first) {
		t.Fatal(got)
	}
	if got := nextRun("daily", 2, 30, first); got.Day() != 26 {
		t.Fatal(got)
	}
}

func TestScheduleDefersElevation(t *testing.T) {
	isolateConfig(t)
	config.SetScheduled(true)
	t.Cleanup(func() { config.SetScheduled(false); elevationDeferred = false })
	var session sudoSession
	err := session.need("doas echo test")
	if err != scheduleDelay("elevation_required") || session.bridge != nil {
		t.Fatalf("unexpected elevation: %v", err)
	}
	if err := recordScheduledRun("update", time.Now(), nil); err != nil {
		t.Fatal(err)
	}
	r, err := scheduler.LastRun()
	if err != nil || r.Deferred != "elevation_required" {
		t.Fatalf("%+v: %v", r, err)
	}
}
