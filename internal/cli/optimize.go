package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/optimize"
	"github.com/lcajigasm/omega/internal/ui"
)

func optimizeCmd() *cobra.Command {
	var asJSON bool
	var compare string
	c := &cobra.Command{
		Use:     "optimize",
		Short:   i18n.T("cmd.optimize"),
		Long:    "Mide RAM disponible tres veces a intervalos de 250 ms. Compara bajo la misma carga tras el ajuste manual.",
		Example: "  omega optimize\n  omega optimize --json > antes.json\n  omega optimize --compare antes.json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
			defer cancel()
			rep := optimize.Assess(ctx)
			if err := rep.Validate(); err != nil {
				return err
			}
			if compare != "" {
				data, err := os.ReadFile(compare)
				if err != nil {
					return err
				}
				var before optimize.Report
				if err := json.Unmarshal(data, &before); err != nil {
					return err
				}
				if err := rep.Compare(before); err != nil {
					return err
				}
			}
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), rep)
			}
			w := cmd.OutOrStdout()
			r := ui.NewReport(w)
			r.Title("omega optimize", i18n.T("optimize.title"))
			r.Blank()
			for _, item := range []struct {
				name string
				m    *optimize.Measurement
			}{{"Antes", rep.Before}, {"Ahora", rep.Metric}} {
				if m := item.m; m != nil {
					r.Line(fmt.Sprintf("%s · RAM disponible %.1f MiB de %.1f MiB · ruido %.1f MiB", item.name, float64(m.Available)/(1<<20), float64(m.Total)/(1<<20), float64(m.Noise)/(1<<20)))
				}
			}
			if rep.Result != "" {
				r.Line(rep.Result)
			}
			if len(rep.Ready) > 0 {
				r.Line(i18n.T("optimize.ready"))
				for _, t := range rep.Ready {
					detail := fmt.Sprintf("%s · Beneficio — %s · Coste — %s · Deshacer — %s", t.Why, t.Benefit, t.Cost, t.Undo)
					r.Check(ui.MarkOK, t.Title, 0, detail)
				}
				r.Blank()
			}
			if len(rep.Skipped) > 0 {
				r.Line(i18n.T("optimize.skipped"))
				for _, t := range rep.Skipped {
					r.Check(ui.MarkSkip, t.Title, 0, t.Skip)
				}
			}
			if len(rep.Ready) == 0 && len(rep.Skipped) == 0 {
				r.Check(ui.MarkOff, i18n.T("optimize.none"), 0, "")
			}
			r.Blank()
			r.Hint("Antes del ajuste guarda omega optimize --json > antes.json. Después ejecuta omega optimize --compare antes.json con la misma carga.")
			return nil
		},
	}
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))
	c.Flags().StringVar(&compare, "compare", "", "Informe JSON inicial")
	return c
}
