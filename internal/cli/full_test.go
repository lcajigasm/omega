package cli

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/steps"
	"github.com/lcajigasm/omega/internal/ui"
)

// fullFixture is the stages of a machine: its system, the tools it has and
// whether omega ran there before.
func fullFixture(t *testing.T, os string, earlierRuns bool, tools ...string) []fullStage {
	t.Helper()
	i18n.Init("en")
	oldOS, oldHas, oldRuns := goos, hasTool, hasRuns
	t.Cleanup(func() { goos, hasTool, hasRuns = oldOS, oldHas, oldRuns })
	goos = os
	hasTool = func(bin string) bool {
		for _, t := range tools {
			if t == bin {
				return true
			}
		}
		return false
	}
	hasRuns = func() bool { return earlierRuns }
	return stagesHere()
}

func stageIDs(stages []fullStage) string {
	var ids []string
	for _, s := range stages {
		ids = append(ids, s.id)
	}
	return strings.Join(ids, " ")
}

func guideStages(stages []fullStage, chosen map[string]bool) []ui.GuideStage {
	var out []ui.GuideStage
	for _, s := range stages {
		out = append(out, guideStage(s, chosen == nil || chosen[s.id]))
	}
	return out
}

func TestFullStagesFitTheMachine(t *testing.T) {
	if got := stageIDs(fullFixture(t, "darwin", true, "docker", "topgrade", "mo")); got != "doctor analyze health update clean docker tune dev mac fix history" {
		t.Errorf("a Mac with Docker, topgrade and Mole that omega has run on: %s", got)
	}
	if got := stageIDs(fullFixture(t, "linux", false)); got != "doctor analyze health update clean tune dev" {
		t.Errorf("a new Linux machine without Docker: %s", got)
	}
	// Mole is a Mac tool: finding a binary called mo elsewhere repairs nothing.
	if got := stageIDs(fullFixture(t, "windows", true, "docker", "mo")); got != "doctor analyze health update clean docker tune dev history" {
		t.Errorf("Windows with Docker: %s", got)
	}
	if got := stageIDs(fullFixture(t, "linux", false, "topgrade")); !strings.HasSuffix(got, "dev fix") {
		t.Errorf("Linux with topgrade: %s", got)
	}
}

// Every stage starts something omega has, says how to start it alone, and is
// explained in every language.
func TestFullStagesAreRealAndExplained(t *testing.T) {
	root := testRoot()
	for _, s := range fullStages {
		if s.task == "" && s.report == nil {
			t.Errorf("%s starts nothing", s.id)
		}
		if s.task != "" {
			if _, ok := agent.TaskPrompts[s.task]; !ok {
				t.Errorf("%s starts the task %q, which has no prompt", s.id, s.task)
			}
		}
		switch {
		case strings.HasPrefix(s.command, "omega "):
			words := strings.Fields(s.command)[1:]
			if c, rest, err := root.Find(words); err != nil {
				t.Errorf("%s: %v", s.id, err)
			} else if c == root {
				if _, ok := taskFor(rest[0]); !ok {
					t.Errorf("%s shows `%s`, which is neither a command nor a task", s.id, s.command)
				}
			}
		case strings.HasPrefix(s.command, "/"):
			found := false
			for _, name := range ui.SlashCommands() {
				found = found || name == s.command
			}
			if !found {
				t.Errorf("%s shows %s, which no session understands", s.id, s.command)
			}
		default:
			t.Errorf("%s: %q is not something the user can type", s.id, s.command)
		}
		for _, lang := range i18n.Supported {
			i18n.Init(lang)
			g := guideStage(s, true)
			for name, text := range map[string]string{"title": g.Title, "what": g.What, "why": g.Why} {
				if text == "" || strings.HasPrefix(text, "full.s.") {
					t.Errorf("%s has no %s in %s", s.id, name, lang)
				}
			}
		}
	}
	i18n.Init("en")
}

// The guided run covers every kind of maintenance the catalogue has: what
// the health stage asks for exists as steps on every system.
func TestFullCoversHealthOnEverySystem(t *testing.T) {
	for _, goos := range []string{"darwin", "linux", "windows"} {
		have := map[string]bool{}
		for _, s := range steps.For(goos) {
			have[s.ID] = true
		}
		for _, id := range []string{"health", "security", "system-logs", "disk"} {
			if !have[id] {
				t.Errorf("%s has no %s step", goos, id)
			}
		}
	}
	for _, task := range []string{agent.TaskHealth, agent.TaskDocker, agent.TaskHistory, agent.TaskFix} {
		if _, ok := taskFor(task); !ok && (task == agent.TaskHealth || task == agent.TaskFix) {
			t.Errorf("`omega %s` is not a task", task)
		}
	}
}

func TestFullOnlyAndSkip(t *testing.T) {
	stages := fullFixture(t, "darwin", true, "docker")
	chosen, err := pickStages(stages, nil, []string{"tune,dev", " Mac "})
	if err != nil {
		t.Fatal(err)
	}
	if chosen["tune"] || chosen["dev"] || chosen["mac"] || !chosen["update"] || !chosen["health"] {
		t.Errorf("--skip: %v", chosen)
	}
	chosen, err = pickStages(stages, []string{"update", "clean"}, []string{"clean"})
	if err != nil {
		t.Fatal(err)
	}
	for id, on := range chosen {
		if on != (id == "update") {
			t.Errorf("--only update,clean --skip clean: %s is %v", id, on)
		}
	}
	// A typo must not run everything.
	if _, err := pickStages(stages, nil, []string{"updaet"}); err == nil || !strings.Contains(err.Error(), "updaet") || !strings.Contains(err.Error(), "update") {
		t.Errorf("unknown stage: %v", err)
	}
	// A stage this machine lacks is a name omega knows: skipping it is fine.
	if _, err := pickStages(fullFixture(t, "linux", false), nil, []string{"mac"}); err != nil {
		t.Errorf("skipping a stage of another system: %v", err)
	}
}

func TestFullRunsInOrderAndCanSkipRepeatOrStop(t *testing.T) {
	terminalProfile(t, "xterm-256color", "")
	stages := fullFixture(t, "darwin", true, "docker")
	const order = "doctor analyze health update clean docker tune dev mac history"
	var ran []string
	run := func(id string) error { ran = append(ran, id); return nil }
	status := func(res []ui.StageResult) map[string]string {
		out := map[string]string{}
		for _, r := range res {
			out[r.ID] = r.Status
		}
		return out
	}
	var b strings.Builder

	// Enter every time: everything runs, in order, each stage explained.
	res := runFull(&b, guideStages(stages, nil), run, func() string { return "\n" }, nil)
	if strings.Join(ran, " ") != order {
		t.Fatalf("ran %v", ran)
	}
	for id, st := range status(res) {
		if st != ui.StageDone {
			t.Errorf("%s: %s", id, st)
		}
	}
	out := b.String()
	for _, want := range []string{"Stage 1 of 10 · Check omega · omega doctor", "Stage 10 of 10 · Loose ends", "What it does: ", "Why: ",
		"3 of 10 stages done. Still to come: Update, Clean up", "Next: Update (omega update)", "[s] skip it"} {
		if !strings.Contains(out, want) {
			t.Errorf("the output lacks %q:\n%s", want, out)
		}
	}

	// Unticked: never run, reported as skipped, and not counted.
	ran = nil
	b.Reset()
	res = runFull(&b, guideStages(stages, map[string]bool{"doctor": true, "update": true, "clean": true}), run, func() string { return "" }, nil)
	if st := status(res); strings.Join(ran, " ") != "doctor update clean" || st["analyze"] != ui.StageSkipped || st["mac"] != ui.StageSkipped {
		t.Fatalf("ran %v result %v", ran, st)
	}
	if !strings.Contains(b.String(), "Stage 2 of 3 · Update") {
		t.Errorf("stages are numbered among the ones that run:\n%s", b.String())
	}

	// "s" skips the next stage (twice in a row skips two), "q" stops.
	ran = nil
	answers := []string{"s", "S ", "", "q"}
	res = runFull(io.Discard, guideStages(stages, nil), run, func() string { a := answers[0]; answers = answers[1:]; return a }, nil)
	if strings.Join(ran, " ") != "doctor update" {
		t.Fatalf("ran %v", ran)
	}
	want := map[string]string{"doctor": ui.StageDone, "analyze": ui.StageSkipped, "health": ui.StageSkipped, "update": ui.StageDone,
		"clean": ui.StagePending, "docker": ui.StagePending, "mac": ui.StagePending}
	for id, st := range want {
		if got := status(res)[id]; got != st {
			t.Errorf("%s: %s, want %s", id, got, st)
		}
	}

	// A stage that ends with an error is recorded, "r" repeats it, and the
	// run goes on.
	ran = nil
	fails := 1
	run = func(id string) error {
		ran = append(ran, id)
		if id == "update" && fails > 0 {
			fails--
			return errors.New("no API key")
		}
		return nil
	}
	b.Reset()
	asked := 0
	res = runFull(&b, guideStages(stages, nil), run, func() string {
		asked++
		if asked == 4 { // after update failed
			return "r"
		}
		return ""
	}, nil)
	if got := strings.Join(ran, " "); got != strings.Replace(order, "update", "update update", 1) {
		t.Fatalf("ran %s", got)
	}
	if status(res)["update"] != ui.StageDone {
		t.Errorf("the repeated stage ended well: %v", status(res))
	}
	if out := b.String(); !strings.Contains(out, "✗ Update · ended with an error · no API key") || !strings.Contains(out, "[r] repeat the last one") {
		t.Errorf("failure:\n%s", out)
	}

	// Unattended: nobody is asked, a failure does not stop the run, ctrl+c does.
	ran = nil
	run = func(id string) error {
		ran = append(ran, id)
		if id == "analyze" {
			return exitCode(1)
		}
		return nil
	}
	res = runFull(io.Discard, guideStages(stages, nil), run, nil, func() bool { return len(ran) == 4 })
	if st := status(res); strings.Join(ran, " ") != "doctor analyze health update" || st["analyze"] != ui.StageFailed || st["update"] != ui.StageStopped || st["clean"] != ui.StagePending {
		t.Fatalf("ran %v result %v", ran, st)
	}
	if !fullFailed(res) {
		t.Error("an unattended run with a failed stage must not exit 0")
	}
	b.Reset()
	fullSummary(&b, guideStages(stages, nil), res)
	for _, want := range []string{"✓ Check omega", "✗ State report", "ended with an error", "→ omega analyze", "■ Update", "stopped by you", "not run",
		"2 done · 2 failed or stopped · 0 skipped · 6 not run"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("the summary lacks %q:\n%s", want, b.String())
		}
	}
}

// A stage is a task started in this process, with the flags of the run: the
// guided run and the stage share one interface instead of starting omega again.
func TestFullStartsTheTaskOfEachStage(t *testing.T) {
	stages := fullFixture(t, "darwin", true, "docker", "topgrade")
	old := startTask
	t.Cleanup(func() { startTask = old })
	var started []string
	startTask = func(task string, f runFlags) error {
		if !f.dryRun || f.model != "m1" {
			t.Errorf("%s did not get the flags of the run: %+v", task, f)
		}
		started = append(started, task)
		return nil
	}
	for _, s := range stages {
		if s.id == "doctor" {
			continue // the doctor reads the real configuration
		}
		if err := runStage(s, runFlags{dryRun: true, model: "m1"}, io.Discard); err != nil {
			t.Errorf("%s: %v", s.id, err)
		}
	}
	if got := strings.Join(started, " "); got != "analyze health update clean docker tune dev mac fix history" {
		t.Errorf("started %s", got)
	}
}

func TestMenuKnowsWhatTakesTheWholeScreen(t *testing.T) {
	for line, want := range map[string]bool{
		"": true, "update": true, "full": true, "full --dry-run": true, "mac": true, "dev --auto": true, "-p why is it slow": true, "health": true,
		"doctor": false, "mac status": false, "dev install": false, "update --no-tui": false, "--help": false, "--version": false,
		"docker": false, "steps": false, "config set language es": false,
	} {
		if got := fullScreen(strings.Fields(line)); got != want {
			t.Errorf("omega %s: full screen %v, want %v", line, got, want)
		}
	}
}

// omega full --unattended asks for the sudo password once, before the first
// stage, then runs every ticked stage with every approval answered.
func TestFullUnattended(t *testing.T) {
	stages := fullFixture(t, "darwin", false)
	oldStart, oldFree, oldAsk, oldTTY := startTask, sudoPasswordless, askSudoOnce, stdinIsTerminal
	t.Cleanup(func() { startTask, sudoPasswordless, askSudoOnce, stdinIsTerminal = oldStart, oldFree, oldAsk, oldTTY })
	asked := 0
	askSudoOnce = func() (string, error) { asked++; return "pw", nil }
	sudoPasswordless = func() bool { return false }
	stdinIsTerminal = func() bool { return true }
	var started []string
	startTask = func(task string, f runFlags) error {
		if !f.unattended || !f.yes || !f.auto || !f.once || !f.noTUI || !f.stage || !f.sudo || sudoAsked != "pw" {
			t.Errorf("%s is not unattended: %+v (password %q)", task, f, sudoAsked)
		}
		started = append(started, task)
		if task == "clean" {
			return exitCode(1)
		}
		return nil
	}
	chosen, err := pickStages(stages, nil, []string{"doctor"})
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]fullStage{}
	for _, s := range stages {
		byID[s.id] = s
	}
	var b strings.Builder
	err = runUnattended(&b, guideStages(stages, chosen), byID, runFlags{})
	if asked != 1 {
		t.Errorf("the password was asked %d times", asked)
	}
	if sudoAsked != "" {
		t.Error("the password outlived the run")
	}
	// Only upkeep: tune, dev and mac change how the user set up the Mac.
	if got := strings.Join(started, " "); got != "analyze health update clean" {
		t.Errorf("started %s", got)
	}
	if code, ok := err.(exitCode); !ok || code != 1 {
		t.Errorf("a failed stage must end with exit 1, got %v", err)
	}
	if out := b.String(); !strings.Contains(out, "Unattended run") || !strings.Contains(out, "✗ ") {
		t.Errorf("output:\n%s", out)
	}

	// Where sudo needs no password, nothing is asked; read-only asks nothing either.
	asked, started = 0, nil
	sudoPasswordless = func() bool { return true }
	startTask = func(task string, f runFlags) error { started = append(started, task); return nil }
	if err := runUnattended(io.Discard, guideStages(stages, chosen), byID, runFlags{}); err != nil || asked != 0 {
		t.Errorf("passwordless sudo: err %v, asked %d", err, asked)
	}
	sudoPasswordless = func() bool { t.Error("a dry run must not touch sudo"); return false }
	if err := runUnattended(io.Discard, guideStages(stages, chosen), byID, runFlags{dryRun: true}); err != nil || asked != 0 {
		t.Errorf("dry run: err %v, asked %d", err, asked)
	}
}

func TestUnattendedShortcut(t *testing.T) {
	var f runFlags
	root := newRoot(&f)
	for _, word := range []string{"unattended", "desatendido", "autopilot"} {
		if got := strings.Join(expandShortcut(root, []string{word, "--skip", "mac"}), " "); got != "full --unattended --skip mac" {
			t.Errorf("%s → %s", word, got)
		}
	}
}

// At a terminal an unattended run has its own screen, and leaves on the
// terminal what the screen reported and the summary; --no-tui keeps lines.
func TestUnattendedScreen(t *testing.T) {
	stages := fullFixture(t, "darwin", false)
	oldStart, oldFree, oldScreen, oldPilot := startTask, sudoPasswordless, pilotScreen, runPilot
	t.Cleanup(func() { startTask, sudoPasswordless, pilotScreen, runPilot = oldStart, oldFree, oldScreen, oldPilot })
	sudoPasswordless = func() bool { return true }
	var started []string
	startTask = func(task string, f runFlags) error {
		if !f.unattended || !f.yes || !f.noTUI || !f.stage {
			t.Errorf("%s is not unattended: %+v", task, f)
		}
		started = append(started, task)
		if task == "clean" {
			return exitCode(1)
		}
		return nil
	}
	var asked []bool
	pilotScreen = func(_ io.Writer, noTUI bool) bool { asked = append(asked, noTUI); return !noTUI }
	piloted := 0
	runPilot = func(info ui.PilotInfo, gs []ui.GuideStage, run ui.StageRunner) ([]ui.StageResult, []string, error) {
		piloted++
		if len(info.Flags) != 1 {
			t.Errorf("the screen is not told about --dry-run: %+v", info)
		}
		res := make([]ui.StageResult, len(gs))
		for i, s := range gs {
			res[i] = ui.StageResult{ID: s.ID, Status: ui.StageSkipped}
			if !s.Selected {
				continue
			}
			res[i].Status = ui.StageDone
			if err := run(s.ID, io.Discard); err != nil {
				res[i].Status = ui.StageFailed
			}
		}
		return res, []string{"what the screen reported"}, nil
	}
	chosen, err := pickStages(stages, []string{"update", "clean"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]fullStage{}
	for _, s := range stages {
		byID[s.id] = s
	}
	var b strings.Builder
	err = runUnattended(&b, guideStages(stages, chosen), byID, runFlags{dryRun: true})
	if code, ok := err.(exitCode); !ok || code != 1 {
		t.Errorf("a failed stage must end with exit 1, got %v", err)
	}
	if piloted != 1 || strings.Join(started, " ") != "update clean" {
		t.Errorf("piloted %d times, started %v", piloted, started)
	}
	out := b.String()
	for _, want := range []string{"Unattended run", "its own screen", "what the screen reported", "What happened"} {
		if !strings.Contains(out, want) {
			t.Errorf("the output does not say %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Stage 1 of") {
		t.Errorf("the stages printed lines under the screen:\n%s", out)
	}

	// --no-tui: lines, as without a terminal.
	b.Reset()
	started = nil
	if err := runUnattended(&b, guideStages(stages, chosen), byID, runFlags{noTUI: true}); err == nil {
		t.Error("a failed stage must not exit 0")
	}
	if piloted != 1 || len(asked) != 2 || !asked[1] || !strings.Contains(b.String(), "Stage 1 of 2") || strings.Contains(b.String(), "its own screen") {
		t.Errorf("--no-tui: piloted %d, asked %v, output:\n%s", piloted, asked, b.String())
	}
	// A buffer is not a terminal: the real check says no.
	if oldScreen(&b, false) {
		t.Error("a run that does not write to the terminal got a screen")
	}
}

// An unattended run keeps the stages that are upkeep and names the others;
// asking for one of those by name is an error, not a silent skip.
func TestUnattendedRunsOnlyUpkeep(t *testing.T) {
	stages := fullFixture(t, "darwin", false)
	var b strings.Builder
	kept, err := upkeepStages(stages, nil, &b)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, s := range kept {
		ids = append(ids, s.id)
	}
	if got := strings.Join(ids, " "); got != "doctor analyze health update clean" {
		t.Errorf("kept %s", got)
	}
	for _, want := range []string{"mac (omega mac)", "dev (omega dev)", "tune (omega tune)", "a person decides"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("the note does not say %q: %s", want, b.String())
		}
	}
	b.Reset()
	if _, err := upkeepStages(stages, []string{"update,mac"}, &b); err == nil || !strings.Contains(err.Error(), "omega mac") ||
		!strings.Contains(err.Error(), "doctor, analyze, health, update, clean, docker") {
		t.Errorf("--only mac: %v", err)
	}
	if kept, err := upkeepStages(stages, []string{"update"}, &b); err != nil || len(kept) != 5 || b.Len() != 0 {
		t.Errorf("--only update: %d kept, %v, note %q", len(kept), err, b.String())
	}
	for _, s := range fullStages {
		switch s.id {
		case "mac", "dev", "tune", "fix", "history":
			if s.upkeep {
				t.Errorf("%s changes how the user set up the machine: it must not run unattended", s.id)
			}
		}
	}
}
