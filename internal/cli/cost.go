package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/i18n"
)

// energyView is the JSON document `omega cost estimate` prints.
type energyView struct {
	EnergyWhEstimate       float64 `json:"energy_wh_estimate"`
	EnergyNote             string  `json:"energy_note"`
	GridKgPerKWhAssumption float64 `json:"grid_kg_per_kwh_assumption"`
	EnergyKgEstimate       float64 `json:"energy_kg_estimate"`
}

func costCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "cost",
		Short: i18n.T("cmd.cost"),
		Long:  "Estimate watt-hours for a local model run from an output token count. The figure is an estimate, not a measurement, and it is not a reading of the grid.",
	}
	c.AddCommand(costEstimateCmd())
	return c
}

func costEstimateCmd() *cobra.Command {
	var tokens int64
	var asJSON bool
	c := &cobra.Command{
		Use:     "estimate",
		Short:   i18n.T("cmd.cost_estimate"),
		Example: "  omega cost estimate --tokens 1000\n  omega cost estimate --tokens 1000 --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if tokens < 0 {
				return usageErr(cmd, i18n.T("err.negative", "--tokens"))
			}
			view := energyFromTokens(tokens)
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), view)
			}
			writeEnergy(cmd.OutOrStdout(), view)
			return nil
		},
	}
	c.Flags().Int64Var(&tokens, "tokens", 0, i18n.T("flag.cost_tokens"))
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.json"))
	return c
}

func energyFromTokens(tokens int64) energyView {
	est := agent.EstimateEnergy(tokens)
	return energyView{
		EnergyWhEstimate:       est.WattHours,
		EnergyNote:             est.Note,
		GridKgPerKWhAssumption: agent.GridKgPerKWhAssumption,
		EnergyKgEstimate:       est.Kg,
	}
}

func writeEnergy(w io.Writer, view energyView) {
	fmt.Fprintf(w, "energy_wh_estimate: %g\n", view.EnergyWhEstimate)
	fmt.Fprintf(w, "energy_note: %s\n", view.EnergyNote)
	fmt.Fprintf(w, "grid_kg_per_kwh_assumption: %g\n", view.GridKgPerKWhAssumption)
	fmt.Fprintf(w, "energy_kg_estimate: %g\n", view.EnergyKgEstimate)
}
