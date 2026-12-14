package feedback

import (
	"strings"
	"testing"
	"time"
)

func TestShouldAsk(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	out := Outcome{Command: "omega ultra", Done: 0, Failed: 2, Total: 2, Version: "v0.47.3"}

	if ShouldAsk("off", out, now) {
		t.Fatal("off must never ask")
	}
	// First few suite ends stay quiet even when interesting.
	for i := 0; i < minRuns; i++ {
		if ShouldAsk("ask", out, now) {
			t.Fatalf("run %d should still be quiet", i+1)
		}
	}
	if !ShouldAsk("", out, now) {
		t.Fatal("after minRuns, a failed plan should ask")
	}
	_ = MarkAsked(now)
	if ShouldAsk("ask", out, now.Add(time.Hour)) {
		t.Fatal("cooldown after ask")
	}
	if !ShouldAsk("ask", out, now.Add(cooldown+time.Hour)) {
		t.Fatal("after cooldown, ask again")
	}
}

func TestIssueURLScrubsHome(t *testing.T) {
	u := IssueURL(Outcome{
		Command: "omega magic /Users/someone/secret",
		Task:    "ultra-plan",
		Version: "v1",
		Done:    1, Failed: 1, Total: 2,
	})
	if !strings.HasPrefix(u, issuesNew+"?") {
		t.Fatalf("url: %s", u)
	}
	if strings.Contains(u, "/Users/someone") {
		t.Fatalf("home path leaked: %s", u)
	}
	if !strings.Contains(u, "feedback") || !strings.Contains(u, "done") {
		t.Fatalf("missing label or tally: %s", u)
	}
}

func TestEnabled(t *testing.T) {
	if !Enabled("") || !Enabled("ask") || Enabled("off") || Enabled("on") {
		t.Fatal("Enabled")
	}
}
