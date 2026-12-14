//go:build unix

package cli

import (
	"context"
	"errors"

	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/runner"
)

// Signal only a helper copy of the test binary. The stand-in package manager
// starts a child in the command group before interrupting the CLI.
func TestRunSignalStopsProcessTree(t *testing.T) {
	if mode := os.Getenv("OMEGA_TEST_INTERRUPT_STAGE"); mode != "" {
		dir := os.Getenv("OMEGA_TEST_INTERRUPT_DIR")
		runner.Configure(nil, dir)
		switch mode {
		case "inventory":
			os.Args = []string{"omega", "export", filepath.Join(dir, "result.json")}
		case "install":
			os.Args = []string{"omega", "bootstrap", filepath.Join(dir, "input.json"), "--yes"}
		case "hook":
			os.Args = []string{"omega", "clean", "--no-ai"}
			hookRun = func(ctx context.Context, name string) error {
				runner.Run(ctx, "brew "+name, 10*time.Second, nil)
				return errors.New("stop after fake hook")
			}
		}
		var code exitCode
		if err := Execute("test"); !errors.As(err, &code) || int(code) != agent.ExitCancelled {
			t.Fatalf("expected cancellation, got %v", err)
		}
		return
	}
	for _, mode := range []string{"inventory", "hook", "install"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "input.json"), `{"homebrew":["one"],"casks":["two"]}`)
			script := `#!/bin/sh
cd "$OMEGA_TEST_INTERRUPT_DIR" || exit 1
if [ "$OMEGA_TEST_INTERRUPT_STAGE" = install ] && [ "$1" = list ]; then exit 0; fi
echo "$*" >> calls
sleep 15 &
child=$!
echo "$child" > pid
trap 'wait "$child"; exit 1' TERM
kill -TERM "$OMEGA_TEST_INTERRUPT_PID"
wait "$child"
`
			if err := os.WriteFile(filepath.Join(dir, "brew"), []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "/bin/sh", "-c", `export OMEGA_TEST_INTERRUPT_PID=$$; exec "$0" -test.run '^TestRunSignalStopsProcessTree$'`, os.Args[0])
			cmd.Env = append(os.Environ(), "OMEGA_TEST_INTERRUPT_STAGE="+mode, "OMEGA_TEST_INTERRUPT_DIR="+dir, "PATH="+dir+":/usr/bin:/bin", "HOME="+dir, "XDG_CONFIG_HOME="+dir, "XDG_STATE_HOME="+dir, "XDG_CACHE_HOME="+dir)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			b, err := os.ReadFile(filepath.Join(dir, "pid"))
			if err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
			if err != nil || pid <= 0 {
				t.Fatalf("bad pid %q", b)
			}
			if !errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
				t.Errorf("child %d survived", pid)
			}
			calls, _ := os.ReadFile(filepath.Join(dir, "calls"))
			if strings.Count(string(calls), "\n") != 1 {
				t.Errorf("unexpected calls %s", calls)
			}
		})
	}
}
