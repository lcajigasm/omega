package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/scheduler"
	"github.com/lcajigasm/omega/internal/ui"
)

func scheduleCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "schedule",
		Short: i18n.T("cmd.schedule"),
		Long:  i18n.T("cmd.schedule_long"),
		Example: "  omega schedule install --interval weekly --task quick --hour 3\n" +
			"  omega schedule status\n" +
			"  omega schedule status --json\n" +
			"  omega schedule uninstall",
	}

	var interval, task string
	var hour, minute int

	install := &cobra.Command{
		Use:   "install",
		Short: i18n.T("cmd.schedule_install"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := scheduler.Install(interval, task, hour, minute); err != nil {
				return err
			}
			r := ui.NewReport(cmd.OutOrStdout())
			r.Check(ui.MarkOK, i18n.T("schedule.installed", intervalWord(interval), fmt.Sprintf("%02d:%02d", hour, minute)), 0, "")
			// Say what will run unattended, and where its output goes.
			r.Detail(i18n.T("schedule.runs", task) + " " + scheduler.Describe(task))
			if next := nextRun(interval, hour, minute, time.Now()); !next.IsZero() {
				r.Detail(i18n.T("schedule.forecast", next.Format("2006-01-02 15:04")))
			}
			if runtime.GOOS == "darwin" {
				r.Detail(i18n.T("schedule.log_in", tildePath(scheduler.LogDir())))
			}
			return nil
		},
	}
	install.Flags().StringVar(&interval, "interval", "weekly", i18n.T("flag.schedule_interval"))
	install.Flags().StringVar(&task, "task", "quick", i18n.T("flag.schedule_task"))
	install.Flags().IntVar(&hour, "hour", 3, i18n.T("flag.schedule_hour"))
	install.Flags().IntVar(&minute, "minute", 0, i18n.T("flag.schedule_minute"))

	var asJSON bool
	status := &cobra.Command{
		Use:   "status",
		Short: i18n.T("cmd.schedule_status"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := scheduler.Status()
			if err != nil {
				return err
			}
			v := describeSchedule(st, runtime.GOOS, time.Now())
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), v)
			}
			writeSchedule(cmd.OutOrStdout(), v)
			return nil
		},
	}
	status.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))

	c.AddCommand(
		install,
		status,
		&cobra.Command{
			Use:   "uninstall",
			Short: i18n.T("cmd.schedule_uninstall"),
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := scheduler.Uninstall(); err != nil {
					return err
				}
				ui.NewReport(cmd.OutOrStdout()).Check(ui.MarkOK, i18n.T("schedule.removed"), 0, "")
				return nil
			},
		},
	)
	return c
}

// scheduleView is what schedule status says.
type scheduleView struct {
	Policy         string    `json:"policy,omitempty"`
	Deferred       string    `json:"deferred,omitempty"`
	Installed      bool      `json:"installed"`
	Platform       string    `json:"platform"`
	Task           string    `json:"task,omitempty"`
	Interval       string    `json:"interval,omitempty"` // daily, weekly, monthly
	Time           string    `json:"time,omitempty"`     // HH:MM
	Next           time.Time `json:"next,omitzero"`
	Job            string    `json:"job,omitempty"` // the job file or task name
	Details        string    `json:"details,omitempty"`
	NextEstimated  bool      `json:"next_estimated"`
	Missed         bool      `json:"missed"`
	LastDurationMS *int64    `json:"last_duration_ms,omitempty"`
	LastRun        time.Time `json:"last_run,omitzero"`
	LastResult     string    `json:"last_result,omitempty"`
	LastExit       *int      `json:"last_exit,omitempty"`
	Log            string    `json:"log,omitempty"`
}

// scheduleRun runs a read-only question to the system. Tests replace it.
var scheduleRun = func(command string) runner.Result {
	return runner.Run(context.Background(), command, 5*time.Second, nil)
}

var (
	plistString  = regexp.MustCompile(`<string>([^<]*)</string>`)
	plistInt     = regexp.MustCompile(`<key>(Weekday|Day|Hour|Minute)</key>\s*<integer>(\d+)</integer>`)
	onCalendar   = regexp.MustCompile(`(?m)^OnCalendar=(.*)$`)
	execStart    = regexp.MustCompile(`(?m)^ExecStart="[^"]*" (\S+)`)
	calendarTime = regexp.MustCompile(`(\d{2}):(\d{2})`)
	lastExit     = regexp.MustCompile(`last exit code = (-?\d+)`)
)

// describeSchedule reads the job omega installed: what it runs, when, when
// it runs next and how its last run went.
func describeSchedule(st *scheduler.ScheduleStatus, goos string, now time.Time) scheduleView {
	v := scheduleView{Installed: st.Installed, Platform: st.Platform, Job: st.Target, Details: st.Details,
		Task: st.Task, Interval: st.Interval}
	hour, minute := -1, 0
	switch goos {
	case "darwin":
		if data, err := os.ReadFile(st.Target); err == nil {
			// ProgramArguments: the omega binary, then the task.
			if m := plistString.FindAllStringSubmatch(string(data), -1); len(m) >= 3 {
				v.Task = m[2][1]
			}
			v.Interval = "daily"
			for _, m := range plistInt.FindAllStringSubmatch(string(data), -1) {
				n, _ := strconv.Atoi(m[2])
				switch m[1] {
				case "Weekday":
					v.Interval = "weekly"
				case "Day":
					v.Interval = "monthly"
				case "Hour":
					hour = n
				case "Minute":
					minute = n
				}
			}
		}
		v.Log = filepath.Join(scheduler.LogDir(), "schedule.log")
		if st.Installed {
			res := scheduleRun("launchctl print gui/" + strconv.Itoa(os.Getuid()) + "/com.omega.maintenance")
			if m := lastExit.FindStringSubmatch(res.Output); m != nil {
				n, _ := strconv.Atoi(m[1])
				v.LastExit = &n
			}
		}
	case "linux":
		if data, err := os.ReadFile(st.Target); err == nil {
			if m := onCalendar.FindStringSubmatch(string(data)); m != nil {
				cal := m[1]
				switch {
				case strings.HasPrefix(cal, "Sat"):
					v.Interval = "weekly"
				case strings.Contains(cal, "-01 "):
					v.Interval = "monthly"
				default:
					v.Interval = "daily"
				}
				if t := calendarTime.FindStringSubmatch(cal); t != nil {
					hour, _ = strconv.Atoi(t[1])
					minute, _ = strconv.Atoi(t[2])
				}
			}
		}
		service := strings.TrimSuffix(st.Target, ".timer") + ".service"
		if data, err := os.ReadFile(service); err == nil {
			if m := execStart.FindStringSubmatch(string(data)); m != nil {
				v.Task = m[1]
			}
		}
		v.Log = "journalctl --user -u omega-maintenance.service"
		if st.Installed {
			res := scheduleRun("systemctl --user show omega-maintenance.service -p ExecMainExitTimestamp -p ExecMainStatus")
			props := map[string]string{}
			for _, line := range strings.Split(res.Output, "\n") {
				if key, value, ok := strings.Cut(strings.TrimSpace(line), "="); ok {
					props[key] = value
				}
			}
			// No exit time: it has not run since the timer was set.
			if t, err := time.Parse("Mon 2006-01-02 15:04:05 MST", props["ExecMainExitTimestamp"]); err == nil {
				v.LastRun = t
				if n, err := strconv.Atoi(props["ExecMainStatus"]); err == nil {
					v.LastExit = &n
				}
			}
		}
	}
	if !st.Installed {
		if hour >= 0 {
			v.Time = fmt.Sprintf("%02d:%02d", hour, minute)
		}
		return v
	}
	v.Policy = schedulePolicy
	var installed time.Time
	if fi, err := os.Stat(st.Target); err == nil {
		installed = fi.ModTime()
	}
	if goos == "windows" {
		if i, err := scheduler.InstalledSchedule(); err == nil {
			v.Task, v.Interval, hour, minute, installed = i.Task, i.Interval, i.Hour, i.Minute, i.InstalledAt
		}
	}
	if v.LastRun.Before(installed) && !v.LastRun.IsZero() {
		v.LastRun = time.Time{}
		v.LastExit = nil
	}
	if run, err := scheduler.LastRun(); err == nil && run.Task == v.Task && !run.Started.IsZero() && !run.Started.Before(installed) && !run.Started.After(now) {
		// A newer OS exit (e.g. killed before writing the record) takes priority.
		end := run.Started.Add(time.Duration(run.DurationMS) * time.Millisecond)
		if !v.LastRun.After(end.Add(time.Second)) && (v.LastExit == nil || *v.LastExit == run.Exit || goos != "darwin") {
			v.Deferred = run.Deferred
			v.LastRun = run.Started.Local()
			v.LastExit = &run.Exit
			v.LastDurationMS = &run.DurationMS
		}
	}
	if v.LastExit != nil {
		v.LastResult = "success"
		if *v.LastExit != 0 {
			v.LastResult = "failed"
		}
	}
	if v.Deferred != "" {
		v.LastResult = "deferred"
	}
	if hour >= 0 {
		v.Time = fmt.Sprintf("%02d:%02d", hour, minute)
		v.Next = nextRun(v.Interval, hour, minute, now)
		v.NextEstimated = !v.Next.IsZero()
		due := calendarSlot(v.Interval, hour, minute, now, -1)
		v.Missed = !installed.IsZero() && due.After(installed) && v.LastRun.Before(due)
		if v.Missed {
			v.Deferred = "no_trigger_recorded"
		}
	}
	return v
}

func recordScheduledRun(task string, started time.Time, err error) error {
	if scheduledLock != nil {
		defer scheduledLock.Close()
		scheduledLock = nil
	}
	var reason scheduleDelay
	errors.As(err, &reason)
	if elevationDeferred {
		reason = "elevation_required"
		elevationDeferred = false
	}
	exit := 0
	if err != nil {
		exit = 1
		var code interface{ ExitCode() int }
		if errors.As(err, &code) {
			exit = code.ExitCode()
		}
	}
	return (scheduler.Run{Deferred: string(reason), Task: task, Started: started, DurationMS: time.Since(started).Milliseconds(), Exit: exit}).Save()
}

func nextRun(interval string, hour, minute int, now time.Time) time.Time {
	return calendarSlot(interval, hour, minute, now, 1)
}

// Rebuild wall time for each date. Skip nonexistent spring-forward times
// and count a repeated autumn hour once.
func calendarSlot(interval string, hour, minute int, now time.Time, direction int) time.Time {
	for d := 0; d <= 62; d++ {
		day := time.Date(now.Year(), now.Month(), now.Day()+direction*d, 12, 0, 0, 0, now.Location())
		switch interval {
		case "weekly":
			if day.Weekday() != time.Saturday {
				continue
			}
		case "monthly":
			if day.Day() != 1 {
				continue
			}
		case "daily":
		default:
			return time.Time{}
		}
		at := time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, now.Location())
		if at.Hour() != hour || at.Minute() != minute {
			continue
		}
		// time.Date may choose the second occurrence during a fallback.
		// Prefer the first regardless of the size of the offset change.
		if start, _ := at.ZoneBounds(); !start.IsZero() {
			_, before := start.Add(-time.Second).Zone()
			_, after := at.Zone()
			if before > after {
				earlier := at.Add(-time.Duration(before-after) * time.Second)
				if earlier.Day() == at.Day() && earlier.Hour() == hour && earlier.Minute() == minute {
					at = earlier
				}
			}
		}
		if at.After(now) == (direction > 0) {
			return at
		}
	}
	return time.Time{}
}

// intervalWord is an interval as the user reads it.
func intervalWord(interval string) string {
	return i18n.TOr("schedule.every_"+interval, interval)
}

func writeSchedule(w io.Writer, v scheduleView) {
	r := ui.NewReport(w)
	r.Title("omega schedule", v.Platform)
	r.Blank()
	if !v.Installed {
		r.Check(ui.MarkOff, i18n.T("schedule.not_installed"), 0, "")
		if v.Details != "" {
			r.Detail(v.Details)
		}
		r.Blank()
		r.Hint(i18n.T("schedule.install_hint"))
		return
	}
	const lw = 14
	if v.Policy != "" {
		r.Detail(v.Policy)
	}
	if v.Deferred != "" {
		r.Check(ui.MarkWarn, "Deferred", lw, v.Deferred)
	}
	r.Check(ui.MarkOK, i18n.T("schedule.label_state"), lw, i18n.T("schedule.active"))
	if v.Task != "" {
		r.Check(ui.MarkNone, i18n.T("schedule.label_task"), lw, "omega "+v.Task+" --yes --no-tui --no-ai "+scheduler.FlagScheduled)
	}
	if v.Interval != "" {
		when := intervalWord(v.Interval)
		if v.Time != "" {
			when += ", " + v.Time
		}
		r.Check(ui.MarkNone, i18n.T("schedule.label_when"), lw, when)
	}
	if !v.Next.IsZero() {
		r.Check(ui.MarkNone, i18n.T("schedule.estimate"), lw, v.Next.Format("2006-01-02 15:04"))
	}
	switch {
	case v.LastResult == "deferred" && v.LastExit != nil:
		r.Check(ui.MarkWarn, i18n.T("schedule.label_last"), lw, fmt.Sprintf("exit %d · %s", *v.LastExit, lastWhen(v.LastRun)))
	case v.LastExit != nil && *v.LastExit != 0:
		r.Check(ui.MarkErr, i18n.T("schedule.label_last"), lw, i18n.T("schedule.last_failed", *v.LastExit, lastWhen(v.LastRun)))
	case v.LastExit != nil:
		r.Check(ui.MarkOK, i18n.T("schedule.label_last"), lw, i18n.T("schedule.last_ok", lastWhen(v.LastRun)))
	default:
		r.Check(ui.MarkOff, i18n.T("schedule.label_last"), lw, i18n.T("schedule.unconfirmed"))
	}
	if v.LastDurationMS != nil {
		r.Detail(i18n.T("schedule.elapsed", (time.Duration(*v.LastDurationMS) * time.Millisecond).String()))
	}
	if v.Missed {
		r.Check(ui.MarkWarn, i18n.T("schedule.missed"), 0, "")
	}
	if v.Log != "" {
		r.Check(ui.MarkNone, i18n.T("schedule.label_log"), lw, tildePath(v.Log))
	}
	if v.Job != "" {
		r.Check(ui.MarkNone, i18n.T("schedule.label_job"), lw, tildePath(v.Job))
	}
	if v.Details != "" && v.Platform == "windows" {
		r.Blank()
		r.Line(r.Muted(v.Details))
	}
	r.Blank()
}

func lastWhen(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Format("2006-01-02 15:04")
}
