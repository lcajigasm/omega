package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/customsteps"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/steps"
)

func TestExternalStepContract(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir := filepath.Join(config.Dir(), "steps.d")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	key := []byte("fixture")
	if err := os.WriteFile(filepath.Join(config.Dir(), "steps.key"), key, 0600); err != nil {
		t.Fatal(err)
	}
	def := customsteps.CustomStepDef{ID: "external-fixture", Command: "echo contract-ok", Version: 2, Capabilities: []string{"run", "detect"}, Requires: "go", Permissions: []string{"shell"}}
	def.Signature = def.Sign(key)
	var data bytes.Buffer
	if err := toml.NewEncoder(&data).Encode(customsteps.CustomStepsFile{Steps: []customsteps.CustomStepDef{def}}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fixture.toml"), data.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	loaded, problems := customsteps.Load()
	if len(problems) > 0 || len(loaded) != 1 || !loaded[0].Available() {
		t.Fatalf("detection: %v %v", loaded, problems)
	}
	var output bytes.Buffer
	calls := 0
	var actual string
	c := customRun{cfg: config.Default(), dryRun: true, yes: true, out: &output, find: func(id string) (steps.Step, bool) { return loaded[0], id == def.ID }, sudo: func(string) error { return nil },
		exec: func(ctx context.Context, command string, timeout time.Duration, line func(string)) runner.Result {
			calls++
			result := runner.Run(ctx, command, timeout, line)
			actual = result.Output
			return result
		}}
	ids := []string{def.ID}
	if err := c.run(context.Background(), ids); err != nil || calls != 0 {
		t.Fatalf("simulation: %v", err)
	}
	c.dryRun = false
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := c.run(ctx, ids); !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatalf("cancel: %v", err)
	}
	output.Reset()
	if err := c.run(context.Background(), ids); err != nil || calls != 1 || strings.TrimSpace(actual) != "contract-ok" || !strings.Contains(output.String(), "contract-ok") {
		t.Fatalf("run: %v %s", err, output.String())
	}
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	c.exec = func(runCtx context.Context, _ string, _ time.Duration, _ func(string)) runner.Result {
		calls++
		cancel()
		if runCtx.Err() != context.Canceled {
			t.Fatal("cancellation did not reach running step")
		}
		return runner.Result{ExitCode: 1}
	}
	if err := c.run(ctx, append(ids, def.ID)); !errors.Is(err, context.Canceled) || calls != 2 {
		t.Fatalf("mid-run cancellation: %v, calls=%d", err, calls)
	}
}

func TestContractSigningCLI(t *testing.T) {
	isolate(t, nil)
	writeFile(t, filepath.Join(config.Dir(), "steps.key"), "fixture")
	file := filepath.Join(t.TempDir(), "example.toml")
	body := `[[steps]]
version=2
id="fixture"
command="echo fixture"
capabilities=["run"]
permissions=["shell"]
`
	writeFile(t, file, body)
	sig, err := execRoot(t, "steps", "sign", "--file", file)
	if err != nil {
		t.Fatal(err)
	}
	sig = strings.TrimSpace(sig)
	signed := body + "signature='" + sig + "'\n"
	writeFile(t, file, signed)
	if _, err = execRoot(t, "steps", "verify", file); err != nil {
		t.Fatal(err)
	}
	writeFile(t, file, signed+"name='changed'\n")
	if _, err = execRoot(t, "steps", "verify", file); err == nil {
		t.Fatal("trusted a changed name")
	}
	writeFile(t, file, signed)
	writeFile(t, filepath.Join(config.Dir(), "steps.revoked"), sig+"\n")
	if _, err = execRoot(t, "steps", "verify", file); err == nil {
		t.Fatal("trusted a revoked signature")
	}
}

func TestConfigDiagnosticsCLI(t *testing.T) {
	isolate(t, nil)
	writeFile(t, config.Path(), "profile='server'\n[providers.demo]\nbase_url='https://user:fixture-secret@localhost'\n")
	for _, args := range [][]string{{"explain"}, {"profiles"}, {"show"}, {"show", "--json"}, {"migrate"}} {
		out, err := execRoot(t, append([]string{"config"}, args...)...)
		if err != nil || strings.Contains(out, "fixture-secret") || out == "" {
			t.Fatalf("%v: %v %s", args, err, out)
		}
		if args[0] == "explain" && !strings.Contains(out, "profile:server") {
			t.Fatal(out)
		}
	}
}
