package cli

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/macos"
	"github.com/lcajigasm/omega/internal/secrets"
	"github.com/lcajigasm/omega/internal/ui"
)

func setupMagicSeams(t *testing.T, checks []macos.AccessCheck) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	i18n.Init("en")

	oldOS := goos
	oldChecks := macAccessChecks
	oldSudo := sudoPasswordless
	oldKey := getKey
	oldTTY := magicTTY
	oldScreen := planScreen
	oldPilot := runPilot
	oldReview := reviewPlan
	oldPreflight := magicPreflightUI
	oldStart := startTask
	oldFree := freeSpace
	t.Cleanup(func() {
		goos = oldOS
		macAccessChecks = oldChecks
		sudoPasswordless = oldSudo
		getKey = oldKey
		magicTTY = oldTTY
		planScreen = oldScreen
		runPilot = oldPilot
		reviewPlan = oldReview
		magicPreflightUI = oldPreflight
		startTask = oldStart
		freeSpace = oldFree
	})

	goos = "darwin"
	macAccessChecks = func() []macos.AccessCheck { return append([]macos.AccessCheck(nil), checks...) }
	sudoPasswordless = func() bool { return true }
	getKey = func(string) (string, secrets.Source, error) { return "sk-ant-test", secrets.FromEnv, nil }
	magicTTY = func() bool { return true }
	planScreen = func(bool) bool { return true }
	freeSpace = func() (uint64, bool) { return 100 << 30, true }
	_ = config.Default().Save()
}

func allGrantedMacChecks() []macos.AccessCheck {
	h := macos.Holder{Kind: macos.HolderTerminal, Name: "Terminal", Client: "com.apple.Terminal", Path: "/System/Applications/Utilities/Terminal.app", Current: true}
	return []macos.AccessCheck{
		{Service: "SystemPolicyAllFiles", Holder: h, State: macos.AccessGranted, Required: true, Why: "access.why.fda"},
		{Service: "AppleEvents", Target: "com.apple.systemevents", Holder: h, State: macos.AccessGranted, Required: true, Why: "access.why.automation"},
		{Service: "SystemPolicyAppBundles", Holder: h, State: macos.AccessGranted, Required: true, Why: "access.why.apps"},
		{Service: "DeveloperTool", Holder: h, State: macos.AccessMissing, Required: false, Why: "access.why.devtools"},
	}
}

func TestMagicCheckPassesWhenPermissionsReady(t *testing.T) {
	setupMagicSeams(t, allGrantedMacChecks())
	var buf bytes.Buffer
	err := runMagicCheckOnly(&buf, runFlags{})
	if err != nil {
		t.Fatalf("expected nil error, got %v\n%s", err, buf.String())
	}
	if !strings.Contains(buf.String(), "All required permissions are ready") {
		t.Fatalf("expected ready hint:\n%s", buf.String())
	}
}

func TestMagicCheckFailsWhenRequiredPermissionMissing(t *testing.T) {
	checks := allGrantedMacChecks()
	checks[0].State = macos.AccessMissing
	setupMagicSeams(t, checks)

	var buf bytes.Buffer
	err := runMagicCheckOnly(&buf, runFlags{})
	var ec interface{ ExitCode() int }
	if !errors.As(err, &ec) || ec.ExitCode() != 1 {
		t.Fatalf("expected exit code 1, got %v", err)
	}
	if !strings.Contains(buf.String(), "Full Disk Access") {
		t.Fatalf("expected missing permission name:\n%s", buf.String())
	}
}

func TestMagicSkipsPreflightUIAndRunsMagicSuiteWhenReady(t *testing.T) {
	setupMagicSeams(t, allGrantedMacChecks())

	preflightOpened := false
	magicPreflightUI = func(ui.PreflightInfo, []ui.PreflightItem) (bool, []ui.PreflightItem, error) {
		preflightOpened = true
		return true, nil, nil
	}

	var pilotInfos []ui.PilotInfo
	var reviewedInfo ui.PlanReviewInfo
	runPilot = func(info ui.PilotInfo, stages []ui.GuideStage, run ui.StageRunner) ([]ui.StageResult, []string, error) {
		pilotInfos = append(pilotInfos, info)
		var res []ui.StageResult
		for _, s := range stages {
			if !s.Selected {
				res = append(res, ui.StageResult{ID: s.ID, Status: ui.StageSkipped})
				continue
			}
			_ = run(s.ID, io.Discard)
			res = append(res, ui.StageResult{ID: s.ID, Status: ui.StageDone})
		}
		return res, nil, nil
	}
	startTask = func(task string, f runFlags) error {
		if f.audit != nil && task == agent.TaskClean {
			f.audit.Mark("noop", agent.ActionPlanned, "")
		}
		return nil
	}
	reviewPlan = func(info ui.PlanReviewInfo, acts []agent.PlannedAction) ([]string, bool, error) {
		reviewedInfo = info
		return nil, false, nil
	}

	here := []fullStage{{id: "clean", command: "omega clean", task: agent.TaskClean, risk: "normal"}}
	var buf bytes.Buffer
	if err := runMagic(&buf, here, map[string]bool{"clean": true}, runFlags{}); err != nil {
		t.Fatalf("runMagic: %v", err)
	}
	if preflightOpened {
		t.Fatal("preflight UI should not open when all required permissions are already granted")
	}
	if len(pilotInfos) != 1 || !pilotInfos[0].Magic || pilotInfos[0].Ultra {
		t.Fatalf("expected Magic pilot branding, got %+v", pilotInfos)
	}
	_ = reviewedInfo
	if !strings.Contains(buf.String(), "omega magic") {
		t.Fatalf("expected magic intro in output:\n%s", buf.String())
	}
}

func TestMagicStopsWhenPreflightCancelled(t *testing.T) {
	checks := allGrantedMacChecks()
	checks[0].State = macos.AccessMissing
	setupMagicSeams(t, checks)

	preflightOpened := false
	magicPreflightUI = func(ui.PreflightInfo, []ui.PreflightItem) (bool, []ui.PreflightItem, error) {
		preflightOpened = true
		return false, nil, nil
	}
	pilotRan := false
	runPilot = func(ui.PilotInfo, []ui.GuideStage, ui.StageRunner) ([]ui.StageResult, []string, error) {
		pilotRan = true
		return nil, nil, nil
	}

	here := []fullStage{{id: "clean", command: "omega clean", task: agent.TaskClean, risk: "normal"}}
	var buf bytes.Buffer
	if err := runMagic(&buf, here, map[string]bool{"clean": true}, runFlags{}); err != nil {
		t.Fatalf("runMagic cancel should return nil, got %v", err)
	}
	if !preflightOpened {
		t.Fatal("expected preflight UI to open when Full Disk Access is missing")
	}
	if pilotRan {
		t.Fatal("audit suite must not run when user cancelled preflight")
	}
}

func TestMagicFlagsRefusedWithExit64(t *testing.T) {
	setupMagicSeams(t, allGrantedMacChecks())
	for _, args := range [][]string{
		{"magic", "--yes"},
		{"magic", "--auto"},
		{"magic", "--no-ai"},
		{"magic", "--json"},
		{"magic", "--prompt", "hi"},
		{"magic", "--review", "--only", "deep"},
	} {
		var f runFlags
		root := newRoot(&f)
		root.SetArgs(args)
		root.SetOut(io.Discard)
		root.SetErr(io.Discard)
		err := root.Execute()
		var ec interface{ ExitCode() int }
		if !errors.As(err, &ec) || ec.ExitCode() != 64 {
			t.Errorf("%v: got %v, want exit 64", args, err)
		}
	}
}

func TestMagicDemoCheckSucceeds(t *testing.T) {
	setupMagicSeams(t, nil)
	var buf bytes.Buffer
	if err := runMagicCheckOnly(&buf, runFlags{demo: true}); err != nil {
		t.Fatalf("demo check failed: %v\n%s", err, buf.String())
	}
	if !strings.Contains(buf.String(), "Full Disk Access") {
		t.Fatalf("demo check missing permissions:\n%s", buf.String())
	}
}
