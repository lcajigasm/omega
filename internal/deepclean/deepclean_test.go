package deepclean

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/quarantine"
)

func TestAgentScratchNames(t *testing.T) {
	for _, name := range []string{".claude-run.json", ".claude-run-3.json", "PLAN.md", ".pr-body.md", ".pr-body2.md",
		".pr-body-master.md", ".issue-body.md", ".review.diff", ".review2.diff", ".spec-2495.md", "wt-10316.codex.txt",
		"wt-2622-canary.codex1.txt", ".codex-review-07c37840ba.txt", ".aider.chat.history.md"} {
		if !IsAgentScratch(name) {
			t.Errorf("%s is an agent's file", name)
		}
	}
	for _, name := range []string{"README.md", "main.go", "plan.go", "notes.md", "CHANGELOG.md", ".env", "review.go", ".c2899.md"} {
		if IsAgentScratch(name) {
			t.Errorf("%s may be the user's: it is not an agent's file", name)
		}
	}
}

func TestParseStatusSplitsWhoseFilesTheyAre(t *testing.T) {
	ch := parseStatus(" M src/a.go\x00?? PLAN.md\x00?? notes/\x00A  b.go\x00?? .claude-run.json\x00!! dist/\x00")
	if strings.Join(ch.tracked, ",") != "src/a.go,b.go" || strings.Join(ch.scratch, ",") != "PLAN.md,.claude-run.json" ||
		strings.Join(ch.others, ",") != "notes/" {
		t.Fatalf("got %+v", ch)
	}
}

func TestWorktreeAgentID(t *testing.T) {
	cases := map[string]string{
		filepath.Join("/home/u", ".claude", "worktrees", "a"): "claude",
		"/tmp/.cursor/worktrees/x":                            "cursor",
	}
	for p, want := range cases {
		if got := WorktreeAgentID(p); got != want {
			t.Errorf("%q: got %q want %q", p, got, want)
		}
	}
}

func TestParseWorktrees(t *testing.T) {
	out := "worktree /r\nHEAD aaa\nbranch refs/heads/main\n\nworktree /r/wt\nHEAD bbb\ndetached\nlocked\n\nworktree /gone\nHEAD ccc\nbranch refs/heads/x\nprunable gitdir file points to non-existent location\n"
	wts := parseWorktrees(out)
	if len(wts) != 3 || wts[0].branch != "main" || wts[1].branch != "" || !wts[1].locked || !wts[2].prunable {
		t.Fatalf("got %+v", wts)
	}
}

// repo makes a repository with one commit pushed to a bare origin.
func repo(t *testing.T) (string, func(dir string, args ...string) string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	base, _ := filepath.EvalSymlinks(t.TempDir())
	run := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t",
			"GIT_COMMITTER_EMAIL=t@t", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	origin := filepath.Join(base, "origin.git")
	main := filepath.Join(base, "work", "app")
	os.MkdirAll(main, 0o755)
	run(base, "init", "-q", "--bare", "-b", "main", origin)
	run(main, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(main, "a.txt"), []byte("a\n"), 0o644)
	run(main, "add", ".")
	run(main, "commit", "-q", "-m", "one")
	run(main, "remote", "add", "origin", origin)
	run(main, "push", "-q", "-u", "origin", "main")
	run(main, "remote", "set-head", "origin", "main")
	return main, run
}

func fakeEnv(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	oldBusy, oldSelf, oldClock, oldTrash, oldJournal := busyDirs, selfDir, clock, trash, openJournal
	busyDirs = func(context.Context) []string { return nil }
	selfDir = func() string { return "/nowhere" }
	// The commits were made a minute ago: look from a week later, so
	// they are not "recent work".
	later := time.Now().Add(7 * 24 * time.Hour)
	clock = func() time.Time { return later }
	trash = func(p string) (string, error) { return "", os.Remove(p) }
	// Keep Apply hermetic: do not write a real quarantine journal.
	openJournal = func() (*quarantine.Journal, error) { return nil, nil }
	t.Cleanup(func() {
		busyDirs, selfDir, clock, trash, openJournal = oldBusy, oldSelf, oldClock, oldTrash, oldJournal
	})
}

func scan(t *testing.T, main string) Report {
	t.Helper()
	return Scan(context.Background(), Options{Roots: []string{filepath.Dir(main)}, Repos: []string{main}, Now: clock()})
}

func finding(t *testing.T, r Report, path string) Finding {
	t.Helper()
	for _, f := range r.Findings {
		if f.Path == path {
			return f
		}
	}
	t.Fatalf("no finding for %s in %+v", path, r.Findings)
	return Finding{}
}

func TestAWorktreeWithOnlyTheAgentsFilesIsSafeAndGoesKeepingItsBranch(t *testing.T) {
	fakeEnv(t)
	main, run := repo(t)
	wt := filepath.Join(filepath.Dir(main), ".claude", "worktrees", "feature")
	run(main, "worktree", "add", "-q", "-b", "feature", wt)
	run(wt, "push", "-q", "-u", "origin", "feature")
	os.WriteFile(filepath.Join(wt, "PLAN.md"), []byte("plan"), 0o644)
	os.WriteFile(filepath.Join(wt, ".claude-run.json"), []byte("{}"), 0o644)

	f := finding(t, scan(t, main), wt)
	if f.Verdict != Safe || f.Owner != "Claude Code" || len(f.Rescue) != 0 {
		t.Fatalf("got %+v", f)
	}
	res, err := Apply(context.Background(), f)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(wt); !os.IsNotExist(err) {
		t.Errorf("the worktree is still there")
	}
	if res.Rescued != "" {
		t.Errorf("nothing needed rescuing, got %s", res.Rescued)
	}
	if run(main, "branch", "--list", "feature") == "" {
		t.Errorf("the branch went with the worktree")
	}
}

func TestAWorktreeWithWorkHasItSavedFirst(t *testing.T) {
	fakeEnv(t)
	main, run := repo(t)
	wt := filepath.Join(filepath.Dir(main), "wt-fix")
	run(main, "worktree", "add", "-q", "-b", "fix", wt)
	os.WriteFile(filepath.Join(wt, "a.txt"), []byte("changed\n"), 0o644)
	os.MkdirAll(filepath.Join(wt, "notes"), 0o755)
	os.WriteFile(filepath.Join(wt, "notes", "idea.txt"), []byte("mine"), 0o644)

	f := finding(t, scan(t, main), wt)
	if f.Verdict != Review || f.Remote == nil || strings.Join(f.Remote.FilesOnlyHere, ",") != "a.txt,notes/idea.txt" {
		t.Fatalf("got %+v", f)
	}
	res, err := Apply(context.Background(), f)
	if err != nil {
		t.Fatal(err)
	}
	patch, err := os.ReadFile(filepath.Join(res.Rescued, "changes.patch"))
	if err != nil || !strings.Contains(string(patch), "+changed") {
		t.Errorf("the patch was not kept: %v %q", err, patch)
	}
	if b, err := os.ReadFile(filepath.Join(res.Rescued, "files", "notes", "idea.txt")); err != nil || string(b) != "mine" {
		t.Errorf("the untracked file was not copied: %v", err)
	}
}

func TestACommitOnNoBranchGetsOne(t *testing.T) {
	fakeEnv(t)
	main, run := repo(t)
	wt := filepath.Join(filepath.Dir(main), "wt-detached")
	run(main, "worktree", "add", "-q", "--detach", wt)
	os.WriteFile(filepath.Join(wt, "b.txt"), []byte("b\n"), 0o644)
	run(wt, "add", ".")
	run(wt, "commit", "-q", "-m", "lost")
	head := run(wt, "rev-parse", "HEAD")

	f := finding(t, scan(t, main), wt)
	if f.Verdict != Review {
		t.Fatalf("got %+v", f)
	}
	if _, err := Apply(context.Background(), f); err != nil {
		t.Fatal(err)
	}
	if got := run(main, "rev-parse", "omega/rescued/wt-detached"); got != head {
		t.Errorf("rescue branch points to %s, want %s", got, head)
	}
}

func TestApplyRefusesWhatChangedSinceTheScan(t *testing.T) {
	fakeEnv(t)
	main, run := repo(t)
	wt := filepath.Join(filepath.Dir(main), "wt-busy")
	run(main, "worktree", "add", "-q", "-b", "busy", wt)
	run(wt, "push", "-q", "-u", "origin", "busy")
	f := finding(t, scan(t, main), wt)
	if f.Verdict != Safe {
		t.Fatalf("got %+v", f)
	}
	// Somebody starts working in it after the scan.
	os.WriteFile(filepath.Join(wt, "a.txt"), []byte("new work\n"), 0o644)
	if _, err := Apply(context.Background(), f); err == nil || !strings.Contains(err.Error(), "changed since") {
		t.Fatalf("want a refusal, got %v", err)
	}
	if _, err := os.Stat(wt); err != nil {
		t.Errorf("the worktree was removed: %v", err)
	}
}

func TestAWorktreeInUseOrOmegasOwnIsKept(t *testing.T) {
	fakeEnv(t)
	main, run := repo(t)
	wt := filepath.Join(filepath.Dir(main), "wt-open")
	run(main, "worktree", "add", "-q", "-b", "open", wt)
	busyDirs = func(context.Context) []string { return []string{filepath.Join(wt, "src")} }
	f := finding(t, scan(t, main), wt)
	if f.Verdict != Keep {
		t.Fatalf("a worktree a process works in must be kept, got %+v", f)
	}
	if _, err := Apply(context.Background(), f); err == nil {
		t.Errorf("a kept finding was removed")
	}
	busyDirs = func(context.Context) []string { return nil }
	selfDir = func() string { return wt }
	if f := finding(t, scan(t, main), wt); f.Verdict != Keep {
		t.Fatalf("omega's own folder must be kept, got %+v", f)
	}
}

func TestRecentWorkIsOnlyForReview(t *testing.T) {
	fakeEnv(t)
	clock = time.Now
	main, run := repo(t)
	wt := filepath.Join(filepath.Dir(main), "wt-today")
	run(main, "worktree", "add", "-q", "-b", "today", wt)
	run(wt, "push", "-q", "-u", "origin", "today")
	if f := finding(t, scan(t, main), wt); f.Verdict != Review {
		t.Fatalf("a worktree committed to today is not safe to remove, got %+v", f)
	}
}

func TestLooseAgentFilesGoToTheTrash(t *testing.T) {
	fakeEnv(t)
	root, _ := filepath.EvalSymlinks(t.TempDir())
	dir := filepath.Join(root, "company")
	os.MkdirAll(dir, 0o755)
	old := clock().Add(-10 * 24 * time.Hour)
	for _, n := range []string{"wt-1.codex.txt", "wt-2.codex1.txt", "budget.txt"} {
		p := filepath.Join(dir, n)
		os.WriteFile(p, []byte("x"), 0o644)
		os.Chtimes(p, old, old)
	}
	r := Scan(context.Background(), Options{Roots: []string{root}, Now: clock()})
	f := finding(t, r, dir)
	if f.Kind != KindAgentScratch || f.Verdict != Safe || f.Owner != "Codex" {
		t.Fatalf("got %+v", f)
	}
	if _, err := Apply(context.Background(), f); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "budget.txt")); err != nil {
		t.Errorf("the user's file went too")
	}
	if _, err := os.Stat(filepath.Join(dir, "wt-1.codex.txt")); !os.IsNotExist(err) {
		t.Errorf("the agent's file is still there")
	}
}

func TestDockerSizes(t *testing.T) {
	for in, want := range map[string]int64{"119.5MB": 119_500_000, "2GB": 2_000_000_000, "0B": 0, "512kB": 512_000, "junk": 0} {
		if got := ParseSize(in); got != want {
			t.Errorf("%s: got %d want %d", in, got, want)
		}
	}
}

func TestStaleWorktreeWithDeletedRemoteBranchAndDSStoreIsSafe(t *testing.T) {
	fakeEnv(t)
	// Look from 20 days later so the worktree is stale (> 14d).
	later := time.Now().Add(20 * 24 * time.Hour)
	clock = func() time.Time { return later }

	main, run := repo(t)
	wt := filepath.Join(filepath.Dir(main), ".claude", "worktrees", "squash-pr")
	run(main, "worktree", "add", "-q", "-b", "squash-pr", wt)
	os.WriteFile(filepath.Join(wt, "feat.txt"), []byte("feat\n"), 0o644)
	run(wt, "add", "feat.txt")
	run(wt, "commit", "-q", "-m", "feat")
	run(wt, "push", "-q", "-u", "origin", "squash-pr")
	// Simulate GitHub deleting the remote branch after squash-merge.
	run(main, "push", "-q", "origin", "--delete", "squash-pr")
	// Leave a .DS_Store untracked inside the worktree.
	os.WriteFile(filepath.Join(wt, ".DS_Store"), []byte("junk"), 0o644)

	f := finding(t, scan(t, main), wt)
	if f.Verdict != Safe {
		t.Fatalf("expected Safe for stale worktree with deleted remote branch and only .DS_Store, got %+v", f)
	}
}

func TestScanDockerAgeAwareContainersAndBuildCache(t *testing.T) {
	fakeEnv(t)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	oldCmd := command
	t.Cleanup(func() { command = oldCmd })

	var prunedArgs []string
	command = func(_ context.Context, _ string, name string, args ...string) (string, error) {
		if name != "docker" {
			return "", nil
		}
		key := strings.Join(args[:min(2, len(args))], " ")
		switch key {
		case "info --format":
			return "27.0.0\n", nil
		case "ps -a":
			return "c-recent\nc-old-tiny\nc-old-big\nc-dead\n", nil
		case "container inspect":
			return strings.Join([]string{
				"c-recent\timg1\texited\t/recent\t" + now.Add(-2*time.Hour).Format(time.RFC3339Nano) + "\t0\tnginx:latest\t" + now.Add(-3*time.Hour).Format(time.RFC3339Nano),
				"c-old-tiny\timg1\texited\t/old-tiny\t" + now.Add(-20*24*time.Hour).Format(time.RFC3339Nano) + "\t4096\tnginx:latest\t" + now.Add(-21*24*time.Hour).Format(time.RFC3339Nano),
				"c-old-big\timg1\texited\t/old-big\t" + now.Add(-20*24*time.Hour).Format(time.RFC3339Nano) + "\t52428800\tpostgres:16\t" + now.Add(-21*24*time.Hour).Format(time.RFC3339Nano),
				"c-dead\timg1\tdead\t/dead-one\t" + now.Add(-1*time.Hour).Format(time.RFC3339Nano) + "\t1024\talpine:3\t" + now.Add(-2*time.Hour).Format(time.RFC3339Nano),
			}, "\n"), nil
		case "image ls":
			return "img1\n", nil
		case "image inspect":
			return "img1\t1000\t1\tnginx:latest\t" + now.Add(-30*24*time.Hour).Format(time.RFC3339Nano) + "\n", nil
		case "volume ls":
			return "", nil
		case "system df":
			return `{"Volumes":[],"BuildCache":[{"Size":"1.5GB","InUse":false},{"Size":"200MB","InUse":true}]}` + "\n", nil
		case "builder prune":
			prunedArgs = args
			return "Total: 1.5GB\n", nil
		}
		return "", nil
	}

	findings, err := scanDocker(context.Background(), now)
	if err != nil {
		t.Fatalf("scanDocker: %v", err)
	}
	byRef := map[string]Finding{}
	for _, f := range findings {
		byRef[f.Ref] = f
	}
	if byRef["c-recent"].Verdict != Review {
		t.Errorf("recently stopped container should be Review, got %+v", byRef["c-recent"])
	}
	if byRef["c-old-tiny"].Verdict != Safe {
		t.Errorf("old container with tiny writable layer should be Safe, got %+v", byRef["c-old-tiny"])
	}
	if byRef["c-old-big"].Verdict != Review {
		t.Errorf("old container with 50 MB writable layer should be Review, got %+v", byRef["c-old-big"])
	}
	if byRef["c-dead"].Verdict != Safe {
		t.Errorf("dead container should be Safe, got %+v", byRef["c-dead"])
	}
	bc, ok := byRef["until=168h"]
	if !ok || bc.Kind != KindDockerBuildCache || bc.Verdict != Safe || bc.Size != 1_500_000_000 {
		t.Fatalf("expected Safe BuildCache finding of 1.5GB, got %+v", bc)
	}
	res, err := Apply(context.Background(), bc)
	if err != nil || res.Freed != bc.Size || len(prunedArgs) == 0 {
		t.Fatalf("Apply BuildCache failed: res=%+v err=%v args=%v", res, err, prunedArgs)
	}
}

func TestScanAndApplyStaleTempFiles(t *testing.T) {
	fakeEnv(t)
	now := clock()
	tmp := t.TempDir()
	oldDirs, oldHome := tempDirs, tempHome
	tempDirs = func() []string { return []string{tmp} }
	tempHome = func() string { return t.TempDir() }
	t.Cleanup(func() { tempDirs, tempHome = oldDirs, oldHome })

	staleTime := now.Add(-10 * 24 * time.Hour)
	freshTime := now.Add(-1 * time.Hour)
	big := make([]byte, 2<<20) // 2 MB

	staleFile := filepath.Join(tmp, "old-dump.tmp")
	freshFile := filepath.Join(tmp, "active-dump.tmp")
	protectedFile := filepath.Join(tmp, "omega-active.tmp")
	os.WriteFile(staleFile, big, 0o600)
	os.WriteFile(freshFile, big, 0o600)
	os.WriteFile(protectedFile, big, 0o600)
	os.Chtimes(staleFile, staleTime, staleTime)
	os.Chtimes(freshFile, freshTime, freshTime)
	os.Chtimes(protectedFile, staleTime, staleTime)

	r := Scan(context.Background(), Options{TempFiles: true, Now: now})
	f := finding(t, r, tmp)
	if f.Kind != KindTempFiles || f.Verdict != Safe || f.Size != int64(len(big)) {
		t.Fatalf("unexpected temp finding: %+v", f)
	}

	res, err := Apply(context.Background(), f)
	if err != nil || res.Freed != 0 || res.RemovedLogical != int64(len(big)) {
		t.Fatalf("Apply temp files: res=%+v err=%v", res, err)
	}
	if _, err := os.Stat(staleFile); !os.IsNotExist(err) {
		t.Errorf("stale temp file should have been removed")
	}
	if _, err := os.Stat(freshFile); err != nil {
		t.Errorf("fresh temp file must stay")
	}
	if _, err := os.Stat(protectedFile); err != nil {
		t.Errorf("protected omega-* temp file must stay")
	}
}

func TestWorktreeRecheckDirtyAndBusy(t *testing.T) {
	fakeEnv(t)
	main, run := repo(t)
	wt := filepath.Join(filepath.Dir(main), "dirty")
	run(main, "worktree", "add", "-q", "-b", "dirty", wt)
	file := filepath.Join(wt, "a.txt")
	if err := os.WriteFile(file, []byte("first"), 0644); err != nil {
		t.Fatal(err)
	}
	f := finding(t, scan(t, main), wt)
	if f.Verdict != Review {
		t.Fatal(f)
	}
	if err := os.WriteFile(file, []byte("later"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(context.Background(), f); err == nil || !strings.Contains(err.Error(), "local files changed") {
		t.Fatalf("dirty worktree: %v", err)
	}
	if b, err := os.ReadFile(file); err != nil || string(b) != "later" {
		t.Fatalf("lost changes: %q %v", b, err)
	}
	f = finding(t, scan(t, main), wt)
	if _, err := exec.LookPath("lsof"); err != nil {
		t.Skip("requires lsof")
	}
	cmd := exec.Command("sleep", "30")
	cmd.Dir = wt
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	busyDirs = processDirs
	if _, err := Apply(context.Background(), f); err == nil || !strings.Contains(err.Error(), "running process") {
		t.Fatalf("busy worktree: %v", err)
	}
}
