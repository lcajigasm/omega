package site

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/safety"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("no caller")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "../.."))
}

type wasmClassifyCase struct {
	Cmd    string `json:"cmd"`
	Want   string `json:"want"`
	Always bool   `json:"always"`
}

func wasmCorpus() []wasmClassifyCase {
	var out []wasmClassifyCase
	appendCorpus := func(list []safety.CorpusCase) {
		for _, c := range list {
			out = append(out, wasmClassifyCase{
				Cmd: c.Cmd, Want: c.Want.String(), Always: safety.AlwaysConfirm(c.Cmd),
			})
		}
	}
	appendCorpus(safety.UnixCorpus())
	appendCorpus(safety.PowerShellCorpus())
	return out
}

// The website loads internal/safety through classify.wasm; the corpus is the
// same regression set fuzz_test uses.
func TestWasmClassifyMatchesSafety(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	root := repoRoot(t)
	wasmPath := filepath.Join(t.TempDir(), "classify.wasm")
	build := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w", "-o", wasmPath, "./internal/site/wasm")
	build.Dir = root
	build.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("wasm build: %v\n%s", err, out)
	}
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	execJS := filepath.Join(strings.TrimSpace(string(goroot)), "lib/wasm/wasm_exec.js")
	if _, err := os.Stat(execJS); err != nil {
		t.Fatalf("wasm_exec.js: %v", err)
	}
	payload, err := json.Marshal(wasmCorpus())
	if err != nil {
		t.Fatal(err)
	}
	casesPath := filepath.Join(t.TempDir(), "corpus.json")
	if err := os.WriteFile(casesPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	harness := filepath.Join(root, "internal/site/testdata/wasm_classify.cjs")
	run := exec.Command("node", harness, wasmPath, casesPath, execJS)
	run.Dir = root
	if out, err := run.CombinedOutput(); err != nil {
		t.Fatalf("wasm classify: %v\n%s", err, out)
	}
}
