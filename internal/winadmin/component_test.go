package winadmin

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/safety"
)

func TestWindowsCleanupReturnCode(t *testing.T) {
	if safety.Classify(ElevatedCleanup) == safety.Blocked {
		t.Fatal("cleanup blocked")
	}
	shell, err := exec.LookPath("pwsh")
	if err != nil {
		t.Skip("requires PowerShell")
	}
	for _, tc := range []struct {
		mock string
		code int
		msg  string
	}{
		{`throw 'denied'`, 1, "UAC cancelled"},
		{`return @{ExitCode=42}`, 42, ""},
	} {
		// Simulate the local desktop check and System32 even on Unix.
		script := strings.Replace(ElevatedCleanup, "[Environment]::SystemDirectory", "'/tmp'", 1)
		script = script[strings.Index(script, "$system="):]
		script = "function Start-Process { " + tc.mock + " }\n" + script
		cmd := exec.Command(shell, "-NoProfile", "-NonInteractive", "-Command", script)
		out, _ := cmd.CombinedOutput()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.code || !strings.Contains(string(out), tc.msg) {
			t.Fatalf("expected %d, got %v %s", tc.code, cmd.ProcessState, out)
		}
	}
}
