package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/macos"
	"github.com/lcajigasm/omega/internal/scheduler"
	"github.com/lcajigasm/omega/internal/steps"
)

func TestMacStatusReadOnly(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("NO_COLOR", "1")
	t.Setenv("COLUMNS", "80")
	old, access, lang := statusInventory, macAccessChecks, i18n.Lang()
	defer func() { statusInventory, macAccessChecks = old, access; i18n.Init(lang) }()
	did := fakeAccessSetup(t)
	statusInventory = func(p *macos.UserPolicy) (*macos.Inventory, error) {
		return &macos.Inventory{Policy: p, NoBTM: true, NoTCC: true, NoSystemTCC: true, UserTCCKind: macos.UserTCCSealed}, nil
	}
	for _, holder := range []string{"Terminal", "iTerm", "LaunchAgent"} {
		checks := accessFixture()
		for i := range checks {
			checks[i].Holder.Name = holder
			if holder == "LaunchAgent" {
				checks[i].Holder.Kind = macos.HolderJob
			}
		}
		macAccessChecks = func() []macos.AccessCheck { return checks }
		for _, lang := range []string{"en", "es"} {
			i18n.Init(lang)
			cmd := macCmd()
			var b bytes.Buffer
			cmd.SetOut(&b)
			if err := macStatus(cmd, nil); err != nil {
				t.Fatal(err)
			}
			for _, part := range []string{holder, "omega mac access --check", "sfltool", "omega mac review health --report"} {
				if !strings.Contains(b.String(), part) {
					t.Fatalf("missing %q: %s", part, b.String())
				}
			}
			if strings.Contains(b.String(), "\x1b[") || len(*did) != 0 {
				t.Fatal(*did, b.String())
			}
		}
	}
}

func TestMacShare(t *testing.T) {
	data := map[string]any{"section": "health", "last_backup": "/Volumes/sentinel", "args": []string{"--key=sentinel", "/Volumes/sentinel"}, "source": "codesign -d /Users/sentinel", "age": int64(1<<58 + 1)}
	a := mustJSON(t, sharedMacReview(data))
	b := mustJSON(t, sharedMacReview(data))
	if !bytes.Equal(a, b) || bytes.Contains(a, []byte("sentinel")) || !bytes.Contains(a, []byte("288230376151711745")) || !bytes.Contains(a, []byte("health")) {
		t.Fatal(string(a))
	}
	var report struct {
		Args   []string
		Backup string `json:"last_backup"`
	}
	if json.Unmarshal(a, &report) != nil || len(report.Args) != 2 || report.Backup != report.Args[1] || report.Args[0] == report.Args[1] {
		t.Fatal(report)
	}
}

func TestMacMCPReview(t *testing.T) {
	original := runOmega
	defer func() { runOmega = original }()
	calls := 0
	runOmega = func(ctx context.Context, args ...string) (string, error) {
		calls++
		if strings.Join(args, " ") != "mac review health --report --share" {
			t.Fatal(args)
		}
		return "ok", nil
	}
	for _, tool := range mcpTools() {
		if tool.Name != "omega_mac_review" {
			continue
		}
		if _, err := tool.call(context.Background(), map[string]any{"section": "health"}); err != nil {
			t.Fatal(err)
		}
		if _, err := tool.call(context.Background(), map[string]any{"section": "permissions --prune"}); err == nil {
			t.Fatal("accepted write")
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}

func TestMacManualExamples(t *testing.T) {
	b, err := os.ReadFile("../../docs/manual/mac.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, block := range strings.Split(string(b), "\x60\x60\x60json\n")[1:] {
		example, _, _ := strings.Cut(block, "\x60\x60\x60")
		if !json.Valid([]byte(example)) {
			t.Fatal(example)
		}
	}
	root := newRoot(&runFlags{})
	count := 0
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "omega mac ") {
			continue
		}
		line, _, _ = strings.Cut(line, "#")
		args := strings.Fields(line)[1:]
		want := "mac"
		if len(args) > 1 && !strings.HasPrefix(args[1], "-") {
			want = args[1]
		}
		cmd, rest, err := root.Find(args)
		if err != nil || cmd == nil || cmd.Name() != want {
			t.Fatalf("%s: %v", line, err)
		}
		if err := cmd.ParseFlags(rest); err != nil {
			t.Fatalf("%s: %v", line, err)
		}
		count++
	}
	if count < 10 {
		t.Fatal("missing manual examples")
	}
}

func TestMacReviewPolicyParity(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg := writePolicy(t, `deny_substrings=["mac review updates"]`)
	var check steps.Step
	for _, s := range steps.For("darwin") {
		if s.ID == "macos" {
			check = s
		}
	}
	if check.ID == "" {
		t.Fatal("missing review")
	}
	for _, scheduled := range []string{"", "1"} {
		t.Setenv(scheduler.EnvScheduled, scheduled)
		d, ran, asked, _ := newDet(runFlags{noAI: true}, false, true)
		d.cfg = cfg
		if _, ok := d.check(context.Background(), check, time.Second); ok || *asked != 0 || len(*ran) != 0 {
			t.Fatal("deterministic policy bypass")
		}
	}
	r, ran, asked, _ := newStepsRun(true, true, check)
	r.cfg = cfg
	if r.run([]string{check.ID}) == nil || *asked != 0 || len(*ran) != 0 {
		t.Fatal("manual policy bypass")
	}
	if reviewPolicy("updates", "") == nil {
		t.Fatal("direct review bypass")
	}
	old := runOmega
	defer func() { runOmega = old }()
	runOmega = func(ctx context.Context, args ...string) (string, error) { return "", reviewPolicy(args[2], "") }
	for _, tool := range mcpTools() {
		if tool.Name == "omega_mac_review" {
			if _, err := tool.call(context.Background(), map[string]any{"section": "updates"}); err == nil {
				t.Fatal("MCP policy bypass")
			}
			return
		}
	}
	t.Fatal("missing review tool")
}

func TestMacReviewStableSchema(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	lang := i18n.Lang()
	defer i18n.Init(lang)
	var previous []byte
	for _, language := range []string{"en", "es", "en"} {
		i18n.Init(language)
		cmd := macReviewCmd()
		var b bytes.Buffer
		cmd.SetOut(&b)
		cmd.SetArgs([]string{"updates", "--report", "--share"})
		cmd.SilenceUsage = true
		cmd.SilenceErrors = true
		if err := cmd.Execute(); err != exitCode(2) {
			t.Fatal(err)
		}
		var result struct {
			Schema  int `json:"schema_version"`
			Section string
			Partial bool
			Sources []macos.SourceStatus
			Data    macos.UpdateReview
		}
		if err := json.Unmarshal(b.Bytes(), &result); err != nil || result.Schema != 1 || result.Section != "updates" || !result.Partial || len(result.Sources) == 0 || result.Data.Updates == nil {
			t.Fatal(err, b.String())
		}
		if previous != nil && !bytes.Equal(previous, b.Bytes()) {
			t.Fatal("shared schema depends on display language")
		}
		previous = append([]byte(nil), b.Bytes()...)
	}
}
