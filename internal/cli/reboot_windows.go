//go:build windows

package cli

import "golang.org/x/sys/windows/registry"

// rebootRequired reports the keys Windows Update and component servicing
// set while a change waits for a restart.
func rebootRequired() bool {
	for _, path := range []string{
		`SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired`,
		`SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending`,
	} {
		if keyExists(path) {
			return true
		}
	}
	return false
}

// windowsInstallerInProgress reports the Windows Installer's InProgress
// key: an MSI installation started and not finished, or still running.
func windowsInstallerInProgress() bool {
	return keyExists(`SOFTWARE\Microsoft\Windows\CurrentVersion\Installer\InProgress`)
}

func keyExists(path string) bool {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	k.Close()
	return true
}
