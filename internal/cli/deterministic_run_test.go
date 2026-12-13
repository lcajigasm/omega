package cli

import (
	"context"
	"encoding/json"
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/safety"
	"github.com/lcajigasm/omega/internal/steps"
)

// ---- runs without the model ----

// A request in the user's own words is not answered with the full
// maintenance, and a task only the model can do fails before printing.
func TestDeterministicRefusesWhatNeedsTheModel(t *testing.T) {
	isolate(t, nil)
	i18n.Init("en")
	for _, f := range []runFlags{
		{noAI: true, prompt: "what is using my disk"},
		{json: true, prompt: "what is using my disk"},
		{format: "json", prompt: "what is using my disk"},
	} {
		err := runTask(agent.TaskFull, f)
		if err == nil || !strings.Contains(err.Error(), "needs the AI") {
			t.Errorf("%+v: %v", f, err)
		}
	}
	// The words after `omega` reach runTask as a prompt with no task.
	if _, err := execRoot(t, "--json", "what", "is", "using", "my", "disk"); err == nil || !strings.Contains(err.Error(), "needs the AI") {
		t.Errorf("omega --json <sentence>: %v", err)
	}
	// fix takes only the agent's flags: --json is refused as an option
	// it does not have, with the help to read and the status of a usage error.
	if _, err := execRoot(t, "fix", "--json"); err == nil || !strings.Contains(err.Error(), "--json") || !strings.Contains(err.Error(), "omega fix --help") {
		t.Errorf("omega fix --json: %v", err)
	}
	needAI := [][]string{{"dev", "--no-ai"}, {"tune", "--no-ai"}}
	if runtime.GOOS == "darwin" { // elsewhere `omega mac` says it is for macOS
		needAI = append(needAI, []string{"mac", "--json"})
	}
	for _, args := range needAI {
		out, err := execRoot(t, args...)
		if err == nil || !strings.Contains(err.Error(), "needs the AI") {
			t.Errorf("omega %v: %v", args, err)
		}
		if strings.TrimSpace(out) != "" {
			t.Errorf("omega %v printed before failing: %q", args, out)
		}
	}
	if !hasDeterministic(agent.TaskFull) || hasDeterministic("") || hasDeterministic(agent.TaskFix) {
		t.Error("the list of tasks that run without the model is wrong")
	}
}

// A configuration that cannot be read or is not valid stops the run: the
// defaults would run what skip_steps turned off.

// A configuration that cannot be read or is not valid stops the run: the
// defaults would run what skip_steps turned off.
func TestDeterministicNeedsAReadableConfig(t *testing.T) {
	isolate(t, nil)
	i18n.Init("en")
	writeFile(t, config.Path(), "skip_steps = [\"trash\"\n")
	if err := runTask(agent.TaskClean, runFlags{noAI: true, dryRun: true, quiet: true}); err == nil || !strings.Contains(err.Error(), "config.toml") {
		t.Errorf("unreadable config: %v", err)
	}
	// With no key the routine tasks fall back to the built-in steps, but
	// not past a configuration error.
	if err := runTask(agent.TaskClean, runFlags{dryRun: true, quiet: true}); err == nil || !strings.Contains(err.Error(), "config.toml") {
		t.Errorf("unreadable config, AI mode: %v", err)
	}
	writeFile(t, config.Path(), "approval = \"sometimes\"\n")
	if err := runTask(agent.TaskClean, runFlags{noAI: true, dryRun: true, quiet: true}); err == nil || !strings.Contains(err.Error(), "approval") {
		t.Errorf("invalid config: %v", err)
	}
}

// Only a missing key falls back to the built-in steps. A provider that does
// not exist is an error.

// Only a missing key falls back to the built-in steps. A provider that does
// not exist is an error.
func TestNoKeyFallbackIsOnlyForAMissingKey(t *testing.T) {
	isolate(t, nil)
	i18n.Init("en")
	err := runTask(agent.TaskClean, runFlags{provider: "bogus", dryRun: true, quiet: true})
	if err == nil || !strings.Contains(err.Error(), "bogus") {
		t.Errorf("--provider bogus: %v", err)
	}
	// No key: the dry run of the built-in steps, which is not an error.
	if err := runTask(agent.TaskClean, runFlags{dryRun: true, quiet: true}); err != nil {
		t.Errorf("missing key: %v", err)
	}
}

// approval = "all" asks before anything that is not read-only, and skips it
// (saying so, and in the report) when nobody can answer.

// approval = "all" asks before anything that is not read-only, and skips it
// (saying so, and in the report) when nobody can answer.
func TestDeterministicApprovalAll(t *testing.T) {
	normal := steps.Step{ID: "brew", Name: "Homebrew", Category: steps.Update, Command: "brew upgrade", Risk: safety.Normal}

	d, ran, asked, _ := newDet(runFlags{}, true, true)
	d.change(context.Background(), normal, time.Second)
	if len(*ran) != 1 || *asked != 0 {
		t.Errorf("approval dangerous: ran %v, asked %d", *ran, *asked)
	}

	d, ran, asked, out := newDet(runFlags{}, false, true)
	d.cfg.Approval = config.ApproveAll
	d.change(context.Background(), normal, time.Second)
	if len(*ran) != 0 || *asked != 0 || !strings.Contains(out.String(), "skipped") || len(d.report.Skipped) != 1 {
		t.Errorf("approval all, no terminal: ran %v, asked %d, said %q, report %+v", *ran, *asked, out.String(), d.report.Skipped)
	}

	d, ran, asked, _ = newDet(runFlags{}, true, false)
	d.cfg.Approval = config.ApproveAll
	d.change(context.Background(), normal, time.Second)
	if len(*ran) != 0 || *asked != 1 {
		t.Errorf("approval all, answered no: ran %v, asked %d", *ran, *asked)
	}

	// --yes answers, as it does for the agent; a read-only step never asks.
	d, ran, asked, _ = newDet(runFlags{yes: true}, false, true)
	d.cfg.Approval = config.ApproveAll
	d.change(context.Background(), normal, time.Second)
	if len(*ran) != 1 || *asked != 0 {
		t.Errorf("approval all with --yes: ran %v, asked %d", *ran, *asked)
	}
	cfg := config.Default()
	cfg.Approval = config.ApproveAll
	if needsAnswer(cfg, steps.Step{Risk: safety.Safe, Command: "df -h"}, false) {
		t.Error("a read-only step asks")
	}
}

// A step that needs sudo and cannot get the password fails without running.

// A step that needs sudo and cannot get the password fails without running.
func TestDeterministicSudoRefused(t *testing.T) {
	d, ran, _, out := newDet(runFlags{yes: true}, false, true)
	d.sudo = func(string) error { return errors.New("no password") }
	d.change(context.Background(), steps.Step{ID: "x", Name: "x", Command: "sudo true", Risk: safety.Normal}, time.Second)
	if len(*ran) != 0 || d.failed != 1 || !strings.Contains(out.String(), "sudo") {
		t.Errorf("ran %v, failed %d, said %q", *ran, d.failed, out.String())
	}
}

// The report is one document a program can rely on: steps_run is a list
// even when empty, a dry run says so and says what it would run, and every
// step has a duration, also in milliseconds.

// The report is one document a program can rely on: steps_run is a list
// even when empty, a dry run says so and says what it would run, and every
// step has a duration, also in milliseconds.
func TestDeterministicReportShape(t *testing.T) {
	d, _, _, _ := newDet(runFlags{dryRun: true}, false, true)
	d.report = &DeterministicReport{DryRun: true, StepsRun: []StepRunRecord{}}
	d.change(context.Background(), trash, time.Second)
	b, err := json.Marshal(d.report)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"steps_run":[]`, `"dry_run":true`, `"would_run":[{"id":"trash"`, `"total_duration_ms":`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("%s is missing from %s", want, b)
		}
	}

	d, _, _, _ = newDet(runFlags{}, false, true)
	d.exec = func(context.Context, string, time.Duration, func(string)) runner.Result {
		time.Sleep(2 * time.Millisecond)
		return runner.Result{}
	}
	check := steps.Step{ID: "c", Name: "c", Category: steps.Check, Command: "true", Risk: safety.Safe}
	if _, ran := d.check(context.Background(), check, time.Second); !ran {
		t.Fatal("the check did not run")
	}
	if r := d.report.StepsRun[0]; r.Duration <= 0 || r.DurationMS < 1 {
		t.Errorf("a check has no duration: %v, %d ms", r.Duration, r.DurationMS)
	}
}

// Only the lines that name a package are counted as outdated.

// Only the lines that name a package are counted as outdated.
func TestOutdatedCount(t *testing.T) {
	for _, c := range []struct {
		id, out string
		want    int
	}{
		{"brew-outdated", "Warning: Some taps failed to update\ngit (2.44.0) < 2.45.0\nmise (2026.11.7) < 2026.11.8\n", 2},
		{"brew-outdated", "==> Auto-updating Homebrew...\nError: something\n", 0},
		{"brew-outdated", "", 0},
		{"apt-outdated", "Listing... Done\ngit/stable 1:2.45 amd64 [upgradable from: 1:2.44]\n", 1},
		{"dnf-outdated", "Last metadata expiration check: 0:10:01 ago.\n\ngit.x86_64  2.45.0-1.fc40  updates\n", 1},
		{"pacman-outdated", "git 2.44.0-1 -> 2.45.0-1\n", 1},
		{"zypper-outdated", "Loading repository data...\nReading installed packages...\nS | Repository | Name | Current | Available | Arch\n--+------------+------+---------+-----------+-----\nv | repo-oss   | git  | 2.44    | 2.45      | x86_64\n", 1},
		{"zypper-outdated", "Loading repository data...\nReading installed packages...\nNo updates found.\n", 0},
		{"snap-outdated", "Name  Version  Rev  Size  Publisher  Notes\ncore22  2024  1380  77MB  canonical  base\n", 1},
		{"snap-outdated", "All snaps up to date.\n", 0},
		{"choco-outdated", "Chocolatey v2.2.2\nOutdated Packages\n Output is package name | current version | available version | pinned?\n\ngit|2.44.0|2.45.0|false\n\nChocolatey has determined 1 package(s) are outdated.\n", 1},
		{"winget-outdated", "Name  Id       Version  Available  Source\n-----------------------------------------\nGit   Git.Git  2.44.0   2.45.0     winget\n1 upgrades available.\n", 1},
	} {
		if got := outdatedCount(c.id, c.out); got != c.want {
			t.Errorf("%s: counted %d, want %d in %q", c.id, got, c.want, c.out)
		}
	}
}

// quick leaves out the checks skip_steps turned off, counts packages and
// not lines, and its last line says what happened instead of "healthy".
