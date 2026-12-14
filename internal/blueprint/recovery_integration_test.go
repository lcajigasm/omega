package blueprint

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/runner"
)

func TestPartialInventoryBootstrapRecovery(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	ctx := context.Background()
	file := filepath.Join(t.TempDir(), "machine.json")
	fake(t, "brew npm pipx", func(cmd string) runner.Result {
		switch {
		case strings.HasPrefix(cmd, "brew leaves"):
			return runner.Result{Output: "jq\n"}
		case strings.HasPrefix(cmd, "brew list"):
			return runner.Result{ExitCode: 1, TimedOut: true, Output: "incomplete"}
		case strings.HasPrefix(cmd, "npm list"):
			return runner.Result{Output: "/opt/lib/node_modules/typescript\n"}
		case strings.HasPrefix(cmd, "pipx list"):
			return runner.Result{Output: "ruff 1.0\nblack 2.0\n"}
		default:
			t.Fatalf("unexpected inventory command %q", cmd)
			return runner.Result{}
		}
	})
	if _, err := Export(ctx, file); err != nil {
		t.Fatal(err)
	}
	bp, err := Load(file)
	if err != nil {
		t.Fatal(err)
	}
	if len(bp.Casks) != 0 || len(bp.Unlisted) != 1 || !strings.Contains(bp.Unlisted[0], "brew list --cask: timed out") {
		t.Fatalf("partial inventory: %+v", bp)
	}
	local := config.Default()
	local.Approval = config.ApproveAll
	if err := local.Save(); err != nil {
		t.Fatal(err)
	}
	restored, kept := bp.RestoredConfig(local)
	if restored == nil || restored.Approval != local.Approval || len(kept) == 0 {
		t.Fatalf("local settings: %+v %v", restored, kept)
	}
	before, err := os.ReadFile(config.Path())
	if err != nil {
		t.Fatal(err)
	}
	locked := true
	ran := fake(t, "brew pipx", func(cmd string) runner.Result {
		if locked && strings.Contains(cmd, "ruff") {
			return runner.Result{ExitCode: 1, Output: "manager locked"}
		}
		return runner.Result{}
	})
	actions, skipped := bp.Plan()
	if len(skipped) != 1 || !strings.Contains(skipped[0], "npm is not installed") {
		t.Fatalf("missing manager: %v", skipped)
	}
	var log []string
	failed := Apply(ctx, actions, func(line string) { log = append(log, line) })
	want := []string{"brew install 'jq'", "pipx install 'ruff'", "pipx install 'black'"}
	if !slices.Equal(*ran, want) || len(failed) != 1 || failed[0].Command != want[1] || !strings.Contains(strings.Join(log, "\n"), "ruff failed") {
		t.Fatalf("ran %v failed %v log %v", *ran, failed, log)
	}
	locked = false
	*ran = nil
	if retry := Apply(ctx, failed, nil); len(retry) != 0 || !slices.Equal(*ran, want[1:2]) {
		t.Fatalf("retry ran %v failed %v", *ran, retry)
	}
	after, err := os.ReadFile(config.Path())
	if err != nil || string(after) != string(before) {
		t.Fatalf("local config changed: %v", err)
	}
}

func TestBootstrapFreshInventoryOnEveryRetry(t *testing.T) {
	bp := SystemBlueprint{Homebrew: []string{"jq", "jq"}, Casks: []string{"app"}, NpmGlobal: []string{"@scope/tool"}, PipxPackages: []string{"ruff", "black"}}
	installed := false
	locked := false
	fake(t, "brew npm pipx", func(cmd string) runner.Result {
		switch {
		case strings.HasPrefix(cmd, "brew list --formula"):
			if locked {
				return runner.Result{ExitCode: 1}
			}
			return runner.Result{Output: "jq\n"}
		case strings.HasPrefix(cmd, "brew list --cask"):
			return runner.Result{Output: "app"}
		case strings.HasPrefix(cmd, "npm list"):
			return runner.Result{Output: "/opt/lib/node_modules/@scope/tool"}
		case strings.HasPrefix(cmd, "pipx list"):
			if installed {
				return runner.Result{Output: "black 1.0\nruff 2.0"}
			}
			return runner.Result{Output: "black 1.0"}
		case strings.HasPrefix(cmd, "pipx install"):
			installed = true
			return runner.Result{}
		}
		t.Fatalf("unexpected command %s", cmd)
		return runner.Result{}
	})
	ctx := t.Context()
	a, _, err := bp.PlanMissing(ctx)
	if err != nil || len(a) != 1 || !strings.Contains(a[0].Command, "ruff") {
		t.Fatalf("%v %v", a, err)
	}
	if failed := Apply(ctx, a, nil); len(failed) > 0 {
		t.Fatal(failed)
	}
	a, _, err = bp.PlanMissing(ctx)
	if err != nil || len(a) != 0 {
		t.Fatalf("repeated install: %v %v", a, err)
	}
	locked = true
	if a, _, err = bp.PlanMissing(ctx); err == nil || len(a) != 0 {
		t.Fatal("failed probe should prevent unverified installs")
	}
}
