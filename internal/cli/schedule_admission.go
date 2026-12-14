package cli

import (
	"context"
	"errors"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/scheduler"
)

const scheduleWindow = 2 * time.Hour
const schedulePolicy = "Local time, 2h start window. Skip missing DST times, repeated starts and older missed runs. No wake request. Defer on detected battery or metered network. Unknown power/network allowed. No interactive elevation."

// The CLI executes one root command per process.
var scheduledLock *os.File
var elevationDeferred bool

func deferElevation() { elevationDeferred = true }

type scheduleDelay string

func (d scheduleDelay) Error() string { return "scheduled maintenance deferred: " + string(d) }
func (d scheduleDelay) ExitCode() int { return 75 }

func scheduledAdmission(ctx context.Context, task string, now time.Time) error {
	if !scheduler.ValidTask(task) {
		return nil
	}
	i, err := scheduler.InstalledSchedule()
	if errors.Is(err, os.ErrNotExist) {
		// Older Unix installations have only a native job file. Never query
		// the service manager for a manual invocation of --scheduled.
		target := scheduler.JobFile()
		fi, statErr := os.Stat(target)
		if target == "" || errors.Is(statErr, os.ErrNotExist) {
			return nil
		}
		if statErr != nil {
			return statErr
		}
		v := describeSchedule(&scheduler.ScheduleStatus{Target: target}, runtime.GOOS, now)
		clock, parseErr := time.Parse("15:04", v.Time)
		if parseErr != nil {
			return scheduleDelay("unknown_schedule")
		}
		i = scheduler.Installation{Task: v.Task, Interval: v.Interval, Hour: clock.Hour(), Minute: clock.Minute(), InstalledAt: fi.ModTime()}
		err = nil
	}
	if err != nil {
		return err
	}
	if i.Task != task {
		return scheduleDelay("task_changed")
	}
	due := calendarSlot(i.Interval, i.Hour, i.Minute, now, -1)
	if due.Before(i.InstalledAt) || now.Sub(due) >= scheduleWindow {
		return scheduleDelay("outside_window")
	}
	if reason := scheduleConditions(ctx, runtime.GOOS); reason != "" {
		return scheduleDelay(reason)
	}
	f, err := scheduler.Claim(i, due)
	if err != nil {
		if errors.Is(err, scheduler.ErrDuplicate) {
			return scheduleDelay("duplicate_slot")
		}
		if errors.Is(err, scheduler.ErrBusy) {
			return scheduleDelay("already_running")
		}
		return err
	}
	scheduledLock = f
	return nil
}

// Only positive evidence blocks a run. Some desktops have neither a
// battery nor NetworkManager and macOS has no universal cost indicator.
func scheduleConditions(ctx context.Context, platform string) string {
	return conditionReason(platform, func(cmd string) string {
		res := runner.Run(ctx, cmd, 3*time.Second, nil)
		if res.ExitCode != 0 {
			return ""
		}
		return strings.ToLower(strings.TrimSpace(res.Output))
	})
}
func conditionReason(platform string, probe func(string) string) string {
	switch platform {
	case "darwin":
		if strings.Contains(probe("pmset -g batt"), "battery power") {
			return "battery"
		}
		if strings.Contains(probe("scutil --nwi"), "expensive") {
			return "metered"
		}
	case "linux":
		if strings.Contains(probe("cat /sys/class/power_supply/*/status"), "discharging") {
			return "battery"
		}
		for _, line := range strings.Split(probe("LC_ALL=C nmcli -g GENERAL.METERED device show"), "\n") {
			if strings.HasPrefix(line, "yes") {
				return "metered"
			}
		}
	case "windows":
		if probe("Add-Type -AssemblyName System.Windows.Forms; [System.Windows.Forms.SystemInformation]::PowerStatus.PowerLineStatus") == "offline" {
			return "battery"
		}
		cost := probe("[Windows.Networking.Connectivity.NetworkInformation,Windows.Networking.Connectivity,ContentType=WindowsRuntime]::GetInternetConnectionProfile().GetConnectionCost().NetworkCostType")
		if cost == "fixed" || cost == "variable" {
			return "metered"
		}
	}
	return ""
}
