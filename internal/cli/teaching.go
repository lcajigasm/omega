package cli

import (
	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/teach"
)

func teachingCmd() *cobra.Command {
	var asJSON bool
	c := &cobra.Command{
		Use:     "teaching <step>",
		Aliases: []string{"teach"},
		Short:   i18n.T("cmd.teaching"),
		Long: "Print what topgrade would do, what Mole would do, and why omega's catalogue step differs. " +
			"The notes are static: brew, apt, trash, clean and docker. Nothing is downloaded or run.",
		Example: "  omega teaching brew\n  omega teach docker\n  omega teaching trash --json",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			lesson, err := teach.Lookup(args[0])
			if err != nil {
				return usageErr(cmd, i18n.T("teach.unknown", args[0]))
			}
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), lesson)
			}
			teach.Write(cmd.OutOrStdout(), lesson)
			return nil
		},
	}
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.json"))
	return c
}
