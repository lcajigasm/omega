package macos

import (
	"os"
	posix "path"
	"regexp"
	"strings"
)

// When macOS privacy protection (TCC) stops a command, the command only says
// "Operation not permitted". This file recognises those failures, names the
// permission that is missing and the app that needs it, and opens the place
// where the user can grant it: macOS's own dialog when it has one, the pane
// of System Settings when it does not.

var accessMarks = []struct {
	re      *regexp.Regexp
	service string
}{
	{regexp.MustCompile(`(?i)not authori[sz]ed to send apple events|\(-1743\)`), "AppleEvents"},
	{regexp.MustCompile(`(?i)not allowed assistive access|\(-1719\)|\(-25211\)`), "Accessibility"},
	{regexp.MustCompile(`(?i)requires full disk access|privacy database could not be read|` +
		`TCC\.db.*(authorization denied|unable to open|not permitted)|(authorization denied|unable to open database).*TCC\.db`), "SystemPolicyAllFiles"},
}

// notPermitted is what a denied file access prints.
var notPermitted = regexp.MustCompile(`(?i)operation not permitted`)

// Folders of the home that macOS protects, with the permission of each. The
// ones under Library have no dialog of their own: only Full Disk Access
// opens them.
var protectedFolders = []struct {
	re      *regexp.Regexp
	service string
}{
	{regexp.MustCompile(`/Users/[^/\s]+/Desktop(/|\b)`), "SystemPolicyDesktopFolder"},
	{regexp.MustCompile(`/Users/[^/\s]+/Documents(/|\b)`), "SystemPolicyDocumentsFolder"},
	{regexp.MustCompile(`/Users/[^/\s]+/Downloads(/|\b)`), "SystemPolicyDownloadsFolder"},
	{regexp.MustCompile(`/Users/[^/\s]+/(\.Trash|Library/(Mail|Messages|Safari|Cookies|Calendars|Reminders|Containers|Group Containers|` +
		`Metadata|Suggestions|HomeKit|IdentityServices|Biome|Sharing|Assistant|DoNotDisturb|Autosave Information|` +
		`Application Support/(com\.apple\.TCC|AddressBook|CallHistoryDB|CallHistoryTransactions|MobileSync|Knowledge|FileProvider)))(/|\b)`), "SystemPolicyAllFiles"},
	{regexp.MustCompile(`/Library/Application Support/com\.apple\.TCC(/|\b)`), "SystemPolicyAllFiles"},
}

// BlockedAccess looks at what a command printed and reports the privacy
// permission whose absence stopped it. A plain "Operation not permitted"
// counts only on a folder macOS protects: elsewhere it is file ownership or
// System Integrity Protection, which no permission lifts.
func BlockedAccess(output string) (service string, ok bool) {
	for _, m := range accessMarks {
		if m.re.MatchString(output) {
			return m.service, true
		}
	}
	for _, line := range strings.Split(output, "\n") {
		if !notPermitted.MatchString(line) {
			continue
		}
		for _, f := range protectedFolders {
			if f.re.MatchString(line) {
				return f.service, true
			}
		}
	}
	return "", false
}

// AsksItself reports whether macOS shows its own dialog for a permission the
// first time an app needs it. Forgetting an earlier "Don't Allow" makes the
// dialog come back; the rest can only be turned on in System Settings.
func AsksItself(service string) bool {
	switch ShortService(service) {
	case "AppleEvents", "SystemPolicyDesktopFolder", "SystemPolicyDocumentsFolder", "SystemPolicyDownloadsFolder",
		"SystemPolicyNetworkVolumes", "SystemPolicyRemovableVolumes", "Camera", "Microphone":
		return true
	}
	return false
}

var bundleID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.\-]*$`)

// termProgramBundles maps common TERM_PROGRAM values to their macOS bundle IDs
// and display names when __CFBundleIdentifier is unset (e.g. inside tmux or
// terminals that do not export it).
var termProgramBundles = map[string]struct{ bundle, name string }{
	"Apple_Terminal": {"com.apple.Terminal", "Terminal"},
	"iTerm.app":      {"com.googlecode.iterm2", "iTerm"},
	"ghostty":        {"com.mitchellh.ghostty", "Ghostty"},
	"WarpTerminal":   {"dev.warp.Warp-Stable", "Warp"},
	"WezTerm":        {"com.github.wez.wezterm", "WezTerm"},
	"vscode":         {"com.microsoft.VSCode", "Visual Studio Code"},
	"Cursor":         {"com.todesktop.230313mzl4w4u92", "Cursor"},
	"Hyper":          {"co.zeit.hyper", "Hyper"},
	"kitty":          {"net.kovidgoyal.kitty", "kitty"},
	"Alacritty":      {"org.alacritty", "Alacritty"},
	"zed":            {"dev.zed.Zed", "Zed"},
}

// hostAncestor walks parent processes to find the enclosing .app bundle when
// environment variables do not identify the host app. Tests may replace it.
var hostAncestor = defaultHostAncestor

func defaultHostAncestor() (bundle, name, appBundlePath string) {
	pid := os.Getpid()
	for i := 0; i < 16 && pid > 1; i++ {
		out, err := Output("ps", "-o", "ppid=,comm=", "-p", strings.TrimSpace(itoa(pid)))
		if err != nil {
			return "", "", ""
		}
		line := strings.TrimSpace(string(out))
		sp := strings.IndexAny(line, " \t")
		if sp <= 0 {
			return "", "", ""
		}
		ppid := atoi(strings.TrimSpace(line[:sp]))
		comm := strings.TrimSpace(line[sp:])
		if idx := strings.Index(comm, ".app/"); idx > 0 {
			appBundlePath = comm[:idx+4]
			plist := readPlist(appBundlePath + "/Contents/Info.plist")
			b := asString(plist["CFBundleIdentifier"])
			n := asString(plist["CFBundleDisplayName"])
			if n == "" {
				n = asString(plist["CFBundleName"])
			}
			if n == "" {
				n = strings.TrimSuffix(posix.Base(appBundlePath), ".app")
			}
			if bundleID.MatchString(b) {
				return b, n, appBundlePath
			}
		}
		if ppid <= 1 || ppid == pid {
			break
		}
		pid = ppid
	}
	return "", "", ""
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func atoi(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		n = n*10 + int(s[i]-'0')
	}
	return n
}

// HostApp is the app macOS holds responsible for what omega does, the one a
// permission has to be given to: the terminal omega runs in, or omega's own
// window. bundle is empty when it cannot be told.
func HostApp() (bundle, name string) {
	if b := os.Getenv("__CFBundleIdentifier"); bundleID.MatchString(b) {
		bundle = b
		if out, err := Output("mdfind", "kMDItemCFBundleIdentifier == '"+b+"'"); err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				if strings.HasSuffix(line, ".app") {
					name = strings.TrimSuffix(posix.Base(line), ".app")
					break
				}
			}
		}
	}
	if tp := os.Getenv("TERM_PROGRAM"); tp != "" {
		if m, ok := termProgramBundles[tp]; ok {
			if bundle == "" {
				bundle = m.bundle
			}
			if name == "" {
				name = m.name
			}
		} else if name == "" {
			name = strings.TrimSuffix(tp, ".app")
		}
	}
	if bundle == "" {
		if ab, an, _ := hostAncestor(); ab != "" {
			bundle = ab
			if name == "" {
				name = an
			}
		}
	}
	if name == "" {
		name = bundle
	}
	return bundle, name
}

// OpenPrivacyPane opens System Settings on the list of a permission.
func OpenPrivacyPane(service string) error {
	_, err := Output("/bin/sh", "-c", PrivacyPane(service))
	return err
}

// ForgetAnswer makes macOS forget what the user answered when bundle asked
// for a permission, so its dialog is shown again the next time.
func ForgetAnswer(service, bundle string) error {
	if !bundleID.MatchString(bundle) {
		return os.ErrInvalid
	}
	_, err := Output("tccutil", "reset", ShortService(service), bundle)
	return err
}
