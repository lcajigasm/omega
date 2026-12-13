package agent

import "github.com/lcajigasm/omega/internal/llm"

// WhPer1kOutputTokens is the planning constant for a local model run:
// 0.3 watt-hours per 1,000 output tokens. It is an estimate, not a
// measurement of this machine.
const WhPer1kOutputTokens = 0.3

// GridKgPerKWhAssumption is the grid intensity used only to turn the
// watt-hour estimate into kilograms. It is labeled grid_kg_per_kwh_assumption
// and is not a reading of the electricity this computer used.
// Kilograms are (watt-hours / 1000) * GridKgPerKWhAssumption, because a
// kilowatt-hour is 1000 watt-hours.
const GridKgPerKWhAssumption = 0.4

// EnergyEstimate is a planning figure for output tokens.
type EnergyEstimate struct {
	WattHours float64
	Kg        float64
	Note      string
}

// EstimateEnergy converts an output-token count into watt-hours.
// Assumption (estimate, not a measurement): WhPer1kOutputTokens (0.3 Wh)
// per 1,000 output tokens, about a laptop-class machine serving a small
// local model. The kilogram figure multiplies that energy, after converting
// watt-hours to kilowatt-hours, by GridKgPerKWhAssumption (0.4 kg/kWh).
// Neither number is a meter reading or a claim about the real grid.
func EstimateEnergy(outputTokens int64) EnergyEstimate {
	if outputTokens < 0 {
		outputTokens = 0
	}
	wh := float64(outputTokens) / 1000 * WhPer1kOutputTokens
	kg := wh / 1000 * GridKgPerKWhAssumption
	return EnergyEstimate{
		WattHours: wh,
		Kg:        kg,
		Note:      "estimate not measurement: 0.3 Wh per 1k output tokens; grid_kg_per_kwh_assumption=0.4 kg/kWh after converting Wh to kWh",
	}
}

// EnergyFor returns the estimate when a run's token cost is known or the
// provider runs locally. Otherwise show is false and a JSON report should
// omit the energy fields.
func EnergyFor(outputTokens int64, costKnown, local bool) (EnergyEstimate, bool) {
	if !costKnown && !local {
		return EnergyEstimate{}, false
	}
	return EstimateEnergy(outputTokens), true
}

// attachEnergy fills the session stats when the cost is known or the
// provider is local. Other sessions leave the fields empty so JSON omits them.
func attachEnergy(s *Stats, provider string) {
	if s == nil {
		return
	}
	info, ok := llm.Lookup(provider)
	est, show := EnergyFor(s.Usage.OutputTokens, s.CostKnown, ok && info.Local)
	if !show {
		return
	}
	s.EnergyWhEstimate = est.WattHours
	s.EnergyKgEstimate = est.Kg
	s.EnergyNote = est.Note
	s.GridKgPerKWhAssumption = GridKgPerKWhAssumption
}
