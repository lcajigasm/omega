package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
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

// Runs in TestRoutineInventory's isolated catalogue.
func testManagerInventory(t *testing.T) {
	for _, id := range []string{"absent", "forbidden", "locked", "working"} {
		steps.Register(steps.Step{ID: "fixture-" + id, Name: id, Category: steps.Update, Command: "echo " + id, Risk: safety.Normal, Detect: func() bool { return id != "absent" }})
	}
	steps.Register(steps.Step{ID: "fixture-outdated", Category: steps.Check, Command: "echo list", Risk: safety.Safe})
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	d, _, _, _ := newDet(runFlags{yes: true}, false, false)
	d.cfg = cfg
	var ran []string
	d.exec = func(_ context.Context, cmd string, _ time.Duration, _ func(string)) runner.Result {
		ran = append(ran, cmd)
		switch cmd {
		case "echo list":
			return runner.Result{Output: "Name Current Latest\nwidget 1 2\n"}
		case "echo locked":
			return runner.Result{ExitCode: 75, Output: "manager locked; retry later"}
		default:
			return runner.Result{}
		}
	}
	ctx := context.Background()
	if err := d.run(ctx, agent.TaskUpdate); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ran, []string{"echo locked", "echo working"}) || d.failed != 2 || d.exit() == nil {
		t.Fatalf("ran %v report %+v", ran, d.report)
	}
	var locked, working bool
	for _, rec := range d.report.StepsRun {
		switch rec.ID {
		case "fixture-locked":
			locked = rec.ExitCode == 75 && strings.Contains(rec.Output, "retry later")
		case "fixture-working":
			working = rec.Success
		}
	}
	if !locked || !working {
		t.Fatalf("partial results: %+v", d.report.StepsRun)
	}
	ran = nil
	d.f.dryRun = true
	d.quick(ctx)
	// No parser knows the fixture's format: it is reported as unknown, never
	// counted as zero or guessed from its lines (CLI-05).
	if !slices.Equal(ran, []string{"echo list"}) || d.report.OutdatedCount != 0 || !slices.Equal(d.report.OutdatedUnknown, []string{"fixture-outdated"}) {
		t.Fatalf("ran %v outdated %d unknown %v", ran, d.report.OutdatedCount, d.report.OutdatedUnknown)
	}
}

func TestMigrationRepeatPreservesLocalEdits(t *testing.T) {
	isolate(t, nil)
	const local = "approval = \"all\"\n"
	writeFile(t, config.Path(), local)
	src := filepath.Join(t.TempDir(), "topgrade.toml")
	writeFile(t, src, "[misc]\ndisable = [\"brew_cask\", \"containers\"]\n")
	args := []string{"migrate", "from-topgrade", src, "--write"}
	out, err := execRoot(t, args...)
	// Narrow terminals wrap the merge hint between "omega" and "config check".
	if err != nil || !strings.Contains(out, "config check") || !strings.Contains(out, "Wrote") {
		t.Fatalf("%v: %s", err, out)
	}
	dest := filepath.Join(config.Dir(), "topgrade-import.toml")
	fragment, err := os.ReadFile(dest)
	if err != nil || !strings.Contains(string(fragment), "brew-greedy") || !strings.Contains(string(fragment), "docker") {
		t.Fatalf("%v: %s", err, fragment)
	}
	edited := string(fragment) + "# local changes\n"
	writeFile(t, dest, edited)
	if _, err := execRoot(t, args...); err == nil || !strings.Contains(err.Error(), "--output") {
		t.Fatalf("repeat: %v", err)
	}
	alternate := filepath.Join(t.TempDir(), "retry.toml")
	if _, err := execRoot(t, append(args, "--output", alternate)...); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{config.Path(): local, dest: edited, alternate: string(fragment)} {
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Errorf("%s: %v %q", path, err, got)
		}
	}
}

func TestBootstrapRepeatKeepsOriginalBackup(t *testing.T) {
	isolate(t, nil)
	const local = "approval = \"all\"\nlanguage = \"en\"\n"
	writeFile(t, config.Path(), local)
	bp := config.Default()
	bp.Language = "es"
	bp.Approval = config.ApproveNever
	data, err := json.Marshal(map[string]any{"config": bp, "custom_toml": "steps = [\"disk\"]\n"})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "machine.json")
	writeFile(t, file, string(data))
	for pass := 1; pass <= 2; pass++ {
		out, err := execRoot(t, "bootstrap", file, "--yes")
		if err != nil {
			t.Fatalf("pass %d: %v %s", pass, err, out)
		}
		cfg, err := config.Load()
		if err != nil || cfg.Approval != config.ApproveAll || cfg.Language != "es" {
			t.Fatalf("pass %d config: %+v %v", pass, cfg, err)
		}
		if backup, err := os.ReadFile(config.Path() + ".bak"); err != nil || string(backup) != local {
			t.Fatalf("pass %d backup: %v %s\n%s", pass, err, backup, out)
		}
		if pass == 2 && !strings.Contains(out, i18n.T("bp.nothing")) {
			t.Fatalf("repeat: %s", out)
		}
	}
}
