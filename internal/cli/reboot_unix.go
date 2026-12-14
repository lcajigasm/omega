//go:build !windows

package cli

import "os"

// rebootFlags are the files Debian, Ubuntu and their derivatives create
// while an installed change waits for a restart.
var rebootFlags = []string{"/var/run/reboot-required", "/run/reboot-required"}

// rebootRequired reports a restart the system says is required. macOS has
// no such flag: softwareupdate says it in its output.
func rebootRequired() bool {
	if goos != "linux" {
		return false
	}
	for _, f := range rebootFlags {
		if _, err := os.Stat(f); err == nil {
			return true
		}
	}
	return false
}

// windowsInstallerInProgress is a Windows question.
func windowsInstallerInProgress() bool { return false }
