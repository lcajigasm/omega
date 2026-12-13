package blueprint

import (
	"testing"

	"github.com/lcajigasm/omega/internal/config"
)

func TestDiffIgnoresHostAndDate(t *testing.T) {
	a := &SystemBlueprint{
		Hostname: "mac-a", Version: "1", Platform: "darwin",
		Homebrew: []string{"ripgrep", "fd"},
		Config:   &config.Config{Provider: "anthropic", SkipSteps: []string{"docker"}},
	}
	b := &SystemBlueprint{
		Hostname: "mac-b", Version: "2", Platform: "darwin",
		Homebrew: []string{"fd", "jq"},
		Config:   &config.Config{Provider: "anthropic", SkipSteps: []string{"docker"}},
	}
	got := Diff(a, b)
	if len(got) != 1 || got[0].Field != "homebrew" {
		t.Fatalf("changes = %+v, want only homebrew", got)
	}
	if len(got[0].OnlyA) != 1 || got[0].OnlyA[0] != "ripgrep" || got[0].OnlyB[0] != "jq" {
		t.Fatalf("homebrew = %+v", got[0])
	}
}

func TestDiffSkipSteps(t *testing.T) {
	a := &SystemBlueprint{Config: &config.Config{SkipSteps: []string{"docker"}}}
	b := &SystemBlueprint{Config: &config.Config{SkipSteps: []string{"simulators"}}}
	got := Diff(a, b)
	if len(got) != 1 || got[0].Field != "config.skip_steps" {
		t.Fatalf("%+v", got)
	}
}
