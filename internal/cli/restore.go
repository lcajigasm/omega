package cli

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/quarantine"
	"github.com/lcajigasm/omega/internal/ui"
	"github.com/spf13/cobra"
)

func restoreCmd() *cobra.Command {
	var asJSON, all, expired bool
	var id, run string
	c := &cobra.Command{
		Use: "restore [path]", Short: i18n.T("cmd.restore"), Long: i18n.T("cmd.restore_long"),
		Example: "  omega restore\n  omega restore --json\n  omega restore --id <id>\n  omega restore --all",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("run") && (run == "" || all || asJSON || id != "" || len(args) > 0) {
				return usageErr(cmd, i18n.T("restore.conflict"))
			}
			if expired {
				return usageErr(cmd, i18n.T("restore.migration"))
			}
			if cmd.Flags().Changed("id") && id == "" {
				return usageErr(cmd, i18n.T("restore.id"))
			}
			if (len(args) > 0 && (all || asJSON || id != "")) || (all && (asJSON || id != "")) || (asJSON && id != "") {
				return usageErr(cmd, i18n.T("restore.conflict"))
			}
			j, err := quarantine.OpenDefault()
			if err != nil {
				return fmt.Errorf("%s: %w", i18n.T("restore.open"), err)
			}
			w := cmd.OutOrStdout()
			switch {
			case run != "":
				var selected []quarantine.Entry
				for _, e := range j.Entries() {
					if e.RunID == run {
						selected = append(selected, e)
					}
				}
				if len(selected) == 0 {
					return errors.New(i18n.T("restore.not_found", run))
				}
				return runEntries(w, j, selected, false)
			case asJSON:
				return runRestoreJSON(w, j)
			case all:
				return runEntries(w, j, j.Pending(), false)
			case id != "":
				e, ok := j.FindByID(id)
				if !ok {
					return errors.New(i18n.T("restore.not_found", id))
				}
				return runEntries(w, j, []quarantine.Entry{e}, false)
			case len(args) > 0:
				path, err := filepath.Abs(expandHome(args[0]))
				if err != nil {
					return err
				}
				if err = quarantine.Restore(j, path); err != nil {
					return fmt.Errorf("%s: %w", i18n.T("restore.failed", path), err)
				}
				ui.NewReport(w).Check(ui.MarkOK, tildePath(path), 0, i18n.T("restore.ok"))
				return nil
			default:
				return listEntries(w, j)
			}
		},
	}
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))
	c.Flags().BoolVar(&all, "all", false, i18n.T("restore.all"))
	c.Flags().BoolVar(&expired, "expired", false, i18n.T("restore.migration"))
	_ = c.Flags().MarkHidden("expired")
	c.Flags().StringVar(&run, "run", "", "Restore entries from a plan digest")
	c.Flags().StringVar(&id, "id", "", i18n.T("restore.id"))
	return c
}

func purgeCmd() *cobra.Command {
	var yes, dry, asJSON bool
	c := &cobra.Command{Use: "purge", Short: i18n.T("restore.expired"), Long: i18n.T("purge.help"),
		Example: "  omega purge --dry-run\n  omega purge\n  omega purge --yes", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := quarantine.OpenDefault()
			if err != nil {
				return fmt.Errorf("%s: %w", i18n.T("restore.open"), err)
			}
			if asJSON {
				return purgeJSON(cmd.OutOrStdout(), j, yes)
			}
			return purgeExpired(cmd.OutOrStdout(), j, yes, dry, stdinIsTerminal(), askYesNo)
		}}
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("purge.json"))
	c.Flags().BoolVarP(&yes, "yes", "y", false, i18n.T("flag.tools_yes"))
	c.Flags().BoolVarP(&dry, "dry-run", "n", false, i18n.T("flag.dry_run"))
	c.MarkFlagsMutuallyExclusive("yes", "dry-run")
	return c
}

func purgeExpired(w io.Writer, j *quarantine.Journal, yes, dry, tty bool, confirm func(string) bool) error {
	entries := j.Expired()
	r := ui.NewReport(w)
	if len(entries) == 0 {
		r.Line(i18n.T("restore.no_expired"))
		return nil
	}
	var size int64
	for _, e := range entries {
		size += e.Size
		r.Check(ui.MarkInfo, e.ID, 0, ui.Bytes(e.Size))
		r.Line(fmt.Sprintf("%q → %q", e.Original, e.Moved))
	}
	r.Line(i18n.T("purge.summary", len(entries), size))
	if dry {
		return nil
	}
	if !yes {
		if !tty {
			return errors.New(i18n.T("purge.need_yes"))
		}
		if !confirm(i18n.T("purge.confirm")) {
			r.Line(i18n.T("tools.nothing_done"))
			return nil
		}
	}
	return runEntries(w, j, entries, true)
}

// Use only the exact generations displayed before confirmation.
func runEntries(w io.Writer, j *quarantine.Journal, entries []quarantine.Entry, purge bool) error {
	r := ui.NewReport(w)
	if len(entries) == 0 {
		r.Line(i18n.T("restore.none_pending"))
		return nil
	}
	var failures []error
	for _, e := range entries {
		action, ok, key := quarantine.RestoreID, "restore.ok", "restore.failed"
		if purge {
			action, ok, key = quarantine.DeleteID, "restore.deleted", "purge.failed"
		}
		if err := action(j, e.ID); err != nil {
			failures = append(failures, fmt.Errorf("%s (%s): %w", i18n.T(key, e.Original), e.ID, err))
			continue
		}
		r.Check(ui.MarkOK, e.ID, 0, i18n.T(ok)+" · "+tildePath(e.Original))
	}
	return errors.Join(failures...)
}

type restoreEntry struct {
	RunID          string `json:"run_id,omitempty"`
	ID             string `json:"id"`
	Original       string `json:"original"`
	Moved          string `json:"moved"`
	Size           int64  `json:"size"`
	SizeIncomplete bool   `json:"size_incomplete,omitempty"`
	MovedAt        string `json:"moved_at"`
	Category       string `json:"category"`
	Expired        bool   `json:"expired"`
	ExpiresAt      string `json:"expires_at"`
}

func runRestoreJSON(w io.Writer, j *quarantine.Journal) error {
	entries := j.Entries()
	out := make([]restoreEntry, 0, len(entries))
	now := time.Now()
	for _, e := range entries {
		out = append(out, restoreEntry{RunID: e.RunID, ID: e.ID, Original: e.Original, Moved: e.Moved, Size: e.Size, SizeIncomplete: e.SizeIncomplete, MovedAt: e.MovedAt.Format(time.RFC3339Nano), Category: e.Category, Expired: e.ExpiredAt(now), ExpiresAt: e.ExpiresAt().Format(time.RFC3339Nano)})
	}
	return writeJSON(w, out)
}

func listEntries(w io.Writer, j *quarantine.Journal) error {
	entries := j.Entries()
	r := ui.NewReport(w)
	if len(entries) == 0 {
		r.Line(i18n.T("restore.empty"))
		return nil
	}
	r.Title("omega restore", "")
	now := time.Now()
	for _, e := range entries {
		r.Check(ui.MarkInfo, e.ID, 0, ui.Bytes(e.Size))
		r.Line(fmt.Sprintf("%q → %q", e.Original, e.Moved))
		if e.RunID != "" {
			r.Line(fmt.Sprintf("run %q", e.RunID))
		}
		when := e.ExpiresAt().Local().Format(time.RFC3339)
		if e.ExpiredAt(now) {
			r.Line(i18n.T("restore.expired_at", when))
		} else {
			r.Line(i18n.T("restore.expires_at", when))
			r.Line("omega restore --id " + e.ID)
		}
	}
	r.Hint(i18n.T("restore.hint", len(entries), ui.Bytes(j.TotalSize())))
	return nil
}

// JSON is a preview unless the caller explicitly authorizes deletion.
func purgeJSON(w io.Writer, j *quarantine.Journal, yes bool) error {
	type item struct {
		ID       string `json:"id"`
		Original string `json:"original"`
		Moved    string `json:"moved"`
		Size     int64  `json:"size"`
		Deleted  bool   `json:"deleted"`
		Error    string `json:"error,omitempty"`
	}
	entries := j.Expired()
	report := struct {
		DryRun     bool   `json:"dry_run"`
		Size       int64  `json:"size"`
		Entries    []item `json:"entries"`
		AuditError string `json:"audit_error,omitempty"`
	}{DryRun: !yes, Entries: make([]item, 0, len(entries))}
	var failures []error
	for _, e := range entries {
		result := item{ID: e.ID, Original: e.Original, Moved: e.Moved, Size: e.Size}
		report.Size += e.Size
		if yes {
			if err := quarantine.DeleteID(j, e.ID); err != nil {
				result.Error = err.Error()
				failures = append(failures, err)
			} else {
				result.Deleted = true
			}
		}
		report.Entries = append(report.Entries, result)
	}
	report.AuditError = j.AuditError()
	return errors.Join(append(failures, writeJSON(w, report))...)
}
