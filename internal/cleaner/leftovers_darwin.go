//go:build darwin

package cleaner

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// dockAndLoginHints lists Dock tiles and Login Items that belong to the app.
// They are manual: omega does not rewrite the Dock plist or System Settings.
func dockAndLoginHints(appName, bundle string) []string {
	var out []string
	if dockHasApp(bundle) {
		out = append(out, "Dock icon (remove from Dock by hand)")
	}
	if loginHasApp(appName, bundle) {
		out = append(out, "Login Items / Background Items (System Settings → General → Login Items)")
	}
	return out
}

func dockHasApp(bundle string) bool {
	home, _ := os.UserHomeDir()
	plist := filepath.Join(home, "Library", "Preferences", "com.apple.dock.plist")
	if _, err := os.Stat(plist); err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/bin/plutil", "-convert", "xml1", "-o", "-", plist).Output()
	if err != nil {
		return false
	}
	b := string(out)
	base := filepath.Base(bundle)
	return strings.Contains(b, bundle) || strings.Contains(b, base)
}

// loginItemsList is replaced in tests.
var loginItemsList = func() string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/bin/osascript", "-e",
		`tell application "System Events" to get the name of every login item`).CombinedOutput()
	if err != nil {
		return ""
	}
	return string(out)
}

func loginHasApp(appName, bundle string) bool {
	low := strings.ToLower(loginItemsList())
	if low == "" {
		return false
	}
	name := strings.ToLower(appName)
	base := strings.ToLower(strings.TrimSuffix(filepath.Base(bundle), ".app"))
	return strings.Contains(low, name) || strings.Contains(low, base)
}
