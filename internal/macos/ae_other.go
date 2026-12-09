//go:build !darwin

package macos

func defaultProbeAutomation(string) (string, bool, bool) {
	return "", false, false
}
