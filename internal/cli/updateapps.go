package cli

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/appupdate"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/macos"
	"github.com/lcajigasm/omega/internal/ui"
)

func updateAppsCmd() *cobra.Command {
	var asJSON bool
	c := &cobra.Command{
		Use:     "apps",
		Short:   i18n.T("cmd.update_apps"),
		Long:    i18n.T("cmd.update_apps_long"),
		Example: "  omega update apps\n  omega update apps --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithTimeout(cmd.Context(), 2*time.Minute)
			defer cancel()
			rep := appupdate.Scan(ctx, appupdate.Options{DryRun: true})
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), rep)
			}
			printAppUpdateReport(cmd.OutOrStdout(), rep)
			return nil
		},
	}
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))
	return c
}

func printAppUpdateReport(w io.Writer, rep appupdate.Report) {
	r := ui.NewReport(w)
	r.Title("omega update apps", i18n.T("appupdate.title"))
	if rep.Limitation != "" {
		r.Blank()
		r.Hint(rep.Limitation)
		return
	}
	r.Blank()
	r.Line(i18n.T("appupdate.dry_run"))
	if len(rep.Outdated) > 0 {
		r.Line(i18n.T("appupdate.outdated"))
		for _, e := range rep.Outdated {
			detail := fmt.Sprintf("%s → %s · %s · %s", e.Installed, e.Latest, e.Source, e.Handoff)
			r.Check(ui.MarkWarn, e.Name, 0, detail+" · "+appIdentity(e))
		}
		r.Blank()
	}
	if len(rep.Unverified) > 0 {
		r.Line(i18n.T("appupdate.unverified"))
		for _, e := range rep.Unverified {
			r.Check(ui.MarkOff, e.Name, 0, strings.TrimSpace(e.Installed+" → "+e.Latest+" · "+e.Note+" · "+appIdentity(e)))
		}
		r.Blank()
	}
	for _, o := range rep.Apps {
		if o.Owner == "choose manually" {
			r.Check(ui.MarkWarn, tildePath(o.Path), 0, i18n.T("appupdate.owner_choice", strings.Join(o.Candidates, ", ")))
		}
	}
	if rep.MixedBrew {
		r.Hint(i18n.T("appupdate.mixed_brew"))
	}
	if len(rep.Outdated) == 0 && len(rep.Unverified) == 0 {
		r.Check(ui.MarkOK, i18n.T("appupdate.none"), 0, i18n.T("appupdate.none_detail", rep.Scanned, rep.Feeds))
	}
	r.Hint(i18n.T("appupdate.hint"))
}

func appIdentity(e appupdate.Entry) string {
	return fmt.Sprintf("%s · %s · %s · %s · %s", e.Channel, e.Team, e.UpdateSignature, i18n.T("review.verified", e.Signed), e.Blocked)
}
func withMacOwners(c *cobra.Command) *cobra.Command {
	var owners bool
	run := c.RunE
	c.Flags().BoolVar(&owners, "owners", false, i18n.T("review.owners"))
	c.RunE = func(cmd *cobra.Command, args []string) error {
		if !owners {
			return run(cmd, args)
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), 2*time.Minute)
		defer cancel()
		ctx, sources := macos.WithSources(ctx)
		r := appupdate.Scan(ctx, appupdate.Options{OwnershipOnly: true, DryRun: true})
		if sources.Partial && r.Limitation == "" {
			r.Limitation = i18n.T("mac.status_partial")
		}
		if err := writeJSON(cmd.OutOrStdout(), r); err != nil {
			return err
		}
		if r.Limitation != "" {
			return exitCode(2)
		}
		return nil
	}
	return c
}
