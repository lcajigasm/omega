package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/quarantine"
	"github.com/lcajigasm/omega/internal/ui"
)

func restoreCmd() *cobra.Command {
	var jsonFlag, all, expired bool
	var id string
	c := &cobra.Command{
		Use:   "restore [path]",
		Short: i18n.T("cmd.restore"),
		Long:  i18n.T("cmd.restore_long"),
		Example: "  omega restore\n" +
			"  omega restore /path/to/item\n" +
			"  omega restore --all\n" +
			"  omega restore --expired\n" +
			"  omega restore --id <id>",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := 0
			if all {
				n++
			}
			if expired {
				n++
			}
			if id != "" {
				n++
			}
			if len(args) > 0 {
				n++
			}
			if n > 1 {
				return fmt.Errorf("use only one of a path, --all, --expired or --id")
			}
			journal, err := quarantine.Open(quarantine.DefaultPath())
			if err != nil {
				return fmt.Errorf("cannot open journal: %w", err)
			}
			if jsonFlag && (all || expired || id != "" || len(args) > 0) {
				return fmt.Errorf("--json only lists the journal; leave out --all, --expired, --id and a path")
			}
			if jsonFlag {
				return runRestoreJSON(cmd.OutOrStdout(), journal)
			}
			switch {
			case all:
				return restoreAll(cmd.OutOrStdout(), journal)
			case expired:
				return restoreExpired(cmd.OutOrStdout(), journal)
			case id != "":
				return restoreByID(cmd.OutOrStdout(), journal, id)
			case len(args) == 1:
				return restoreByPath(cmd.OutOrStdout(), journal, args[0])
			default:
				return listEntries(cmd.OutOrStdout(), journal)
			}
		},
	}
	c.Flags().BoolVar(&jsonFlag, "json", false, i18n.T("flag.tools_json"))
	c.Flags().BoolVar(&all, "all", false, i18n.T("restore.all"))
	c.Flags().BoolVar(&expired, "expired", false, i18n.T("restore.expired"))
	c.Flags().StringVar(&id, "id", "", i18n.T("restore.id"))
	return c
}

func runRestoreJSON(w io.Writer, j *quarantine.Journal) error {
	entries := j.Entries()
	type entryJSON struct {
		ID       string `json:"id"`
		Original string `json:"original"`
		Moved    string `json:"moved"`
		Size     int64  `json:"size"`
		MovedAt  string `json:"moved_at"`
		Category string `json:"category"`
		Expired  bool   `json:"expired"`
	}
	var out []entryJSON
	now := time.Now()
	for _, e := range entries {
		expired := e.TTL > 0 && now.After(e.MovedAt.Add(e.TTL))
		if !expired {
			expired = e.TTL == 0 && now.After(e.MovedAt.Add(quarantine.DefaultMaxAge()))
		}
		out = append(out, entryJSON{
			ID:       e.ID,
			Original: e.Original,
			Moved:    e.Moved,
			Size:     e.Size,
			MovedAt:  e.MovedAt.Format(time.RFC3339),
			Category: e.Category,
			Expired:  expired,
		})
	}
	return writeJSON(w, out)
}

func listEntries(w io.Writer, j *quarantine.Journal) error {
	entries := j.Entries()
	if len(entries) == 0 {
		ui.NewReport(w).Check(ui.MarkOK, i18n.T("restore.empty"), 0, "")
		return nil
	}
	r := ui.NewReport(w)
	r.Title("omega restore", "")
	r.Blank()
	now := time.Now()
	for i, e := range entries {
		action := "restore"
		if e.TTL > 0 {
			remaining := e.MovedAt.Add(e.TTL).Sub(now)
			if remaining < 0 {
				action = "expired · delete"
			} else {
				action = fmt.Sprintf("auto-delete in %s", ui.Duration(remaining))
			}
		}
		r.Check(ui.MarkInfo, tildePath(e.Original), i+1,
			"→ "+filepath.Base(e.Moved)+" · "+ui.Bytes(e.Size)+" · "+action)
	}
	r.Blank()
	r.Hint(i18n.T("restore.hint", len(entries), ui.Bytes(j.TotalSize())))
	return nil
}

func restoreByPath(w io.Writer, j *quarantine.Journal, path string) error {
	if err := quarantine.Restore(j, path); err != nil {
		ui.NewReport(w).Check(ui.MarkErr, tildePath(path), 0, err.Error())
		ui.NewReport(w).Hint(i18n.T("restore.not_found", path))
		return err
	}
	ui.NewReport(w).Check(ui.MarkOK, tildePath(path), 0, i18n.T("restore.ok"))
	return nil
}

func restoreByID(w io.Writer, j *quarantine.Journal, id string) error {
	found, ok := j.FindByID(id)
	if !ok {
		ui.NewReport(w).Check(ui.MarkErr, id, 0, "entry not found")
		return fmt.Errorf("entry with id %q not found", id)
	}
	return restoreByPath(w, j, found.Original)
}

func restoreAll(w io.Writer, j *quarantine.Journal) error {
	if err := quarantine.RestoreAll(j); err != nil {
		ui.NewReport(w).Check(ui.MarkErr, i18n.T("restore.all"), 0, err.Error())
		return err
	}
	ui.NewReport(w).Check(ui.MarkOK, i18n.T("restore.all"), 0, i18n.T("restore.ok_all"))
	return nil
}

func restoreExpired(w io.Writer, j *quarantine.Journal) error {
	expired := j.Expired()
	if len(expired) == 0 {
		ui.NewReport(w).Check(ui.MarkOK, i18n.T("restore.no_expired"), 0, "")
		return nil
	}
	for _, e := range expired {
		if err := quarantine.Delete(j, e.Original); err != nil {
			ui.NewReport(w).Check(ui.MarkErr, tildePath(e.Original), 0, err.Error())
		} else {
			ui.NewReport(w).Check(ui.MarkOK, tildePath(e.Original), 0, i18n.T("restore.deleted"))
		}
	}
	return nil
}
