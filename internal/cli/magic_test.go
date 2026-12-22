package cli

import (
	"bytes"
	"context"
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
	oldRecheckAll := macAccessRecheckAll
	oldOpen := macAccessOpen
	oldReveal := macAccessReveal
	oldAsk := macAccessAsk
	oldReset := macAccessReset
	oldOpenURL := magicOpenURL
	oldSudo := sudoPasswordless
	oldKey := getKey
	oldSaveKey := saveKey
	oldTTY := magicTTY
	oldScreen := planScreen
	oldPilot := runPilot
	oldReview := reviewPlan
	oldPreflight := magicPreflightUI
	oldStart := startTask
	oldFree := freeSpace
	oldSnap := agent.BuildSnapshot
	t.Cleanup(func() {
		goos = oldOS
		macAccessChecks = oldChecks
		macAccessRecheckAll = oldRecheckAll
		macAccessOpen = oldOpen
		macAccessReveal = oldReveal
		macAccessAsk = oldAsk
		macAccessReset = oldReset
		agent.BuildSnapshot = oldSnap
		magicOpenURL = oldOpenURL
		sudoPasswordless = oldSudo
		getKey = oldKey
		saveKey = oldSaveKey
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
	macAccessRecheckAll = func([]macos.Holder) []macos.AccessCheck { return macAccessChecks() }
	sudoPasswordless = func() bool { return true }
	getKey = func(string) (string, secrets.Source, error) { return "sk-ant-test", secrets.FromEnv, nil }
	magicTTY = func() bool { return true }
	planScreen = func(bool) bool { return true }
	freeSpace = func() (uint64, bool) { return 100 << 30, true }
	agent.BuildSnapshot = func(context.Context) agent.MachineSnapshot {
		return agent.MachineSnapshot{TopgradeOK: true, MoleOK: true, Text: "\nMACHINE SNAPSHOT (test stub)\n"}
	}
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
	if err := runMagic(&buf, here, map[string]bool{"clean": true}, runFlags{}, nil, nil); err != nil {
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
	if err := runMagic(&buf, here, map[string]bool{"clean": true}, runFlags{}, nil, nil); err != nil {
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

func TestMagicPreflightCallbacksChangePermissionsAndSaveKey(t *testing.T) {
	checks := allGrantedMacChecks()
	checks[0].State = macos.AccessMissing // Full Disk Access
	checks[1].State = macos.AccessUnknown // Automation (unreadable without FDA)
	checks[2].State = macos.AccessUnknown // App Management (unreadable without FDA)
	setupMagicSeams(t, checks)

	storedKey := ""
	getKey = func(string) (string, secrets.Source, error) {
		if storedKey == "" {
			return "", "", errors.New("missing")
		}
		return storedKey, secrets.FromKeychain, nil
	}
	saveKey = func(prov, key string) (secrets.Source, error) {
		storedKey = key
		return secrets.FromKeychain, nil
	}

	var openedPanes []string
	var revealedPaths []string
	var askResets []bool
	var resetServices []string
	var openedURL string
	macAccessOpen = func(service string) error {
		openedPanes = append(openedPanes, service)
		return nil
	}
	macAccessReveal = func(path string) error {
		revealedPaths = append(revealedPaths, path)
		return nil
	}
	macAccessAsk = func(bundle string, reset bool) (bool, error) {
		askResets = append(askResets, reset)
		if !reset {
			return false, nil // simulate previously refused when TCC.db couldn't be read
		}
		checks[1].State = macos.AccessGranted
		return true, nil
	}
	macAccessReset = func(service, bundle string) error {
		resetServices = append(resetServices, service+"@"+bundle)
		return nil
	}
	magicOpenURL = func(u string) error {
		openedURL = u
		return nil
	}
	macAccessChecks = func() []macos.AccessCheck { return append([]macos.AccessCheck(nil), checks...) }

	magicPreflightUI = func(info ui.PreflightInfo, items []ui.PreflightItem) (bool, []ui.PreflightItem, error) {
		// App Management with AccessUnknown must still be Fixable, CanOpen, CanReset.
		var appItem, autoItem, provItem ui.PreflightItem
		for _, it := range items {
			switch {
			case strings.HasPrefix(it.ID, "SystemPolicyAppBundles"):
				appItem = it
			case strings.HasPrefix(it.ID, "AppleEvents"):
				autoItem = it
			case it.ID == "sys:provider":
				provItem = it
			}
		}
		if !appItem.Fixable || !appItem.CanOpen || !appItem.CanReset {
			t.Fatalf("App Management (unknown) should be actionable: %+v", appItem)
		}
		if !provItem.Fixable || !provItem.PromptSecret || !provItem.CanOpen {
			t.Fatalf("missing provider key should be fixable inline: %+v", provItem)
		}

		// Fix App Management opens Settings + Finder.
		if _, _, err := info.Fix(appItem); err != nil {
			t.Fatalf("Fix App Management: %v", err)
		}

		// Fix Automation twice: first attempt refused, second opens System Settings.
		if _, _, err := info.Fix(autoItem); err != nil {
			t.Fatalf("Fix Automation #1: %v", err)
		}
		if _, _, err := info.Fix(autoItem); err != nil {
			t.Fatalf("Fix Automation #2: %v", err)
		}

		// System permissions cannot be reset via 'x'.
		if _, _, err := info.Reset(items[0]); err != nil {
			t.Fatalf("Reset FDA: %v", err)
		}

		// Open provider URL via 'o' and save API key inline.
		if _, err := info.Open(provItem); err != nil {
			t.Fatalf("Open provider URL: %v", err)
		}
		_, updated, err := info.SaveSecret(provItem, "sk-ant-inline-test")
		if err != nil {
			t.Fatalf("SaveSecret: %v", err)
		}
		for _, it := range updated {
			if it.ID == "sys:provider" && it.State != ui.PreflightOK {
				t.Fatalf("expected provider OK after SaveSecret, got %+v", it)
			}
		}

		// FixAll opens Settings for the remaining missing FDA check.
		_, _, focusID, err := info.FixAll()
		if err != nil {
			t.Fatalf("FixAll: %v", err)
		}
		if !strings.HasPrefix(focusID, "SystemPolicyAllFiles") {
			t.Fatalf("expected FixAll to focus FDA, got %q", focusID)
		}
		return false, updated, nil
	}

	var buf bytes.Buffer
	if _, err := runMagicPreflight(&buf, runFlags{}); err != nil {
		t.Fatalf("runMagicPreflight: %v", err)
	}
	if len(askResets) != 1 || askResets[0] || len(openedPanes) < 2 || openedPanes[1] != "AppleEvents" {
		t.Fatalf("expected one Automation prompt and manual review, got %v", askResets)
	}
	if len(openedPanes) < 2 || openedPanes[0] != "SystemPolicyAppBundles" {
		t.Fatalf("expected Settings panes opened, got %v", openedPanes)
	}
	if len(revealedPaths) < 2 {
		t.Fatalf("expected Finder reveal called, got %v", revealedPaths)
	}
	if len(resetServices) != 0 {
		t.Fatalf("unexpected tccutil reset, got %v", resetServices)
	}
	if storedKey != "sk-ant-inline-test" {
		t.Fatalf("expected key saved, got %q", storedKey)
	}
	if !strings.HasPrefix(openedURL, "https://") {
		t.Fatalf("expected provider key URL opened, got %q", openedURL)
	}
}
