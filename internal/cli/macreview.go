package cli

import (
	"context"
	"encoding/json"
	"time"

	"github.com/lcajigasm/omega/internal/appupdate"
	"github.com/lcajigasm/omega/internal/macos"
	"github.com/spf13/cobra"
)

func macReviewCmd() *cobra.Command {
	return &cobra.Command{
		Use:       "review updates|assets|health|beta",
		Short:     "Review macOS evidence without applying changes (JSON)",
		ValidArgs: []string{"updates", "assets", "health", "beta"},
		Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithTimeout(cmd.Context(), 2*time.Minute)
			defer cancel()
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			switch args[0] {
			case "beta":
				return enc.Encode(appupdate.Scan(ctx, appupdate.Options{Channel: "beta", DryRun: true}))
			case "updates":
				return enc.Encode(macos.ReviewUpdates(ctx))
			case "assets":
				return enc.Encode(macos.ReviewAssets(ctx))
			default:
				inv, err := loadInventory("login", "background")
				if err != nil {
					return err
				}
				return enc.Encode(macos.Health(ctx, inv))
			}
		}}
}
