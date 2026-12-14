package customsteps

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lcajigasm/omega/internal/config"
)

func TestContractTrust(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := os.MkdirAll(config.Dir(), 0700); err != nil {
		t.Fatal(err)
	}
	key := []byte("unit-test")
	d := CustomStepDef{Version: 2, ID: "local", Name: "Example", Command: "echo ok", Risk: "normal", Capabilities: []string{"run"}, Permissions: []string{"shell"}}
	d.Signature = d.Sign(key)
	if err := d.Verify(key); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*CustomStepDef){
		func(s *CustomStepDef) { s.Name = "replacement" },
		func(s *CustomStepDef) { s.Command = "echo changed" },
		func(s *CustomStepDef) { s.Risk = "safe" },
		func(s *CustomStepDef) { s.Permissions = []string{"shell", "admin"} },
		func(s *CustomStepDef) { s.Version = 3 },
		func(s *CustomStepDef) { s.Capabilities = []string{"run", "detect"} },
	} {
		copy := d
		change(&copy)
		if copy.Verify(key) == nil {
			t.Fatal("accepted changed manifest")
		}
	}
	if err := os.WriteFile(filepath.Join(config.Dir(), "steps.revoked"), []byte(d.Signature+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if d.Verify(key) == nil {
		t.Fatal("accepted revoked signature")
	}
}

func TestContractRejectsUnsignedHooksAndEmptyKey(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir := filepath.Join(config.Dir(), "steps.d")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{"steps.key": " ", "steps.d/hooks.toml": "[hooks]\npre_update='echo blocked'", "steps.d/legacy.toml": "[[steps]]\nid='local'\ncommand='echo legacy'"} {
		if err := os.WriteFile(filepath.Join(config.Dir(), name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if loaded, problems := Load(); len(loaded) != 0 || len(problems) != 2 || len(Hooks("pre_update")) > 0 {
		t.Fatal(loaded, problems)
	}
}
