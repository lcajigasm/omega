package cli

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/policy"
	"github.com/lcajigasm/omega/internal/safety"
	"github.com/lcajigasm/omega/internal/steps"
)

func writePolicy(t *testing.T, body string) *config.Config {
	t.Helper()
	if err := os.MkdirAll(config.Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(policy.Path(config.Dir()), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func tempKey(t *testing.T) string {
	t.Helper()
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(buf)
}

func TestPolicyShowAndCheck(t *testing.T) {
	isolate(t, nil)
	secret := tempKey(t)
	writePolicy(t, "deny_substrings = [\"NEVER_RUN_MARKER\"]\nallow_steps = [\"disk\"]\nrequire_blueprint_sig = true\nhmac_key = \""+secret+"\"\n")

	out, err := execRoot(t, "policy", "show")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "NEVER_RUN_MARKER") || !strings.Contains(out, "disk") {
		t.Fatalf("show:\n%s", out)
	}
	if strings.Contains(out, secret) {
		t.Fatalf("show printed hmac_key:\n%s", out)
	}
	if !strings.Contains(out, "set") {
		t.Fatalf("show should say the hmac key is set:\n%s", out)
	}

	if _, err := execRoot(t, "policy", "check", "--command", "echo NEVER_RUN_MARKER"); err == nil {
		t.Fatal("a denied command exited 0")
	}
	if _, err := execRoot(t, "policy", "check", "--step", "trash"); err == nil {
		t.Fatal("a step outside allow_steps exited 0")
	}
	if _, err := execRoot(t, "policy", "check", "--command", "rm -rf /"); err == nil {
		t.Fatal("a safety-blocked command exited 0")
	}
	out, err = execRoot(t, "policy", "check", "--command", "echo hello", "--step", "disk")
	if err != nil {
		t.Fatalf("allowed sample: %v\n%s", err, out)
	}
}

func TestPolicyCheckHMAC(t *testing.T) {
	isolate(t, nil)
	key := tempKey(t)
	writePolicy(t, "require_blueprint_sig = true\nhmac_key = \""+key+"\"\n")
	body := []byte("{}\n")
	file := filepath.Join(t.TempDir(), "blueprint.json")
	if err := os.WriteFile(file, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file+".sig", []byte(policy.HMACSignature(key, body)), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := execRoot(t, "policy", "check", file); err != nil {
		t.Fatalf("valid signature: %v\n%s", err, out)
	}
	if err := os.WriteFile(file, []byte("tampered\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := execRoot(t, "policy", "check", file); err == nil {
		t.Fatal("tampered blueprint exited 0")
	}
}

func TestDeniedSubstringNeverReachesRunner(t *testing.T) {
	isolate(t, nil)
	i18n.Init("en")
	cfg := writePolicy(t, "deny_substrings = [\"NEVER_RUN_MARKER\"]\n")

	d, ran, _, out := newDet(runFlags{yes: true}, false, true)
	d.cfg = cfg
	d.change(context.Background(), steps.Step{ID: "x", Name: "x", Command: "echo NEVER_RUN_MARKER", Risk: safety.Normal}, time.Second)
	if len(*ran) != 0 {
		t.Fatalf("denied command reached the runner: %v", *ran)
	}
	if d.failed == 0 || !strings.Contains(out.String(), "blocked") {
		t.Fatalf("failed=%d out=%q", d.failed, out.String())
	}

	d, ran, _, _ = newDet(runFlags{yes: true}, false, true)
	d.cfg = cfg
	_, ranCheck := d.check(context.Background(), steps.Step{ID: "disk", Command: "df NEVER_RUN_MARKER", Risk: safety.Safe}, time.Second)
	if ranCheck || len(*ran) != 0 {
		t.Fatalf("denied check reached the runner: ranCheck=%v commands=%v", ranCheck, *ran)
	}

	d, ran, _, _ = newDet(runFlags{yes: true}, false, true)
	d.cfg = cfg
	d.change(context.Background(), steps.Step{ID: "x", Name: "x", Command: "echo ok", Risk: safety.Normal}, time.Second)
	if len(*ran) != 1 || (*ran)[0] != "echo ok" {
		t.Fatalf("allowed command did not run: %v", *ran)
	}

	r, ranSteps, _, _ := newStepsRun(true, true, steps.Step{ID: "keep", Name: "keep", Command: "echo NEVER_RUN_MARKER", Risk: safety.Safe})
	r.cfg = cfg
	if err := r.run([]string{"keep"}); err == nil || len(*ranSteps) != 0 {
		t.Fatalf("steps run reached the runner: err=%v ran=%v", err, *ranSteps)
	}
}

func TestPlanShowIncludesEvidence(t *testing.T) {
	isolate(t, nil)
	i18n.Init("en")
	dir := t.TempDir()
	file := filepath.Join(dir, "note.txt")
	planFile := filepath.Join(dir, "plan.json")
	if err := os.WriteFile(file, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := execRoot(t, "plan", "-o", planFile, file)
	if err != nil {
		t.Fatal(err)
	}
	show, err := execRoot(t, "plan", "show", planFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(show, "size 5") || !strings.Contains(show, "ownership") {
		t.Fatalf("plan show text:\n%s\nwrite:\n%s", show, out)
	}
	js, err := execRoot(t, "plan", "show", "--json", planFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(js, `"evidence"`) || !strings.Contains(js, "size 5") {
		t.Fatalf("plan show json:\n%s", js)
	}
}
