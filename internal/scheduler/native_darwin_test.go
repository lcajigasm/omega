package scheduler

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/runner"
)

// The opt-in integration test can only address a unique fixture job. Never
// call the user's Omega binary, even if the calendar interval is reached.
func TestNativeFixtureAgent(t *testing.T) {
	if os.Getenv("OMEGA_NATIVE_FIXTURES") != "1" {
		t.Skip("requires a logged-in test session")
	}
	oldRun, oldLabel, oldExe := run, macLaunchAgentLabel, executable
	macLaunchAgentLabel = fmt.Sprintf("org.omega.fixture.%d.%d", os.Getpid(), time.Now().UnixNano())
	defer func() { run, macLaunchAgentLabel, executable = oldRun, oldLabel, oldExe }()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	executable = func() (string, error) { return "/usr/bin/true", nil }
	reject := 0
	run = func(ctx context.Context, cmd string, timeout time.Duration) runner.Result {
		if reject > 0 && strings.HasPrefix(cmd, "launchctl bootstrap ") {
			reject--
			return runner.Result{ExitCode: 5}
		}
		if !strings.HasPrefix(cmd, "launchctl ") || !strings.Contains(cmd, macLaunchAgentLabel) {
			t.Fatal(cmd)
		}
		c, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		proc := exec.CommandContext(c, "/bin/sh", "-c", "/bin/"+cmd)
		b, err := proc.CombinedOutput()
		if err != nil && proc.ProcessState == nil {
			t.Fatal(err)
		}
		return runner.Result{ExitCode: proc.ProcessState.ExitCode(), Output: string(b)}
	}
	defer func() {
		if loaded, _ := launchState(); loaded {
			if err := unloadAgent(); err != nil {
				t.Error(err)
			}
		}
	}()
	for _, interval := range []string{"weekly", "daily"} {
		if err := Install(interval, "quick", 3, 5); err != nil {
			t.Fatal(err)
		}
		if st, err := Status(); err != nil || !st.Installed {
			t.Fatal(st, err)
		}
	}
	reject = 2
	if err := Install("monthly", "health", 7, 30); err == nil {
		t.Fatal("failed replacement reported as installed")
	}
	job, err := os.ReadFile(macPlistPath())
	if err != nil || !strings.Contains(string(job), "<string>quick</string>") || strings.Contains(string(job), "<key>Day</key>") {
		t.Fatal("previous definition lost", err)
	}
	if loaded, err := launchState(); err != nil || !loaded {
		t.Fatal("previous job not reloaded", err)
	}
	for range 2 {
		if err := Uninstall(); err != nil {
			t.Fatal(err)
		}
	}
}
