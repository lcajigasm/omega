package cli

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/hardware"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/safety"
	"github.com/lcajigasm/omega/internal/steps"
)

// quick leaves out the checks skip_steps turned off, counts packages and
// not lines, and its last line says what happened instead of "healthy".
func TestQuickHonoursSkipAndSaysWhatItDid(t *testing.T) {
	var outdated []steps.Step
	for _, s := range steps.For(goos) {
		if strings.HasSuffix(s.ID, "-outdated") && s.Risk == safety.Safe && s.Available() {
			outdated = append(outdated, s)
		}
	}
	if len(outdated) == 0 {
		t.Skip("no package manager with an outdated check is installed")
	}
	fake := func(_ context.Context, command string, _ time.Duration, _ func(string)) runner.Result {
		if command == outdated[0].Command {
			return runner.Result{Output: "Warning: a tap is broken\n"}
		}
		return runner.Result{}
	}
	oldBattery := batteryInfo
	t.Cleanup(func() { batteryInfo = oldBattery })
	batteryInfo = func(context.Context) (*hardware.BatteryHealth, error) { return nil, nil }
	d, _, _, out := newDet(runFlags{dryRun: true}, false, true)
	var ran []string
	d.exec = func(ctx context.Context, command string, timeout time.Duration, onLine func(string)) runner.Result {
		ran = append(ran, command)
		return fake(ctx, command, timeout, onLine)
	}
	d.cfg.SkipSteps = []string{outdated[0].ID}
	d.quick(context.Background())
	for _, c := range ran {
		if c == outdated[0].Command {
			t.Errorf("%s ran although skip_steps names it", outdated[0].ID)
		}
	}
	if strings.Contains(out.String(), "healthy") {
		t.Errorf("quick still calls the machine healthy:\n%s", out.String())
	}

	d, _, _, out = newDet(runFlags{dryRun: true}, false, true)
	d.exec = fake
	d.quick(context.Background())
	if d.report.OutdatedCount != 0 {
		t.Errorf("a warning was counted as %d outdated package(s)", d.report.OutdatedCount)
	}
	// A check that fails is said in the last line.
	d, _, _, out = newDet(runFlags{dryRun: true}, false, true)
	d.exec = func(context.Context, string, time.Duration, func(string)) runner.Result {
		return runner.Result{ExitCode: 1}
	}
	d.quick(context.Background())
	if !strings.Contains(d.report.Summary, "could not be run") || strings.Contains(d.report.Summary, "No problems") {
		t.Errorf("failed checks are not in the summary: %q", d.report.Summary)
	}
}

// ---- steps run ----

func newStepsRun(tty, answer bool, list ...steps.Step) (*stepsRun, *[]string, *int, *bytes.Buffer) {
	var ran []string
	asked := 0
	out := &bytes.Buffer{}
	r := &stepsRun{
		cfg: config.Default(), out: out, tty: tty,
		find: func(id string) (steps.Step, bool) {
			for _, s := range list {
				if s.ID == id {
					return s, true
				}
			}
			return steps.Step{}, false
		},
		confirm: func(string) bool { asked++; return answer },
		sudo:    func(string) error { return nil },
		exec: func(_ context.Context, command string, _ time.Duration, _ func(string)) runner.Result {
			ran = append(ran, command)
			return runner.Result{}
		},
	}
	return r, &ran, &asked, out
}

// `omega steps run <id> --yes` does not answer for a step that always asks,
// and a step nobody could confirm makes the command fail.

// `omega steps run <id> --yes` does not answer for a step that always asks,
// and a step nobody could confirm makes the command fail.
func TestStepsRunAlwaysConfirm(t *testing.T) {
	i18n.Init("en")
	// --yes, no terminal: skipped, said, and not exit 0.
	r, ran, asked, out := newStepsRun(false, true, volumes, trash)
	r.yes = true
	err := r.run([]string{"docker-volumes"})
	if len(*ran) != 0 || *asked != 0 || err == nil || !strings.Contains(out.String(), "needs confirmation") {
		t.Errorf("--yes without a terminal: ran %v, asked %d, err %v, said %q", *ran, *asked, err, out.String())
	}
	// --yes at a terminal: still asked.
	r, ran, asked, _ = newStepsRun(true, false, volumes)
	r.yes = true
	if err := r.run([]string{"docker-volumes"}); err != nil || len(*ran) != 0 || *asked != 1 {
		t.Errorf("--yes at a terminal, answered no: ran %v, asked %d, err %v", *ran, *asked, err)
	}
	r, ran, asked, _ = newStepsRun(true, true, volumes)
	r.yes = true
	if err := r.run([]string{"docker-volumes"}); err != nil || len(*ran) != 1 || *asked != 1 {
		t.Errorf("--yes at a terminal, answered yes: ran %v, asked %d, err %v", *ran, *asked, err)
	}
	// An ordinary dangerous step: --yes is enough; without it and without
	// a terminal it is skipped and the command fails.
	r, ran, asked, _ = newStepsRun(false, true, trash)
	r.yes = true
	if err := r.run([]string{"trash"}); err != nil || len(*ran) != 1 || *asked != 0 {
		t.Errorf("dangerous with --yes: ran %v, asked %d, err %v", *ran, *asked, err)
	}
	r, ran, _, _ = newStepsRun(false, true, trash)
	if err := r.run([]string{"trash"}); err == nil || len(*ran) != 0 {
		t.Errorf("dangerous without a terminal: ran %v, err %v", *ran, err)
	}
	// --dry-run shows the command and runs nothing.
	r, ran, asked, out = newStepsRun(true, true, trash)
	r.dryRun, r.yes = true, true
	if err := r.run([]string{"trash"}); err != nil || len(*ran) != 0 || *asked != 0 || !strings.Contains(out.String(), "would run trash") {
		t.Errorf("--dry-run: ran %v, asked %d, err %v, said %q", *ran, *asked, err, out.String())
	}
	if _, _, err := testRoot().Find([]string{"steps", "run"}); err != nil {
		t.Fatal(err)
	}
	c, _, _ := testRoot().Find([]string{"steps", "run"})
	if c.Flags().Lookup("dry-run") == nil {
		t.Error("steps run has no --dry-run")
	}
}

// ---- hooks ----

// ---- hooks ----

func TestHooksRunAroundATask(t *testing.T) {
	isolate(t, nil)
	i18n.Init("en")
	writeFile(t, filepath.Join(config.Dir(), "steps.d", "hooks.toml"), "[hooks]\npre_clean = \"echo before\"\npost_clean = \"echo after\"\n")
	var names []string
	oldRun, oldOut := hookRun, hookOut
	t.Cleanup(func() { hookRun, hookOut = oldRun, oldOut })
	fail := ""
	hookRun = func(_ context.Context, name string) error {
		names = append(names, name)
		if name == fail {
			return errors.New("hook " + name + " failed")
		}
		return nil
	}
	var out bytes.Buffer
	hookOut = &out

	// Under --dry-run a hook is named, not run; and the run without the
	// model has hooks too.
	if err := runDeterministic(agent.TaskClean, runFlags{noAI: true, dryRun: true}); err != nil {
		t.Fatal(err)
	}
	if len(names) != 0 {
		t.Errorf("hooks ran under --dry-run: %v", names)
	}
	if !strings.Contains(out.String(), "would run hook pre_clean: echo before") || !strings.Contains(out.String(), "would run hook post_clean: echo after") {
		t.Errorf("the dry run does not name the hooks:\n%s", out.String())
	}

	// A real run calls them in order, around the task.
	ranTask := false
	task := func() error { ranTask = true; return nil }
	if err := withHooks(agent.TaskClean, runFlags{}, task); err != nil || !ranTask {
		t.Fatalf("err %v, task ran %v", err, ranTask)
	}
	if strings.Join(names, " ") != "pre_clean post_clean" {
		t.Errorf("hooks: %v", names)
	}
	// A pre hook that fails stops the task and is returned.
	names, ranTask, fail = nil, false, "pre_clean"
	if err := withHooks(agent.TaskClean, runFlags{}, task); err == nil || ranTask {
		t.Errorf("failed pre hook: err %v, task ran %v", err, ranTask)
	}
	// A post hook that fails makes the run fail.
	names, fail = nil, "post_clean"
	if err := withHooks(agent.TaskClean, runFlags{}, task); err == nil {
		t.Error("a failed post hook left the run successful")
	}
	// A task that fails runs on_error, then the post hook.
	names, fail = nil, ""
	boom := errors.New("boom")
	if err := withHooks(agent.TaskClean, runFlags{}, func() error { return boom }); err != boom {
		t.Errorf("the task's error was lost: %v", err)
	}
	if strings.Join(names, " ") != "pre_clean on_error post_clean" {
		t.Errorf("hooks after a failure: %v", names)
	}
	// A request in the user's words and the demo have none.
	names = nil
	withHooks(agent.TaskFull, runFlags{prompt: "why"}, task)
	withHooks(agent.TaskFull, runFlags{demo: true}, task)
	if len(names) != 0 {
		t.Errorf("hooks ran for a prompt or the demo: %v", names)
	}
}

// ---- commands, flags and arguments ----

// `omega full --json` is refused instead of printing several documents.

// ---- commands, flags and arguments ----

// `omega full --json` is refused instead of printing several documents.
func TestFullRefusesJSON(t *testing.T) {
	isolate(t, nil)
	for _, args := range [][]string{{"full", "--json", "--yes"}, {"full", "--format", "json", "--unattended"}} {
		out, err := execRoot(t, args...)
		if err == nil || !strings.Contains(err.Error(), "JSON") || strings.TrimSpace(out) != "" {
			t.Errorf("omega %v: %v, printed %q", args, err, out)
		}
	}
}

// A word that is not a subcommand is an error on every command that only
// holds subcommands; on its own such a command shows its help.
