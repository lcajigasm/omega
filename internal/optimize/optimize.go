// Package optimize lists OS maintenance tasks with honest skip reasons
// (Mole Optimize-style): each task says why it was omitted when a precheck fails.
package optimize

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Task is one maintenance action with a precheck.
type Task struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Risk    string `json:"risk"` // read-only | normal | dangerous
	Command string `json:"command,omitempty"`
	Why     string `json:"why"`
	Skip    string `json:"skip,omitempty"` // filled when omitted
	Ready   bool   `json:"ready"`
}

// Report is the Optimize pass result.
type Report struct {
	OS      string `json:"os"`
	Ready   []Task `json:"ready"`
	Skipped []Task `json:"skipped"`
}

var (
	lookPath = exec.LookPath
	stat     = os.Stat
	runCmd   = func(ctx context.Context, name string, args ...string) (string, error) {
		out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
		return string(out), err
	}
	userHome = os.UserHomeDir
	goos     = runtime.GOOS
)

// Assess returns every known optimize task for this OS, with Skip filled when
// a precheck fails so the UI can show "omitido porque…".
func Assess(ctx context.Context) Report {
	rep := Report{OS: goos}
	for _, t := range catalog() {
		t = applyPrecheck(ctx, t)
		if t.Ready {
			rep.Ready = append(rep.Ready, t)
		} else {
			rep.Skipped = append(rep.Skipped, t)
		}
	}
	return rep
}

func catalog() []Task {
	switch goos {
	case "darwin":
		return []Task{
			{ID: "ql-cache", Title: "Rebuild Quick Look cache", Risk: "normal",
				Command: "qlmanage -r cache", Why: "Corrupt previews after app updates"},
			{ID: "ql-reset", Title: "Reset Quick Look generators", Risk: "normal",
				Command: "qlmanage -r", Why: "Generators stuck after installing a new preview plugin"},
			{ID: "spotlight-volume", Title: "Reindex Spotlight on /", Risk: "dangerous",
				Command: "sudo mdutil -E /", Why: "Spotlight results missing or stale"},
			{ID: "dns-flush", Title: "Flush DNS cache", Risk: "normal",
				Command: "sudo dscacheutil -flushcache; sudo killall -HUP mDNSResponder", Why: "Stale DNS after VPN or network changes"},
			{ID: "font-cache", Title: "Clear user font caches", Risk: "normal",
				Command: "atsutil databases -removeUser", Why: "Fonts missing in apps after install"},
			{ID: "sqlite-vacuum-chrome", Title: "VACUUM Chrome History (if closed)", Risk: "dangerous",
				Why: "Shrink bloated browser History DB"},
			{ID: "orphaned-agents", Title: "List LaunchAgents whose binary is gone", Risk: "read-only",
				Why: "Orphaned login/background jobs left by uninstalled apps"},
			{ID: "local-snapshots", Title: "List local Time Machine snapshots", Risk: "read-only",
				Command: "tmutil listlocalsnapshots /", Why: "Local snapshots inflate System Data"},
		}
	case "linux":
		return []Task{
			{ID: "font-cache", Title: "Rebuild font cache", Risk: "normal", Command: "fc-cache -f", Why: "Fonts missing after install"},
			{ID: "thumbnails", Title: "Clear thumbnail cache", Risk: "normal", Why: "Thumbnail cache under ~/.cache/thumbnails"},
			{ID: "journal-vacuum", Title: "Vacuum journal to 200M", Risk: "dangerous", Command: "sudo journalctl --vacuum-size=200M", Why: "Journal eating disk"},
			{ID: "dns-flush", Title: "Flush systemd-resolved cache", Risk: "normal", Command: "sudo resolvectl flush-caches", Why: "Stale DNS"},
		}
	case "windows":
		return []Task{
			{ID: "dns-flush", Title: "Flush DNS cache", Risk: "normal", Command: "ipconfig /flushdns", Why: "Stale DNS"},
			{ID: "thumbnails", Title: "Clear thumbnail cache", Risk: "normal", Why: "Explorer thumbnail cache"},
			{ID: "temp", Title: "Clear user TEMP", Risk: "normal", Why: "Leftover installer files in %TEMP%"},
		}
	}
	return nil
}

func applyPrecheck(ctx context.Context, t Task) Task {
	home, _ := userHome()
	switch t.ID {
	case "ql-cache", "ql-reset":
		if _, err := lookPath("qlmanage"); err != nil {
			t.Skip = "qlmanage not found"
			return t
		}
		t.Ready = true
	case "spotlight-volume":
		if _, err := lookPath("mdutil"); err != nil {
			t.Skip = "mdutil not found"
			return t
		}
		t.Ready = true
	case "dns-flush":
		if goos == "darwin" {
			if _, err := lookPath("dscacheutil"); err != nil {
				t.Skip = "dscacheutil not found"
				return t
			}
		}
		if goos == "linux" {
			if _, err := lookPath("resolvectl"); err != nil {
				t.Skip = "systemd-resolved (resolvectl) not available"
				return t
			}
		}
		t.Ready = true
	case "font-cache":
		if goos == "darwin" {
			if _, err := lookPath("atsutil"); err != nil {
				t.Skip = "atsutil not found"
				return t
			}
		}
		if goos == "linux" {
			if _, err := lookPath("fc-cache"); err != nil {
				t.Skip = "fc-cache not found"
				return t
			}
		}
		t.Ready = true
	case "sqlite-vacuum-chrome":
		db := filepath.Join(home, "Library/Application Support/Google/Chrome/Default/History")
		if goos != "darwin" {
			t.Skip = "Chrome History vacuum is wired for macOS paths in this pass"
			return t
		}
		if _, err := stat(db); err != nil {
			t.Skip = "Chrome History not found"
			return t
		}
		// Chrome locks History while open.
		if chromeRunning(ctx) {
			t.Skip = "Chrome is running (close it before VACUUM)"
			return t
		}
		t.Command = "sqlite3 " + shellQuote(db) + " 'VACUUM;'"
		if _, err := lookPath("sqlite3"); err != nil {
			t.Skip = "sqlite3 not installed"
			return t
		}
		t.Ready = true
	case "orphaned-agents":
		t.Command = "omega optimize --orphaned-agents"
		t.Ready = true
	case "local-snapshots":
		if _, err := lookPath("tmutil"); err != nil {
			t.Skip = "tmutil not found"
			return t
		}
		t.Ready = true
	case "thumbnails":
		switch goos {
		case "linux":
			p := filepath.Join(home, ".cache/thumbnails")
			if _, err := stat(p); err != nil {
				t.Skip = "no ~/.cache/thumbnails"
				return t
			}
			t.Command = "rm -rf ~/.cache/thumbnails/*"
			t.Ready = true
		case "windows":
			t.Command = `Remove-Item -Recurse -Force "$env:LOCALAPPDATA\Microsoft\Windows\Explorer\thumbcache_*.db" -ErrorAction SilentlyContinue`
			t.Ready = true
		default:
			t.Skip = "not applicable"
		}
	case "journal-vacuum":
		if _, err := lookPath("journalctl"); err != nil {
			t.Skip = "journalctl not found"
			return t
		}
		t.Ready = true
	case "temp":
		t.Command = `Remove-Item -Recurse -Force "$env:TEMP\*" -ErrorAction SilentlyContinue`
		t.Ready = true
	default:
		t.Skip = "unknown task"
	}
	_ = ctx
	return t
}

func chromeRunning(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := runCmd(ctx, "pgrep", "-x", "Google Chrome")
	return err == nil && strings.TrimSpace(out) != ""
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
