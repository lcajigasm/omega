package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/safety"
	"github.com/lcajigasm/omega/internal/steps"
)

func TestReviewedUpdate(t *testing.T) {
	step, ok := steps.Find("brew")
	if !ok {
		t.Skip("no Homebrew catalogue")
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "brew"), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	const inventory = "git (1) < 2"
	for _, tc := range []struct {
		name, initial, after string
		calls                int
		fail                 bool
	}{
		{"verified", inventory, "", 3, false}, {"changed", "make (1) < 2", "", 1, true}, {"partial", inventory, inventory, 3, true}, {"gone", "", "", 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			d, ran := journalDet(t, t.TempDir(), false, func(_ context.Context, cmd string) runner.Result {
				calls++
				if calls == 1 {
					return runner.Result{Output: tc.initial}
				}
				if calls == 2 && cmd != step.Command {
					t.Error("wrong operation")
				}
				if calls == 3 {
					return runner.Result{Output: tc.after}
				}
				return runner.Result{}
			})
			d.report.StepsRun = []StepRunRecord{{ID: "brew-outdated", Success: true, Output: inventory}}
			r := &ReviewResult{Findings: []finding{{checkID: "brew-outdated", Votes: []string{"one"}}}}
			pending := d.offerUpdates(r)
			f := r.Findings[0]
			if f.Ticket == "" || f.Command != step.Command {
				t.Fatalf("no offer: available=%v risk=%v always=%v sudo=%v", step.Available(), safety.Classify(step.Command), safety.AlwaysConfirm(step.Command), sudoWord.MatchString(step.Command))
			}
			d.report = &DeterministicReport{}
			msg, err := d.applyReviewed(t.Context(), pending[f.Ticket])
			if (err != nil) != tc.fail || len(*ran) != tc.calls {
				t.Fatalf("calls=%d msg=%s err=%v", len(*ran), msg, err)
			}
			if !tc.fail && (!d.report.StepsRun[0].Verified || !strings.Contains(msg, "applied")) {
				t.Fatal(msg)
			}
		})
	}
}
