package agent

import (
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/llm"
)

func TestEstimateEnergy(t *testing.T) {
	est := EstimateEnergy(1000)
	if est.WattHours != WhPer1kOutputTokens {
		t.Fatalf("1000 tokens: %v Wh", est.WattHours)
	}
	if est.Kg != est.WattHours/1000*GridKgPerKWhAssumption {
		t.Fatalf("kg %v", est.Kg)
	}
	if GridKgPerKWhAssumption != 0.4 {
		t.Fatalf("grid assumption %v", GridKgPerKWhAssumption)
	}
	if !strings.Contains(est.Note, "estimate not measurement") || !strings.Contains(est.Note, "grid_kg_per_kwh_assumption") {
		t.Fatalf("note: %s", est.Note)
	}
	if EstimateEnergy(-10).WattHours != 0 {
		t.Fatal("negative tokens were not treated as zero")
	}
}

func TestEnergyForGatesTheEstimate(t *testing.T) {
	if _, show := EnergyFor(1000, false, false); show {
		t.Fatal("unknown cloud cost should stay out of the report")
	}
	est, show := EnergyFor(1000, true, false)
	if !show || est.WattHours != WhPer1kOutputTokens {
		t.Fatalf("known cost: show %v %+v", show, est)
	}
	est, show = EnergyFor(0, false, true)
	if !show || est.Note == "" {
		t.Fatal("a local provider should still carry the labeled estimate")
	}
}

func TestAttachEnergyUsesProvider(t *testing.T) {
	s := Stats{CostKnown: true, Usage: llm.Usage{OutputTokens: 1000}}
	attachEnergy(&s, "anthropic")
	if s.EnergyWhEstimate != WhPer1kOutputTokens || s.GridKgPerKWhAssumption != GridKgPerKWhAssumption || s.EnergyNote == "" {
		t.Fatalf("%+v", s)
	}
	s = Stats{Usage: llm.Usage{OutputTokens: 1000}}
	attachEnergy(&s, "anthropic")
	if s.EnergyNote != "" {
		t.Fatal("cloud cost unknown filled energy fields")
	}
	s = Stats{Usage: llm.Usage{OutputTokens: 1000}}
	attachEnergy(&s, "ollama")
	if s.EnergyWhEstimate != WhPer1kOutputTokens {
		t.Fatalf("local: %v", s.EnergyWhEstimate)
	}
}
