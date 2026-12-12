package cli

import (
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/deepclean"
)

func TestWorktreeRemoveHintNeverUsesForceFlag(t *testing.T) {
	safe := deepclean.Finding{
		Verdict: deepclean.Safe,
		Kind:    deepclean.KindWorktree,
		Path:    "/Users/me/proj/.claude/worktrees/wt",
		Repo:    "/Users/me/proj",
	}
	hint := worktreeRemoveHint(safe)
	if !strings.Contains(hint, "git worktree remove") {
		t.Fatalf("hint: %q", hint)
	}
	if !strings.Contains(hint, "never --force") {
		t.Fatalf("must warn against --force: %q", hint)
	}
}

func TestWorktreeRowSafeToDropMatchesVerdict(t *testing.T) {
	report := deepclean.Report{Findings: []deepclean.Finding{
		{Kind: deepclean.KindWorktree, Path: "/a", Verdict: deepclean.Safe, Ref: "feature"},
		{Kind: deepclean.KindWorktree, Path: "/b", Verdict: deepclean.Keep, Ref: "main"},
	}}
	rows := worktreeRows(report)
	if len(rows) != 2 || !rows[0].SafeToDrop || rows[1].SafeToDrop {
		t.Fatalf("safe_to_drop: %+v", rows)
	}
}
