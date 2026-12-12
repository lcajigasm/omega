package migrate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFromTopgradeMapsDisableAndCommands(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "topgrade.toml")
	body := `
[misc]
disable = ["brew_cask", "containers", "gnome_shell"]

[commands]
"hello" = "echo hi"
`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := FromTopgrade(path)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(rep.SkipSteps, ",")
	for _, want := range []string{"brew-greedy", "docker"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("skip_steps=%v want %s", rep.SkipSteps, want)
		}
	}
	if strings.Contains(joined, "gnome") {
		t.Fatalf("gnome_shell should map away: %v", rep.SkipSteps)
	}
	if len(rep.Custom) != 1 || !strings.Contains(rep.Custom[0], "echo hi") {
		t.Fatalf("custom=%v", rep.Custom)
	}
	if !strings.Contains(rep.OmegaTOML, "skip_steps") || !strings.Contains(rep.OmegaTOML, "brew-greedy") {
		t.Fatalf("fragment=%s", rep.OmegaTOML)
	}
	if !strings.Contains(rep.StepsD, `id = "hello"`) || !strings.Contains(rep.StepsD, "echo hi") {
		t.Fatalf("steps_d=%s", rep.StepsD)
	}
}
