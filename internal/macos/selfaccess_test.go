package macos

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// exitErr is what a command that ran and said no returns.
type exitErr int

func (e exitErr) Error() string { return fmt.Sprintf("exit status %d", int(e)) }
func (e exitErr) ExitCode() int { return int(e) }

// fakeSelf serves canned privacy databases, Spotlight answers and the
// probe of Full Disk Access, and records every other command.
type fakeSelf struct {
	user, system string
	userErr      error
	readErr      error
	apps         map[string]string // bundle id → .app path
	osascript    error
	env          map[string]string
	ran          []string
}

func (f *fakeSelf) install(t *testing.T) {
	t.Helper()
	oldOut, oldDBs, oldRead, oldExe, oldEnv, oldHome, oldProbe := Output, tccDBs, canRead, executable, getenv, Home, probeAutomation
	t.Cleanup(func() {
		Output, tccDBs, canRead, executable, getenv, Home, probeAutomation = oldOut, oldDBs, oldRead, oldExe, oldEnv, oldHome, oldProbe
	})
	// The real probe asks macOS about the machine the tests run on.
	probeAutomation = func(string) (string, bool, bool) { return "", false, false }
	Home = t.TempDir()
	tccDBs = func() []string { return []string{"/user/TCC.db", "/system/TCC.db"} }
	canRead = func(p string) error {
		if p != "/user/TCC.db" {
			t.Errorf("the probe read %s, not the user's privacy database", p)
		}
		return f.readErr
	}
	executable = func() string { return "/opt/homebrew/Cellar/omega/0.37.0/bin/omega" }
	env := map[string]string{"__CFBundleIdentifier": "com.apple.Terminal", "TERM_PROGRAM": "Apple_Terminal"}
	getenv = func(k string) string { return env[k] }
	f.env = env
	t.Setenv("__CFBundleIdentifier", "com.apple.Terminal")
	t.Setenv("TERM_PROGRAM", "Apple_Terminal")
	Output = func(name string, args ...string) ([]byte, error) {
		f.ran = append(f.ran, name+" "+strings.Join(args, " "))
		switch name {
		case "sqlite3":
			for _, a := range args {
				switch a {
				case "/user/TCC.db":
					return []byte(f.user), f.userErr
				case "/system/TCC.db":
					return []byte(f.system), nil
				}
			}
		case "mdfind":
			for b, p := range f.apps {
				if strings.Contains(args[0], "'"+b+"'") {
					return []byte(p + "\n"), nil
				}
			}
			return nil, nil
		case "osascript":
			if f.osascript != nil {
				return nil, f.osascript
			}
			return []byte("System Events\n"), nil
		case "tccutil", "open":
			return nil, nil
		}
		return nil, errors.New("unexpected " + name)
	}
}

func byID(checks []AccessCheck) map[string]AccessCheck {
	out := map[string]AccessCheck{}
	for _, c := range checks {
		out[c.ID()] = c
	}
	return out
}

func TestCheckAccessWithFullDiskAccess(t *testing.T) {
	f := &fakeSelf{
		user: row("kTCCServiceAppleEvents", "com.apple.Terminal", "0", "2", "com.apple.systemevents", "0") +
			row("kTCCServiceAppleEvents", "com.apple.Terminal", "0", "0", "com.apple.finder", "0"),
		system: row("kTCCServiceSystemPolicyAllFiles", "com.apple.Terminal", "0", "2", "UNUSED", "0") +
			row("kTCCServiceDeveloperTool", "com.apple.Terminal", "0", "2", "UNUSED", "0"),
		apps: map[string]string{"com.apple.Terminal": "/System/Applications/Utilities/Terminal.app"},
	}
	f.install(t)
	checks := CheckAccess()
	if len(checks) != 4 {
		t.Fatalf("got %d checks, want the terminal's four: %+v", len(checks), checks)
	}
	by := byID(checks)
	h := checks[0].Holder
	if h.Kind != HolderTerminal || !h.Current || h.Name != "Terminal" || h.Path != "/System/Applications/Utilities/Terminal.app" {
		t.Errorf("holder: %+v", h)
	}
	want := map[string]string{
		"SystemPolicyAllFiles@com.apple.Terminal":               AccessGranted,
		"AppleEvents:com.apple.systemevents@com.apple.Terminal": AccessGranted,
		"SystemPolicyAppBundles@com.apple.Terminal":             AccessMissing,
		"DeveloperTool@com.apple.Terminal":                      AccessGranted,
	}
	for id, st := range want {
		if by[id].State != st {
			t.Errorf("%s: %s, want %s", id, by[id].State, st)
		}
	}
	if by["DeveloperTool@com.apple.Terminal"].Required {
		t.Error("Developer Tools is optional")
	}
	for _, r := range f.ran {
		if strings.HasPrefix(r, "osascript") || strings.HasPrefix(r, "tccutil") || strings.HasPrefix(r, "open") {
			t.Errorf("a check must not act: %s", r)
		}
	}
}

func TestCheckAccessWithoutFullDiskAccess(t *testing.T) {
	f := &fakeSelf{
		userErr: errors.New("authorization denied"),
		readErr: &fs.PathError{Op: "open", Path: "/user/TCC.db", Err: syscall.EPERM},
		system: row("kTCCServiceSystemPolicyAllFiles", "com.apple.Terminal", "0", "2", "UNUSED", "0") +
			row("kTCCServiceSystemPolicyAllFiles", OmegaAppBundle, "0", "2", "UNUSED", "0"),
		apps: map[string]string{OmegaAppBundle: "/Applications/omega.app"},
	}
	f.install(t)
	by := byID(CheckAccess())
	fda := by["SystemPolicyAllFiles@com.apple.Terminal"]
	if fda.State != AccessMissing || !fda.Stale {
		t.Errorf("listed as on but blocked: the terminal must be reopened: %+v", fda)
	}
	if ae := by["AppleEvents:com.apple.systemevents@com.apple.Terminal"]; ae.State != AccessUnknown {
		t.Errorf("Automation cannot be read without Full Disk Access: %+v", ae)
	}
	app := by["SystemPolicyAllFiles@"+OmegaAppBundle]
	if app.State != AccessGranted || app.Holder.Kind != HolderApp || app.Holder.Current || app.Holder.Path != "/Applications/omega.app" {
		t.Errorf("omega's window, read from the system-wide list: %+v", app)
	}

	// A sandbox hides the folder altogether: nothing is known, and the
	// grant in the list says why.
	f.readErr = &fs.PathError{Op: "open", Path: "/user/TCC.db", Err: syscall.ENOENT}
	fda = byID(CheckAccess())["SystemPolicyAllFiles@com.apple.Terminal"]
	if fda.State != AccessUnknown || !fda.Stale {
		t.Errorf("hidden database: %+v", fda)
	}
}

func TestCheckAccessScheduledJob(t *testing.T) {
	f := &fakeSelf{
		user:   row("kTCCServiceAppleEvents", "com.apple.Terminal", "0", "0", "com.apple.systemevents", "0"),
		system: row("kTCCServiceSystemPolicyAllFiles", "/opt/homebrew/bin/omega", "1", "2", "UNUSED", "0"),
	}
	f.install(t)
	agents := filepath.Join(Home, "Library", "LaunchAgents")
	os.MkdirAll(agents, 0o755)
	os.WriteFile(filepath.Join(agents, scheduleLabel+".plist"), []byte(`<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict><key>ProgramArguments</key><array><string>/opt/homebrew/bin/omega</string><string>update</string></array></dict></plist>`), 0o644)

	checks := CheckAccess()
	by := byID(checks)
	ae := by["AppleEvents:com.apple.systemevents@com.apple.Terminal"]
	if ae.State != AccessMissing || !ae.Asked {
		t.Errorf("refused before: macOS will not ask again by itself: %+v", ae)
	}
	var job []AccessCheck
	for _, c := range checks {
		if c.Holder.Kind == HolderJob {
			job = append(job, c)
		}
	}
	if len(job) != 1 || job[0].Service != "SystemPolicyAllFiles" || job[0].State != AccessGranted || !job[0].Holder.IsPath {
		t.Errorf("the job needs Full Disk Access only, found by the path in its job file: %+v", job)
	}

	// The scheduled run itself: the binary is all macOS asks.
	f.env["OMEGA_SCHEDULED"] = "1"
	checks = CheckAccess()
	if len(checks) != 1 || !checks[0].Holder.Current || checks[0].Holder.Kind != HolderJob {
		t.Errorf("a scheduled run checks only itself: %+v", checks)
	}
}

func TestAskAutomation(t *testing.T) {
	f := &fakeSelf{}
	f.install(t)
	ok, err := AskAutomation("com.apple.Terminal", false)
	if !ok || err != nil {
		t.Errorf("granted: %v %v", ok, err)
	}
	if len(f.ran) != 1 || !strings.Contains(f.ran[0], `tell application id "com.apple.systemevents" to get name`) {
		t.Errorf("only a harmless event is sent: %v", f.ran)
	}

	f.ran, f.osascript = nil, exitErr(1)
	ok, err = AskAutomation("com.apple.Terminal", true)
	if ok || err != nil {
		t.Errorf("refused: %v %v", ok, err)
	}
	if len(f.ran) != 2 || f.ran[0] != "tccutil reset AppleEvents com.apple.Terminal" {
		t.Errorf("the earlier answer is forgotten first: %v", f.ran)
	}
	if _, err := AskAutomation("not a bundle'", true); err == nil {
		t.Error("a bad bundle id must not reach tccutil")
	}
}

func TestHostAppFallbacks(t *testing.T) {
	oldAnc := hostAncestor
	t.Cleanup(func() { hostAncestor = oldAnc })
	hostAncestor = func() (string, string, string) { return "", "", "" }

	t.Setenv("__CFBundleIdentifier", "")
	t.Setenv("TERM_PROGRAM", "ghostty")
	b, n := HostApp()
	if b != "com.mitchellh.ghostty" || n != "Ghostty" {
		t.Fatalf("ghostty fallback: got (%q, %q)", b, n)
	}

	t.Setenv("TERM_PROGRAM", "")
	hostAncestor = func() (string, string, string) {
		return "com.googlecode.iterm2", "iTerm2", "/Applications/iTerm.app"
	}
	b, n = HostApp()
	if b != "com.googlecode.iterm2" || n != "iTerm2" {
		t.Fatalf("ancestor fallback: got (%q, %q)", b, n)
	}
}

func TestCheckAccessENOENTFallsBackToProtectedDirs(t *testing.T) {
	f := &fakeSelf{
		userErr: errors.New("unable to open database file"),
		readErr: &fs.PathError{Op: "open", Path: "/user/TCC.db", Err: syscall.ENOENT},
	}
	f.install(t)
	oldReadDir := canReadDir
	t.Cleanup(func() { canReadDir = oldReadDir })

	// macOS 26/27 without FDA: user TCC.db returns ENOENT, ~/Library/Safari returns EPERM.
	canReadDir = func(p string) error {
		return &fs.PathError{Op: "open", Path: p, Err: syscall.EPERM}
	}
	by := byID(CheckAccess())
	if fda := by["SystemPolicyAllFiles@com.apple.Terminal"]; fda.State != AccessMissing {
		t.Fatalf("ENOENT on user TCC.db + EPERM on Safari must report missing, got %+v", fda)
	}
	// The user's database cannot be read: App Management is not concluded.
	if am := by["SystemPolicyAppBundles@com.apple.Terminal"]; am.State != AccessUnknown {
		t.Fatalf("App Management without the user database must be unknown, got %+v", am)
	}

	// With FDA granted but user TCC.db not yet created: Safari read succeeds.
	canReadDir = func(string) error { return nil }
	by = byID(CheckAccess())
	if fda := by["SystemPolicyAllFiles@com.apple.Terminal"]; fda.State != AccessGranted {
		t.Fatalf("ENOENT on user TCC.db + readable Safari must report granted, got %+v", fda)
	}
	// Without a user database file, App Management has no rows: missing.
	if am := by["SystemPolicyAppBundles@com.apple.Terminal"]; am.State != AccessMissing {
		t.Fatalf("App Management with FDA granted and no user TCC.db must be missing, got %+v", am)
	}
}

// Automation of the running process is read from macOS itself, so it is
// known before Full Disk Access and without any privacy database.
func TestCheckAccessAutomationProbe(t *testing.T) {
	f := &fakeSelf{
		userErr: errors.New("authorization denied"),
		readErr: &fs.PathError{Op: "open", Path: "/user/TCC.db", Err: syscall.EPERM},
	}
	f.install(t)
	const id = "AppleEvents:com.apple.systemevents@com.apple.Terminal"
	for _, c := range []struct {
		state string
		asked bool
	}{{AccessGranted, true}, {AccessMissing, true}, {AccessMissing, false}} {
		probeAutomation = func(target string) (string, bool, bool) {
			if target != systemEvents {
				t.Errorf("probed %s, not System Events", target)
			}
			return c.state, c.asked, true
		}
		if ae := byID(CheckAccess())[id]; ae.State != c.state || ae.Asked != c.asked {
			t.Errorf("probe says %s/asked=%v, check says %+v", c.state, c.asked, ae)
		}
	}
	// A probe that cannot answer leaves the database as the source.
	probeAutomation = func(string) (string, bool, bool) { return "", false, false }
	if ae := byID(CheckAccess())[id]; ae.State != AccessUnknown {
		t.Errorf("no probe and no database: %+v", ae)
	}
	// Other holders have no probe: only the database tells.
	probeAutomation = func(string) (string, bool, bool) {
		t.Error("probed a process that is not this one")
		return "", false, false
	}
	f.readErr, f.userErr = nil, nil
	f.user = row("kTCCServiceAppleEvents", OmegaAppBundle, "0", "2", "com.apple.systemevents", "0")
	f.apps = map[string]string{OmegaAppBundle: "/Applications/omega.app"}
	probeAutomation = func(string) (string, bool, bool) { return AccessMissing, true, true } // only for the current process
	if ae := byID(CheckAccess())["AppleEvents:com.apple.systemevents@"+OmegaAppBundle]; ae.State != AccessGranted {
		t.Errorf("omega's window from the database: %+v", ae)
	}
}
