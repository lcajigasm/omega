package customsteps

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/lcajigasm/omega/internal/stepsign"
)

func TestCustomStepsDecode(t *testing.T) {
	sample := `
[[steps]]
id = "test-custom"
name = "Test Custom Step"
category = "clean"
command = "echo clean"
risk = "safe"

[hooks]
pre_full = "echo pre"
`
	var csf CustomStepsFile
	_, err := toml.Decode(sample, &csf)
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if len(csf.Steps) != 1 {
		t.Fatalf("expected 1 step, got %d", len(csf.Steps))
	}
	if csf.Steps[0].ID != "test-custom" {
		t.Errorf("expected step id 'test-custom', got %s", csf.Steps[0].ID)
	}
	if csf.Hooks["pre_full"] != "echo pre" {
		t.Errorf("expected hook 'echo pre', got %s", csf.Hooks["pre_full"])
	}
}

func TestRollbackSmoke(t *testing.T) {
	ctx := context.Background()
	msg, err := Rollback(ctx)
	// The system's restore point service may not answer in time on a CI
	// runner (Get-ComputerRestorePoint on Windows): that is the machine,
	// not omega.
	if err != nil && strings.Contains(err.Error(), "timed out") {
		t.Skipf("the system did not answer in time: %v", err)
	}
	if err != nil {
		t.Fatalf("Rollback returned error: %v", err)
	}
	if msg == "" {
		t.Errorf("expected non-empty message from Rollback")
	}
}

func TestStepsKeyRejectsAnUnsignedStep(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	dir := filepath.Join(root, "omega", "steps.d")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	body := "[[steps]]\nid = \"echo-step\"\nname = \"Echo\"\ncategory = \"clean\"\ncommand = \"echo hi\"\nrisk = \"safe\"\n"
	if err := os.WriteFile(filepath.Join(dir, "echo.toml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	key := []byte("test-key-not-a-secret")
	if err := os.WriteFile(filepath.Join(root, "omega", "steps.key"), key, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, problems := Load(); len(problems) != 1 || !strings.Contains(problems[0], "echo-step") {
		t.Fatalf("unsigned step: %#v", problems)
	}
	sig := stepsign.Sign(key, "echo-step", "echo hi")
	signed := body + "signature = \"" + sig + "\"\n"
	if err := os.WriteFile(filepath.Join(dir, "echo.toml"), []byte(signed), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, problems := Load()
	if len(problems) != 0 || len(loaded) != 1 || loaded[0].ID != "echo-step" {
		t.Fatalf("signed step: loaded=%#v problems=%#v", loaded, problems)
	}
}
