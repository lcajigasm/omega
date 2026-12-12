package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/optimize"
	"github.com/lcajigasm/omega/internal/ui"
)

func optimizeCmd() *cobra.Command {
	var asJSON bool
	c := &cobra.Command{
		Use:     "optimize",
		Short:   i18n.T("cmd.optimize"),
		Long:    i18n.T("cmd.optimize_long"),
		Example: "  omega optimize\n  omega optimize --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
			defer cancel()
			rep := optimize.Assess(ctx)
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), rep)
			}
			w := cmd.OutOrStdout()
			r := ui.NewReport(w)
			r.Title("omega optimize", i18n.T("optimize.title"))
			r.Blank()
			if len(rep.Ready) > 0 {
				r.Line(i18n.T("optimize.ready"))
				for _, t := range rep.Ready {
					detail := t.Why
					if t.Command != "" {
						detail = t.Command + " — " + t.Why
					}
					r.Check(ui.MarkOK, t.Title, 0, detail)
				}
				r.Blank()
			}
			if len(rep.Skipped) > 0 {
				r.Line(i18n.T("optimize.skipped"))
				for _, t := range rep.Skipped {
					r.Check(ui.MarkSkip, t.Title, 0, fmt.Sprintf("%s (%s)", t.Skip, t.Why))
				}
			}
			if len(rep.Ready) == 0 && len(rep.Skipped) == 0 {
				r.Check(ui.MarkOff, i18n.T("optimize.none"), 0, "")
			}
			r.Blank()
			r.Hint(i18n.T("optimize.hint"))
			return nil
		},
	}
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))
	return c
}
