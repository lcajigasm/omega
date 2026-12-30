package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/appupdate"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/hardware"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/llm"
	"github.com/lcajigasm/omega/internal/macrun"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/safety"
	"github.com/lcajigasm/omega/internal/steps"
	"github.com/lcajigasm/omega/internal/ui"
)

// StepRunRecord records the outcome of a single maintenance step.
type StepRunRecord struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Command  string `json:"command"`
	Success  bool   `json:"success"`
	ExitCode int    `json:"exit_code"`
	// Duration is in nanoseconds, as it always was; DurationMS is the same
	// time in milliseconds, for whoever reads the report.
	Duration   time.Duration `json:"duration"`
	DurationMS int64         `json:"duration_ms"`
	Output     string        `json:"output,omitempty"`
	// Status is what became of the step: unchanged, applied,
	// reboot_pending, skipped, partial, failed or unknown. Verified is set
	// when a measurement after the step backs it (the manager's list of
	// outdated packages, free space, the restart flag); StatusReason says
	// what was measured or why it is unknown.
	Status       runner.Status `json:"status"`
	Verified     bool          `json:"verified,omitempty"`
	StatusReason string        `json:"status_reason,omitempty"`
}

// PlannedStep is a step a run did not carry out: one --dry-run would have
// run, or one that was skipped and why.
type PlannedStep struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Command  string `json:"command"`
	Reason   string `json:"reason,omitempty"`
	// Status is skipped for a step that was not run, unknown for one an
	// interrupted earlier run left unverified, and unchanged or
	// reboot_pending for one an earlier verified result still covers.
	Status runner.Status `json:"status,omitempty"`
}

// DeterministicReport contains the full results of an offline or deterministic run.
type DeterministicReport struct {
	Review    *ReviewResult `json:"review,omitempty"`
	Task      string        `json:"task"`
	Timestamp time.Time     `json:"timestamp"`
	// TotalDuration is in nanoseconds; TotalDurationMS in milliseconds.
	TotalDuration   time.Duration   `json:"total_duration"`
	TotalDurationMS int64           `json:"total_duration_ms"`
	DryRun          bool            `json:"dry_run"`
	StepsRun        []StepRunRecord `json:"steps_run"`
	WouldRun        []PlannedStep   `json:"would_run,omitempty"` // under --dry-run
	Skipped         []PlannedStep   `json:"skipped,omitempty"`   // nobody was there to confirm them
	FreedMB         int64           `json:"freed_mb,omitempty"`
	OutdatedCount   int             `json:"outdated_count,omitempty"`
	// OutdatedUnknown are the outdated checks whose list could not be read:
	// OutdatedCount leaves them out and is a lower bound when this is set.
	OutdatedUnknown []string          `json:"outdated_unknown,omitempty"`
	AppUpdates      []appupdate.Entry `json:"app_updates,omitempty"`
	WarningCount    int               `json:"warning_count,omitempty"`
	// Settled are the steps not run because an earlier run's verified
	// result still holds (nothing left to update; a restart pending).
	Settled []PlannedStep `json:"settled,omitempty"`
	// Outcomes counts the steps by status; Interrupted is set when the
	// run was cancelled or a step timed out, and no new step started.
	Outcomes    map[runner.Status]int `json:"outcomes,omitempty"`
	Interrupted bool                  `json:"interrupted,omitempty"`
	Summary     string                `json:"summary"`
	// Energy fields are set only when the provider is local or a caller
	// marks the token cost as known. They stay nil otherwise so existing
	// JSON documents do not grow a new key. See agent.EstimateEnergy.
	EnergyWhEstimate       *float64 `json:"energy_wh_estimate,omitempty"`
	EnergyNote             string   `json:"energy_note,omitempty"`
	GridKgPerKWhAssumption *float64 `json:"grid_kg_per_kwh_assumption,omitempty"`
}

// fillReportEnergy sets the energy fields when costKnown is set or cfg's
// provider runs locally. A cloud run with an unknown price leaves them nil.
func fillReportEnergy(rep *DeterministicReport, cfg *config.Config, outputTokens int64, costKnown bool) {
	if rep == nil {
		return
	}
	local := false
	if cfg != nil {
		if info, ok := llm.Lookup(cfg.Provider); ok {
			local = info.Local
		}
	}
	est, show := agent.EnergyFor(outputTokens, costKnown, local)
	if !show {
		rep.EnergyWhEstimate = nil
		rep.EnergyNote = ""
		rep.GridKgPerKWhAssumption = nil
		return
	}
	wh := est.WattHours
	g := agent.GridKgPerKWhAssumption
	rep.EnergyWhEstimate = &wh
	rep.EnergyNote = est.Note
	rep.GridKgPerKWhAssumption = &g
}

// batteryInfo is a seam the tests replace.
var batteryInfo = hardware.GetBatteryInfo

// detRun is one run without the model: where the readable text goes, how a
// step is confirmed, and what failed.
type detRun struct {
	f       runFlags
	cfg     *config.Config
	report  *DeterministicReport
	su      *sudoSession
	sudo    func(command string) error // prepares sudo for a command that uses it
	out     io.Writer                  // readable progress: nowhere when the answer is JSON
	tty     bool
	confirm func(question string) bool
	exec    func(ctx context.Context, command string, timeout time.Duration, onLine func(string)) runner.Result
	failed  int // steps that change something and did not work
	// acts is the action journal and what results are verified with; nil
	// runs every step unrecorded. halted is set once the run was
	// interrupted: no step that changes something starts after it.
	acts   *actions
	halted bool
}

// wantsJSON reports whether stdout has to hold one JSON document only.
func (f runFlags) wantsJSON() bool { return f.json || strings.EqualFold(f.format, "json") }

// deterministic reports whether the run does without the model: when it was
// asked to, and always in the job `omega schedule install` creates. That job
// runs with --yes and nobody watching; with a model it would be an agent
// that approves its own commands every week, on whatever a page or a file
// told it. A scheduled run is the built-in steps and nothing else.
func (f runFlags) deterministic() bool {
	return f.noAI || f.wantsJSON() || config.Scheduled()
}

// validate refuses a flag value omega would otherwise ignore or misread.
func (f runFlags) validate() error {
	switch strings.ToLower(f.format) {
	case "", "json", "text":
	default:
		return fmt.Errorf("%s", i18n.T("err.bad_format", f.format))
	}
	switch strings.ToLower(f.effort) {
	case "", "low", "medium", "high", "xhigh", "max":
	default:
		return fmt.Errorf("--effort %s: %s", f.effort, i18n.T("config.bad_effort"))
	}
	if f.maxTurns < 0 {
		return fmt.Errorf("%s", i18n.T("err.negative", "--max-turns"))
	}
	if math.IsNaN(f.maxCost) || math.IsInf(f.maxCost, 0) {
		return errors.New(i18n.T("err.cost_finite"))
	}
	if f.maxCost < 0 {
		return fmt.Errorf("%s", i18n.T("err.negative", "--max-cost"))
	}
	return nil
}

func (f runFlags) validateMode() error {
	if err := f.validate(); err != nil {
		return err
	}
	if f.json && strings.EqualFold(f.format, "text") {
		return errors.New(i18n.T("err.sources", "--json, --format text"))
	}
	if !f.deterministic() {
		if flags := f.noAIOnly(); len(flags) > 0 {
			return errors.New(i18n.T("err.needs_noai", strings.Join(flags, ", ")))
		}
	}
	return nil
}

// hasDeterministic reports whether a task can be done without the model.
func hasDeterministic(task string) bool {
	switch task {
	case agent.TaskFull, agent.TaskQuick, agent.TaskUpdate, agent.TaskClean, agent.TaskAnalyze, agent.TaskHealth, taskCustom:
		return true
	}
	return false
}

// taskCustom is the user's default routine as a task, for the job `omega
// schedule install --task custom` creates: it runs `omega custom`, and a
// run without the AI may be asked for it by name too.
const taskCustom = "custom"

// runDeterministic runs a task without the model, between its hooks. A
// request in the user's own words and a task only the model can do are
// refused before anything is printed or run: answering them with the full
// maintenance would do what nobody asked for.
func runDeterministic(task string, f runFlags) error {
	if f.prompt != "" {
		return usageErr(nil, i18n.T("err.prompt_needs_ai"))
	}
	if !hasDeterministic(task) {
		return usageErr(nil, i18n.T("err.task_needs_ai", task))
	}
	return withHooks(task, f, func() error { return detTask(task, f) })
}

// detTask is the run itself, without the hooks.
func detTask(task string, f runFlags) error {
	if err := preflightWindowsAdmin(f.sudo); err != nil {
		return err
	}
	// A configuration that cannot be read is not replaced by the defaults:
	// they would run the steps skip_steps turned off.
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	panel, err := newPanel(cfg, f.reviewers)
	if err != nil {
		return err
	}
	d := &detRun{
		f:       f,
		cfg:     cfg,
		report:  &DeterministicReport{Task: task, Timestamp: time.Now(), DryRun: f.dryRun, StepsRun: []StepRunRecord{}},
		su:      &sudoSession{},
		out:     os.Stdout,
		tty:     term.IsTerminal(int(os.Stdin.Fd())),
		confirm: askYesNo,
		exec:    macrun.New(),
	}
	if !f.dryRun {
		d.acts = openActions()
	}
	d.sudo = d.su.need
	defer d.su.close()
	if f.quiet || f.wantsJSON() {
		d.out = io.Discard
	}
	if f.wantsJSON() {
		// A question would be printed in the middle of the document.
		d.tty = false
	}
	err = d.run(f.context(), task)
	f.observations.capture(d.report)
	if err == nil && len(panel) > 0 {
		d.report.Review, err = reviewFindings(f.context(), panel, findings(d.report), recentEvidence(cfg.Profile))
		d.report.Review.print(d.out)
		d.report.TotalDuration = time.Since(d.report.Timestamp)
		d.report.TotalDurationMS = d.report.TotalDuration.Milliseconds()
	}
	if f.wantsJSON() {
		if encErr := writeVersionedJSON(os.Stdout, schemaReport, d.report); encErr != nil {
			return encErr
		}
	}
	if err != nil {
		return err
	}
	return d.exit()
}

// run does the task and fills the report.
func (d *detRun) run(ctx context.Context, task string) error {
	start := time.Now()
	defer func() {
		d.report.TotalDuration = time.Since(start)
		d.report.TotalDurationMS = d.report.TotalDuration.Milliseconds()
		// A deterministic run has no token bill. A local provider still
		// gets the labeled estimate (zero tokens until a cost is known).
		if len(d.f.reviewers) == 0 {
			fillReportEnergy(d.report, d.cfg, 0, false)
		}
		d.tally()
	}()
	if task != taskCustom {
		// The routine opens with its own title.
		label := i18n.T("det.no_ai")
		if len(d.f.reviewers) > 0 {
			label = "local checks + model review"
		}
		d.rep().Title("omega "+task, label)
	}
	switch task {
	case agent.TaskUpdate:
		d.update(ctx)
	case agent.TaskClean:
		d.clean(ctx)
	case agent.TaskAnalyze:
		d.analyze(ctx)
	case agent.TaskHealth:
		d.health(ctx)
	case agent.TaskQuick:
		d.quick(ctx)
	case agent.TaskFull:
		// Everything, in the order the model would do it.
		d.update(ctx)
		d.clean(ctx)
		d.analyze(ctx)
		d.report.Summary = i18n.T("det.sum_full", len(d.report.StepsRun), d.failed, d.report.OutdatedCount)
	case taskCustom:
		return d.custom(ctx)
	default:
		return fmt.Errorf("%s", i18n.T("err.task_needs_ai", task))
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if task != agent.TaskQuick {
		d.closing()
	}
	return nil
}

// rep is the report the run writes its progress with.
func (d *detRun) rep() *ui.Report { return ui.NewReport(d.out) }

// closing ends the run with its summary, marked by how it went.
func (d *detRun) closing() {
	r := d.rep()
	mark := ui.MarkOK
	switch {
	case d.failed > 0:
		mark = ui.MarkErr
	case d.report.WarningCount > 0 || len(d.report.Skipped) > 0:
		mark = ui.MarkWarn
	}
	r.Blank()
	fmt.Fprintln(d.out, r.Glyph(mark)+" "+d.report.Summary)
}

// exit is the status of the run: a step that failed is an error, and the
// --fail-on flags ask for more.
func (d *detRun) exit() error {
	if d.failed > 0 {
		return exitCode(1)
	}
	if d.f.failOnCritical {
		for _, s := range d.report.StepsRun {
			if !s.Success {
				return exitCode(1)
			}
		}
	}
	if d.f.failOnOutdated && (d.report.OutdatedCount > 0 || len(d.report.OutdatedUnknown) > 0) {
		return exitCode(2)
	}
	if d.f.failOnWarning && d.report.WarningCount > 0 {
		return exitCode(2)
	}
	return nil
}

// needsAnswer reports whether a person has to say yes before a step runs,
// by the rule the agent follows.
//
// A step marked AlwaysConfirm (the Docker cleanups, which delete volumes
// and images), or whose command always asks by the safety policy (mo purge
// --yes deletes node_modules, .venv and target; a script run from $HOME),
// needs a person at a terminal, every time: --yes does not answer for it.
// That holds for omega's own steps as for the user's.
//
// One exception, for omega's own steps only: a command that always asks for
// no reason but sudo (the macOS update, apt, dnf, pacman, snap, the journal).
// Every run from the command line (steps run, custom, a run without the AI)
// prepares sudo through sudoSession, which asks for the password at the
// terminal, and that question is the person saying yes; with nobody there
// the step fails instead of running. A machine whose user set up sudo
// without a password chose to let such commands run unattended, and the
// scheduled update keeps working there. A step from steps.d gets no such
// trust: its command is judged like anything the model would run.
//
// A read-only step never asks. Any other step asks when it is dangerous,
// or when the configuration says approval = "all", unless --yes was given.
func needsAnswer(cfg *config.Config, s steps.Step, yes bool) bool {
	if s.AlwaysConfirm {
		return true
	}
	if safety.AlwaysConfirm(s.Command) && !(steps.Builtin(s.ID) && onlySudoAsks(s.Command)) {
		return true
	}
	if s.Risk == safety.Safe || yes {
		return false
	}
	return s.Risk >= safety.Dangerous || cfg.Approval == config.ApproveAll
}

// sudoWord is sudo (or doas) with its options, where a command starts.
var sudoWord = regexp.MustCompile(`(^|[\s;&|(])(sudo|doas)(\s+-[A-Za-z]+)*\s+`)

// onlySudoAsks reports a command that always asks only because it runs as
// root: without sudo, the same command would not.
func onlySudoAsks(command string) bool {
	without := sudoWord.ReplaceAllString(command, "$1")
	return without != command && !safety.AlwaysConfirm(without)
}

// planned is a step as the report lists the ones that did not run.
func planned(s steps.Step, reason string) PlannedStep {
	p := PlannedStep{ID: s.ID, Name: s.Name, Category: s.Category, Command: s.Command, Reason: reason}
	if reason != "" {
		p.Status = runner.StatusSkipped
	}
	return p
}

// stepName is a step's name in the user's language.
func stepName(s steps.Step) string { return i18n.TOr("step."+s.ID, s.Name) }

// allowed decides whether a step that changes something runs: at once when
// nobody has to answer for it, after a yes at the terminal otherwise, and
// not at all when there is no terminal, which is said and reported.
func (d *detRun) allowed(s steps.Step) bool {
	if !needsAnswer(d.cfg, s, d.f.yes) {
		return true
	}
	if !d.tty {
		r := d.rep()
		fmt.Fprintln(d.out, "  "+r.Glyph(ui.MarkSkip)+" "+r.Muted(i18n.T("det.skipped", s.ID)))
		d.report.Skipped = append(d.report.Skipped, planned(s, i18n.T("det.reason_tty")))
		return false
	}
	// The question is asked on the terminal even when stdout is JSON.
	if !d.confirm(i18n.T("steps.confirm", stepName(s), steps.Brief(s.Command))) {
		d.report.Skipped = append(d.report.Skipped, planned(s, i18n.T("det.reason_declined")))
		return false
	}
	return true
}

// record adds a step that ran to the report.
func (d *detRun) record(s steps.Step, res runner.Result, dur time.Duration, output string) {
	d.report.StepsRun = append(d.report.StepsRun, StepRunRecord{
		ID: s.ID, Name: s.Name, Category: s.Category, Command: s.Command,
		Success: res.ExitCode == 0 && !res.TimedOut, ExitCode: res.ExitCode, Duration: dur, DurationMS: dur.Milliseconds(), Output: output,
		Status: defaultStatus(s, res),
	})
}

// change runs a step that changes something, after the dry-run and the
// confirmation rules.
func (d *detRun) change(ctx context.Context, s steps.Step, timeout time.Duration) {
	if d.cfg.CommandDenied(s.Command) {
		d.failed++
		d.record(s, runner.Result{ExitCode: 1}, 0, i18n.T("policy.blocked"))
		r := d.rep()
		fmt.Fprintln(d.out, "  "+r.Glyph(ui.MarkErr)+" "+r.Err(i18n.T("policy.blocked_step", s.ID)))
		return
	}
	if d.f.dryRun {
		// The command of some steps is a whole script: one line of it is
		// enough to know what would run.
		r := d.rep()
		fmt.Fprintln(d.out, "  "+r.Glyph(ui.MarkInfo)+" "+r.Clip(i18n.T("det.would_run", s.ID, steps.Brief(s.Command)), 4))
		d.report.WouldRun = append(d.report.WouldRun, planned(s, ""))
		return
	}
	// After a cancel or a timeout nothing new starts.
	if d.halted || ctx.Err() != nil {
		d.halted = true
		d.halt(s)
		return
	}
	// A step an earlier run left unfinished is reconciled first; one an
	// earlier verified result still covers is not repeated.
	g := d.gate(ctx, s)
	if !g.run {
		d.refuse(s, g)
		return
	}
	if !d.allowed(s) {
		return
	}
	// The step's name goes out first and its result after it on the same
	// line, so a long update shows what it is busy with.
	r := d.rep()
	fmt.Fprint(d.out, "  "+r.Faint("●")+" "+stepName(s)+r.Faint(" … "))
	// Without the password the command would stop at sudo's own prompt,
	// which nobody can answer: the step fails here instead.
	if config.Scheduled() && sudoWord.MatchString(s.Command) {
		deferElevation()
		d.report.Skipped = append(d.report.Skipped, planned(s, "elevation_required"))
		fmt.Fprintln(d.out, r.Glyph(ui.MarkSkip)+" elevation_required")
		return
	}
	if err := d.sudo(s.Command); err != nil {
		d.failed++
		d.record(s, runner.Result{ExitCode: 1}, 0, "sudo: "+err.Error())
		fmt.Fprintln(d.out, r.Glyph(ui.MarkErr)+" "+r.Err("sudo: "+err.Error()))
		return
	}

	var logFn func(string)
	if d.f.verbose {
		fmt.Fprintln(d.out)
		logFn = func(l string) { fmt.Fprintln(d.out, "    "+r.Faint("│")+" "+l) }
	}
	b := d.measure(s)
	act, runCtx := d.begin(ctx, s)
	stepStart := time.Now()
	res := d.exec(runCtx, s.Command, timeout, logFn)
	dur := time.Since(stepStart)
	// A command that ended by itself with 0 is not interrupted, even if
	// the cancel came just after.
	interrupted := res.TimedOut || (ctx.Err() != nil && res.ExitCode != 0)
	d.record(s, res, dur, res.Output)
	o := d.verify(ctx, s, res, interrupted, b)
	d.finish(act, interrupted, res, o, g.note)
	if interrupted {
		d.halted = true
	}
	if d.f.verbose {
		fmt.Fprint(d.out, "    ")
	}
	if res.ExitCode == 0 && !interrupted {
		mark := ui.MarkOK
		if o.status == runner.StatusPartial || o.status == runner.StatusRebootPending {
			mark = ui.MarkWarn
		}
		fmt.Fprintln(d.out, r.Glyph(mark)+r.Faint(" "+ui.Duration(dur)))
		return
	}
	d.failed++
	fmt.Fprintln(d.out, r.Glyph(ui.MarkErr)+" "+r.Err(fmt.Sprintf("exit %d", res.ExitCode))+r.Faint(" · "+ui.Duration(dur)))
}

// check runs a read-only step. Anything else is not a check, whatever its
// category says: "docker-start" is listed with the checks and starts Docker.
func (d *detRun) check(ctx context.Context, s steps.Step, timeout time.Duration) (runner.Result, bool) {
	if d.cfg.CommandDenied(s.Command) {
		d.report.WarningCount++
		return runner.Result{ExitCode: 1, Output: i18n.T("policy.blocked")}, false
	}
	if s.Risk != safety.Safe || !s.Available() || d.cfg.Skipped(s.ID) {
		return runner.Result{}, false
	}
	began := time.Now()
	res := d.exec(ctx, s.Command, timeout, nil)
	d.record(s, res, time.Since(began), strings.TrimSpace(res.Output))
	if res.ExitCode != 0 {
		d.report.WarningCount++
	}
	return res, true
}

func (d *detRun) timeout(def time.Duration) time.Duration {
	if t, _ := time.ParseDuration(d.cfg.Timeout); t > 0 {
		return t
	}
	return def
}

// heading starts the part of a run: "UPDATE", under the run's title.
func (d *detRun) heading(key string) {
	d.rep().Section(i18n.T(key), -1)
}

// checkOutput shows what a read-only step printed: its name marked by how
// it went, then its lines indented under it as the command wrote them.
func (d *detRun) checkOutput(s steps.Step, res runner.Result) {
	r := d.rep()
	mark := ui.MarkOK
	if res.ExitCode != 0 {
		mark = ui.MarkWarn
	}
	r.Check(mark, stepName(s), 0, "")
	for _, l := range strings.Split(strings.TrimRight(res.Output, "\n"), "\n") {
		if strings.TrimSpace(l) != "" {
			fmt.Fprintln(d.out, "    "+strings.TrimRight(l, " "))
		}
	}
}

func (d *detRun) update(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	d.heading("det.h_update")
	before := len(d.report.StepsRun)
	for _, s := range steps.For(goos) {
		if ctx.Err() != nil {
			return
		}
		if s.Category != steps.Update || !s.Available() || d.cfg.Skipped(s.ID) {
			continue
		}
		d.change(ctx, s, d.timeout(30*time.Minute))
	}
	d.report.Summary = i18n.N("det.sum_update", len(d.report.StepsRun)-before)
}

func (d *detRun) clean(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	d.heading("det.h_clean")
	before := len(d.report.StepsRun)
	for _, s := range steps.For(goos) {
		if ctx.Err() != nil {
			return
		}
		if s.Category != steps.Clean || !s.Available() || d.cfg.Skipped(s.ID) {
			continue
		}
		d.change(ctx, s, d.timeout(15*time.Minute))
	}
	d.report.Summary = i18n.N("det.sum_clean", len(d.report.StepsRun)-before)
}

// custom runs the user's default routine, by the rules of `omega custom`,
// with this run's flags and seams. Its output is the routine's own report.
func (d *detRun) custom(ctx context.Context) error {
	rs, _, err := config.LoadRoutines()
	if err != nil {
		return err
	}
	name := rs.DefaultName()
	rt, ok := rs.Get(name)
	if !ok || len(rt.Steps) == 0 {
		writeEmpty(d.out, "omega custom", routineTitle(name), i18n.T("custom.empty"), i18n.T("custom.empty_hint"))
		d.report.Summary = i18n.T("custom.none")
		return nil
	}
	cr := customRun{cfg: d.cfg, out: d.out, yes: d.f.yes, dryRun: d.f.dryRun, name: name, routine: rt,
		find: steps.Find, tty: d.tty, confirm: d.confirm, sudo: d.sudo, free: systemFree, history: loadCustomHistory(),
		now: time.Now, scheduled: config.Scheduled(),
		exec: func(ctx context.Context, command string, timeout time.Duration, onLine func(string)) runner.Result {
			if d.cfg.CommandDenied(command) {
				return runner.Result{ExitCode: 1, Output: i18n.T("policy.blocked")}
			}
			var step steps.Step
			found := false
			for _, id := range rt.Steps {
				if s, ok := steps.Find(id); ok && s.Command == command {
					step, found = s, true
					break
				}
			}
			// The routine's steps go through the journal as well: one an
			// interrupted run left unverified is not run again on faith.
			if found && step.Risk != safety.Safe {
				if g := d.gate(ctx, step); !g.run {
					p := planned(step, g.reason)
					p.Status = g.status
					if g.settled {
						d.report.Settled = append(d.report.Settled, p)
						return runner.Result{Output: g.reason}
					}
					d.report.Skipped = append(d.report.Skipped, p)
					return runner.Result{ExitCode: 75, Output: g.reason}
				}
			}
			start := time.Now()
			var act *runner.Action
			runCtx := ctx
			if found {
				act, runCtx = d.begin(ctx, step)
			}
			res := d.exec(runCtx, command, timeout, onLine)
			if found {
				interrupted := res.TimedOut || (ctx.Err() != nil && res.ExitCode != 0)
				d.record(step, res, time.Since(start), res.Output)
				d.finish(act, interrupted, res, d.verify(ctx, step, res, interrupted, before{}), "")
			}
			return res
		},
	}
	err = cr.run(ctx, rt.Steps)
	d.report.Summary = i18n.T("det.sum_custom", name, len(d.report.StepsRun))
	if err != nil && ctx.Err() == nil {
		// Said in the routine's own table; the run fails with 1.
		fmt.Fprintln(d.out, err)
		d.failed++
		return nil
	}
	return err
}

// outdatedNoise starts the lines a package manager prints around its list:
// warnings, headers, progress and the closing sentence.
var outdatedNoise = []string{"warning", "error", "==>", "note:", "npm warn", "listing...", "loading ", "reading ",
	"last metadata", "no updates", "no installed package", "all snaps", "everything is ok", "scoop is up to date",
	"chocolatey ", "outdated packages", "output is package", "name ", "obsoleting", "wsl:"}

// outdatedCount is parseOutdated for callers that only want a number. An
// output it cannot read gives 0 here, so such a caller must tell that zero
// apart (nothingListed); the runs below use countOutdated instead.
func outdatedCount(id, output string) int {
	n, _ := parseOutdated(id, output)
	return n
}

// countOutdated adds what an outdated check lists to the report. A check
// that failed or printed a format no parser knows is not a zero: it is named
// in OutdatedUnknown and said in the output.
func (d *detRun) countOutdated(s steps.Step, res runner.Result) bool {
	n, ok := parseOutdated(s.ID, res.Output)
	if res.ExitCode != 0 || res.TimedOut {
		ok = false
	}
	if !ok {
		d.report.OutdatedUnknown = append(d.report.OutdatedUnknown, s.ID)
		d.rep().Check(ui.MarkWarn, i18n.T("det.outdated_unknown", stepName(s)), 0, "")
		return false
	}
	d.report.OutdatedCount += n
	return true
}

type checkResult struct {
	step     steps.Step
	result   runner.Result
	ran      bool
	warnings int
	record   StepRunRecord
}

// Keep each manager's checks serial and merge reports in catalogue order.
func (d *detRun) parallelChecks(ctx context.Context, catalogue []steps.Step) []checkResult {
	var results []checkResult
	var lanes [4][]int
	var custom []int
	managers := map[string]int{}
	for _, s := range catalogue {
		if s.Category != steps.Check || s.Risk != safety.Safe {
			continue
		}
		idx := len(results)
		results = append(results, checkResult{step: s})
		if !steps.Builtin(s.ID) {
			custom = append(custom, idx)
			continue
		}
		manager, _, _ := strings.Cut(s.ID, "-")
		if s.Requires != "" {
			manager = s.Requires
		}
		lane, ok := managers[manager]
		if !ok {
			lane = len(managers) % len(lanes)
			managers[manager] = lane
		}
		lanes[lane] = append(lanes[lane], idx)
	}
	runLane := func(lane []int) {
		for _, i := range lane {
			if ctx.Err() != nil {
				return
			}
			c := &results[i]
			worker := detRun{cfg: d.cfg, exec: d.exec, report: &DeterministicReport{}}
			c.result, c.ran = worker.check(ctx, c.step, 30*time.Second)
			c.warnings = worker.report.WarningCount
			if c.ran {
				c.record = worker.report.StepsRun[0]
			}
		}
	}
	var wg sync.WaitGroup
	for _, lane := range lanes {
		wg.Go(func() { runLane(lane) })
	}
	wg.Wait()
	runLane(custom)
	return results
}

func (d *detRun) analyze(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	d.heading("det.h_analyze")
	checks := 0
	for _, c := range d.parallelChecks(ctx, steps.For(goos)) {
		d.report.WarningCount += c.warnings
		if !c.ran {
			continue
		}
		s, res := c.step, c.result
		d.report.StepsRun = append(d.report.StepsRun, c.record)
		checks++
		if strings.Contains(s.ID, "outdated") {
			d.countOutdated(s, res)
		}
		d.checkOutput(s, res)
	}
	d.scanAppUpdates(ctx)
	d.report.Summary = i18n.T("det.sum_analyze", checks, d.report.OutdatedCount)
}

var scanInstalledApps = appupdate.Scan

func (d *detRun) scanAppUpdates(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	rep := scanInstalledApps(ctx, appupdate.Options{DryRun: true, MaxChecks: 12})
	if rep.Limitation != "" {
		return
	}
	d.report.AppUpdates = append(d.report.AppUpdates, rep.Outdated...)
	d.report.OutdatedCount += len(rep.Outdated)
	if len(rep.Outdated) == 0 {
		return
	}
	d.rep().Blank()
	d.rep().Line(i18n.T("appupdate.outdated"))
	for _, e := range rep.Outdated {
		detail := fmt.Sprintf("%s → %s · %s", e.Installed, e.Latest, e.Handoff)
		d.rep().Check(ui.MarkWarn, e.Name, 0, detail)
	}
	d.rep().Hint(i18n.T("appupdate.hint"))
}

func (d *detRun) health(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	d.heading("det.h_health")
	if bat, _ := batteryInfo(ctx); bat != nil && bat.Supported {
		d.rep().Check(ui.MarkOK, i18n.T("det.battery"), 0, bat.Text())
	}
	for _, s := range steps.For(goos) {
		if ctx.Err() != nil {
			return
		}
		if s.ID != "health" && s.ID != "security" && s.ID != "disk" {
			continue
		}
		if res, ran := d.check(ctx, s, 20*time.Second); ran {
			d.checkOutput(s, res)
		}
	}
	d.report.Summary = i18n.T("det.sum_health", len(d.report.StepsRun), d.report.WarningCount)
}

// quick is the short safe round: three cleanups, then a look at the battery,
// the disk and what is outdated. Its last line says what was looked at and
// what went wrong, and nothing more: it does not call a machine healthy.
func (d *detRun) quick(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	r := d.rep()
	r.Line(r.Muted(i18n.T("det.quick_intro")))
	r.Blank()
	// The battery and the disk line up with each other.
	lw := max(lipgloss.Width(i18n.T("det.battery_health")), lipgloss.Width(i18n.T("det.disk")))

	// Recovery items are never disposable caches, even with --yes.
	for _, id := range []string{"thumbnail-cache", "temp-files"} {
		if ctx.Err() != nil {
			return
		}
		if s, ok := steps.Find(id); ok && s.Available() && !d.cfg.Skipped(s.ID) {
			d.change(ctx, s, 30*time.Second)
		}
	}
	if ctx.Err() != nil {
		return
	}
	cleaned := len(d.report.StepsRun)

	// 2. Battery
	var looked []string
	if bat, _ := batteryInfo(ctx); bat != nil && bat.Supported {
		r.Check(ui.MarkOK, i18n.T("det.battery_health"), lw, bat.HealthText())
		looked = append(looked, i18n.T("det.w_battery"))
	}

	// 3. Disk space and outdated software: read-only checks, which leave
	// out what skip_steps turned off like any other run.
	diskSeen, outdatedChecks, checksFailed := false, 0, 0
	for _, s := range steps.For(goos) {
		if ctx.Err() != nil {
			return
		}
		outdated := strings.HasSuffix(s.ID, "-outdated")
		if s.ID != "disk" && !outdated {
			continue
		}
		res, ran := d.check(ctx, s, 15*time.Second)
		if !ran {
			continue
		}
		out := strings.TrimSpace(res.Output)
		switch {
		case res.ExitCode != 0:
			checksFailed++
			r.Check(ui.MarkWarn, i18n.T("det.check_failed", stepName(s), res.ExitCode), 0, "")
		case outdated:
			outdatedChecks++
			if !d.countOutdated(s, res) {
				checksFailed++
			}
		case d.f.verbose:
			diskSeen = true
			d.checkOutput(s, res)
		default:
			diskSeen = true
			// df prints its header first; the line after it is the disk.
			if rows := strings.Split(out, "\n"); len(rows) > 1 && goos != "windows" {
				r.Check(ui.MarkOK, i18n.T("det.disk"), lw, strings.Join(strings.Fields(rows[1]), " "))
			}
		}
	}
	if diskSeen {
		looked = append(looked, i18n.T("det.w_disk"))
	}
	if outdatedChecks > 0 {
		looked = append(looked, i18n.T("det.w_updates"))
	}

	var wrong []string
	if d.failed > 0 {
		wrong = append(wrong, i18n.N("det.cleanups_failed", d.failed))
	}
	if checksFailed > 0 {
		wrong = append(wrong, i18n.N("det.checks_failed", checksFailed))
	}
	state := i18n.T("det.no_problems")
	if len(wrong) > 0 {
		state = strings.Join(wrong, ", ") + "."
	}
	checked := i18n.T("det.w_nothing")
	if len(looked) > 0 {
		checked = strings.Join(looked, ", ")
	}
	d.report.Summary = state + " " + i18n.T("det.sum_quick", cleaned, checked, d.report.OutdatedCount)
	d.closing()
	if skipped := len(d.report.Skipped); skipped > 0 {
		r.Line(r.Muted(i18n.N("det.quick_skipped", skipped)))
	}
	if d.report.OutdatedCount > 0 {
		r.Hint(i18n.T("det.hint_update"))
	}
}

func (obs *observations) capture(report *DeterministicReport) {
	if obs != nil {
		for _, step := range report.StepsRun {
			outcome := stepOutcome{ID: step.ID, Failed: !step.Success, Status: step.Status, Verified: step.Verified}
			if n, ok := parseOutdated(step.ID, step.Output); step.Success && ok {
				outcome.Outdated = &n
			}
			obs.record(outcome)
		}
	}
}
