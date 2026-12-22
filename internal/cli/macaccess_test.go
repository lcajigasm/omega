package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/macos"
)

func accessFixture() []macos.AccessCheck {
	term := macos.Holder{Kind: macos.HolderTerminal, Name: "Terminal", Client: "com.apple.Terminal", Path: "/System/Applications/Utilities/Terminal.app", Current: true}
	return []macos.AccessCheck{
		{Service: "SystemPolicyAllFiles", Holder: term, State: macos.AccessMissing, Required: true, Why: "access.why.fda"},
		{Service: "AppleEvents", Target: "com.apple.systemevents", Holder: term, State: macos.AccessMissing, Asked: true, Required: true, Why: "access.why.automation"},
		{Service: "SystemPolicyAppBundles", Holder: term, State: macos.AccessGranted, Required: true, Why: "access.why.apps"},
		{Service: "DeveloperTool", Holder: term, State: macos.AccessMissing, Why: "access.why.devtools"},
	}
}

// fakeAccessSetup replaces what the setup does on screen and records it.
func fakeAccessSetup(t *testing.T, answers ...string) *[]string {
	t.Helper()
	var did []string
	oldOpen, oldReveal, oldAsk, oldRecheck, oldAnswer := macAccessOpen, macAccessReveal, macAccessAsk, macAccessRecheck, macAccessAnswer
	t.Cleanup(func() {
		macAccessOpen, macAccessReveal, macAccessAsk, macAccessRecheck, macAccessAnswer = oldOpen, oldReveal, oldAsk, oldRecheck, oldAnswer
	})
	macAccessOpen = func(s string) error { did = append(did, "pane "+s); return nil }
	macAccessReveal = func(p string) error { did = append(did, "reveal "+p); return nil }
	macAccessAsk = func(b string, reset bool) (bool, error) {
		did = append(did, "ask "+b+map[bool]string{true: " reset", false: ""}[reset])
		return true, nil
	}
	macAccessRecheck = func(c macos.AccessCheck) macos.AccessCheck {
		did = append(did, "recheck "+c.ID())
		if c.Service != "SystemPolicyAllFiles" {
			c.State = macos.AccessGranted
		}
		return c
	}
	macAccessAnswer = func(string) string {
		if len(answers) == 0 {
			t.Fatal("asked more than expected")
		}
		a := answers[0]
		answers = answers[1:]
		return a
	}
	return &did
}

func TestMacAccessReport(t *testing.T) {
	i18n.Init("en")
	var b bytes.Buffer
	printAccess(&b, accessFixture())
	out := b.String()
	for _, want := range []string{"Terminal (com.apple.Terminal) — runs this omega", "Full Disk Access", "missing",
		"Automation → System Events", "App Management", "on", "Developer Tools", "off"} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}
	if accessMissing(accessFixture()) != 2 {
		t.Errorf("Developer Tools is optional: %d missing", accessMissing(accessFixture()))
	}
	var code interface{ ExitCode() int }
	if err := accessExit(accessFixture()); !errors.As(err, &code) || code.ExitCode() != 1 {
		t.Errorf("--check with something missing: %v", err)
	}
	if accessExit(accessFixture()[2:3]) != nil {
		t.Error("nothing missing: success")
	}
	var info []AccessInfo
	if err := json.Unmarshal(mustJSON(t, accessJSON(accessFixture())), &info); err != nil || len(info) != 4 || info[0].Settings == "" || info[1].Target == "" {
		t.Errorf("json: %v %+v", err, info)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := writeJSON(&b, v); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestMacAccessSetup(t *testing.T) {
	i18n.Init("en")
	// Full Disk Access: yes, Enter. Automation: yes, Enter. Developer Tools: no.
	did := fakeAccessSetup(t, "", "", "y", "", "n")
	var b bytes.Buffer
	checks := setupAccess(&b, accessFixture())
	got := strings.Join(*did, "\n")
	want := strings.Join([]string{
		"pane SystemPolicyAllFiles", "reveal /System/Applications/Utilities/Terminal.app", "recheck SystemPolicyAllFiles@com.apple.Terminal",
		"pane AppleEvents", "recheck AppleEvents:com.apple.systemevents@com.apple.Terminal",
	}, "\n")
	if got != want {
		t.Errorf("setup did:\n%s\nwant:\n%s", got, want)
	}
	out := b.String()
	if !strings.Contains(out, "quit and opened again") {
		t.Errorf("Full Disk Access needs the terminal reopened:\n%s", out)
	}
	if checks[1].State != macos.AccessGranted || checks[3].State != macos.AccessMissing {
		t.Errorf("after setup: %+v", checks)
	}
}

func TestMacAccessSetupLeavesAStaleGrantAndOtherHolders(t *testing.T) {
	did := fakeAccessSetup(t) // asking anything fails the test
	c := accessFixture()[:2]
	c[0].Stale = true
	c[1].Holder.Current = false // Automation can only be asked by the process itself
	setupAccess(&bytes.Buffer{}, c)
	if len(*did) != 0 {
		t.Errorf("nothing to do: %v", *did)
	}
}

func TestDoctorMacAccess(t *testing.T) {
	i18n.Init("en")
	oldGOOS, oldChecks := goos, macAccessChecks
	t.Cleanup(func() { goos, macAccessChecks = oldGOOS, oldChecks })
	goos = "darwin"
	macAccessChecks = accessFixture
	var b bytes.Buffer
	doctorMacAccess(&b)
	if out := b.String(); !strings.Contains(out, "Terminal lacks Full Disk Access, Automation → System Events") || !strings.Contains(out, "omega mac access") {
		t.Errorf("doctor: %q", out)
	}
	goos = "linux"
	b.Reset()
	doctorMacAccess(&b)
	if b.Len() != 0 {
		t.Errorf("not on Linux: %q", b.String())
	}
}

func TestAccessExitAndFixableForUnknownAndStale(t *testing.T) {
	term := macos.Holder{Kind: macos.HolderTerminal, Name: "Terminal", Client: "com.apple.Terminal", Current: true}
	unknownChecks := []macos.AccessCheck{
		{Service: "SystemPolicyAllFiles", Holder: term, State: macos.AccessUnknown, Stale: true, Required: true},
		{Service: "SystemPolicyAppBundles", Holder: term, State: macos.AccessUnknown, Required: true},
	}
	var code interface{ ExitCode() int }
	if err := accessExit(unknownChecks); !errors.As(err, &code) || code.ExitCode() != 1 {
		t.Fatalf("accessExit must fail when current holder permissions are unknown/stale, got %v", err)
	}
	if !fixable(unknownChecks[1]) {
		t.Fatal("fixable must be true for unknown permission on current holder so setup helps grant it")
	}
}
