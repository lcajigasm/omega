package macrun

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/appupdate"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/steps"
)

func TestOwnershipGuard(t *testing.T) {
	cmds := map[string]string{}
	for _, s := range steps.For("darwin") {
		cmds[s.ID] = s.Command
	}
	for _, id := range []string{"brew", "brew-greedy", "mas"} {
		t.Run(id, func(t *testing.T) {
			var got string
			conflict := true
			guarded := guardManagers(func(_ context.Context, cmd string, _ time.Duration, _ func(string)) runner.Result {
				got = cmd
				return runner.Result{}
			}, func(_ context.Context, o appupdate.Options) appupdate.Report {
				if !o.OwnershipOnly || !o.DryRun {
					t.Fatal(o)
				}
				if !conflict {
					return appupdate.Report{}
				}
				return appupdate.Report{Apps: []appupdate.Ownership{{Owner: "choose manually", Evidence: []string{"homebrew", "app-store"}}}}
			})
			r := guarded(context.Background(), cmds[id], time.Second, nil)
			if r.ExitCode != 2 || id == "brew" && (!strings.Contains(got, "brew upgrade --formula") || strings.Contains(got, "--cask")) || id != "brew" && got != "" {
				t.Fatal(id, r, got)
			}
			conflict = false
			if r := guarded(context.Background(), cmds[id], time.Second, nil); r.ExitCode != 0 || got != cmds[id] {
				t.Fatal(id, r)
			}
		})
	}
}
