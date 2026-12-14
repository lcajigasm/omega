package telemetry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func isolate(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
}

func TestOffWritesNothing(t *testing.T) {
	isolate(t)
	if err := Record("", "crash", "dev"); err != nil {
		t.Fatal(err)
	}
	if err := Record(Off, "crash", "dev"); err != nil {
		t.Fatal(err)
	}
	if err := Record(On, "/Users/me/.ssh/id_ed25519", "dev"); err == nil {
		t.Fatal("a path was accepted")
	}
	if err := Record(On, "prompt", "dev"); err == nil {
		t.Fatal("an unknown name was accepted")
	}
	if _, err := os.Stat(Path()); !os.IsNotExist(err) {
		t.Fatalf("file exists after rejected events: %v", err)
	}
}

func TestOnStoresOnlyAllowlistedFields(t *testing.T) {
	isolate(t)
	if err := Record(On, "crash", "v9"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(Path())
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(data))), &raw); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"name": true, "os": true, "arch": true, "version": true, "time": true}
	for k, v := range raw {
		if !want[k] {
			t.Errorf("unexpected field %s=%v", k, v)
		}
		delete(want, k)
		s, _ := v.(string)
		if strings.ContainsAny(s, "/\\") || strings.Contains(s, "~") {
			t.Errorf("%s holds a path: %q", k, s)
		}
	}
	for k := range want {
		t.Errorf("missing %s", k)
	}
	if raw["name"] != "crash" || raw["version"] != "v9" {
		t.Fatalf("event = %#v", raw)
	}
}

func TestSyntheticCredentialExcludedFromEventAndError(t *testing.T) {
	isolate(t)
	const secret = "sk-proj-syntheticOnly1234567890"
	if err := Record(On, secret, "dev"); err == nil || strings.Contains(err.Error(), secret) {
		t.Fatalf("unsafe rejected event: %v", err)
	}
	if err := Record(On, "crash", secret); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(Path())
	if err != nil || !json.Valid(b) || strings.Contains(string(b), secret) {
		t.Fatalf("event %q: %v", b, err)
	}
}

func TestRetentionAndErase(t *testing.T) {
	isolate(t)
	if err := Record(On, "crash", "dev"); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(Path(), MaxBytes); err != nil {
		t.Fatal(err)
	}
	if err := Record(On, "cli.telemetry", "dev"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(Path())
	if err != nil || !json.Valid(b) || strings.Contains(string(b), "crash") {
		t.Fatalf("rotation failed: %d bytes, %v", len(b), err)
	}
	if err := Erase(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(Path()); !os.IsNotExist(err) {
		t.Fatal("log survived erase")
	}
}
