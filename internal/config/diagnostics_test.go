package config

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestExplainAndMigrate(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := os.MkdirAll(Dir(), 0700); err != nil {
		t.Fatal(err)
	}
	original := []byte("# original\nskip_steps=[]\nprofile='laptop'\napproval='dangerous'\n[providers.demo]\nbase_url='https://name:secret@example.com/token'\n")
	if err := os.WriteFile(Path(), original, 0600); err != nil {
		t.Fatal(err)
	}
	before, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	options, err := Explain()
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(options)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("secret")) || options["command_timeout"].Source != "profile:laptop" || options["language"].Source != "default" || options["approval"].Source != "config.toml" || options["providers.demo.base_url"].Source != "config.toml" {
		t.Fatal(string(data))
	}
	backup, err := Migrate()
	if err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(backup)
	if err != nil || !bytes.Equal(saved, original) {
		t.Fatal("missing original")
	}
	after, err := Load()
	if err != nil || !before.SameSettings(after) {
		t.Fatalf("round trip: %v", err)
	}
	if err = writeAtomic(Path(), saved); err != nil {
		t.Fatal(err)
	}
	restored, err := Load()
	if err != nil || !before.SameSettings(restored) {
		t.Fatal("restore failed")
	}
}

func TestMigrationRejectsUnknownAndConflict(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, src := range []string{"typo=1", "[invalid", "skip_steps=['brew','brew']", "skip_steps=['nonexistent-step']"} {
		if err := writeAtomic(Path(), []byte(src)); err != nil {
			t.Fatal(err)
		}
		if _, err := Migrate(); err == nil {
			t.Fatal(src)
		}
		got, err := os.ReadFile(Path())
		if err != nil || string(got) != src {
			t.Fatal("changed invalid config")
		}
	}
	c := Default()
	c.Profile = ProfileServer
	ApplyProfile(c)
	if err := c.Validate(); err != nil || !c.Skipped("trash") || !c.Skipped("docker-images-all") {
		t.Fatal(err)
	}
}
