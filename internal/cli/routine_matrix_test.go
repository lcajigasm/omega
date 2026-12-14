package cli

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/appupdate"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/hardware"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/safety"
	"github.com/lcajigasm/omega/internal/steps"
	"github.com/lcajigasm/omega/internal/ui"
)

// Register changes the process-wide catalogue, including entries for other
// platforms. Keep the synthetic machine entirely inside a child test binary.
func TestRoutineInventory(t *testing.T) {
	if os.Getenv("OMEGA_TEST_INVENTORY") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestRoutineInventory$", "-test.v")
		cmd.Env = append(os.Environ(), "OMEGA_TEST_INVENTORY=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	isolate(t, nil)
	t.Setenv("OMEGA_SCHEDULED", "")
	i18n.Init("en")
	scanInstalledApps = func(context.Context, appupdate.Options) appupdate.Report { return appupdate.Report{} }
	batteryInfo = func(context.Context) (*hardware.BatteryHealth, error) { return nil, nil }
	for _, s := range steps.All {
		s.Detect = func() bool { return false }
		steps.Register(s)
	}
	ids := []string{"trash", "thumbnail-cache", "temp-files"}
	commands := []string{"echo accepted", "echo forbidden", "echo approval"}
	for i, id := range ids {
		steps.Register(steps.Step{ID: id, OS: goos, Name: id, Command: commands[i], Category: steps.Clean, Risk: safety.Normal, AlwaysConfirm: i == 2})
	}
	cfg := writePolicy(t, "deny_substrings = [\"forbidden\"]\n")
	if err := config.SaveNamedRoutine(config.DefaultRoutine, config.Routine{Steps: ids}); err != nil {
		t.Fatal(err)
	}
	for _, task := range []string{agent.TaskQuick, agent.TaskFull, taskCustom} {
		t.Run(task, func(t *testing.T) {
			for _, dry := range []bool{true, false} {
				d, ran, asked, out := newDet(runFlags{yes: true, dryRun: dry}, true, false)
				d.cfg = cfg
				if err := d.run(context.Background(), task); err != nil {
					t.Fatal(err)
				}
				if d.failed == 0 || strings.Contains(out.String(), commands[1]) {
					t.Fatalf("denial: %s", out)
				}
				expect := commands[:1]
				if task == agent.TaskQuick {
					expect = nil
				}
				if dry {
					if len(*ran) != 0 || *asked != 0 || strings.Contains(out.String(), commands[0]) != (len(expect) > 0) || !strings.Contains(out.String(), commands[2]) {
						t.Fatalf("preview ran %v, asked %d: %s", *ran, *asked, out)
					}
				} else if !slices.Equal(*ran, expect) || *asked != 1 {
					t.Fatalf("ran %v, asked %d: %s", *ran, *asked, out)
				}
			}
		})
	}
	t.Run("care", func(t *testing.T) {
		out, err := execRoot(t, "care", "--yes", "--no-ai")
		if err != nil || !strings.Contains(out, i18n.T("care.skipped_run")) || strings.Contains(out, i18n.T("care.running_quick")) {
			t.Fatalf("%v: %s", err, out)
		}
	})
	for _, sc := range []suiteConfig{magicSuiteConfig(), ultraSuiteConfig()} {
		name := "ultra"
		if sc.magic {
			name = "magic"
		}
		t.Run(name, func(t *testing.T) {
			p := agent.NewPlan()
			for i, id := range ids {
				p.Actions = append(p.Actions, agent.PlannedAction{ID: id, Title: id, Stage: agent.TaskClean, Steps: []agent.PlanStep{{Tool: "run_command", Show: commands[i], Input: map[string]any{"command": commands[i], "reason": "fixture"}}}})
			}
			if err := p.Save(); err != nil {
				t.Fatal(err)
			}
			planScreen = func(bool) bool { return true }
			runPilot = func(info ui.PilotInfo, stages []ui.GuideStage, run ui.StageRunner) ([]ui.StageResult, []string, error) {
				if info.Magic != sc.magic || len(stages) != 1 || stages[0].What != ids[0] {
					t.Fatalf("unexpected execution: %+v", stages)
				}
				return nil, nil, run(stages[0].ID, io.Discard)
			}
			for _, phase := range []string{"cancel", "preview", "apply", "resume"} {
				var out bytes.Buffer
				called := false
				reviewPlan = func(info ui.PlanReviewInfo, acts []agent.PlannedAction) ([]string, bool, error) {
					called = true
					var shown []string
					for _, a := range acts {
						shown = append(shown, a.Steps[0].Show)
					}
					want := commands
					if phase == "resume" {
						want = commands[1:]
					}
					if info.Magic != sc.magic || !slices.Equal(shown, want) {
						t.Fatalf("%s shown %v", phase, shown)
					}
					return ids[:1], phase != "cancel" && phase != "resume", nil
				}
				if err := reviewSuite(&out, runFlags{demo: true, noAI: true, dryRun: phase == "preview"}, sc); err != nil || !called {
					t.Fatalf("%s: %v %s", phase, err, &out)
				}
				if phase == "preview" && (!strings.Contains(out.String(), commands[0]) || strings.Contains(out.String(), commands[2])) {
					t.Fatal(out.String())
				}
				saved, err := agent.LoadPlan()
				if err != nil {
					t.Fatal(err)
				}
				for i, a := range saved.List() {
					want := agent.ActionPlanned
					if i == 0 && (phase == "apply" || phase == "resume") {
						want = agent.ActionDone
					}
					if a.Status != want {
						t.Fatalf("%s: %+v", phase, a)
					}
				}
			}
		})
	}
	t.Run("update", testManagerInventory)
}
