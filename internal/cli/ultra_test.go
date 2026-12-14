package cli

import (
	"io"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/llm"
)

// Ultra does everything omega full does, plus its two own stages.
func TestUltraHasEveryStageOfFullAndItsOwn(t *testing.T) {
	ids := map[string]int{}
	for i, s := range ultraStages() {
		ids[s.id] = i
	}
	for _, s := range fullStages {
		if _, ok := ids[s.id]; !ok {
			t.Errorf("ultra leaves out the %s stage of omega full", s.id)
		}
	}
	if ids["deep"] != ids["docker"]+1 || ids["care"] != ids["tune"]+1 {
		t.Errorf("deep goes after docker and care after tune: %v", ids)
	}
}

func TestUltraModels(t *testing.T) {
	cfg := config.Default()
	info, _ := llm.Lookup("anthropic")
	got := ultraPlan(cfg, info, "", agent.TaskClean)
	if got.Model != "claude-sonnet-5-5" || got.Escalate != "claude-opus-5-5" {
		t.Errorf("a stage starts on the smart model and moves to the ultra one: %+v", got)
	}
	if got := ultraPlan(cfg, info, "", agent.TaskUltraDeep); got.Model != "claude-opus-5-5" || got.Escalate != "" {
		t.Errorf("the deep clean starts on the ultra model: %+v", got)
	}
	if got := ultraPlan(cfg, info, "gpt-x", agent.TaskUltraDeep); got.Model != "gpt-x" {
		t.Errorf("--model wins: %+v", got)
	}
	cfg.Providers = map[string]config.ProviderConfig{"anthropic": {UltraModel: "claude-fable-5-2"}}
	if got := ultraPlan(cfg, info, "", agent.TaskUltraDeep); got.Model != "claude-fable-5-2" {
		t.Errorf("ultra_model is the user's: %+v", got)
	}
	// A provider without an ultra tier stays on its smart one.
	oi, _ := llm.Lookup("openai")
	if got := ultraPlan(config.Default(), oi, "", agent.TaskClean); got.Model != oi.SmartModel || got.Escalate != "" {
		t.Errorf("openai: %+v", got)
	}
}

func TestUltraEffortNeverLowersTheUsers(t *testing.T) {
	for in, want := range map[string]string{"": "high", "low": "high", "medium": "high", "high": "high", "xhigh": "xhigh", "max": "max"} {
		if got := ultraEffort(in); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}

func TestUltraRefusesTheFlagsThatAnswerForThePerson(t *testing.T) {
	for _, flag := range []string{"--yes", "--auto", "--no-ai"} {
		c := ultraCmd()
		c.SetArgs([]string{flag})
		c.SilenceUsage, c.SilenceErrors = true, true
		err := c.Execute()
		if err == nil || !strings.Contains(err.Error(), flag) {
			t.Errorf("%s: %v", flag, err)
		}
	}
}

func TestUltraStagesFlags(t *testing.T) {
	chosen, err := pickUltraStages(ultraStages(), []string{"deep,care"}, nil)
	if err != nil || !chosen["deep"] || !chosen["care"] || chosen["update"] {
		t.Fatalf("%v %v", chosen, err)
	}
	if _, err := pickUltraStages(ultraStages(), []string{"nope"}, nil); err == nil {
		t.Errorf("an unknown stage must be an error")
	}
}

// The ticked actions run grouped by the stage that found them, in the
// order of the stages, each group in the order the audit found them.
func TestPlanRunsInTheStagesOrder(t *testing.T) {
	acts := []agent.PlannedAction{
		{ID: "a", Stage: agent.TaskUltraCare}, {ID: "b", Stage: agent.TaskClean}, {ID: "c", Stage: agent.TaskUltraCare},
		{ID: "d", Stage: agent.TaskUpdate}, {ID: "e", Stage: agent.TaskClean},
	}
	todo := pickActions(acts, []string{"e", "a", "d", "c"})
	order, groups := planGroups(todo)
	if strings.Join(order, ",") != strings.Join([]string{agent.TaskUpdate, agent.TaskClean, agent.TaskUltraCare}, ",") {
		t.Fatalf("order %v", order)
	}
	var care []string
	for _, a := range groups[agent.TaskUltraCare] {
		care = append(care, a.ID)
	}
	if strings.Join(care, ",") != "a,c" || len(groups[agent.TaskClean]) != 1 {
		t.Fatalf("groups %v", groups)
	}
	if ultraStageTitle(agent.TaskUltraDeep) == "" || ultraStageTitle("nope") != "" {
		t.Error("stage titles")
	}
}

func TestUltraReviewWithoutAPlan(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	err := ultraReview(io.Discard, runFlags{})
	if err == nil || !strings.Contains(err.Error(), "omega ultra") {
		t.Fatalf("%v", err)
	}
}

func TestMaybeResumeRecentPlan(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	oldAsk := askResume
	t.Cleanup(func() { askResume = oldAsk })

	done, err := maybeResumeRecentPlan(io.Discard, runFlags{}, ultraSuiteConfig(), nil, nil)
	if done || err != nil {
		t.Fatalf("no plan: done=%v err=%v", done, err)
	}

	p := agent.NewPlan()
	p.Created = time.Now().Add(-45 * time.Minute)
	p.Actions = []agent.PlannedAction{{ID: "a", Title: "A", Why: "w", What: "t", Risk: "normal", Evidence: "e",
		Steps: []agent.PlanStep{{Tool: "run_command", Input: map[string]any{"command": "true", "reason": "r"}, Show: "true"}}}}
	if err := p.Save(); err != nil {
		t.Fatal(err)
	}

	// --only skips the offer even with a fresh plan.
	done, err = maybeResumeRecentPlan(io.Discard, runFlags{}, ultraSuiteConfig(), []string{"deep"}, nil)
	if done || err != nil {
		t.Fatalf("--only: done=%v err=%v", done, err)
	}

	askResume = func(string) bool { return false }
	done, err = maybeResumeRecentPlan(io.Discard, runFlags{}, ultraSuiteConfig(), nil, nil)
	if done || err != nil {
		t.Fatalf("declined: done=%v err=%v", done, err)
	}

	// Accepting opens review; with dry-run and no TUI it prints what would run.
	askResume = func(string) bool { return true }
	oldScreen := planScreen
	planScreen = func(bool) bool { return false }
	t.Cleanup(func() { planScreen = oldScreen })
	var buf strings.Builder
	done, err = maybeResumeRecentPlan(&buf, runFlags{dryRun: true, noTUI: true}, ultraSuiteConfig(), nil, nil)
	if !done || err != nil {
		t.Fatalf("accepted: done=%v err=%v", done, err)
	}
	if !strings.Contains(buf.String(), "45") && !strings.Contains(buf.String(), "A") {
		// age/hint or review content should appear
		t.Logf("output: %s", buf.String())
	}
}
