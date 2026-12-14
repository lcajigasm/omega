package scheduler

import (
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/runner"
)

func TestWindowsScheduleState(t *testing.T) {
	fake(t, "windows", nil)
	if err := Install("monthly", "health", 4, 15); err != nil {
		t.Fatal(err)
	}
	i, err := InstalledSchedule()
	if err != nil || i.InstalledAt.IsZero() || i.Task != "health" || i.Interval != "monthly" || i.Hour != 4 || i.Minute != 15 {
		t.Fatalf("installation %+v: %v", i, err)
	}
	for _, code := range []int{1, 0} {
		r := Run{Task: i.Task, Started: time.Now(), DurationMS: 425, Exit: code}
		if err := r.Save(); err != nil {
			t.Fatal(err)
		}
		got, err := LastRun()
		if err != nil || !got.Started.Equal(r.Started) || got.Exit != code || got.Task != i.Task || got.DurationMS != r.DurationMS {
			t.Fatalf("result %+v: %v", got, err)
		}
	}
}

func TestScheduleInactiveTimer(t *testing.T) {
	fake(t, "linux", func(command string) runner.Result {
		if strings.Contains(command, "is-active") {
			return runner.Result{ExitCode: 3, Output: "inactive"}
		}
		return runner.Result{}
	})
	if err := Install("daily", "quick", 3, 0); err != nil {
		t.Fatal(err)
	}
	st, err := Status()
	if err != nil || st.Installed || st.Details != "inactive" {
		t.Fatalf("status %+v: %v", st, err)
	}
}
