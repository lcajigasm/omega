package cli

import (
	"github.com/lcajigasm/omega/internal/steps"
	"github.com/lcajigasm/omega/internal/winadmin"
)

// Configure only the built-in DISM action before building the CLI plan. No
// privilege prompt occurs until the user actually approves that step.
func preflightWindowsAdmin(want bool) error {
	if goos != "windows" {
		return nil
	}
	configureCleanup(steps.All, want && stdinIsTerminal() && !winadmin.Elevated())
	return nil
}

func configureCleanup(list []steps.Step, elevate bool) {
	for i := range list {
		s := &list[i]
		if s.OS != "windows" || s.ID != "component-store" {
			continue
		}
		if s.Command == winadmin.ElevatedCleanup {
			s.Command = winadmin.ComponentCleanup
		}
		if s.Command == winadmin.ComponentCleanup && elevate {
			s.Command = winadmin.ElevatedCleanup
			s.AlwaysConfirm = true
		}
	}
}

// prepareSuiteElevation is the shared elevation policy for full / ultra / magic.
// On Windows, --sudo scopes UAC to component cleanup. On Unix, the password is asked once
// before any TUI takes the terminal when alwaysAsk (ultra/magic) or f.sudo (full).
// Cleanup wipes the cached password.
func prepareSuiteElevation(f *runFlags, alwaysAsk bool) (func(), error) {
	noop := func() {}
	if f == nil || f.dryRun || f.deterministic() {
		return noop, nil
	}
	if goos == "windows" {
		return noop, preflightWindowsAdmin(f.sudo)
	}
	if f.demo || sudoPasswordless() || (!alwaysAsk && !f.sudo) || !stdinIsTerminal() {
		return noop, nil
	}
	pw, err := askSudoOnce()
	if err != nil {
		return noop, err
	}
	sudoAsked, f.sudo = pw, true
	return func() { sudoAsked = "" }, nil
}
