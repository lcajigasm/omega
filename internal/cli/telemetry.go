package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/appapi"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/secrets"
	"github.com/lcajigasm/omega/internal/telemetry"
)

func telemetryCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "telemetry",
		Short: i18n.T("cmd.telemetry"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return telemetryStatus(cmd)
		},
	}
	c.AddCommand(
		&cobra.Command{Use: "status", Short: i18n.T("cmd.telemetry_status"), Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			return telemetryStatus(cmd)
		}},
		&cobra.Command{Use: "on", Short: i18n.T("cmd.telemetry_on"), Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			if err := appapi.SetConfig("telemetry", "on"); err != nil {
				return secrets.ScrubError(err)
			}
			noteFeature("cli.telemetry")
			return telemetryStatus(cmd)
		}},
		&cobra.Command{Use: "off", Short: i18n.T("cmd.telemetry_off"), Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			if err := appapi.SetConfig("telemetry", "off"); err != nil {
				return secrets.ScrubError(err)
			}
			return telemetryStatus(cmd)
		}},
		&cobra.Command{Use: "path", Short: i18n.T("cmd.telemetry_path"), Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			fmt.Fprintln(cmd.OutOrStdout(), secrets.Scrub(telemetry.Path()))
			return nil
		}},
	)
	return c
}

func telemetryStatus(cmd *cobra.Command) error {
	cfg, err := config.Load()
	if err != nil {
		return secrets.ScrubError(err)
	}
	state := "off"
	if telemetry.Enabled(cfg.Telemetry) {
		state = "on"
	}
	fmt.Fprintln(cmd.OutOrStdout(), i18n.T("telemetry.status", state))
	return nil
}

// noteFeature records an allowlisted feature name when the user opted in.
// A failure to write the local file does not fail the command.
func noteFeature(name string) {
	cfg, err := config.Load()
	if err != nil || cfg == nil {
		return
	}
	_ = telemetry.Record(cfg.Telemetry, name, version)
}
