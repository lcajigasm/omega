package cli

// What became of each action of a run without the AI, and what a later run
// does with it (MOT-06, MOT-08).
//
// Before a step that changes the machine starts, its intention goes into
// the action journal (StateDir/actions); after it ends, its result. A run
// cut short leaves an intention without a result. The next run does not
// start that step again on faith: it first reconciles, asking whether the
// command or the native operation it started is still going (Busy), left a
// half-done transaction (Broken), or left a consistent state (Clear). Only
// Clear runs again by itself; Unverified asks a person, and without one the
// step is reported as unknown and left alone.
//
// After a step ran, its result is measured again where omega knows how: the
// manager's own list of outdated packages, free space after a cleanup, the
// system's restart-required flag. The report says unchanged, applied,
// reboot_pending, skipped, partial, failed or unknown, and whether a
// measurement backs it. A second run soon after does not repeat an update
// an earlier run verified, when the list is still empty, nor one that is
// waiting for a restart in the same boot.

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/process"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/safety"
	"github.com/lcajigasm/omega/internal/steps"
	"github.com/lcajigasm/omega/internal/ui"
)

// verifiedFresh is how long an update an earlier run verified as complete
// is not run again while the manager still lists nothing. The lists of
// some managers (brew, apt) come from an index only the update refreshes,
// so an empty list is trusted only that long after the refresh.
const verifiedFresh = 12 * time.Hour

// actions is a run's journal and the measurements it verifies with. A nil
// *actions (the tests' default) runs every step as before, unrecorded.
type actions struct {
	journal *runner.Journal
	free    func() (uint64, bool)
	reboot  func() bool
	probe   func(steps.Step) runner.Probe
	now     func() time.Time
}

// openActions opens the journal under the state directory. Without one
// (a read-only home) the run goes on unrecorded, as before.
func openActions() *actions {
	j, err := runner.OpenJournal(filepath.Join(config.StateDir(), "actions"))
	if err != nil {
		return nil
	}
	return &actions{journal: j, free: systemFree, reboot: rebootRequired, probe: probeFor, now: time.Now}
}

// gate is what the journal says about running a step now.
type gate struct {
	run     bool
	status  runner.Status // when not run
	reason  string
	settled bool // not run because an earlier verified result still holds
	broken  bool // the native state needs a repair first
	note    string
}

// gate reconciles a step with its journal record before it runs.
func (d *detRun) gate(ctx context.Context, s steps.Step) gate {
	if d.acts == nil || d.acts.journal == nil {
		return gate{run: true}
	}
	a, ok := d.acts.journal.Get(runner.ActionKey(s.ID, s.Command))
	if !ok {
		return gate{run: true}
	}
	if a.Unfinished() {
		v, why := runner.Reconcile(ctx, a, d.acts.probe(s))
		switch v {
		case runner.Clear:
			return gate{run: true, note: "reconciled after an interrupted run: " + why}
		case runner.Busy:
			return gate{status: runner.StatusUnknown, reason: "still running: " + why}
		case runner.Broken:
			return gate{status: runner.StatusUnknown, reason: "needs repair: " + why, broken: true}
		}
		if d.tty && d.confirm(i18n.T("det.unfinished_confirm", stepName(s))) {
			return gate{run: true, note: "run again after an interrupted run, confirmed at the terminal"}
		}
		return gate{status: runner.StatusUnknown, reason: "interrupted earlier; result unverified: " + why}
	}
	if a.Status == runner.StatusRebootPending && a.Marker != "" && a.Marker == bootMarker() {
		return gate{settled: true, status: runner.StatusRebootPending, reason: i18n.T("det.reason_reboot")}
	}
	fresh := !a.Ended.IsZero() && d.acts.now().Sub(a.Ended) < verifiedFresh
	if a.Verified && fresh && (a.Status == runner.StatusApplied || a.Status == runner.StatusUnchanged) {
		if c, ok := d.companion(s); ok {
			if n, sure := d.listed(ctx, c); sure && n == 0 {
				return gate{settled: true, status: runner.StatusUnchanged, reason: i18n.T("det.reason_uptodate")}
			}
		}
	}
	return gate{run: true}
}

// refuse reports a step the gate did not let run.
func (d *detRun) refuse(s steps.Step, g gate) {
	r := d.rep()
	p := planned(s, g.reason)
	p.Status = g.status
	if g.settled {
		d.report.Settled = append(d.report.Settled, p)
		fmt.Fprintln(d.out, "  "+r.Glyph(ui.MarkOK)+" "+r.Muted(i18n.T("det.settled", stepName(s), g.reason)))
		return
	}
	d.report.Skipped = append(d.report.Skipped, p)
	if g.broken {
		d.failed++
	} else {
		d.report.WarningCount++
	}
	fmt.Fprintln(d.out, "  "+r.Glyph(ui.MarkWarn)+" "+r.Warn(i18n.T("det.unfinished", stepName(s), g.reason)))
}

// halt skips a step after the run was interrupted: no new action starts.
func (d *detRun) halt(s steps.Step) {
	r := d.rep()
	d.report.Skipped = append(d.report.Skipped, planned(s, i18n.T("det.reason_halted")))
	fmt.Fprintln(d.out, "  "+r.Glyph(ui.MarkSkip)+" "+r.Muted(i18n.T("det.halted", stepName(s))))
}

// before is what is measured before a step runs, to compare after.
type before struct {
	free   uint64
	freeOK bool
	reboot bool
}

func (d *detRun) measure(s steps.Step) before {
	var b before
	if d.acts == nil {
		return b
	}
	if s.Category == steps.Clean && d.acts.free != nil {
		b.free, b.freeOK = d.acts.free()
	}
	if s.Category == steps.Update && d.acts.reboot != nil {
		b.reboot = d.acts.reboot()
	}
	return b
}

// begin writes the intention to run s and returns the context the command
// runs in, which records its process as soon as it starts.
func (d *detRun) begin(ctx context.Context, s steps.Step) (*runner.Action, context.Context) {
	if d.acts == nil || d.acts.journal == nil || s.Risk == safety.Safe {
		return nil, ctx
	}
	a, err := d.acts.journal.Begin(s.ID, s.Command)
	if err != nil {
		return nil, ctx
	}
	j := d.acts.journal
	return &a, runner.WithStartHook(ctx, func(pid int) { _ = j.Running(&a, pid) })
}

// outcome is the verified result of a step that ran.
type outcome struct {
	status   runner.Status
	verified bool
	reason   string
	marker   string
}

// rebootWords is how a manager says the change waits for a restart.
var rebootWords = regexp.MustCompile(`(?i)(restart|reboot)\w*\s+(is\s+)?(required|needed|pending)|requires?\s+a\s+(restart|reboot)|(restart|reboot)\s+(your|the)\s+(computer|system|machine)\s+to`)

// verify measures what a step that ended did. An interrupted step is
// unknown, whatever its exit code said.
func (d *detRun) verify(ctx context.Context, s steps.Step, res runner.Result, interrupted bool, b before) outcome {
	switch {
	case interrupted:
		why := "cancelled"
		if res.TimedOut {
			why = "timed out"
		}
		return outcome{status: runner.StatusUnknown, reason: "interrupted (" + why + "); the next run reconciles it before any retry"}
	case res.ExitCode != 0:
		return outcome{status: runner.StatusFailed, verified: true, reason: fmt.Sprintf("exit %d", res.ExitCode)}
	}
	o := outcome{status: runner.StatusApplied}
	if d.acts == nil {
		return o
	}
	if s.Category == steps.Clean && b.freeOK && d.acts.free != nil {
		if after, ok := d.acts.free(); ok {
			if after > b.free {
				o.verified, o.reason = true, fmt.Sprintf("%d MB more free", (after-b.free)>>20)
			} else {
				o.status, o.reason = runner.StatusUnchanged, "no free space change measured"
			}
		}
	}
	if s.Category == steps.Update {
		if c, ok := d.companion(s); ok && ctx.Err() == nil {
			if n, sure := d.listed(ctx, c); sure {
				o.verified = true
				if n > 0 {
					o.status, o.reason = runner.StatusPartial, fmt.Sprintf("%d still listed by %s", n, c.ID)
				} else {
					o.reason = c.ID + " lists nothing"
				}
			}
		}
		pending := rebootWords.MatchString(res.Output)
		if !pending && d.acts.reboot != nil && !b.reboot {
			pending = d.acts.reboot()
		}
		if pending && o.status == runner.StatusApplied {
			o.status, o.marker = runner.StatusRebootPending, bootMarker()
			o.reason = strings.TrimPrefix(strings.TrimSpace(o.reason+"; a restart is required"), "; ")
		}
	}
	return o
}

// finish records a step's outcome in the report and the journal.
func (d *detRun) finish(a *runner.Action, interrupted bool, res runner.Result, o outcome, note string) {
	if n := len(d.report.StepsRun); n > 0 {
		rec := &d.report.StepsRun[n-1]
		rec.Status, rec.Verified = o.status, o.verified
		rec.StatusReason = strings.TrimPrefix(strings.TrimSpace(note+"; "+o.reason), "; ")
		rec.StatusReason = strings.TrimSuffix(rec.StatusReason, ";")
	}
	if a != nil {
		_ = d.acts.journal.Finish(a, interrupted, res.ExitCode, o.status, o.verified, o.reason, o.marker)
	}
	if interrupted {
		d.report.Interrupted = true
	}
}

// companion is the read-only step that lists what an update step would
// change: brew-outdated for brew, winget-outdated for winget.
func (d *detRun) companion(s steps.Step) (steps.Step, bool) {
	if s.Category != steps.Update {
		return steps.Step{}, false
	}
	for _, c := range companionCatalog(goos) {
		if c.ID == s.ID+"-outdated" && c.Category == steps.Check && c.Risk == safety.Safe &&
			c.Available() && !d.cfg.Skipped(c.ID) && !d.cfg.CommandDenied(c.Command) {
			return c, true
		}
	}
	return steps.Step{}, false
}

// companionCatalog is where companion checks are looked up. A seam.
var companionCatalog = steps.For

// listed runs a companion check: how many packages it lists, and whether
// the answer can be trusted. A failed check, or output with lines that are
// neither a package nor known noise, is not an answer: an unknown format
// never counts as zero.
func (d *detRun) listed(ctx context.Context, c steps.Step) (int, bool) {
	res := d.exec(ctx, c.Command, 2*time.Minute, nil)
	if res.ExitCode != 0 || res.TimedOut || ctx.Err() != nil {
		return 0, false
	}
	n, known := parseOutdated(c.ID, res.Output)
	if !known || (n == 0 && !nothingListed(res.Output)) {
		return 0, false
	}
	return n, true
}

// nothingListed reports output with no line but noise: empty, rules,
// headers and the manager's own "nothing to do".
func nothingListed(output string) bool {
lines:
	for _, line := range strings.Split(output, "\n") {
		l := strings.TrimSpace(line)
		if strings.Trim(l, "-+=|\\/ ") == "" {
			continue
		}
		lower := strings.ToLower(l)
		for _, p := range outdatedNoise {
			if strings.HasPrefix(lower, p) {
				continue lines
			}
		}
		return false
	}
	return true
}

// tally fills the report's count of outcomes.
func (d *detRun) tally() {
	counts := map[runner.Status]int{}
	for _, s := range d.report.StepsRun {
		if s.Status != "" {
			counts[s.Status]++
		}
	}
	for _, list := range [][]PlannedStep{d.report.Skipped, d.report.Settled} {
		for _, p := range list {
			if p.Status != "" {
				counts[p.Status]++
			}
		}
	}
	if len(counts) == 0 {
		d.report.Outcomes = nil
		return
	}
	d.report.Outcomes = counts
}

// defaultStatus is a record's status before any verification: a read-only
// step changes nothing; a step that ran and succeeded applied, unverified.
func defaultStatus(s steps.Step, res runner.Result) runner.Status {
	switch {
	case res.TimedOut:
		return runner.StatusUnknown
	case res.ExitCode != 0:
		return runner.StatusFailed
	case s.Risk == safety.Safe:
		return runner.StatusUnchanged
	}
	return runner.StatusApplied
}

// bootMarker names this boot, so a restart is noticed: "" when unknown.
func bootMarker() string {
	if t := runner.BootTime(); t > 0 {
		return "boot:" + strconv.FormatUint(t, 10)
	}
	return ""
}

// ---- reconciliation probes ----

// procInfo is a running process: its name and command line, lower case.
type procInfo struct{ name, cmdline string }

// runningProcs lists the processes, read-only. A seam the tests replace.
var runningProcs = func() []procInfo {
	ps, err := process.Processes()
	if err != nil {
		return nil
	}
	out := make([]procInfo, 0, len(ps))
	for _, p := range ps {
		name, _ := p.Name()
		cmd, _ := p.Cmdline()
		out = append(out, procInfo{strings.ToLower(name), strings.ToLower(cmd)})
	}
	return out
}

// Where dpkg and pacman keep their state. Seams the tests replace.
var (
	dpkgAdminDir = "/var/lib/dpkg"
	pacmanDBLock = "/var/lib/pacman/db.lck"
	// msiInProgress reports the Windows Installer's InProgress key.
	msiInProgress = windowsInstallerInProgress
)

func procRunning(match func(procInfo) bool) (procInfo, bool) {
	for _, p := range runningProcs() {
		if match(p) {
			return p, true
		}
	}
	return procInfo{}, false
}

func named(names ...string) func(procInfo) bool {
	return func(p procInfo) bool {
		n := strings.TrimSuffix(p.name, ".exe")
		for _, want := range names {
			if n == want {
				return true
			}
		}
		return false
	}
}

// dpkgProbe: apt or dpkg still running is Busy; a dpkg journal with
// entries (updates/) or a package left half installed, unpacked or
// half configured is Broken: `sudo dpkg --configure -a` has to finish it
// before anything installs again. Otherwise Clear.
func dpkgProbe(context.Context) (runner.Verdict, string, bool) {
	if p, ok := procRunning(named("apt", "apt-get", "aptitude", "dpkg", "unattended-upgr", "unattended-upgrade")); ok {
		return runner.Busy, p.name + " is running", true
	}
	if _, err := os.Stat(dpkgAdminDir); err != nil {
		return 0, "", false
	}
	if entries, err := os.ReadDir(filepath.Join(dpkgAdminDir, "updates")); err == nil {
		for _, e := range entries {
			if _, err := strconv.Atoi(e.Name()); err == nil {
				return runner.Broken, "dpkg was interrupted; run: sudo dpkg --configure -a", true
			}
		}
	}
	if pkg, state := dpkgHalfDone(filepath.Join(dpkgAdminDir, "status")); pkg != "" {
		return runner.Broken, fmt.Sprintf("%s is %s; run: sudo dpkg --configure -a", pkg, state), true
	}
	return runner.Clear, "dpkg reports a consistent state", true
}

// dpkgHalfDone finds the first package dpkg's status file shows in the
// middle of an operation.
func dpkgHalfDone(path string) (pkg, state string) {
	f, err := os.Open(path)
	if err != nil {
		return "", ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	name := ""
	for sc.Scan() {
		l := sc.Text()
		if v, ok := strings.CutPrefix(l, "Package: "); ok {
			name = strings.TrimSpace(v)
			continue
		}
		if v, ok := strings.CutPrefix(l, "Status: "); ok {
			f := strings.Fields(v)
			if len(f) == 3 {
				switch f[2] {
				case "half-installed", "unpacked", "half-configured", "triggers-awaited":
					return name, f[2]
				}
			}
		}
	}
	return "", ""
}

// pacmanProbe: pacman running is Busy; its lock left behind without it is
// Broken (an interrupted transaction, or a crash).
func pacmanProbe(context.Context) (runner.Verdict, string, bool) {
	if p, ok := procRunning(named("pacman", "pamac", "yay", "paru")); ok {
		return runner.Busy, p.name + " is running", true
	}
	if _, err := os.Stat(pacmanDBLock); err == nil {
		return runner.Broken, pacmanDBLock + " is left without pacman running; check the last transaction, then remove it", true
	}
	return runner.Clear, "no pacman transaction pending", true
}

// rpmProbe: dnf, yum or rpm still running is Busy. Whether an interrupted
// transaction left duplicates is not known here.
func rpmProbe(context.Context) (runner.Verdict, string, bool) {
	if p, ok := procRunning(named("dnf", "dnf5", "yum", "rpm", "zypper")); ok {
		return runner.Busy, p.name + " is running", true
	}
	return 0, "", false
}

// brewProbe: Homebrew still running is Busy; otherwise an interrupted
// upgrade or cleanup is resumed by running it again.
func brewProbe(context.Context) (runner.Verdict, string, bool) {
	if p, ok := procRunning(func(p procInfo) bool {
		return p.name == "brew" || strings.Contains(p.cmdline, "/homebrew/library/homebrew/brew.rb")
	}); ok {
		return runner.Busy, "Homebrew is running (" + p.name + ")", true
	}
	return runner.Clear, "Homebrew is not running", true
}

// windowsInstallerProbe: an installer a PowerShell step started may
// outlive the shell (msiexec, an updater). While one runs, or the Windows
// Installer marks an installation in progress, the step is Busy.
func windowsInstallerProbe(context.Context) (runner.Verdict, string, bool) {
	if p, ok := procRunning(named("msiexec", "winget", "choco", "wusa", "appinstallercli", "setup")); ok {
		return runner.Busy, p.name + " is running", true
	}
	if msiInProgress() {
		return runner.Busy, "Windows Installer has an installation in progress", true
	}
	return runner.Clear, "no installer is running", true
}

// cleanProbe: a cleanup that is not a package transaction can run again.
func cleanProbe(context.Context) (runner.Verdict, string, bool) {
	return runner.Clear, "a cleanup can run again", true
}

var (
	aptWords = regexp.MustCompile(`\b(apt|apt-get|aptitude|dpkg)\b`)
	rpmWords = regexp.MustCompile(`\b(dnf|yum|rpm|zypper)\b`)
)

// probeFor chooses how an interrupted step is reconciled, by the manager
// its command drives. A step none applies to has no probe: Unverified.
func probeFor(s steps.Step) runner.Probe {
	cmd := strings.ToLower(s.Command)
	var chain []runner.Probe
	if goos == "windows" {
		chain = append(chain, windowsInstallerProbe)
	}
	if aptWords.MatchString(cmd) {
		chain = append(chain, dpkgProbe)
	}
	if strings.Contains(cmd, "pacman") {
		chain = append(chain, pacmanProbe)
	}
	if rpmWords.MatchString(cmd) {
		chain = append(chain, rpmProbe)
	}
	if strings.Contains(cmd, "brew ") {
		chain = append(chain, brewProbe)
	}
	if s.Category == steps.Clean {
		chain = append(chain, cleanProbe)
	}
	if len(chain) == 0 {
		return nil
	}
	return func(ctx context.Context) (runner.Verdict, string, bool) {
		clear, why, any := false, "", false
		for _, p := range chain {
			v, reason, ok := p(ctx)
			if !ok {
				continue
			}
			if v != runner.Clear {
				return v, reason, true
			}
			clear, any = true, true
			if why == "" {
				why = reason
			}
		}
		if any && clear {
			return runner.Clear, why, true
		}
		return 0, "", false
	}
}
