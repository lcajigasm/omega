package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/diagnostic"
	"github.com/lcajigasm/omega/internal/hardware"
	"github.com/lcajigasm/omega/internal/netdiag"
	"github.com/spf13/cobra"
)

func diagnosticCmd() *cobra.Command {
	var online, asJSON bool
	c := &cobra.Command{Use: "diagnostic", Short: "Diagnóstico de hardware, copias y red", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := context.WithTimeout(cmd.Context(), 20*time.Second)
		defer cancel()
		readings := diagnostic.Correlate(append(hardware.Diagnose(ctx), netdiag.Diagnose(ctx, online)...))
		w := cmd.OutOrStdout()
		if asJSON {
			return writeJSON(w, readings)
		}
		for _, r := range readings {
			fmt.Fprintf(w, "%s [%s] %s · %s · %s\n", r.Topic, r.Status, r.Evidence, r.Source, r.At.Format(time.RFC3339))
			if r.Status == "alert" {
				fmt.Fprintf(w, "  Impacto — %s\n  Acción — %s\n  Prueba — %s\n", r.Impact, r.Action, r.Verify)
				if len(r.Related) > 0 {
					fmt.Fprintf(w, "  Relacionado — %s\n", strings.Join(r.Related, ", "))
				}
			}
		}
		return nil
	}}
	c.Flags().BoolVar(&online, "online", false, "Consultar DNS y TLS directo de example.com sin usar proxy")
	c.Flags().BoolVar(&asJSON, "json", false, "JSON")
	return c
}
