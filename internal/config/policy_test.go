package config

import (
	"os"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/policy"
)

func TestPolicyAllowListSkipsOtherSteps(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := os.MkdirAll(Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "deny_substrings = [\"NEVER_RUN_MARKER\"]\nallow_steps = [\"disk\"]\n"
	if err := os.WriteFile(policy.Path(Dir()), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.AllowsStep("disk") || cfg.AllowsStep("trash") {
		t.Fatalf("allow disk=%v trash=%v", cfg.AllowsStep("disk"), cfg.AllowsStep("trash"))
	}
	if !cfg.Skipped("trash") || cfg.Skipped("disk") {
		t.Fatalf("skipped trash=%v disk=%v", cfg.Skipped("trash"), cfg.Skipped("disk"))
	}
	if len(cfg.SkipSteps) != 0 {
		t.Fatalf("policy must not rewrite skip_steps: %v", cfg.SkipSteps)
	}
	if !cfg.CommandDenied("echo NEVER_RUN_MARKER") || cfg.CommandDenied("echo ok") {
		t.Fatal("deny_substrings was not applied")
	}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(Path())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(saved), "NEVER_RUN_MARKER") || strings.Contains(string(saved), "allow_steps") {
		t.Fatalf("config.toml absorbed the policy:\n%s", saved)
	}
}

func TestBrokenPolicyFailsLoad(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := os.MkdirAll(Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(policy.Path(Dir()), []byte("deny_substrings = [\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil {
		t.Fatal("a broken policy.toml was accepted")
	}
}
