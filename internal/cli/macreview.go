package cli

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/appupdate"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/macos"
	"github.com/lcajigasm/omega/internal/steps"
)

func macReviewCmd() *cobra.Command {
	var report, share bool
	var asset string
	c := &cobra.Command{
		Use:       "review updates|assets|health|beta",
		Short:     i18n.T("review.short"),
		ValidArgs: []string{"updates", "assets", "health", "beta"},
		Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			if asset != "" && (args[0] != "assets" || (asset != "simulators" && asset != "xcode-derived" && asset != "ios-device-support")) {
				return exitCode(64)
			}
			if err := reviewPolicy(args[0], asset); err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 2*time.Minute)
			defer cancel()
			ctx, s := macos.WithSources(ctx)
			var value any
			switch args[0] {
			case "beta":
				r := appupdate.Scan(ctx, appupdate.Options{Channel: "beta", DryRun: true})
				if r.Limitation != "" {
					s.Add("applications", "partial")
				} else {
					s.Add("applications", "ok")
				}
				for _, e := range r.Unverified {
					s.Add(e.Path, "unverified")
				}
				value = r
			case "updates":
				value = macos.ReviewUpdates(ctx)
			case "assets":
				assets := macos.ReviewAssets(ctx)
				if asset != "" {
					assets = macos.FilterAssets(assets, asset)
				}
				value = assets
			default:
				inv, err := loadInventoryContext(ctx, "login", "background")
				if err != nil {
					if !report {
						return err
					}
					s.Add("login", "failed")
					inv = &macos.Inventory{NoBTM: true}
				}
				value = macos.Health(ctx, inv)
			}
			if ctx.Err() != nil {
				s.Add("review", ctx.Err().Error())
			}
			if report {
				value = map[string]any{"schema_version": 1, "section": args[0], "partial": s.Partial, "sources": s.Sources, "data": value}
			}
			if share {
				value = sharedMacReview(value)
			}
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			if err := enc.Encode(value); err != nil {
				return err
			}
			if report && s.Partial {
				return exitCode(2)
			}
			return nil
		}}
	c.Flags().BoolVar(&report, "report", false, i18n.T("review.report"))
	c.Flags().BoolVar(&share, "share", false, i18n.T("review.share"))
	c.Flags().StringVar(&asset, "asset", "", "xcode-derived | ios-device-support | simulators")
	return c
}

// A direct or MCP review must respect the same exclusions as run_step.
func reviewPolicy(section, asset string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.CommandDenied("omega mac review " + section) {
		return errors.New(i18n.T("policy.blocked"))
	}
	var ids []string
	switch section {
	case "updates":
		ids = []string{"macos"}
	case "assets":
		if asset != "" {
			ids = []string{asset}
		} else {
			ids = []string{"simulators", "ios-device-support", "xcode-derived"}
		}
	}
	for _, id := range ids {
		if cfg.Skipped(id) || cfg.CommandDenied(steps.MacReviewCommand(id)) {
			return errors.New(i18n.T("policy.denied_step", id))
		}
	}
	return nil
}
