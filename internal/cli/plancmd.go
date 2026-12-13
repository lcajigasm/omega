package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/plan"
	"github.com/lcajigasm/omega/internal/quarantine"
	"github.com/lcajigasm/omega/internal/ui"
)

func planCmd() *cobra.Command {
	var (
		outPath  string
		category string
		asJSON   bool
		yes      bool
	)
	c := &cobra.Command{
		Use:   "plan [path...]",
		Short: i18n.T("cmd.plan"),
		Long:  i18n.T("cmd.plan_long"),
		Example: "  omega plan ~/Library/Caches/foo\n" +
			"  omega plan apply\n" +
			"  omega plan apply --yes /tmp/cleanup-plan.json\n" +
			"  omega plan show",
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runPlanWrite(cmd.OutOrStdout(), args, outPath, category, asJSON)
		},
	}
	c.Flags().StringVarP(&outPath, "output", "o", "", i18n.T("plan.output"))
	c.Flags().StringVar(&category, "category", "plan", i18n.T("plan.category"))
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))

	apply := &cobra.Command{
		Use:   "apply [file]",
		Short: i18n.T("cmd.plan_apply"),
		Long:  i18n.T("cmd.plan_apply_long"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := plan.DefaultPath()
			if len(args) == 1 {
				path = args[0]
			}
			return runPlanApply(cmd.OutOrStdout(), path, yes)
		},
	}
	apply.Flags().BoolVarP(&yes, "yes", "y", false, i18n.T("flag.tools_yes"))

	show := &cobra.Command{
		Use:   "show [file]",
		Short: i18n.T("cmd.plan_show"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := plan.DefaultPath()
			if len(args) == 1 {
				path = args[0]
			}
			return runPlanShow(cmd.OutOrStdout(), path, asJSON)
		},
	}
	show.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))

	c.AddCommand(apply, show)
	return c
}

func runPlanWrite(w io.Writer, paths []string, outPath, category string, asJSON bool) error {
	if len(paths) == 0 {
		return runPlanShow(w, plan.DefaultPath(), asJSON)
	}
	abs := make([]string, 0, len(paths))
	for _, p := range paths {
		a, err := filepath.Abs(expandHome(p))
		if err != nil {
			return err
		}
		if _, err := os.Lstat(a); err != nil {
			return err
		}
		abs = append(abs, a)
	}
	p, err := plan.FromPaths(abs, category, "omega plan")
	if err != nil {
		return err
	}
	if outPath == "" {
		outPath = plan.DefaultPath()
	}
	if err := p.Save(outPath); err != nil {
		return err
	}
	if asJSON {
		return writeJSON(w, p)
	}
	r := ui.NewReport(w)
	r.Title("omega plan", "")
	r.Blank()
	r.Check(ui.MarkOK, i18n.T("plan.written", len(p.Mutations), ui.Bytes(p.TotalSize())), 0, "")
	r.Check(ui.MarkInfo, "digest", 0, p.Digest[:16]+"…")
	r.Check(ui.MarkInfo, "file", 0, tildePath(outPath))
	if p.ExpiresAt != nil {
		r.Check(ui.MarkInfo, "expires", 0, p.ExpiresAt.Format(time.RFC3339))
	}
	r.Blank()
	r.Hint(i18n.T("plan.apply_hint"))
	return nil
}

func runPlanShow(w io.Writer, path string, asJSON bool) error {
	p, err := plan.Load(path)
	if err != nil {
		if os.IsNotExist(err) {
			ui.NewReport(w).Check(ui.MarkOff, i18n.T("plan.none"), 0, "")
			return nil
		}
		return err
	}
	if asJSON {
		return writeJSON(w, p)
	}
	r := ui.NewReport(w)
	r.Title("omega plan", "")
	r.Blank()
	status := i18n.T("plan.valid")
	if err := p.Precondition(); err != nil {
		status = err.Error()
		r.Check(ui.MarkWarn, status, 0, "")
	} else {
		r.Check(ui.MarkOK, status, 0, "")
	}
	r.Check(ui.MarkInfo, "digest", 0, p.Digest)
	r.Check(ui.MarkInfo, "mutations", 0, fmt.Sprintf("%d · %s", len(p.Mutations), ui.Bytes(p.TotalSize())))
	if p.ExpiresAt != nil {
		r.Check(ui.MarkInfo, "expires", 0, p.ExpiresAt.Format(time.RFC3339))
	}
	r.Blank()
	for i, m := range p.Mutations {
		detail := m.Action
		if m.Size > 0 {
			detail += " · " + ui.Bytes(m.Size)
		}
		label := m.Original
		if label == "" {
			label = m.Moved
		}
		r.Check(ui.MarkInfo, tildePath(label), i+1, detail)
		if m.Evidence != "" {
			r.Detail(m.Evidence)
		}
	}
	return nil
}

func runPlanApply(w io.Writer, path string, yes bool) error {
	p, err := plan.Load(path)
	if err != nil {
		return err
	}
	if err := p.Precondition(); err != nil {
		return err
	}
	r := ui.NewReport(w)
	r.Title("omega plan apply", "")
	r.Blank()
	r.Line(i18n.T("plan.apply_summary", len(p.Mutations), ui.Bytes(p.TotalSize())))
	if !yes {
		if !stdinIsTerminal() {
			return fmt.Errorf("%s", i18n.T("plan.need_yes"))
		}
		if !askYesNo(i18n.T("plan.confirm")) {
			fmt.Fprintln(w, r.Glyph(ui.MarkSkip)+" "+i18n.T("tools.nothing_done"))
			return nil
		}
	}
	journal, err := quarantine.OpenDefault()
	if err != nil {
		return err
	}
	n, err := quarantine.ApplyPlan(journal, p)
	r.Blank()
	r.Check(ui.MarkOK, i18n.T("plan.applied", n), 0, "")
	if err != nil {
		r.Check(ui.MarkWarn, err.Error(), 0, "")
		return err
	}
	r.Hint(i18n.T("plan.restore_hint"))
	return nil
}
