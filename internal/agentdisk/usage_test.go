package agentdisk

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lcajigasm/omega/internal/deepclean"
)

func TestScanTranscriptsAndWorktrees(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir on Windows
	claude := filepath.Join(home, ".claude")
	projects := filepath.Join(claude, "projects")
	if err := os.MkdirAll(projects, 0o755); err != nil {
		t.Fatal(err)
	}
	const payload = "0123456789"
	if err := os.WriteFile(filepath.Join(projects, "a.jsonl"), []byte(payload), 0o644); err != nil {
		t.Fatal(err)
	}
	wt := filepath.Join(claude, "worktrees", "feat")
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wt, "f.txt"), []byte(payload), 0o644); err != nil {
		t.Fatal(err)
	}
	if deepclean.WorktreeAgentID(wt) != "claude" {
		t.Fatalf("worktree owner want claude")
	}
	// Worktrees need git; transcripts should show without repos.
	r := Scan(t.Context())
	var cl *Agent
	for i := range r.Agents {
		if r.Agents[i].ID == "claude" {
			cl = &r.Agents[i]
			break
		}
	}
	if cl == nil {
		t.Fatal("no claude row")
	}
	if cl.B.Transcripts < int64(len(payload)) {
		t.Fatalf("transcripts %d, want at least %d", cl.B.Transcripts, len(payload))
	}
}
