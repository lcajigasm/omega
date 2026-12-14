package cli

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/telemetry"
)

func TestErasePrivateHistory(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := os.MkdirAll(agent.RunsDir(), 0700); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(agent.RunsDir(), "2026-01-01_120000.log")
	if err := os.WriteFile(log, []byte("secret"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := telemetry.Record("on", "crash", "dev"); err != nil {
		t.Fatal(err)
	}
	for _, confirm := range []bool{false, true} {
		c := privacyCmd()
		args := []string{"--erase-history", "--json"}
		if confirm {
			args = append(args, "--yes")
		}
		c.SetArgs(args)
		if err := c.Execute(); (err == nil) != confirm {
			t.Fatalf("confirm=%t: %v", confirm, err)
		}
		for _, path := range []string{log, telemetry.Path()} {
			if _, err := os.Stat(path); os.IsNotExist(err) != confirm {
				t.Fatalf("confirm=%t: %v", confirm, err)
			}
		}
	}
}

func TestMCPRejectsTrashChecks(t *testing.T) {
	old := runOmega
	defer func() { runOmega = old }()
	runOmega = func(context.Context, ...string) (string, error) { t.Fatal("unexpected execution"); return "", nil }
	for _, tool := range mcpTools() {
		if tool.Name == "omega_set_limit" || tool.Name == "omega_apply_check" {
			for _, id := range []string{"trash", "recycle-bin"} {
				if _, err := tool.call(context.Background(), map[string]any{"check": id, "value": "1"}); err == nil {
					t.Fatalf("accepted %s", id)
				}
			}
		}
	}
}
