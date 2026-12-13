package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/config"
)

func TestTeachingCommand(t *testing.T) {
	out, err := execRoot(t, "teaching", "brew")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"step: brew", "topgrade:", "mole:", "omega:", "why:"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	out, err = execRoot(t, "teach", "docker")
	if err != nil || !strings.Contains(out, "docker-volumes") {
		t.Fatalf("teach docker: %v\n%s", err, out)
	}
	out, err = execRoot(t, "teaching", "apt", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var lesson struct {
		ID, Topgrade, Mole, Omega, Why string
	}
	if err := json.Unmarshal([]byte(out), &lesson); err != nil {
		t.Fatal(err)
	}
	if lesson.ID != "apt" || lesson.Topgrade == "" || lesson.Mole == "" || !strings.Contains(lesson.Omega, "apt-autoremove") {
		t.Fatalf("json lesson: %+v", lesson)
	}
	if _, err := execRoot(t, "teaching", "no-such-step"); err == nil {
		t.Fatal("unknown step was accepted")
	}
	if _, err := execRoot(t, "teaching"); err == nil {
		t.Fatal("missing step id was accepted")
	}
}

func TestCostEstimateCommand(t *testing.T) {
	out, err := execRoot(t, "cost", "estimate", "--tokens", "1000")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"energy_wh_estimate: 0.3", "energy_note:", "estimate not measurement", "grid_kg_per_kwh_assumption: 0.4"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	out, err = execRoot(t, "cost", "estimate", "--tokens", "2000", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var view energyView
	if err := json.Unmarshal([]byte(out), &view); err != nil {
		t.Fatal(err)
	}
	want := agent.EstimateEnergy(2000)
	if view.EnergyWhEstimate != want.WattHours || view.EnergyKgEstimate != want.Kg || view.GridKgPerKWhAssumption != agent.GridKgPerKWhAssumption {
		t.Fatalf("json estimate: %+v want wh %v kg %v", view, want.WattHours, want.Kg)
	}
	if _, err := execRoot(t, "cost", "estimate", "--tokens", "-5"); err == nil {
		t.Fatal("negative tokens were accepted")
	}
}

func TestConfigSetProfile(t *testing.T) {
	t.Setenv("OMEGA_SCHEDULED", "")
	config.SetScheduled(false)
	t.Cleanup(func() { config.SetScheduled(false) })

	isolate(t, nil)
	if _, err := execRoot(t, "config", "set", "profile", "laptop"); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Profile != config.ProfileLaptop || cfg.Timeout != "15m" || !cfg.Skipped("docker-images-all") || !cfg.Skipped("docker") || !cfg.Skipped("simulators") {
		t.Fatalf("laptop preset: %+v", cfg)
	}
	if cfg.Skipped("brew") {
		t.Fatal("laptop skipped brew")
	}

	if _, err := execRoot(t, "config", "set", "profile", "phone"); err == nil {
		t.Fatal("unknown profile was saved")
	}
	cfg, err = config.Load()
	if err != nil || cfg.Profile != config.ProfileLaptop {
		t.Fatalf("rejected profile changed the file: %+v %v", cfg, err)
	}

	if _, err := execRoot(t, "config", "set", "skip_steps", "brew,macos"); err != nil {
		t.Fatal(err)
	}
	if _, err := execRoot(t, "config", "set", "profile", "dev"); err != nil {
		t.Fatal(err)
	}
	cfg, err = config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Profile != config.ProfileDev || cfg.Skipped("brew") || !cfg.Skipped("macos") {
		t.Fatalf("dev preset: %+v", cfg)
	}

	if _, err := execRoot(t, "config", "set", "profile", "ci"); err != nil {
		t.Fatal(err)
	}
	cfg, err = config.Load()
	if err != nil || !cfg.Skipped("trash") || !cfg.Skipped("recycle-bin") || cfg.Skipped("brew") {
		t.Fatalf("ci preset: %+v %v", cfg, err)
	}

	if _, err := execRoot(t, "config", "set", "profile", "desk"); err != nil {
		t.Fatal(err)
	}
	cfg, err = config.Load()
	if err != nil || cfg.Profile != config.ProfileDesk || cfg.Skipped("trash") || cfg.Skipped("docker") {
		t.Fatalf("desk preset: %+v %v", cfg, err)
	}
}

func TestReportEnergyFields(t *testing.T) {
	rep := &DeterministicReport{StepsRun: []StepRunRecord{}}
	cloud := config.Default()
	fillReportEnergy(rep, cloud, 2000, false)
	b, err := json.Marshal(rep)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "energy_wh_estimate") || strings.Contains(string(b), "energy_note") {
		t.Fatalf("cloud run with unknown cost grew the report: %s", b)
	}

	fillReportEnergy(rep, cloud, 1000, true)
	if rep.EnergyWhEstimate == nil || *rep.EnergyWhEstimate != agent.EstimateEnergy(1000).WattHours || !strings.Contains(rep.EnergyNote, "estimate not measurement") {
		t.Fatalf("known cost: %+v note %q", rep.EnergyWhEstimate, rep.EnergyNote)
	}
	if rep.GridKgPerKWhAssumption == nil || *rep.GridKgPerKWhAssumption != agent.GridKgPerKWhAssumption {
		t.Fatalf("grid assumption: %v", rep.GridKgPerKWhAssumption)
	}

	local := config.Default()
	local.Provider = "ollama"
	rep = &DeterministicReport{StepsRun: []StepRunRecord{}}
	fillReportEnergy(rep, local, 0, false)
	b, _ = json.Marshal(rep)
	if !strings.Contains(string(b), `"energy_wh_estimate"`) || !strings.Contains(string(b), `"energy_note"`) || !strings.Contains(string(b), `"grid_kg_per_kwh_assumption"`) {
		t.Fatalf("local provider omitted the estimate: %s", b)
	}
}
