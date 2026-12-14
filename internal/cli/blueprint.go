package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/lcajigasm/omega/internal/blueprint"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/ui"
)

func exportCmd() *cobra.Command {
	var force bool
	c := &cobra.Command{
		Use:   "export [file | -]",
		Short: i18n.T("cmd.export"),
		Long:  i18n.T("cmd.export_long"),
		Example: "  omega export\n" +
			"  omega export ~/Desktop/mac.json\n" +
			"  omega export - > blueprint.json\n" +
			"  omega export old.json --force",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			outFile := "omega-blueprint.json"
			if len(args) == 1 {
				outFile = args[0]
			}
			return exportBlueprint(cmd.Context(), cmd.OutOrStdout(), cmd.ErrOrStderr(), outFile, force, stdinIsTerminal(), askYesNo)
		},
	}
	c.Flags().BoolVarP(&force, "force", "f", false, i18n.T("flag.export_force"))
	c.AddCommand(exportDiffCmd())
	return c
}

func exportDiffCmd() *cobra.Command {
	var asJSON bool
	c := &cobra.Command{
		Use:   "diff <a.json> <b.json>",
		Short: i18n.T("cmd.export_diff"),
		Long:  i18n.T("cmd.export_diff_long"),
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := blueprint.Load(args[0])
			if err != nil {
				return err
			}
			b, err := blueprint.Load(args[1])
			if err != nil {
				return err
			}
			changes := blueprint.Diff(a, b)
			noteFeature("cli.export_diff")
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), changes)
			}
			w := cmd.OutOrStdout()
			if len(changes) == 0 {
				fmt.Fprintln(w, i18n.T("export.diff_same"))
				return nil
			}
			for _, ch := range changes {
				fmt.Fprintln(w, i18n.T("export.diff_row", ch.Field, strings.Join(ch.OnlyA, ", "), strings.Join(ch.OnlyB, ", ")))
			}
			return nil
		},
	}
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))
	return c
}

// exportBlueprint writes the blueprint to file, or to w when file is "-".
// A file that is there is replaced only with force or after a yes at a
// terminal; without one it is an error.
func exportBlueprint(ctx context.Context, w, errw io.Writer, file string, force, tty bool, confirm func(string) bool) error {
	if file == "-" {
		bp, err := blueprint.Export(ctx, "")
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(bp, "", "  ")
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(w, string(data))
		for _, u := range bp.Unlisted {
			fmt.Fprintln(errw, "omega export: ⚠ "+u)
		}
		return err
	}
	absPath, _ := filepath.Abs(file)
	if fi, err := os.Stat(absPath); err == nil {
		if fi.IsDir() {
			return fmt.Errorf("%s", i18n.T("export.is_dir", absPath))
		}
		if !force {
			if !tty {
				return fmt.Errorf("%s", i18n.T("export.exists", absPath))
			}
			if !confirm(i18n.T("export.overwrite", absPath)) {
				fmt.Fprintln(w, ui.NewReport(w).Glyph(ui.MarkSkip)+" "+i18n.T("tools.nothing_done"))
				return nil
			}
		}
	}
	r := ui.NewReport(w)
	r.Title("omega export", tildePath(absPath))
	bp, err := blueprint.Export(ctx, absPath)
	if err != nil {
		return err
	}
	r.Blank()
	const lw = 20
	r.Check(ui.MarkOK, i18n.T("export.brew"), lw, fmt.Sprint(len(bp.Homebrew)))
	r.Check(ui.MarkOK, i18n.T("export.casks"), lw, fmt.Sprint(len(bp.Casks)))
	r.Check(ui.MarkOK, i18n.T("export.npm"), lw, fmt.Sprint(len(bp.NpmGlobal)))
	r.Check(ui.MarkOK, i18n.T("export.pipx"), lw, fmt.Sprint(len(bp.PipxPackages)))
	r.Check(ui.MarkOK, i18n.T("export.devtools"), lw, fmt.Sprint(len(bp.DevTools)))
	if bp.Routines != "" {
		r.Check(ui.MarkOK, i18n.T("export.routines"), lw, filepath.Base(config.CustomPath()))
	}
	if len(bp.Unlisted) > 0 {
		// An incomplete file that says "exported successfully" would
		// be trusted as the whole machine.
		r.Blank()
		r.Line(i18n.T("bp.unlisted"))
		for _, u := range bp.Unlisted {
			r.Check(ui.MarkWarn, u, 0, "")
		}
	}
	r.Blank()
	r.Line(i18n.T("export.done", tildePath(absPath)))
	r.Hint(i18n.T("export.restore", file))
	return nil
}

// bootstrapRun is one `omega bootstrap`: what was asked for and who answers.
type bootstrapRun struct {
	yes, dryRun bool
	force       bool                       // replace a different custom.toml without asking
	tty         bool                       // somebody can answer
	confirm     func(question string) bool // asks at the terminal
}

func bootstrapCmd() *cobra.Command {
	var b bootstrapRun
	c := &cobra.Command{
		Use:     "bootstrap <blueprint-file>",
		Short:   i18n.T("cmd.bootstrap"),
		Long:    i18n.T("cmd.bootstrap_long"),
		Example: "  omega bootstrap omega-blueprint.json --dry-run\n  omega bootstrap omega-blueprint.json\n  omega bootstrap omega-blueprint.json --yes --force",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			b.tty = term.IsTerminal(int(os.Stdin.Fd()))
			b.confirm = askYesNo
			return b.runContext(cmd.Context(), cmd.OutOrStdout(), args[0])
		},
	}
	c.Flags().BoolVarP(&b.yes, "yes", "y", false, i18n.T("flag.bp_yes"))
	c.Flags().BoolVarP(&b.dryRun, "dry-run", "n", false, i18n.T("flag.bp_dry"))
	c.Flags().BoolVarP(&b.force, "force", "f", false, i18n.T("flag.bp_force"))
	return c
}

// run shows the plan of a blueprint and carries it out once someone agreed:
// a blueprint is a file from somewhere else that installs software and
// replaces settings, so nothing in it runs unasked.
func (b bootstrapRun) run(w io.Writer, file string) error {
	return b.runContext(context.Background(), w, file)
}

func (b bootstrapRun) runContext(ctx context.Context, w io.Writer, file string) error {
	bp, err := blueprint.Load(file)
	if err != nil {
		return err
	}
	current, err := config.Load()
	if err != nil {
		return err
	}
	actions, skipped, err := bp.PlanMissing(ctx)
	if err != nil {
		return err
	}
	newCfg, kept := bp.RestoredConfig(current)
	if newCfg != nil && newCfg.SameSettings(current) {
		newCfg = nil // the settings are already these
	}
	writeRoutines, replacesRoutines := bp.RoutinesChange()

	r := ui.NewReport(w)
	r.Title("omega bootstrap", tildePath(file))
	r.Blank()
	r.Line(r.Muted(i18n.T("bp.plan", tildePath(file), bp.ExportDate.Format("2006-01-02"), bp.Platform)))
	r.Blank()
	step := func(text string) { r.Line(r.Glyph(ui.MarkInfo) + " " + text) }
	for _, a := range actions {
		step(a.What)
		fmt.Fprintln(w, "    "+r.Faint("$ "+r.Clip(a.Command, 6)))
	}
	for _, s := range skipped {
		r.Line(r.Glyph(ui.MarkSkip) + " " + r.Muted(i18n.T("bp.skipped", s)))
	}
	if newCfg != nil {
		step(i18n.T("bp.config_replace", tildePath(config.Path()), tildePath(config.Path())+".bak"))
	}
	for _, k := range kept {
		r.Detail(i18n.T("bp.config_kept", k))
	}
	switch {
	case replacesRoutines:
		step(i18n.T("bp.routines_replace", tildePath(config.CustomPath()), tildePath(config.CustomPath())+".bak"))
	case writeRoutines:
		step(i18n.T("bp.routines_write", tildePath(config.CustomPath())))
	}
	if len(actions) == 0 && newCfg == nil && !writeRoutines {
		r.Line(r.Glyph(ui.MarkOK) + " " + i18n.T("bp.nothing"))
		return nil
	}
	if b.dryRun {
		r.Blank()
		r.Hint(i18n.T("bp.dry_run"))
		return nil
	}
	if !b.yes && !b.tty {
		return fmt.Errorf("%s", i18n.T("bp.need_yes"))
	}

	fmt.Fprintln(w)
	install := len(actions) > 0 && (b.yes || b.confirm(i18n.T("bp.ask_install")))
	restore := newCfg != nil && (b.yes || b.confirm(i18n.T("bp.ask_config")))
	// Routines that differ from the ones here replace them only with
	// --force or after a yes at the terminal: --yes alone keeps them.
	routines := false
	switch {
	case !writeRoutines:
	case b.force:
		routines = true
	case !replacesRoutines:
		routines = b.yes || b.confirm(i18n.T("bp.ask_routines"))
	case b.tty:
		routines = b.confirm(i18n.T("bp.ask_routines_replace", config.CustomPath()))
	default:
		r.Line(r.Glyph(ui.MarkSkip) + " " + i18n.T("bp.routines_kept", tildePath(config.CustomPath())))
	}
	if !install && !restore && !routines {
		fmt.Fprintln(w, r.Glyph(ui.MarkSkip)+" "+i18n.T("bp.cancelled"))
		return nil
	}
	done := func(m ui.Mark, text string) { fmt.Fprintln(w, "  "+r.Glyph(m)+" "+text) }

	if err := ctx.Err(); err != nil {
		return err
	}
	failed := 0
	if restore {
		backup, err := blueprint.SaveConfig(newCfg)
		switch {
		case err != nil:
			failed++
			done(ui.MarkErr, i18n.T("bp.config_failed", err))
		case backup != "":
			done(ui.MarkOK, i18n.T("bp.config_saved", tildePath(backup)))
		default:
			done(ui.MarkOK, i18n.T("bp.config_new", tildePath(config.Path())))
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if routines {
		backup, err := bp.SaveRoutines()
		switch {
		case err != nil:
			failed++
			done(ui.MarkErr, i18n.T("bp.routines_failed", err))
		case backup != "":
			done(ui.MarkOK, i18n.T("bp.routines_saved", tildePath(backup)))
		default:
			done(ui.MarkOK, i18n.T("bp.routines_new", tildePath(config.CustomPath())))
		}
	}
	if install {
		failed += len(blueprint.Apply(ctx, actions, func(line string) { fmt.Fprintln(w, "  "+line) }))
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("%s", i18n.N("bp.failed", failed))
	}
	r.Blank()
	fmt.Fprintln(w, r.Glyph(ui.MarkOK)+" "+i18n.T("bp.done"))
	return nil
}
