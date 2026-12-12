package cli

import "github.com/lcajigasm/omega/internal/winadmin"

// preflightWindowsAdmin relaunches with UAC when --sudo is set on Windows.
func preflightWindowsAdmin(want bool) error {
	if goos != "windows" || !want {
		return nil
	}
	return winadmin.EnsureElevated(true)
}

// prepareSuiteElevation is the shared elevation policy for full / ultra / magic.
// On Windows, --sudo triggers UAC relaunch. On Unix, the password is asked once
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
