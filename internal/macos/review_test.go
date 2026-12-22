package macos

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestReviewUpdates(t *testing.T) {
	list := "* Label: macOS 15.3\nTitle: macOS, Version: 15.3,\n* Label: macOS 26\nTitle: macOS, Version: 26.0, Action: restart,\n* Label: Command Line Tools for Xcode\nVersion: 26.0"
	p := Preflight{"15.2", 20 << 30, true, true, true}
	u := classifyUpdates(list, p)
	if len(u) != 3 || u[0].Deferred != "" || u[1].Kind != "major" || u[1].Deferred == "" || u[2].Kind != "developer" {
		t.Fatal(u)
	}
	for _, bad := range []Preflight{{"15", 0, true, true, true}, {"15", 20 << 30, false, true, true}, {"15", 20 << 30, true, false, true}, {"15", 20 << 30, true, true, false}} {
		if classifyUpdates(list, bad)[0].Deferred == "" {
			t.Fatal(bad)
		}
	}
}

func TestSharedGroup(t *testing.T) {
	g := map[string][]string{}
	for _, id := range []string{"vendor.first", "vendor.second"} {
		addGroups(g, id, map[string]any{"com.apple.security.application-groups": []any{"group.vendor"}})
	}
	if len(g["group.vendor"]) != 2 {
		t.Fatal(g)
	}
}

func TestPreferenceUndoGuard(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("requires shell")
	}
	if _, err := exec.LookPath("shasum"); err != nil && runtime.GOOS != "windows" {
		t.Skip("requires shasum")
	}
	old := Output
	defer func() { Output = old }()
	Output = func(string, ...string) ([]byte, error) { return []byte("1\n"), nil }
	c, err := protectUndo(preference(Change{Command: "true", Undo: ": > restored"}, "com.apple.dock", "autohide"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	run := func(value, mode string) error {
		command := strings.Replace(c.Undo, "/usr/bin/defaults read 'com.apple.dock' 'autohide'", "echo "+value, 1)
		if runtime.GOOS == "windows" {
			// Model the exact Darwin shasum output, independent of MSYS
			// binary mode, PATH and CRLF conversion.
			digest := fmt.Sprintf("%x  -", sha256.Sum256([]byte(value+"\n")))
			command = strings.Replace(command, "echo "+value+" | /usr/bin/shasum -a 256", "printf '%s' "+shellQuote(digest), 1)
		}
		i := strings.Index(command, "/usr/bin/osascript")
		j := strings.Index(command[i:], ")\" = free")
		command = command[:i] + "echo " + mode + command[i+j:]
		cmd := exec.Command("sh", "-c", command)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("%w: %s", err, out)
		}
		return nil
	}
	if run("2", "free") == nil || run("1", "managed") == nil {
		t.Fatal("unsafe undo")
	}
	if _, err := os.Stat(filepath.Join(dir, "restored")); !os.IsNotExist(err) {
		t.Fatal("user preference overwritten")
	}
	if err := run("1", "free"); err != nil {
		t.Fatal(err)
	}
}
