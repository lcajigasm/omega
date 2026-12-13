package config

import (
	"os"
	"strings"
	"testing"
)

func TestApplyProfilePresets(t *testing.T) {
	t.Setenv("OMEGA_SCHEDULED", "")
	SetScheduled(false)
	t.Cleanup(func() { SetScheduled(false) })

	laptop := Default()
	laptop.Profile = ProfileLaptop
	laptop.SkipSteps = []string{"macos", "docker"}
	ApplyProfile(laptop)
	for _, id := range []string{"macos", "docker-images-all", "docker", "simulators"} {
		if !laptop.Skipped(id) {
			t.Errorf("laptop does not skip %s: %v", id, laptop.SkipSteps)
		}
	}
	if laptop.Skipped("brew") {
		t.Error("laptop skipped brew")
	}
	if laptop.Timeout != laptopTimeout {
		t.Errorf("laptop timeout = %q, want %s", laptop.Timeout, laptopTimeout)
	}

	custom := Default()
	custom.Profile = ProfileLaptop
	custom.Timeout = "2h"
	ApplyProfile(custom)
	if custom.Timeout != "2h" {
		t.Errorf("laptop overwrote a custom timeout: %s", custom.Timeout)
	}

	desk := Default()
	desk.Profile = ProfileDesk
	desk.SkipSteps = []string{"macos", "docker", "trash"}
	desk.Timeout = laptopTimeout
	ApplyProfile(desk)
	if desk.Skipped("docker") || desk.Skipped("trash") {
		t.Errorf("desk kept profile skips: %v", desk.SkipSteps)
	}
	if !desk.Skipped("macos") {
		t.Error("desk dropped a skip it does not own")
	}
	if desk.Timeout != laptopTimeout {
		t.Errorf("desk changed timeout: %s", desk.Timeout)
	}

	unset := Default()
	unset.SkipSteps = []string{"docker", "brew"}
	ApplyProfile(unset)
	if !unset.Skipped("docker") || !unset.Skipped("brew") || unset.Timeout != defaultTimeout {
		t.Errorf("unset profile changed the config: %+v", unset)
	}

	ci := Default()
	ci.Profile = ProfileCI
	ci.SkipSteps = []string{"docker-images-all"}
	ApplyProfile(ci)
	for _, id := range []string{"trash", "recycle-bin"} {
		if !ci.Skipped(id) {
			t.Errorf("ci does not skip %s: %v", id, ci.SkipSteps)
		}
	}
	if ci.Skipped("docker-images-all") || ci.Skipped("brew") {
		t.Errorf("ci skips the wrong steps: %v", ci.SkipSteps)
	}

	SetScheduled(true)
	scheduled := Default()
	scheduled.Profile = ProfileCI
	ApplyProfile(scheduled)
	for _, id := range scheduled.SkipSteps {
		if id == "trash" || id == "recycle-bin" {
			t.Errorf("scheduled ci wrote %s into skip_steps: %v", id, scheduled.SkipSteps)
		}
	}
	if !scheduled.Skipped("trash") || !scheduled.Skipped("recycle-bin") {
		t.Error("a scheduled run still skips the Trash")
	}
	SetScheduled(false)

	dev := Default()
	dev.Profile = ProfileDev
	dev.SkipSteps = []string{"brew", "macos", "docker"}
	ApplyProfile(dev)
	if dev.Skipped("brew") || dev.Skipped("docker") {
		t.Errorf("dev skipped brew or a profile prune: %v", dev.SkipSteps)
	}
	if !dev.Skipped("macos") {
		t.Error("dev dropped macos")
	}
}

func TestProfileValidation(t *testing.T) {
	ok := Default()
	ok.Profile = " CI "
	if err := ok.Validate(); err != nil || ok.Profile != ProfileCI {
		t.Fatalf("profile %q, %v", ok.Profile, err)
	}
	bad := Default()
	bad.Profile = "phone"
	if err := bad.Validate(); err == nil || !strings.Contains(err.Error(), "phone") {
		t.Fatalf("phone: %v", err)
	}
}

func TestLoadAppliesProfile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("OMEGA_SCHEDULED", "")
	SetScheduled(false)
	if err := os.MkdirAll(Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "profile = \"laptop\"\nskip_steps = [\"macos\"]\ncommand_timeout = \"45m\"\n"
	if err := os.WriteFile(Path(), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Profile != ProfileLaptop || cfg.Timeout != laptopTimeout || !cfg.Skipped("docker") || !cfg.Skipped("macos") {
		t.Fatalf("loaded profile: %+v", cfg)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}
