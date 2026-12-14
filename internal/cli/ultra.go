package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/demo"
	"github.com/lcajigasm/omega/internal/feedback"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/llm"
	"github.com/lcajigasm/omega/internal/steps"
	"github.com/lcajigasm/omega/internal/ui"
)

// omega ultra is the whole of omega in two stages. The audit runs every
// stage of omega full, plus a deep clean of what the cleaning steps never
// reach and a pass through every review omega has (AI agents, configuration
// assistants, security, privacy, network, skills), on stronger models, with
// more effort and more turns, changing nothing and needing nobody: each
// change it recommends goes into a plan with its evidence and its exact
// steps. Then the person reviews the plan once, ticks what they want, and
// omega carries out exactly that.

// ultraTurns is the default turn budget for an ultra stage. Deep clean can
// still go this high; ordinary stages get ultraTurnsLite once a machine
// snapshot is available (see stageUltraTurns).
const ultraTurns = 120

// ultraTurnsLite is enough for stages that mostly confirm the snapshot and
// plan a few actions (update/clean/fix/tune/history).
const ultraTurnsLite = 40

// ultraTurnsDeep is the budget for deep/care, where evidence gathering is harder.
const ultraTurnsDeep = 120

// stageUltraTurns picks a turn budget for one ultra audit stage.
func stageUltraTurns(task string) int {
	switch task {
	case agent.TaskUltraDeep, agent.TaskUltraCare:
		return ultraTurnsDeep
	default:
		return ultraTurnsLite
	}
}

func init() { agent.OmegaRun = runOmega }

// ultraStages are omega full's stages with the two only ultra has: the
// deep clean after Docker, the reviews after tune.
func ultraStages() []fullStage {
	deep := fullStage{id: "deep", command: "omega ultra --only deep", task: agent.TaskUltraDeep, risk: "dangerous"}
	care := fullStage{id: "care", command: "omega ultra --only care", task: agent.TaskUltraCare, risk: "normal"}
	var out []fullStage
	for _, s := range fullStages {
		out = append(out, s)
		switch s.id {
		case "docker":
			out = append(out, deep)
		case "tune":
			out = append(out, care)
		}
	}
	return out
}

// ultraTier is the provider's most capable model: the user's ultra_model,
// else the provider's, else the smart one.
func ultraTier(cfg *config.Config, info llm.Info) string {
	_, smart := tiers(cfg, info)
	if m := cfg.Providers[info.Name].UltraModel; m != "" {
		return m
	}
	if info.UltraModel != "" {
		return info.UltraModel
	}
	return smart
}

// ultraPlan decides the models of an ultra stage. A model given with
// --model is used as it is. Otherwise the stages start on the smart tier,
// never the fast one, and move to the ultra tier when a step fails; the
// deep clean, where the analysis is hardest and a mistake costs most,
// starts on the ultra tier.
func ultraPlan(cfg *config.Config, info llm.Info, flagModel, task string) modelPlan {
	fast, smart := tiers(cfg, info)
	top := ultraTier(cfg, info)
	var plan modelPlan
	switch {
	case flagModel != "":
		plan = modelPlan{Model: flagModel}
	case task == agent.TaskUltraDeep:
		plan = modelPlan{Model: top}
	case smart != top:
		plan = modelPlan{Model: smart, Escalate: top}
	default:
		plan = modelPlan{Model: smart}
	}
	plan.Choices = uniqueModels(plan.Model, plan.Escalate, top, smart, fast)
	return plan
}

// efforts in order: ultra never lowers what the user configured.
var efforts = []string{"low", "medium", "high", "xhigh", "max"}

// ultraEffort is the effort of an ultra stage: high, or the configured one
// when it is higher.
func ultraEffort(configured string) string {
	rank := func(e string) int {
		for i, v := range efforts {
			if v == e {
				return i
			}
		}
		return -1
	}
	if rank(configured) > rank("high") {
		return configured
	}
	return "high"
}

// suiteConfig customizes the two-stage suite titles and branding between
// omega ultra and omega magic, which share the exact same audit/review/run engine.
type suiteConfig struct {
	magic      bool
	introKey   string
	auditTitle string
	auditNote  string
	runTitle   string
	runNote    string
	needTTYKey string
}

func ultraSuiteConfig() suiteConfig {
	return suiteConfig{
		magic:      false,
		introKey:   "ultra.intro",
		auditTitle: "ultra.audit_title",
		auditNote:  "ultra.audit_note",
		runTitle:   "ultra.run_title",
		runNote:    "ultra.run_note",
		needTTYKey: "ultra.need_tty",
	}
}

func validateSuiteFlags(cmd *cobra.Command, f runFlags, review bool, only, skip []string) error {
	if err := f.validate(); err != nil {
		return err
	}
	// Ultra/magic are the runs where a person chooses every change: the
	// flags that answer for them or override stage prompts have no place.
	for _, fl := range []struct {
		on   bool
		name string
	}{
		{f.yes, "--yes"},
		{f.auto, "--auto"},
		{f.noAI, "--no-ai"},
		{f.wantsJSON(), "--json"},
		{f.prompt != "", "--prompt"},
	} {
		if fl.on {
			return usageErr(cmd, i18n.T("ultra.flag_refused", fl.name))
		}
	}
	if review && (len(only) > 0 || len(skip) > 0) {
		return usageErr(cmd, i18n.T("err.flags_together", "--review, --only, --skip"))
	}
	return nil
}

func bindSuiteFlags(c *cobra.Command, f *runFlags, skip, only *[]string, review *bool) {
	bindRunFlags(c.Flags(), f)
	// What ultra/magic refuses or has no use for is not offered in its help.
	for _, name := range []string{"prompt", "once", "yes", "auto", "no-ai", "json", "format", "quiet", "verbose",
		"fail-on-warning", "fail-on-outdated", "fail-on-critical", "debug"} {
		c.Flags().MarkHidden(name)
	}
	c.Flags().StringSliceVar(skip, "skip", nil, i18n.T("flag.full_skip", ultraStageIDList()))
	c.Flags().StringSliceVar(only, "only", nil, i18n.T("flag.full_only"))
	c.Flags().BoolVar(review, "review", false, i18n.T("flag.ultra_review"))
}

func ultraCmd() *cobra.Command {
	var f runFlags
	var skip, only []string
	var review bool
	c := &cobra.Command{
		Use:     "ultra",
		Aliases: []string{"deep"},
		Short:   i18n.T("cmd.ultra"),
		Long:    i18n.T("cmd.ultra_long"),
		Example: "  omega ultra\n  omega ultra --review\n  omega ultra --only deep,care\n  omega ultra --skip update,mac\n  omega ultra --dry-run",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateSuiteFlags(cmd, f, review, only, skip); err != nil {
				return err
			}
			if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
				return fmt.Errorf("%s", i18n.T("ultra.need_tty"))
			}
			w := cmd.OutOrStdout()
			if review {
				return reviewSuite(w, f, ultraSuiteConfig())
			}
			if done, err := maybeResumeRecentPlan(w, f, ultraSuiteConfig(), only, skip); done || err != nil {
				return err
			}
			here := ultraStagesHere()
			chosen, err := pickUltraStages(here, only, skip)
			if err != nil {
				return err
			}
			return runSuite(w, here, chosen, f, ultraSuiteConfig(), only)
		},
	}
	bindSuiteFlags(c, &f, &skip, &only, &review)
	return c
}

// Seams the tests replace.
var (
	reviewPlan = ui.RunPlanReview
	freeSpace  = systemFree
	planScreen = func(noTUI bool) bool { return ui.WantTUI(noTUI) }
)

// runUltra keeps the test entry point calling runSuite with ultra branding.
func runUltra(w io.Writer, here []fullStage, chosen map[string]bool, f runFlags) error {
	return runSuite(w, here, chosen, f, ultraSuiteConfig(), nil)
}

// ultraReview keeps the test entry point calling reviewSuite with ultra branding.
func ultraReview(w io.Writer, f runFlags) error {
	return reviewSuite(w, f, ultraSuiteConfig())
}

// runSuite is the shared two-stage engine for omega ultra and omega magic:
// Stage 1 runs every stage read-only on the strongest models and gathers
// planned actions; Stage 2 reviews the plan and executes only what was ticked.
func runSuite(w io.Writer, here []fullStage, chosen map[string]bool, f runFlags, sc suiteConfig, only []string) error {
	// Precompute once for the whole audit: skip the redundant fix stage when
	// topgrade and Mole already dry-run clean (biggest token sink in feedback).
	// Honour an explicit --only fix.
	onlyFix := false
	for _, id := range only {
		if id == "fix" {
			onlyFix = true
			break
		}
	}
	snap := agent.BuildSnapshot(context.Background())
	if snap.TopgradeOK && snap.MoleOK && chosen["fix"] && !onlyFix {
		chosen["fix"] = false
		fmt.Fprintln(w, "omega: skipping fix stage — machine snapshot says topgrade and Mole dry-runs are OK")
	}
	byID := map[string]fullStage{}
	var stages []ui.GuideStage
	for _, s := range here {
		byID[s.id] = s
		stages = append(stages, guideStage(s, chosen[s.id]))
	}
	plan := agent.NewPlan()
	f.stage, f.ultra, f.audit = true, true, plan
	f.share = newStageShare()
	fmt.Fprintln(w, i18n.T(sc.introKey))
	cleanupSudo, err := ultraSudo(w, &f)
	if err != nil {
		return err
	}
	defer cleanupSudo()
	var before uint64
	if free, ok := freeSpace(); ok {
		before = free
	}
	began := time.Now()
	var res []ui.StageResult
	if planScreen(f.noTUI) {
		info := ui.PilotInfo{Version: version, Title: i18n.T(sc.auditTitle), Ultra: !sc.magic, Magic: sc.magic, Found: plan.Count,
			Note: i18n.T(sc.auditNote)}
		if m := ultraModelLabel(f); m != "" {
			info.Flags = append(info.Flags, m)
		}
		info.Flags = append(info.Flags, ultraFlags(f)...)
		var report []string
		res, report, err = runPilot(info, stages, func(id string, out io.Writer) error { return runStage(byID[id], f, out) })
		if err != nil {
			return err
		}
		for _, line := range report {
			fmt.Fprintln(w, line)
		}
	} else {
		stopped := interrupted()
		defer stopped.stop()
		res = runFull(w, stages, func(id string) error { return runStage(byID[id], f, w) }, nil, stopped.check)
	}
	fullSummary(w, stages, res)
	if stoppedRun(res) {
		return nil
	}
	// The terminal's bell: the audit has ended and the plan waits.
	fmt.Fprint(w, "\a")
	if err := plan.Save(); err != nil {
		fmt.Fprintln(w, "omega:", err)
	}
	cost, known := 0.0, true
	for _, r := range res {
		cost += r.Cost
		if r.Cost > 0 && !r.CostKnown {
			known = false
		}
	}
	acts := plan.List()
	fmt.Fprintln(w, i18n.N("ultra.audit_done", len(acts), ui.Duration(time.Since(began)), len(acts)))
	if len(acts) == 0 {
		if fullFailed(res) {
			return exitCode(1)
		}
		fmt.Fprintln(w, i18n.T("ultra.nothing"))
		return nil
	}
	info := ui.PlanReviewInfo{Version: version, Audit: time.Since(began), Cost: cost, CostKnown: known, StageTitle: ultraStageTitle,
		DryRun: f.dryRun, Magic: sc.magic, Flags: ultraFlags(f)}
	return reviewAndRun(w, plan, acts, info, f, sc, before)
}

// reviewSuite reopens the last audit's plan without auditing again.
func reviewSuite(w io.Writer, f runFlags, sc suiteConfig) error {
	plan, err := agent.LoadPlan()
	if errors.Is(err, agent.ErrNoPlan) {
		return fmt.Errorf("%s", i18n.T("ultra.no_plan"))
	}
	if err != nil {
		return err
	}
	acts := plan.Pending()
	if len(acts) == 0 {
		fmt.Fprintln(w, i18n.T("ultra.review_done"))
		return nil
	}
	age := time.Since(plan.Created)
	fmt.Fprintln(w, i18n.T("ultra.review_age", ui.Duration(age.Round(time.Minute)), len(acts)))
	f.ultra = true
	cleanupSudo, err := ultraSudo(w, &f)
	if err != nil {
		return err
	}
	defer cleanupSudo()
	var before uint64
	if free, ok := freeSpace(); ok {
		before = free
	}
	info := ui.PlanReviewInfo{Version: version, StageTitle: ultraStageTitle, DryRun: f.dryRun, Magic: sc.magic, Flags: ultraFlags(f)}
	return reviewAndRun(w, plan, acts, info, f, sc, before)
}

// askResume is the yes/no card for reusing a fresh plan; tests replace it.
var askResume = askYesDefaultYes

// maybeResumeRecentPlan offers to reopen a plan younger than PlanFreshFor
// instead of starting a new audit. Skipped with --only/--skip (those shape a
// new audit) and when the user declines. done is true when the review path
// already ran (or there was nothing left to do after they accepted).
func maybeResumeRecentPlan(w io.Writer, f runFlags, sc suiteConfig, only, skip []string) (done bool, err error) {
	if len(only) > 0 || len(skip) > 0 {
		return false, nil
	}
	_, pending, age, ok := agent.FreshPending(agent.PlanFreshFor)
	if !ok {
		return false, nil
	}
	fmt.Fprintln(w, i18n.T("ultra.resume_hint", ui.Duration(age.Round(time.Minute)), len(pending)))
	if !askResume(i18n.T("ultra.resume_ask")) {
		return false, nil
	}
	return true, reviewSuite(w, f, sc)
}

// ultraSudo is the suite elevation path for ultra/magic (always ask once on
// Unix). w is unused; kept so call sites stay readable.
func ultraSudo(_ io.Writer, f *runFlags) (func(), error) {
	return prepareSuiteElevation(f, true)
}

func ultraFlags(f runFlags) []string {
	var out []string
	if f.dryRun {
		out = append(out, i18n.T("full.flag_dry"))
	}
	if f.demo {
		out = append(out, i18n.T("full.flag_demo"))
	}
	return out
}

// ultraStageTitle names the stage a task belongs to.
func ultraStageTitle(task string) string {
	for _, s := range ultraStages() {
		if s.task == task || s.id == task {
			return i18n.T("full.s." + s.id + ".title")
		}
	}
	return ""
}

// stoppedRun reports a run the user stopped: nothing is reviewed then.
func stoppedRun(res []ui.StageResult) bool {
	for _, r := range res {
		if r.Status == ui.StageStopped {
			return true
		}
	}
	return false
}

// reviewAndRun shows the plan, then carries out what was ticked.
func reviewAndRun(w io.Writer, plan *agent.Plan, acts []agent.PlannedAction, info ui.PlanReviewInfo, f runFlags, sc suiteConfig, before uint64) error {
	var ids []string
	if planScreen(f.noTUI) {
		picked, ok, err := reviewPlan(info, acts)
		if err != nil {
			return err
		}
		if !ok {
			fmt.Fprintln(w, i18n.T("ultra.kept", agent.PlanPath()))
			return nil
		}
		ids = picked
	} else {
		var opts []ui.Option
		for _, a := range acts {
			detail := a.Why + " → " + a.What
			opts = append(opts, ui.Option{ID: a.ID, Label: a.Title, Detail: detail, Badge: planImpact(a), Risk: a.Risk, Selected: a.Recommended})
		}
		picked, err := ui.Pick(i18n.T("plan.title"), i18n.T("ultra.pick_hint"), opts, true, false, os.Stdin, w)
		if err != nil {
			if errors.Is(err, ui.ErrCancelled) {
				fmt.Fprintln(w, i18n.T("ultra.kept", agent.PlanPath()))
				return nil
			}
			return err
		}
		ids = picked
	}
	todo := pickActions(acts, ids)
	if len(todo) == 0 {
		fmt.Fprintln(w, i18n.T("ultra.kept", agent.PlanPath()))
		return nil
	}
	if f.dryRun {
		r := ui.NewReport(w)
		r.Blank()
		r.Line(r.Bold(i18n.T("ultra.dry")))
		for _, a := range todo {
			mark := ui.MarkInfo
			if a.Risk == "dangerous" {
				mark = ui.MarkWarn
			}
			r.Blank()
			r.Line(r.Glyph(mark) + " " + r.Bold(a.Title))
			for _, s := range a.Steps {
				r.Detail("$ " + steps.Brief(s.Show))
			}
		}
		return nil
	}
	return executePlan(w, plan, todo, f, sc, before)
}

func planImpact(a agent.PlannedAction) string {
	if a.Bytes > 0 {
		return ui.Bytes(a.Bytes)
	}
	return a.Impact
}

func planRiskWord(risk string) string {
	if risk == "dangerous" {
		return "▲"
	}
	return "●"
}

// pickActions keeps the ticked actions, in the plan's order.
func pickActions(acts []agent.PlannedAction, ids []string) []agent.PlannedAction {
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	var out []agent.PlannedAction
	for _, a := range acts {
		if want[a.ID] {
			out = append(out, a)
		}
	}
	return out
}

// planGroups splits the ticked actions by the stage that found them, in
// the stages' order: each group is one stage of carrying out the plan.
func planGroups(todo []agent.PlannedAction) (order []string, groups map[string][]agent.PlannedAction) {
	groups = map[string][]agent.PlannedAction{}
	for _, a := range todo {
		if _, ok := groups[a.Stage]; !ok {
			order = append(order, a.Stage)
		}
		groups[a.Stage] = append(groups[a.Stage], a)
	}
	rank := map[string]int{}
	for i, s := range ultraStages() {
		rank[s.task] = i + 1
	}
	sort.SliceStable(order, func(i, j int) bool { return rank[order[i]] < rank[order[j]] })
	return order, groups
}

// executePlan carries out the ticked actions on the same screen the audit
// had, stage by stage, and reports how each one ended and the space freed.
func executePlan(w io.Writer, plan *agent.Plan, todo []agent.PlannedAction, f runFlags, sc suiteConfig, before uint64) error {
	order, groups := planGroups(todo)
	var stages []ui.GuideStage
	for _, st := range order {
		acts := groups[st]
		title := ultraStageTitle(st)
		if title == "" {
			title = st
		}
		risk := "normal"
		var names []string
		for _, a := range acts {
			names = append(names, a.Title)
			if a.Risk == "dangerous" {
				risk = "dangerous"
			}
		}
		stages = append(stages, ui.GuideStage{ID: st, Title: title, Command: i18n.N("ultra.n_actions", len(acts)), Risk: risk, Selected: true,
			What: strings.Join(names, " · "), Why: i18n.T("ultra.run_why")})
	}
	run := func(id string, out io.Writer) error { return runPlanned(groups[id], f, plan) }
	var res []ui.StageResult
	if planScreen(f.noTUI) {
		info := ui.PilotInfo{Version: version, Title: i18n.T(sc.runTitle), Ultra: !sc.magic, Magic: sc.magic, Note: i18n.T(sc.runNote), Flags: ultraFlags(f)}
		var err error
		res, _, err = runPilot(info, stages, run)
		if err != nil {
			return err
		}
	} else {
		stopped := interrupted()
		defer stopped.stop()
		res = runFull(w, stages, func(id string) error { return run(id, w) }, nil, stopped.check)
	}
	if err := plan.Save(); err != nil {
		fmt.Fprintln(w, "omega:", err)
	}
	planReport(w, plan, todo, before)
	fmt.Fprint(w, "\a")
	if fullFailed(res) {
		return exitCode(1)
	}
	return nil
}

// planReport is what stays on the terminal: every action and how it ended,
// the space measured before and after, and where the plan and logs are.
func planReport(w io.Writer, plan *agent.Plan, todo []agent.PlannedAction, before uint64) {
	status := map[string]agent.PlannedAction{}
	for _, a := range plan.List() {
		status[a.ID] = a
	}
	r := ui.NewReport(w)
	r.Section(i18n.T("ultra.results"), len(todo))
	done, failed := 0, 0
	for _, a := range todo {
		got := status[a.ID]
		mark, note := ui.MarkOff, i18n.T("ultra.not_run")
		switch got.Status {
		case agent.ActionDone:
			mark, note = ui.MarkOK, planImpact(a)
			done++
		case agent.ActionFailed:
			mark, note = ui.MarkErr, got.Result
			failed++
		}
		line := r.Glyph(mark) + " " + a.Title
		if note != "" {
			line += " " + r.Muted("· "+note)
		}
		r.Line(line)
	}
	r.Blank()
	r.Line(i18n.T("ultra.tally", done, failed, len(todo)-done-failed))
	if after, ok := freeSpace(); ok && before > 0 {
		diff := int64(after) - int64(before)
		sign := "+"
		if diff < 0 {
			sign, diff = "−", -diff
		}
		r.Line(i18n.T("ultra.freed", ui.Bytes(int64(before)), ui.Bytes(int64(after)), sign+ui.Bytes(diff)))
	}
	r.Line(r.Muted(i18n.T("ultra.plan_at", agent.PlanPath())))
	if dir := agent.RunsDir(); dir != "" {
		r.Line(r.Muted(i18n.T("full.logs", dir)))
	}
	offerFeedback(w, feedback.Outcome{
		Command: strings.TrimSpace(strings.Join(os.Args, " ")),
		Task:    "ultra-plan",
		Version: version,
		Done:    done,
		Failed:  failed,
		Total:   len(todo),
	})
}

// offerFeedback sometimes asks to open a GitHub issue after a suite. Quiet
// when feedback is off, nobody is at the terminal, or the cooldown says so.
func offerFeedback(w io.Writer, out feedback.Outcome) {
	if !stdinIsTerminal() || !term.IsTerminal(int(os.Stdout.Fd())) {
		return
	}
	cfg, err := config.Load()
	if err != nil || cfg == nil {
		cfg = config.Default()
	}
	if !feedback.ShouldAsk(cfg.Feedback, out, time.Now()) {
		return
	}
	r := ui.NewReport(w)
	r.Blank()
	if !askYesNo(i18n.T("feedback.ask")) {
		_ = feedback.MarkAsked(time.Now())
		return
	}
	u := feedback.IssueURL(out)
	if err := openBrowserURL(u); err != nil {
		r.Line(i18n.T("feedback.failed", err))
		_ = feedback.MarkAsked(time.Now())
		return
	}
	_ = feedback.MarkShared(time.Now())
	r.Line(i18n.T("feedback.opened"))
}

// runPlanned carries out one stage's ticked actions with the executor: the
// same tools as a session, no model, the tick as the approval.
func runPlanned(acts []agent.PlannedAction, f runFlags, plan *agent.Plan) error {
	cfg, err := config.Load()
	if err != nil {
		cfg = config.Default()
	}
	timeout, perr := time.ParseDuration(cfg.Timeout)
	if perr != nil || timeout <= 0 {
		timeout = 45 * time.Minute
	}
	opts := agent.Options{Config: cfg, SudoPassword: sudoAsked, Version: version, Task: "ultra-plan",
		Command: strings.Join(os.Args, " "), Timeout: timeout, MaxTurns: 1}
	if f.demo {
		opts.Provider, opts.Exec, opts.SkipDetect = "anthropic", demo.Exec, true
	}
	ag := agent.NewExecutor(opts)
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go ag.RunPlanned(ctx, acts, plan.Mark)
	if ui.Piloted() {
		ui.PilotSession(ctx, cancel, ag, ui.Header{Version: version, Provider: "omega", Model: i18n.T("ultra.no_model"), Task: "ultra"})
	} else {
		ui.RunPlain(ctx, ag, os.Stdin, false)
	}
	for range ag.Events() {
	}
	f.share.changed()
	if code := ag.ExitCode(); code != 0 {
		return exitCode(code)
	}
	return nil
}

// interrupt notices ctrl+c in a run without the screen.
type interrupt struct {
	sig chan os.Signal
}

func interrupted() interrupt {
	i := interrupt{sig: make(chan os.Signal, 1)}
	signal.Notify(i.sig, os.Interrupt)
	return i
}

func (i interrupt) stop() { signal.Stop(i.sig) }

func (i interrupt) check() bool {
	select {
	case <-i.sig:
		return true
	default:
		return false
	}
}

// ultraStagesHere are the ultra stages that apply to this machine.
func ultraStagesHere() []fullStage {
	var out []fullStage
	for _, s := range ultraStages() {
		if s.when == nil || s.when() {
			out = append(out, s)
		}
	}
	return out
}

func ultraStageIDList() string {
	var ids []string
	for _, s := range ultraStages() {
		ids = append(ids, s.id)
	}
	return strings.Join(ids, ", ")
}

// pickUltraStages reads --only and --skip against the ultra stages.
func pickUltraStages(stages []fullStage, only, skip []string) (map[string]bool, error) {
	chosen, err := pickStagesFrom(ultraStages(), stages, only, skip, ultraStageIDList())
	if err != nil {
		return nil, usageErr(nil, err.Error())
	}
	return chosen, nil
}

// ultraModelLabel is what the top bar says about the models before the
// first stage starts: "smart → ultra".
func ultraModelLabel(f runFlags) string {
	if f.demo {
		return ""
	}
	cfg, err := config.Load()
	if err != nil {
		return ""
	}
	name := f.provider
	if name == "" {
		name = cfg.Provider
	}
	info, ok := llm.Lookup(name)
	if !ok {
		return ""
	}
	if f.model != "" {
		return f.model
	}
	_, smart := tiers(cfg, info)
	if top := ultraTier(cfg, info); top != smart {
		return smart + " → " + top
	}
	return smart
}
