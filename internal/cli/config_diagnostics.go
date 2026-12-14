package cli

import (
	"fmt"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/spf13/cobra"
)

func configDiagnosticsCmds() []*cobra.Command {
	return []*cobra.Command{
		{Use: "explain", Short: "Show effective settings and their sources as JSON", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			settings, err := config.Explain()
			if err != nil {
				return err
			}
			return writeJSON(cmd.OutOrStdout(), settings)
		}},
		{Use: "profiles", Short: "Compare profile defaults as JSON", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			profiles := map[string]any{}
			for _, name := range []string{config.ProfileLaptop, config.ProfileDev, config.ProfileServer, config.ProfileDesk, config.ProfileCI} {
				c := config.Default()
				c.Profile = name
				config.ApplyProfile(c)
				profiles[name] = map[string]any{"skip_steps": c.SkipSteps, "command_timeout": c.Timeout, "remove_brew_from_skip_steps": name == config.ProfileDev}
			}
			return writeJSON(cmd.OutOrStdout(), profiles)
		}},
		{Use: "migrate", Short: "Back up and normalize config.toml", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := config.Migrate()
			if path != "" {
				fmt.Fprintln(cmd.OutOrStdout(), path)
			}
			return err
		}},
	}
}
