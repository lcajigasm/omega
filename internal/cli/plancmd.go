package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"time"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/cleaner"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/plan"
	"github.com/lcajigasm/omega/internal/quarantine"
	"github.com/lcajigasm/omega/internal/sysdata"
	"github.com/lcajigasm/omega/internal/ui"
)

func planCmd() *cobra.Command {
	var (
		outPath    string
		category   string
		asJSON     bool
		yes        bool
		allowPurge bool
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
			return runPlanApply(cmd.OutOrStdout(), path, yes, allowPurge)
		},
	}
	apply.Flags().BoolVar(&allowPurge, "allow-purge", false, i18n.T("plan.allow_purge"))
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

	check := &cobra.Command{Use: "check [file]", Short: i18n.T("plan.check_short"), Long: i18n.T("plan.check"), Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := plan.DefaultPath()
			if len(args) > 0 {
				path = args[0]
			}
			return runPlanCheck(cmd.OutOrStdout(), path, asJSON)
		}}
	check.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))
	c.AddCommand(apply, show, check, nativePlanCmd())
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
		abs = append(abs, a)
	}
	ctx, cancel := signalContext()
	defer cancel()
	p, err := plan.FromPathsContext(ctx, abs, category, "omega plan")
	if err != nil {
		return err
	}
	if outPath == "" {
		outPath = plan.DefaultPath()
		err = p.SaveLatest()
	} else {
		err = p.Save(outPath)
	}
	if err != nil {
		return err
	}
	if asJSON {
		return writeVersionedJSON(w, schemaPlan, p)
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
		return writeVersionedJSON(w, schemaPlan, p)
	}
	r := ui.NewReport(w)
	r.Title("omega plan", "")
	r.Blank()
	status := i18n.T("plan.valid")
	ctx, cancel := signalContext()
	defer cancel()
	if err := checkReviewedPlan(ctx, p); err != nil {
		status = err.Error()
		r.Check(ui.MarkWarn, status, 0, "")
	} else {
		r.Check(ui.MarkOK, status, 0, "")
	}
	if p.Native != nil {
		printNative(w, p)
		return nil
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

func runPlanApply(w io.Writer, path string, yes, allowPurge bool) error {
	p, err := plan.Load(path)
	if err != nil {
		return err
	}
	if err := p.Valid(); err != nil {
		return err
	}
	r := ui.NewReport(w)
	r.Title("omega plan apply", "")
	r.Blank()
	if p.Native != nil {
		printNative(w, p)
	} else {
		r.Line(i18n.T("plan.apply_summary", len(p.Mutations), ui.Bytes(p.TotalSize())))
		fmt.Fprintln(w, "digest", p.Digest)
	}
	purge := false
	for _, m := range p.Mutations {
		detail := i18n.T("tools.nothing_done")
		switch m.Action {
		case "quarantine", "delete":
			detail = i18n.T("plan.recoverable")
		case "purge":
			purge = true
			detail = i18n.T("plan.permanent")
		case "restore":
			detail = i18n.T("plan.restored_path")
		}
		fmt.Fprintf(w, "%q %q", m.Action, m.Original)
		if m.Moved != "" {
			fmt.Fprintf(w, " (%q, ID %q)", m.Moved, m.ID)
		}
		fmt.Fprintln(w, "·", detail)
	}
	if purge && !allowPurge {
		return fmt.Errorf("%s", i18n.T("plan.allow_purge"))
	}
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
	ctx, cancel := signalContext()
	defer cancel()
	if p.Native != nil {
		return journal.ApplyNative(ctx, p, nativeManager{})
	}
	var meter cleaner.Meter
	var before map[string]int64
	if runtime.GOOS == "darwin" {
		for _, m := range p.Mutations {
			switch m.Action {
			case "delete", "quarantine":
				meter.Measure(ctx, m.Original)
			case "restore", "purge":
				meter.Measure(ctx, m.Moved)
			}
		}
		before = meter.FreeSpace()
	}
	results, err := quarantine.ApplyPlanContext(ctx, journal, p)
	if runtime.GOOS == "darwin" {
		reportPlanSpace(ctx, r, &meter, before)
	}
	n := 0
	failed := map[string]bool{}
	for _, result := range results {
		if result.Err == nil {
			n++
		} else {
			failed[result.Mutation.ID] = true
		}
	}
	r.Blank()
	r.Check(ui.MarkOK, i18n.T("plan.applied", n), 0, "")
	if err != nil {
		if n > 0 && len(failed) > 0 {
			retry := p.Pending(failed)
			retryPath := path + "." + retry.Digest[:16] + ".pending.json"
			if saveErr := retry.Save(retryPath); saveErr != nil {
				err = errors.Join(err, saveErr)
			} else {
				r.Line(i18n.T("plan.retry_file", fmt.Sprintf("%q", retryPath)))
			}
		}
		r.Check(ui.MarkWarn, err.Error(), 0, "")
		return err
	}
	if len(p.MutationsForAction("quarantine"))+len(p.MutationsForAction("delete")) > 0 {
		r.Hint("omega restore --run " + p.Digest)
	}
	return nil
}

func runPlanCheck(w io.Writer, path string, asJSON bool) error {
	ctx, cancel := signalContext()
	defer cancel()
	p, err := plan.Load(path)
	if err == nil {
		err = checkReviewedPlan(ctx, p)
	}
	cause := ""
	if err != nil {
		cause = err.Error()
	}
	if asJSON {
		if writeErr := writeJSON(w, map[string]any{"valid": err == nil, "cause": cause}); writeErr != nil {
			return writeErr
		}
	} else if err == nil {
		fmt.Fprintln(w, i18n.T("plan.valid"))
	} else {
		fmt.Fprintln(w, cause)
	}
	return err
}

// A change in free space includes unrelated processes and snapshot activity.
// Never add APFS volume deltas or translate a rename to physical savings.
func reportPlanSpace(ctx context.Context, r *ui.Report, meter *cleaner.Meter, before map[string]int64) {
	meter.RecordFreed(before)
	var keys []string
	for key := range meter.Volumes {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		v := meter.Volumes[key]
		allocated, delta := "?", "?"
		if v.Allocated != nil {
			allocated = ui.Bytes(*v.Allocated)
		}
		if v.Freed != nil {
			delta = fmt.Sprintf("%+d B", *v.Freed)
		}
		r.Line(fmt.Sprintf("Volume %s · logical %s · allocated %s · observed free-space change %s", key, ui.Bytes(v.Logical), allocated, delta))
	}
	if meter.Partial() {
		r.Line("Some paths could not be measured.")
	}
	if len(keys) == 0 {
		return
	}
	r.Line("Shared blocks may overlap. Moving to Trash does not establish physical savings.")
	timeout, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	if free := sysdata.DataContainerFree(timeout); free != nil {
		r.Line("Data APFS container available · " + ui.Bytes(*free))
	}
}
