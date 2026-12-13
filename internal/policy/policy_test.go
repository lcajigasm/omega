package policy

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestDeniesCommandAndAllowsStep(t *testing.T) {
	p := &Policy{
		DenySubstrings: []string{"", "NEVER_RUN_MARKER"},
		AllowSteps:     []string{"disk", " "},
	}
	if p.DeniesCommand("echo hello") {
		t.Fatal("a command without the substring was denied")
	}
	if !p.DeniesCommand("echo NEVER_RUN_MARKER") {
		t.Fatal("denied substring was allowed")
	}
	if !p.AllowsStep("disk") || p.AllowsStep("trash") {
		t.Fatalf("allow list: disk %v trash %v", p.AllowsStep("disk"), p.AllowsStep("trash"))
	}
	open := &Policy{}
	if open.DeniesCommand("echo NEVER_RUN_MARKER") || !open.AllowsStep("trash") {
		t.Fatal("empty policy should deny nothing and allow every step")
	}
	if (&Policy{AllowSteps: []string{"", " "}}).AllowsStep("trash") != true {
		t.Fatal("blank allow_steps should allow every step")
	}
}

func TestLoadMissingFile(t *testing.T) {
	p, err := Load(filepath.Join(t.TempDir(), "policy.toml"))
	if err != nil || p.DeniesCommand("x") || !p.AllowsStep("disk") {
		t.Fatalf("missing file: %+v %v", p, err)
	}
}

func TestHMACSignatureRoundTrip(t *testing.T) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		t.Fatal(err)
	}
	key := hex.EncodeToString(buf)
	dir := t.TempDir()
	body := []byte("{\"version\":\"1\"}\n")
	file := filepath.Join(dir, "blueprint.json")
	if err := os.WriteFile(file, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file+".sig", []byte(HMACSignature(key, body)), 0o600); err != nil {
		t.Fatal(err)
	}
	tomlBody := "require_blueprint_sig = true\nhmac_key = " + strconvQuote(key) + "\n"
	polPath := filepath.Join(dir, "policy.toml")
	if err := os.WriteFile(polPath, []byte(tomlBody), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := Load(polPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.VerifyBlueprint(file); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := p.VerifyBlueprint(file); err == nil {
		t.Fatal("tampered blueprint was accepted")
	}
}

func TestEd25519Signature(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	body := []byte("blueprint\n")
	file := filepath.Join(dir, "blueprint.json")
	if err := os.WriteFile(file, body, 0o600); err != nil {
		t.Fatal(err)
	}
	sig := ed25519.Sign(priv, body)
	line := "ed25519 " + base64.StdEncoding.EncodeToString(sig) + "\n"
	if err := os.WriteFile(file+".sig", []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	p := &Policy{RequireBlueprintSig: true, Ed25519Pub: base64.StdEncoding.EncodeToString(pub)}
	if err := p.VerifyBlueprint(file); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file+".sig", []byte("ed25519 "+base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := p.VerifyBlueprint(file); err == nil {
		t.Fatal("bad ed25519 signature was accepted")
	}
}

func TestRequireSigWithoutKey(t *testing.T) {
	p := &Policy{RequireBlueprintSig: true}
	if err := p.VerifyBlueprint(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("signature required without a key was accepted")
	}
	if err := (&Policy{}).VerifyBlueprint(filepath.Join(t.TempDir(), "missing.json")); err != nil {
		t.Fatal(err)
	}
}

func strconvQuote(s string) string {
	return `"` + s + `"`
}
