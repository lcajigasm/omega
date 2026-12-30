package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/llm"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/safety"
	"github.com/lcajigasm/omega/internal/secrets"
	"github.com/lcajigasm/omega/internal/steps"
)

type ballot string

func (ballot) SetModel(string) {}
func (b ballot) Send(_ context.Context, _ string, _ []llm.ToolResult) (*llm.Reply, error) {
	return &llm.Reply{Text: string(b)}, nil
}
func TestReviewVotes(t *testing.T) {
	actions := findings(&DeterministicReport{StepsRun: []StepRunRecord{{ID: "disk", Output: "private"}, {ID: "brew-outdated", Success: true, Output: "git (2.44.0) < 2.45.0"}}})
	if len(actions) != 2 || strings.Contains(fmt.Sprint(actions), "private") {
		t.Fatal(actions)
	}
	panel := []reviewer{{"one", ballot("[1]")}, {"two", ballot("[0,1]")}, {"three", ballot("[1,1]")}, {"four", ballot("[null]")}}
	r, err := reviewFindings(t.Context(), panel, actions, "")
	if err != nil || len(r.Failed) != 2 || len(r.Findings[0].Votes) != 2 || r.Findings[0].Action != actions[1].Action {
		t.Fatal(r, err)
	}
	for _, bad := range []ballot{"null", "[2]", "[-1]", "free text"} {
		if _, err := reviewFindings(t.Context(), []reviewer{{"bad", bad}}, actions, ""); err == nil {
			t.Fatal(bad)
		}
	}
	if _, err := reviewFindings(t.Context(), []reviewer{{"empty", ballot("[]")}}, actions, ""); err != nil {
		t.Fatal(err)
	}
}
func TestReviewerSlots(t *testing.T) {
	t.Setenv("OMEGA_OPENAI_API_KEY_TEST", "")
	if _, err := newPanel(config.Default(), []string{"openai:model@TEST"}); err == nil {
		t.Fatal("missing slot silently fell back")
	}
	for _, args := range [][]string{{"analyze", "--no-ai", "--reviewer", "openai:model"}, {"analyze", "--reviewer", "bad"}} {
		if _, err := execRoot(t, args...); err == nil {
			t.Fatal(args)
		}
	}
}
func TestRecentStepContext(t *testing.T) {
	isolateConfig(t)
	s := localSample{Task: "analyze", Machine: machineID(), Profile: "dev", Started: time.Now(), Steps: []stepOutcome{{ID: "disk", Failed: true}, {ID: "disk"}, {ID: "injected"}}}
	if err := updateSamples(&s, 0); err != nil {
		t.Fatal(err)
	}
	got := recentEvidence("dev")
	if !strings.Contains(got, "disk failed=false") || strings.Contains(got, "injected") || strings.Contains(got, "failed=true") || recentEvidence("other") != "" {
		t.Fatal(got)
	}
	out, err := execRoot(t, "history", "--steps", "--task", "analyze")
	if err != nil || !strings.Contains(out, "disk") {
		t.Fatal(err, out)
	}
}
func TestParallelChecksOrder(t *testing.T) {
	ready := make(chan string, 2)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	release := make(chan struct{})
	d := detRun{cfg: config.Default(), exec: func(ctx context.Context, cmd string, _ time.Duration, _ func(string)) runner.Result {
		ready <- cmd
		select {
		case <-release:
		case <-ctx.Done():
		}
		return runner.Result{Output: cmd}
	}}
	go func() {
		for range 2 {
			select {
			case <-ready:
			case <-ctx.Done():
				return
			}
		}
		close(release)
	}()
	var catalogue []steps.Step
	for _, id := range []string{"disk", "brew-outdated", "brew-doctor"} {
		catalogue = append(catalogue, steps.Step{ID: id, Category: steps.Check, Risk: safety.Safe, Command: id})
	}
	got := d.parallelChecks(ctx, catalogue)
	if ctx.Err() != nil || len(got) != 3 {
		t.Fatal(ctx.Err(), got)
	}
	for i, c := range got {
		if c.record.Output != catalogue[i].ID {
			t.Fatal(got)
		}
	}
}

func TestReviewEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil || !strings.Contains(string(b), "brew-outdated") || strings.Contains(string(b), "private-package") || strings.Contains(string(b), "\"tools\"") {
			t.Error("unexpected review payload")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"[0]"},"finish_reason":"stop"}]}`)
	}))
	defer server.Close()
	cfg := config.Default()
	cfg.Providers = map[string]config.ProviderConfig{"custom": {BaseURL: server.URL}}
	t.Setenv("OMEGA_CUSTOM_API_KEY_FIRST", "test-fixture-first")
	t.Setenv("OMEGA_CUSTOM_API_KEY_SECOND", "test-fixture-second")
	panel, err := newPanel(cfg, []string{"custom:model-a@FIRST", "custom:model-b@SECOND"})
	if err != nil {
		t.Fatal(err)
	}
	actions := findings(&DeterministicReport{StepsRun: []StepRunRecord{{ID: "brew-outdated", Success: true, Output: "private-package (1) < 2"}}})
	result, err := reviewFindings(t.Context(), panel, actions, "")
	if err != nil || len(result.Findings) != 1 || len(result.Findings[0].Votes) != 2 {
		t.Fatal(err, result)
	}
}

func TestReviewerMissingCredential(t *testing.T) {
	old := getKey
	t.Cleanup(func() { getKey = old })
	getKey = func(string) (string, secrets.Source, error) { return "", "", secrets.ErrNotFound }
	if _, err := newPanel(config.Default(), []string{"anthropic:test"}); !errors.Is(err, secrets.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestReviewerSharedKeyTiers(t *testing.T) {
	old := getKey
	t.Cleanup(func() { getKey = old })
	for _, provider := range []string{"openrouter", "opencode"} {
		t.Run(provider, func(t *testing.T) {
			calls := 0
			getKey = func(name string) (string, secrets.Source, error) {
				calls++
				if name != provider {
					t.Fatal(name)
				}
				return "fixture-review-key", "", nil
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer fixture-review-key" {
					t.Error("wrong credential")
				}
				fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"[0]"},"finish_reason":"stop"}]}`)
			}))
			defer server.Close()
			cfg := config.Default()
			cfg.Catalog = config.CatalogOff
			cfg.Providers = map[string]config.ProviderConfig{provider: {BaseURL: server.URL, FastModel: "model-a", SmartModel: "model-b"}}
			panel, err := newPanel(cfg, []string{provider + ":~fast", provider + ":~smart"})
			if err != nil || calls != 1 || len(panel) != 2 || panel[0].name != provider+":model-a" || panel[1].name != provider+":model-b" {
				t.Fatal(err, calls, panel)
			}
			result, err := reviewFindings(t.Context(), panel, []finding{{Action: "check"}}, "")
			if err != nil || len(result.Findings[0].Votes) != 2 {
				t.Fatal(err, result)
			}
			if _, err := newPanel(cfg, []string{provider + ":~fast", provider + ":model-a"}); err == nil {
				t.Fatal("duplicate accepted")
			}
		})
	}
}
