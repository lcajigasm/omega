package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/aiagents"
	"github.com/lcajigasm/omega/internal/stepsign"
	"github.com/lcajigasm/omega/internal/telemetry"
)

func isolateConfig(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
}

func TestTelemetryStaysOffUntilAsked(t *testing.T) {
	isolateConfig(t)
	out, err := execRoot(t, "telemetry", "status")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "off") {
		t.Fatalf("status: %s", out)
	}
	if _, err := os.Stat(telemetry.Path()); !os.IsNotExist(err) {
		t.Fatalf("telemetry file exists while off: %v", err)
	}
	if _, err := execRoot(t, "telemetry", "on"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(telemetry.Path())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "prompt") || strings.Contains(string(data), "/") || strings.Contains(string(data), "~") {
		t.Fatalf("event holds a prompt or a path: %s", data)
	}
	if !strings.Contains(string(data), `"name":"cli.telemetry"`) {
		t.Fatalf("event: %s", data)
	}
}

func TestAgentsWatchDoesNotEnd(t *testing.T) {
	isolateConfig(t)
	old := agentScan
	now := time.Now()
	agentScan = func() (*aiagents.Report, error) {
		return &aiagents.Report{
			Taken: now,
			Sessions: []aiagents.Session{{
				Agent: "claude", ID: "abc123", Status: aiagents.Idle, Since: now.Add(-3 * time.Hour),
			}},
			Leftovers: []aiagents.Group{{
				Agent: "codex", Session: "left1", Procs: []aiagents.Proc{{PID: 42}},
			}},
		}, nil
	}
	t.Cleanup(func() { agentScan = old })
	out, err := execRoot(t, "agents", "watch", "--after", "30m")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "abc123") || !strings.Contains(out, "left1") {
		t.Fatalf("watch: %s", out)
	}
	if strings.Contains(strings.ToLower(out), "ended") {
		t.Fatalf("watch ended a process: %s", out)
	}
}

func TestExportDiff(t *testing.T) {
	isolateConfig(t)
	dir := t.TempDir()
	a := filepath.Join(dir, "a.json")
	b := filepath.Join(dir, "b.json")
	if err := os.WriteFile(a, []byte(`{"hostname":"one","homebrew":["ripgrep","fd"],"platform":"darwin"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte(`{"hostname":"two","homebrew":["fd","jq"],"platform":"darwin"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := execRoot(t, "export", "diff", a, b)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "hostname") || strings.Contains(out, "one") {
		t.Fatalf("hostname leaked into the diff: %s", out)
	}
	if !strings.Contains(out, "ripgrep") || !strings.Contains(out, "jq") {
		t.Fatalf("diff: %s", out)
	}
}

func TestRescueNamesTheFirstFailedStep(t *testing.T) {
	isolateConfig(t)
	path := filepath.Join(t.TempDir(), "run.log")
	body := "[run_step:brew exit=1 2s]\n[run_step:npm exit=1 1s]\n## update (ended with an error: its summary may be incomplete)\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := execRoot(t, "rescue", "--log", path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "brew") || !strings.Contains(out, "npm") {
		t.Fatalf("rescue: %s", out)
	}
	if !strings.Contains(out, "rollback") {
		t.Fatalf("rescue did not point at rollback: %s", out)
	}
}

func TestRescueSnapshotIsOptIn(t *testing.T) {
	isolateConfig(t)
	path := filepath.Join(t.TempDir(), "run.log")
	if err := os.WriteFile(path, []byte("[run_step:brew exit=1 1s]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	called := 0
	old := rescueSnapshot
	rescueSnapshot = func(context.Context, string) (string, error) {
		called++
		return "local snapshot", nil
	}
	t.Cleanup(func() { rescueSnapshot = old })
	if _, err := execRoot(t, "rescue", "--log", path); err != nil {
		t.Fatal(err)
	}
	if called != 0 {
		t.Fatalf("snapshot ran without --snapshot (%d)", called)
	}
	out, err := execRoot(t, "rescue", "--log", path, "--snapshot")
	if err != nil {
		t.Fatal(err)
	}
	if called != 1 || !strings.Contains(out, "local snapshot") {
		t.Fatalf("called=%d out=%s", called, out)
	}
}

func TestStepsSignAndVerify(t *testing.T) {
	isolateConfig(t)
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "steps.key")
	if err := os.WriteFile(keyPath, []byte("test-key-not-a-secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sigOut, err := execRoot(t, "steps", "sign", "--key", keyPath, "--id", "echo-step", "--command", "echo hi")
	if err != nil {
		t.Fatal(err)
	}
	sig := strings.TrimSpace(sigOut)
	if sig != stepsign.Sign([]byte("test-key-not-a-secret"), "echo-step", "echo hi") {
		t.Fatalf("sig %q", sig)
	}
	step := filepath.Join(dir, "echo.toml")
	body := "[[steps]]\nid = \"echo-step\"\ncommand = \"echo hi\"\nsignature = \"" + sig + "\"\n"
	if err := os.WriteFile(step, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := execRoot(t, "steps", "verify", step, "--key", keyPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "echo-step") {
		t.Fatalf("verify: %s", out)
	}
	bad := strings.Replace(body, sig, sig[:8]+"00000000"+sig[16:], 1)
	if err := os.WriteFile(step, []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := execRoot(t, "steps", "verify", step, "--key", keyPath); err == nil {
		t.Fatal("a bad signature verified")
	}
}
