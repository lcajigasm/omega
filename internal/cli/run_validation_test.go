package cli

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/llm"
	"github.com/lcajigasm/omega/internal/secrets"
)

func TestRunRejectsAmbiguousOptionsBeforeHooksOrKeyLookup(t *testing.T) {
	isolate(t, nil)
	old := hookRun
	defer func() { hookRun = old }()
	hookRun = func(context.Context, string) error { t.Fatal("unexpected hook"); return nil }
	getKey = func(string) (string, secrets.Source, error) { t.Fatal("unexpected provider"); return "", "", nil }
	for _, opts := range []string{"clean --format text", "clean --json --format text", "clean --quiet", "clean -v", "clean --fail-on-warning", "clean --fail-on-critical", "clean --fail-on-outdated", "clean --max-cost NaN", "fix --max-cost +Inf", "full --max-cost -Inf", "ultra --max-cost NaN"} {
		_, err := execRoot(t, strings.Fields(opts)...)
		var code interface{ ExitCode() int }
		if !errors.As(err, &code) || code.ExitCode() != 64 {
			t.Errorf("%s: %v", opts, err)
		}
	}
	for _, f := range []runFlags{{noAI: true, format: "text"}, {json: true, failOnCritical: true}, {format: "json", quiet: true}} {
		if !f.deterministic() || f.validateMode() != nil {
			t.Errorf("rejected %+v", f)
		}
	}
}

func TestFixInputLimitsAndSources(t *testing.T) {
	isolate(t, nil)
	file := filepath.Join(t.TempDir(), "log")
	writeFile(t, file, strings.Repeat("x", maxFixBytes+1))
	for _, args := range [][]string{{"--log", file}, {"--log", file, "message"}, {"--log", file, "-"}, {"-", "extra"}, {"--prompt", "a", "b"}, {"--prompt", " "}, {"  "}} {
		if _, err := execRoot(t, append([]string{"fix"}, args...)...); !errors.As(err, new(usageError)) {
			t.Errorf("%v: %v", args, err)
		}
	}
	for _, input := range []string{"", " \n", strings.Repeat("a", maxFixBytes), strings.Repeat("a", maxFixBytes+8)} {
		cmd := fixCmd(&runFlags{})
		r := strings.NewReader(input)
		cmd.SetIn(r)
		_, err := fixPrompt(cmd, []string{"-"}, "", "")
		if (err == nil) != (len(input) == maxFixBytes) || r.Len() != max(0, len(input)-maxFixBytes-1) {
			t.Fatalf("size %d: %v, remaining %d", len(input), err, r.Len())
		}
	}
}

type fixRecorder struct{ sent string }

func (*fixRecorder) Name() string                                      { return "test" }
func (*fixRecorder) Models(context.Context) ([]string, error)          { return nil, nil }
func (p *fixRecorder) NewChat(string, string, []llm.ToolSpec) llm.Chat { return p }
func (*fixRecorder) SetModel(string)                                   {}
func (p *fixRecorder) Send(_ context.Context, text string, _ []llm.ToolResult) (*llm.Reply, error) {
	p.sent += text
	return &llm.Reply{Text: "done"}, nil
}

func TestFixRedactsProviderAndTranscript(t *testing.T) {
	isolate(t, nil)
	const key = "sk-ant-abcdefghij0123456789abcdefghij"
	const input = "build failed " + key
	old := os.Args
	defer func() { os.Args = old }()
	os.Args = []string{"omega", "fix", input}
	file := filepath.Join(t.TempDir(), "log")
	writeFile(t, file, input)
	for _, args := range [][]string{{input}, {"-"}, {"--log", file}, {"--prompt", input}} {
		f := runFlags{demo: true}
		cmd := fixCmd(&f)
		cmd.SetIn(strings.NewReader(input))
		if err := cmd.ParseFlags(args); err != nil {
			t.Fatal(err)
		}
		logFile, _ := cmd.Flags().GetString("log")
		prompt, err := fixPrompt(cmd, cmd.Flags().Args(), logFile, f.prompt)
		if err != nil {
			t.Fatal(err)
		}
		f.demo = true
		f.prompt = prompt
		r, err := prepareRun(agent.TaskFix, f)
		if err != nil {
			t.Fatal(err)
		}
		p := new(fixRecorder)
		r.p = p
		a := r.agent(false, false, "")
		path := a.LogPath()
		go a.Run(t.Context(), r.prompt)
		for range a.Events() {
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range []string{p.sent, string(data)} {
			if strings.Contains(s, key) || !strings.Contains(s, "build failed") {
				t.Fatal("missing diagnostic or unredacted key")
			}
		}
	}
}

func TestCancellationStopsAfterInventoryAndPreHook(t *testing.T) {
	isolate(t, nil)
	oldSnapshot, oldHook := agent.BuildSnapshot, hookRun
	defer func() { agent.BuildSnapshot, hookRun = oldSnapshot, oldHook }()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	agent.BuildSnapshot = func(got context.Context) agent.MachineSnapshot {
		if got != ctx {
			t.Fatal("lost inventory context")
		}
		cancel()
		return agent.MachineSnapshot{}
	}
	if err := runSuite(io.Discard, nil, nil, runFlags{ctx: ctx}, ultraSuiteConfig(), nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	ctx, cancel = context.WithCancel(t.Context())
	defer cancel()
	hookRun = func(got context.Context, name string) error {
		if got != ctx || name != "pre_clean" {
			t.Fatalf("unexpected hook %s", name)
		}
		cancel()
		return nil
	}
	if err := withHooks("clean", runFlags{ctx: ctx}, func() error { t.Fatal("task ran"); return nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
