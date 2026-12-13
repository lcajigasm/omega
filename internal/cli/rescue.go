package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/customsteps"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/rescue"
)

// rescueSnapshot is the restore point omega rescue --snapshot creates.
// Tests replace it.
var rescueSnapshot = customsteps.CreateSnapshot

func rescueCmd() *cobra.Command {
	var logPath string
	var snapshot bool
	c := &cobra.Command{
		Use:   "rescue",
		Short: i18n.T("cmd.rescue"),
		Long:  i18n.T("cmd.rescue_long"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if logPath == "" {
				logs, err := agent.ListRunLogs()
				if err != nil {
					return err
				}
				if len(logs) == 0 {
					return fmt.Errorf("%s", i18n.T("rescue.no_log"))
				}
				logPath = logs[0].Path
			}
			data, err := os.ReadFile(logPath)
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			f := rescue.Inspect(string(data))
			if f.Empty() {
				fmt.Fprintln(w, i18n.T("rescue.none"))
			} else {
				if f.Step != "" {
					fmt.Fprintln(w, i18n.T("rescue.step", f.Step))
				}
				if len(f.Later) > 0 {
					fmt.Fprintln(w, i18n.T("rescue.later", strings.Join(f.Later, ", ")))
				}
				if f.Stage != "" {
					fmt.Fprintln(w, i18n.T("rescue.stage", f.Stage))
				}
			}
			fmt.Fprintln(w, i18n.T("rescue.rollback"))
			if snapshot {
				msg, err := rescueSnapshot(cmd.Context(), "omega-rescue")
				if err != nil {
					return err
				}
				fmt.Fprintln(w, i18n.T("rescue.snap", msg))
			}
			noteFeature("cli.rescue")
			return nil
		},
	}
	c.Flags().StringVar(&logPath, "log", "", i18n.T("flag.rescue_log"))
	c.Flags().BoolVar(&snapshot, "snapshot", false, i18n.T("flag.rescue_snapshot"))
	return c
}
