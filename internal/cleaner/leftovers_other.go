//go:build !darwin

package cleaner

func dockAndLoginHints(appName, bundle string) []string { return nil }

// loginItemsList exists so tests can stub it on all platforms.
var loginItemsList = func() string { return "" }
