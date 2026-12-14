package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/steps"
)

// A word that is not a subcommand is an error on every command that only
// holds subcommands; on its own such a command shows its help.
func TestGroupCommandsRejectUnknownWords(t *testing.T) {
	isolate(t, nil)
	for _, name := range []string{"net", "audit", "git", "disk", "schedule", "completion", "auth", "config", "policy"} {
		// "zzz" is not the start of any subcommand: a unique start of one
		// is accepted, as everywhere in omega.
		if _, err := execRoot(t, name, "zzz"); err == nil || !strings.Contains(err.Error(), "unknown command") {
			t.Errorf("omega %s zzz: %v", name, err)
		}
		out, err := execRoot(t, name)
		if err != nil || !strings.Contains(out, "omega "+name) {
			t.Errorf("omega %s: %v\n%s", name, err, out)
		}
	}
}

func TestRunFlagsAreValidated(t *testing.T) {
	i18n.Init("en")
	for _, f := range []runFlags{{format: "yaml"}, {format: "xml"}, {effort: "bogus"}, {maxTurns: -3}, {maxCost: -1}} {
		if err := f.validate(); err == nil {
			t.Errorf("%+v was accepted", f)
		}
		// The task does not start.
		if err := runTask(agent.TaskClean, f); err == nil {
			t.Errorf("%+v started a task", f)
		}
	}
	for _, f := range []runFlags{{}, {format: "json"}, {format: "JSON"}, {format: "text"}, {effort: "xhigh"}, {maxTurns: 5, maxCost: 0.5}} {
		if err := f.validate(); err != nil {
			t.Errorf("%+v: %v", f, err)
		}
	}
	if _, err := execRoot(t, "full", "--format", "yaml"); err == nil {
		t.Error("omega full --format yaml was accepted")
	}
}

// A number that is not one, and a folder that is not there, are errors.

// A number that is not one, and a folder that is not there, are errors.
func TestBadArgumentsAreErrors(t *testing.T) {
	isolate(t, nil)
	for _, args := range [][]string{
		{"net", "ports", "abc"}, {"net", "ports", "0"}, {"net", "ports", "70000"},
		{"disk", "large", filepath.Join(t.TempDir(), "missing"), "50"},
		{"disk", "large", t.TempDir(), "xx"}, {"disk", "large", t.TempDir(), "-5"},
		{"disk", "artifacts", "abc"}, {"disk", "artifacts", "0"},
	} {
		if _, err := execRoot(t, args...); err == nil {
			t.Errorf("omega %v succeeded", args)
		}
	}
}

// The help of --model names its value "string", not "omega models", and
// the man page describes the flags as they behave.

// The help of --model names its value "string", not "omega models", and
// the man page describes the flags as they behave.
func TestHelpText(t *testing.T) {
	for _, lang := range i18n.Supported {
		i18n.Init(lang)
		name, usage := flagValueName(t, "model")
		if name != "string" || strings.Contains(usage, "`") {
			t.Errorf("%s: --model shows the value as %q (%s)", lang, name, usage)
		}
		long := i18n.T("cli.long")
		if !strings.Contains(long, "omega clean --no-ai --dry-run") || !strings.Contains(long, "omega health --no-ai") {
			t.Errorf("%s: missing offline examples", lang)
		}
	}
	i18n.Init("en")
	man := generateManPage(testRoot())
	for _, wrong := range []string{"YAML", "safe non-destructive", "only print errors"} {
		if strings.Contains(man, wrong) {
			t.Errorf("the man page still says %q", wrong)
		}
	}
	if c, _, _ := testRoot().Find([]string{"quick"}); strings.Contains(c.Long, "disk health") {
		t.Errorf("quick still promises a disk health check: %s", c.Long)
	}
}

func flagValueName(t *testing.T, flag string) (name, usage string) {
	t.Helper()
	f := testRoot().Flags().Lookup(flag)
	if f == nil {
		t.Fatalf("no --%s", flag)
	}
	// What cobra prints after the flag: a back-quoted word of the usage,
	// or the type.
	if i := strings.Index(f.Usage, "`"); i >= 0 {
		if j := strings.Index(f.Usage[i+1:], "`"); j >= 0 {
			return f.Usage[i+1 : i+1+j], f.Usage
		}
	}
	return f.Value.Type(), f.Usage
}

// A yes-or-no question shows its answers once.

// A yes-or-no question shows its answers once.
func TestYesNoPrompt(t *testing.T) {
	i18n.Init("en")
	if got := yesNoPrompt("Delete these branches?"); got != "Delete these branches? [y/N]: " {
		t.Errorf("%q", got)
	}
	// A translated question that brings its own answers keeps them.
	for _, q := range []string{i18n.T("docker.confirm", 2), i18n.T("steps.confirm", "Trash", "rm"), "Run it? [y/N]"} {
		got := yesNoPrompt(q)
		if strings.Count(got, "/N") != 1 || strings.Contains(got, "[n]") {
			t.Errorf("the answers are shown twice: %q", got)
		}
	}
	i18n.Init("es")
	if got := yesNoPrompt("¿Borrar?"); got != "¿Borrar? [s/N]: " {
		t.Errorf("%q", got)
	}
	i18n.Init("en")
}

// $VISUAL comes before $EDITOR, either may hold arguments, and the fallback
// exists on the system it is used on.

// $VISUAL comes before $EDITOR, either may hold arguments, and the fallback
// exists on the system it is used on.
func TestEditorArgv(t *testing.T) {
	old := goos
	t.Cleanup(func() { goos = old })
	for _, c := range []struct {
		visual, editor, os string
		want               []string
	}{
		{"", "code -w", "darwin", []string{"code", "-w", "f.toml"}},
		{"vim", "nano", "linux", []string{"vim", "f.toml"}},
		{"", `"/Applications/Sublime Text.app/Contents/SharedSupport/bin/subl" -w`, "darwin", []string{"/Applications/Sublime Text.app/Contents/SharedSupport/bin/subl", "-w", "f.toml"}},
		{"", "", "linux", []string{"nano", "f.toml"}},
		{"  ", "", "windows", []string{"notepad", "f.toml"}},
	} {
		t.Setenv("VISUAL", c.visual)
		t.Setenv("EDITOR", c.editor)
		goos = c.os
		if got := editorArgv("f.toml"); strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("VISUAL=%q EDITOR=%q on %s: %q, want %q", c.visual, c.editor, c.os, got, c.want)
		}
	}
}

// ---- setup, the doctor's short report, completion ----

// ---- setup, the doctor's short report, completion ----

func TestSetupNeedsATerminal(t *testing.T) {
	isolate(t, nil)
	old := stdinIsTerminal
	t.Cleanup(func() { stdinIsTerminal = old })
	stdinIsTerminal = func() bool { return false }
	if _, err := execRoot(t, "setup"); err == nil || !strings.Contains(err.Error(), "terminal") {
		t.Errorf("omega setup without a terminal: %v", err)
	}
	if _, err := os.Stat(config.Path()); err == nil {
		t.Error("setup wrote a configuration")
	}
}

// The guided run's doctor stage leaves out every step line, also the ones
// of steps the user turned off.

// The guided run's doctor stage leaves out every step line, also the ones
// of steps the user turned off.
func TestDoctorBriefDropsSkippedSteps(t *testing.T) {
	isolate(t, nil)
	i18n.Init("en")
	writeFile(t, config.Path(), "skip_steps = [\""+alwaysThere+"\"]\n")
	var full, brief bytes.Buffer
	runDoctor(&full)
	doctorBrief(&brief)
	if !strings.Contains(full.String(), alwaysThere+" (skipped)") {
		t.Fatalf("the doctor does not mark the skipped step:\n%s", full.String())
	}
	if strings.Contains(brief.String(), "(skipped)") || strings.Contains(brief.String(), alwaysThere) {
		t.Errorf("the short report keeps a step line:\n%s", brief.String())
	}
	if !strings.Contains(brief.String(), "steps:") || !strings.Contains(brief.String(), "config:") {
		t.Errorf("the short report lost its own lines:\n%s", brief.String())
	}
}

func TestCompletionTarget(t *testing.T) {
	i18n.Init("en")
	for _, c := range []struct{ os, shell, want string }{
		{"darwin", "/bin/zsh", "zsh"}, {"linux", "/usr/bin/fish", "fish"}, {"linux", "/bin/bash", "bash"},
		{"windows", "", "powershell"}, {"windows", `C:\Program Files\PowerShell\7\pwsh.exe`, "powershell"},
		{"windows", "/usr/bin/bash", "bash"}, // Git Bash sets SHELL
		{"linux", "", ""}, {"linux", "/usr/bin/nu", ""},
	} {
		kind, path, err := completionTarget(c.os, c.shell, "/home/u")
		if kind != c.want || (c.want == "") != (err != nil) || (c.want != "" && path == "") {
			t.Errorf("%s with SHELL=%q: %q %q %v", c.os, c.shell, kind, path, err)
		}
	}
}

// ---- custom steps ----

// A steps.d file omega cannot use is listed by `config check` and the
// doctor, by name.

// ---- custom steps ----

// A steps.d file omega cannot use is listed by `config check` and the
// doctor, by name.
func TestCustomStepProblemsAreReported(t *testing.T) {
	isolate(t, nil)
	i18n.Init("en")
	writeFile(t, filepath.Join(config.Dir(), "steps.d", "broken.toml"), "[[steps]\nid = ")
	writeFile(t, filepath.Join(config.Dir(), "steps.d", "odd.toml"), "[[steps]]\nid = \"mine\"\ncategory = \"maintenance\"\ncommand = \"echo hi\"\n")
	_, err := execRoot(t, "config", "check")
	if err == nil || !strings.Contains(err.Error(), "broken.toml") || !strings.Contains(err.Error(), "odd.toml") {
		t.Errorf("config check: %v", err)
	}
	var b bytes.Buffer
	if err := runDoctor(&b); err == nil {
		t.Error("the doctor passed")
	}
	if !strings.Contains(b.String(), "broken.toml") || !strings.Contains(b.String(), `category "maintenance"`) {
		t.Errorf("the doctor does not list the files:\n%s", b.String())
	}
	if info := doctorInfo(); len(info.CustomStepProblems) != 2 || info.OK {
		t.Errorf("doctor --json: %+v", info.CustomStepProblems)
	}
}

// ---- json ----

// ---- json ----

func TestStepsAndDoctorJSON(t *testing.T) {
	isolate(t, nil)
	i18n.Init("es") // the stable fields do not follow the language
	t.Cleanup(func() { i18n.Init("en") })
	root := testRoot()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"steps", "--json"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var list []map[string]any
	if err := json.Unmarshal(out.Bytes(), &list); err != nil {
		t.Fatalf("steps --json is not one JSON document: %v\n%s", err, out.String())
	}
	if len(list) != len(steps.All) {
		t.Fatalf("%d steps, want %d", len(list), len(steps.All))
	}
	cats := map[string]bool{}
	for _, s := range list {
		for _, key := range []string{"id", "name", "category", "risk", "installed", "skipped", "category_id", "risk_id", "command", "available"} {
			if _, ok := s[key]; !ok {
				t.Fatalf("step %v has no %q", s["id"], key)
			}
		}
		cats[s["category_id"].(string)] = true
		if r := s["risk_id"].(string); r != "read-only" && r != "normal" && r != "dangerous" {
			t.Errorf("%v: risk_id %q", s["id"], r)
		}
	}
	for c := range cats {
		if c != steps.Check && c != steps.Update && c != steps.Clean && c != steps.Backend {
			t.Errorf("category_id %q is not a category", c)
		}
	}

	// No key: the doctor fails, says so in the document and by its status.
	root = testRoot()
	out.Reset()
	root.SetOut(&out)
	root.SetArgs([]string{"doctor", "--json"})
	err := root.Execute()
	var code interface{ ExitCode() int }
	if !errors.As(err, &code) || code.ExitCode() != 1 || err.Error() != "" {
		t.Errorf("doctor --json with no key: %v", err)
	}
	var doc struct {
		OK      *bool    `json:"ok"`
		Lines   []string `json:"lines"`
		Version *string  `json:"version"`
		Config  struct {
			Path string `json:"path"`
			OK   bool   `json:"ok"`
		} `json:"config"`
		Provider struct {
			Name string `json:"name"`
			OK   bool   `json:"ok"`
		} `json:"provider"`
		Steps []map[string]any `json:"steps"`
	}
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("doctor --json is not one JSON document: %v\n%s", err, out.String())
	}
	if doc.OK == nil || *doc.OK || doc.Version == nil || len(doc.Lines) == 0 || len(doc.Steps) != len(steps.All) {
		t.Errorf("doctor --json: %s", out.String())
	}
	if !doc.Config.OK || doc.Config.Path != config.Path() || doc.Provider.Name != "anthropic" || doc.Provider.OK {
		t.Errorf("doctor --json facts: %+v %+v", doc.Config, doc.Provider)
	}
}

// The Homebrew formula asks for the completion scripts as
// `omega completion completion <shell>`. v0.26.0 refused that and
// `brew upgrade omega` failed; v0.25.0 printed the help instead of a script.

// The Homebrew formula asks for the completion scripts as
// `omega completion completion <shell>`. v0.26.0 refused that and
// `brew upgrade omega` failed; v0.25.0 printed the help instead of a script.
func TestCompletionAsHomebrewAsksForIt(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		// The script goes to the command's output, which is stdout when
		// Homebrew runs the binary.
		script, runErr := execRoot(t, "completion", "completion", shell)
		if runErr != nil {
			t.Errorf("%s: %v", shell, runErr)
		}
		if len(script) < 200 || strings.Contains(string(script), "Usage:") {
			t.Errorf("%s: not a completion script:\n%.200s", shell, script)
		}
	}
	for _, args := range [][]string{{"completion", "bogus"}, {"completion", "completion", "install"}, {"completion", "completion", "nope"}} {
		if _, err := execRoot(t, args...); err == nil {
			t.Errorf("omega %v: accepted", args)
		}
	}
}
