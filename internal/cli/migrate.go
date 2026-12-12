package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/migrate"
	"github.com/lcajigasm/omega/internal/ui"
)

func migrateCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "migrate",
		Short: i18n.T("cmd.migrate"),
		Long:  i18n.T("cmd.migrate_long"),
	}
	c.AddCommand(migrateFromTopgradeCmd())
	return group(c)
}

func migrateFromTopgradeCmd() *cobra.Command {
	var (
		path, out string
		asJSON    bool
		write     bool
	)
	c := &cobra.Command{
		Use:     "from-topgrade [topgrade.toml]",
		Short:   i18n.T("cmd.migrate_topgrade"),
		Long:    i18n.T("cmd.migrate_topgrade_long"),
		Example: "  omega migrate from-topgrade\n  omega migrate from-topgrade ~/.config/topgrade.toml --write",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				path = args[0]
			}
			rep, err := migrate.FromTopgrade(path)
			if err != nil {
				return err
			}
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), rep)
			}
			w := cmd.OutOrStdout()
			r := ui.NewReport(w)
			r.Title("omega migrate from-topgrade", tildePath(rep.Source))
			r.Blank()
			if len(rep.SkipSteps) > 0 {
				r.Line(i18n.T("migrate.skip_steps"))
				for _, s := range rep.SkipSteps {
					r.Check(ui.MarkInfo, s, 0, "")
				}
				r.Blank()
			}
			if len(rep.Custom) > 0 {
				r.Line(i18n.T("migrate.custom"))
				for _, s := range rep.Custom {
					r.Check(ui.MarkInfo, "", 0, s)
				}
				r.Blank()
			}
			r.Line(i18n.T("migrate.fragment"))
			fmt.Fprintln(w, rep.OmegaTOML)
			for _, n := range rep.Notes {
				r.Hint(n)
			}
			if !write {
				return nil
			}
			dest := out
			if dest == "" {
				dest = filepath.Join(filepath.Dir(config.Path()), "topgrade-import.toml")
			}
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			if _, err := os.Stat(dest); err == nil {
				return errors.New(i18n.T("migrate.exists", dest))
			}
			if err := os.WriteFile(dest, []byte(rep.OmegaTOML), 0o600); err != nil {
				return err
			}
			r.Blank()
			r.Check(ui.MarkOK, i18n.T("migrate.wrote", tildePath(dest)), 0, "")
			r.Hint(i18n.T("migrate.merge_hint", config.Path()))
			return nil
		},
	}
	c.Flags().BoolVar(&write, "write", false, i18n.T("flag.migrate_write"))
	c.Flags().StringVar(&out, "output", "", i18n.T("flag.migrate_output"))
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))
	return c
}
