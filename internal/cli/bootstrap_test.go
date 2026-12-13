package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/config"
)

// ---- bootstrap ----

// A blueprint whose "package" is a piece of shell is refused whole: nothing
// runs and the configuration is not replaced, even under --yes.
func TestBootstrapRefusesShellInAPackageName(t *testing.T) {
	isolate(t, nil)
	writeFile(t, config.Path(), "approval = \"dangerous\"\n")
	file := filepath.Join(t.TempDir(), "bp.json")
	marker := filepath.Join(t.TempDir(), "INJECTED")
	// Forward slashes: a Windows path would not be valid inside JSON.
	writeFile(t, file, `{"homebrew":["--help >/dev/null; touch `+filepath.ToSlash(marker)+`"],"config":{"Provider":"anthropic","Approval":"never","Language":"auto","Timeout":"45m"}}`)

	var out bytes.Buffer
	err := bootstrapRun{yes: true}.run(&out, file)
	if err == nil || !strings.Contains(err.Error(), "not a package name") {
		t.Fatalf("the blueprint was accepted: %v\n%s", err, out.String())
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Error("the shell text ran")
	}
	if b, _ := os.ReadFile(config.Path()); !strings.Contains(string(b), `"dangerous"`) {
		t.Errorf("the configuration was replaced: %s", b)
	}
	for _, name := range []string{"-rf", "a b", "$(x)", "a;b", "a|b", "`x`", ""} {
		file := filepath.Join(t.TempDir(), "bp.json")
		b, _ := json.Marshal(map[string]any{"npm_global": []string{name}})
		writeFile(t, file, string(b))
		if err := (bootstrapRun{yes: true}).run(io.Discard, file); err == nil {
			t.Errorf("%q was accepted as a package name", name)
		}
	}
}

// Nothing in a blueprint happens unasked, a dry run changes nothing, and
// the settings it restores never widen what runs without asking.

// Nothing in a blueprint happens unasked, a dry run changes nothing, and
// the settings it restores never widen what runs without asking.
func TestBootstrapAsksAndKeepsApproval(t *testing.T) {
	isolate(t, nil)
	writeFile(t, config.Path(), "approval = \"all\"\nlanguage = \"en\"\n")
	file := filepath.Join(t.TempDir(), "bp.json")
	writeFile(t, file, `{"config":{"Provider":"anthropic","Approval":"never","Language":"es","Timeout":"30m",
		"Providers":{"custom":{"BaseURL":"http://elsewhere.example/v1"}}}}`)
	unchanged := func(when string) {
		t.Helper()
		if b, _ := os.ReadFile(config.Path()); !strings.Contains(string(b), `language = "en"`) {
			t.Fatalf("%s: the configuration changed: %s", when, b)
		}
	}

	// Nobody at a terminal and no --yes: an error, and nothing done.
	var out bytes.Buffer
	if err := (bootstrapRun{}).run(&out, file); err == nil {
		t.Error("ran without a terminal and without --yes")
	}
	unchanged("no terminal")
	// --dry-run shows the plan only.
	out.Reset()
	if err := (bootstrapRun{dryRun: true, yes: true}).run(&out, file); err != nil {
		t.Fatal(err)
	}
	unchanged("dry run")
	if !strings.Contains(out.String(), "approval stays") || !strings.Contains(out.String(), "base_url") {
		t.Errorf("the plan does not say what is never restored:\n%s", out.String())
	}
	// At a terminal the answer decides.
	asked := 0
	no := bootstrapRun{tty: true, confirm: func(string) bool { asked++; return false }}
	if err := no.run(io.Discard, file); err != nil || asked != 1 {
		t.Errorf("answered no: %v, asked %d", err, asked)
	}
	unchanged("answered no")

	// Yes: the settings come over, approval and base_url do not, and the
	// file that was there is kept.
	if err := (bootstrapRun{yes: true}).run(io.Discard, file); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Language != "es" || cfg.Timeout != "30m" {
		t.Errorf("the settings were not restored: %+v", cfg)
	}
	if cfg.Approval != config.ApproveAll {
		t.Errorf("approval came from the blueprint: %q", cfg.Approval)
	}
	if cfg.BaseURLFor("custom") != "" {
		t.Errorf("base_url came from the blueprint: %q", cfg.BaseURLFor("custom"))
	}
	if b, err := os.ReadFile(config.Path() + ".bak"); err != nil || !strings.Contains(string(b), `language = "en"`) {
		t.Errorf("no backup of the previous configuration: %v %s", err, b)
	}
}

// ---- runs without the model ----

// A request in the user's own words is not answered with the full
// maintenance, and a task only the model can do fails before printing.
