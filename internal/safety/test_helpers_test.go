package safety

import (
	"testing"
)

// at pins the working directory and XDG_CONFIG_HOME the policy sees.
func at(t *testing.T, wd, xdg string) {
	t.Helper()
	oldWd, oldXDG := getwd, configHome
	getwd = func() (string, error) { return wd, nil }
	configHome = func() string { return xdg }
	t.Cleanup(func() { getwd, configHome = oldWd, oldXDG })
}
