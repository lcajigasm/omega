package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/plan"
	"github.com/lcajigasm/omega/internal/policy"
)

func TestNativePlanConfig(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("XDG_STATE_HOME", d)
	cfg := config.Default()
	cfg.Telemetry = "on"
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(d, "review.json")
	cmd := planCmd()
	cmd.SetArgs([]string{"native", "config", "telemetry", "-o", path})
	var out bytes.Buffer
	cmd.SetOut(&out)
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if err := runPlanShow(&out, path, false); err != nil {
		t.Fatal(err)
	}
	if err := runPlanCheck(&out, path, true); err != nil {
		t.Fatal(err)
	}
	pol := policy.Path(config.Dir())
	if err := os.WriteFile(pol, []byte("deny_substrings=['telemetry']"), 0600); err != nil {
		t.Fatal(err)
	}
	if runPlanApply(&out, path, true, false) == nil {
		t.Fatal("ignored policy")
	}
	if err := os.Remove(pol); err != nil {
		t.Fatal(err)
	}
	if err := runPlanApply(&out, path, true, false); err != nil {
		t.Fatal(err)
	}
	c, err := config.Load()
	if err != nil || c.Telemetry != "off" {
		t.Fatal(c, err)
	}
	if err := runPlanApply(&out, path, true, false); err != nil {
		t.Fatal(err)
	}
}

func TestNativePlanRejectsOptions(t *testing.T) {
	for _, kind := range []string{"package", "service", "config"} {
		if _, err := plan.NewNative(t.Context(), nativeManager{}, kind, "--help"); err == nil {
			t.Fatal(kind)
		}
	}
}

func TestPlanRestoreRun(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_STATE_HOME", d)
	t.Setenv("HOME", d)
	t.Setenv("XDG_DATA_HOME", d)
	if runtime.GOOS == "windows" {
		t.Skip("no native quarantine")
	}
	var run string
	for _, name := range []string{"a", "b"} {
		path := filepath.Join(d, name)
		if err := os.WriteFile(path, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
		p, err := plan.FromPaths([]string{path}, "test", "test")
		if err != nil {
			t.Fatal(err)
		}
		if name == "a" {
			run = p.Digest
		}
		if err = p.Save(path + ".json"); err != nil {
			t.Fatal(err)
		}
		if err = runPlanApply(io.Discard, path+".json", true, false); err != nil {
			t.Fatal(err)
		}
	}
	c := restoreCmd()
	c.SetArgs([]string{"--run", run})
	c.SetOut(io.Discard)
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(d, "a")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(d, "b")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestNativePlanManagers(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX test executables")
	}
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("XDG_STATE_HOME", d)
	t.Setenv("PATH", d)
	t.Setenv("FIXTURE", d)
	t.Setenv("REMOTE", "https://example.org/repo")
	t.Setenv("OLD", strings.Repeat("a", 64))
	t.Setenv("NEW", strings.Repeat("b", 64))
	for _, name := range []string{"flatpak", "systemctl"} {
		if err := os.WriteFile(filepath.Join(d, name), []byte(`#!/bin/sh
case "$2 $3" in
 "info --show-origin") echo repo ;;
 "info --show-commit") if test -f "$FIXTURE/package"; then echo "$NEW"; else echo "$OLD"; fi ;;
 "remotes --columns=name,url") echo "repo $REMOTE" ;;
 "remote-info --show-commit") echo "$NEW" ;;
 "update --noninteractive") echo "$*" > "$FIXTURE/package" ;;
 "cat example.service") echo "[Service]" ;;
 "show --property=ActiveState") if test -f "$FIXTURE/service"; then echo active; else echo inactive; fi ;;
 "start example.service") echo "$*" > "$FIXTURE/service" ;;
 *) exit 1 ;;
esac
`), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ kind, target, args string }{
		{"package", "app/org.example.App/x86_64/stable", "--user update --noninteractive --no-deps --no-related --commit=" + os.Getenv("NEW") + " app/org.example.App/x86_64/stable"},
		{"service", "example.service", "--user start example.service"},
	} {
		p, err := plan.NewNative(t.Context(), nativeManager{}, tc.kind, tc.target)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(d, tc.kind+".json")
		if err = p.Save(path); err != nil {
			t.Fatal(err)
		}
		if tc.kind == "package" {
			t.Setenv("REMOTE", "https://changed.example.org/")
			if runPlanApply(io.Discard, path, true, false) == nil {
				t.Fatal("accepted changed repo")
			}
			t.Setenv("REMOTE", "https://example.org/repo")
		}
		if err = runPlanApply(io.Discard, path, true, false); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(d, tc.kind))
		if err != nil || strings.TrimSpace(string(b)) != tc.args {
			t.Fatal(string(b), err)
		}
	}
}
