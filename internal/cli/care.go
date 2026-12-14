package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/ui"
)

// careCmd is a home-friendly entry: analyze the machine, explain the plan in
// plain language, then one confirmation before running quick maintenance.
func careCmd(f *runFlags) *cobra.Command {
	c := &cobra.Command{
		Use:     "care",
		Short:   i18n.T("cmd.care"),
		Long:    i18n.T("cmd.care_long"),
		Example: "  omega care\n  omega care --no-ai --yes",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			f.noAI = true
			if err := f.validateMode(); err != nil {
				return usageErr(cmd, err.Error())
			}
			w := cmd.OutOrStdout()
			r := ui.NewReport(w)
			r.Title("omega care", i18n.T("care.subtitle"))
			r.Blank()
			for _, line := range strings.Split(strings.TrimSpace(i18n.T("care.intro")), "\n") {
				r.Line(strings.TrimSpace(line))
			}
			r.Blank()
			r.Hint(i18n.T("care.step_analyze"))
			analyzeFlags := *f
			analyzeFlags.noAI = true
			if err := runDeterministic(agent.TaskAnalyze, analyzeFlags); err != nil {
				return err
			}
			r = ui.NewReport(w)
			r.Blank()
			for _, line := range strings.Split(strings.TrimSpace(i18n.T("care.plan")), "\n") {
				r.Line(strings.TrimSpace(line))
			}
			r.Blank()
			tty := term.IsTerminal(int(os.Stdin.Fd()))
			if f.yes || f.dryRun || !tty {
				r.Hint(i18n.T("care.skipped_run"))
				return nil
			}
			if !askYesNo(i18n.T("care.confirm")) {
				r.Hint(i18n.T("care.declined"))
				return nil
			}
			quickFlags := *f
			quickFlags.noAI = true
			quickFlags.yes = true
			fmt.Fprintln(w)
			r.Hint(i18n.T("care.running_quick"))
			return runDeterministic(agent.TaskQuick, quickFlags)
		},
	}
	bindRunFlags(c.Flags(), f)
	return c
}
