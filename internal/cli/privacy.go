package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/cleaner"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/llm"
	"github.com/lcajigasm/omega/internal/quarantine"
	"github.com/lcajigasm/omega/internal/secscan"
	"github.com/lcajigasm/omega/internal/telemetry"
	"github.com/lcajigasm/omega/internal/ui"
)

// privacyClearCache moves a browser cache folder to Trash (journaled when
// possible) and recreates an empty directory the browser expects.
func privacyClearCache(journal *quarantine.Journal, path string) error {
	if journal != nil {
		if _, err := cleaner.RemoveJournaled(journal, path, "privacy"); err == nil {
			return os.MkdirAll(path, 0o755)
		}
	}
	if err := os.RemoveAll(path); err != nil {
		return err
	}
	return os.MkdirAll(path, 0o755)
}

func privacyCmd() *cobra.Command {
	var clean, yes, asJSON, erase bool
	c := &cobra.Command{
		Use:     "privacy",
		Short:   i18n.T("cmd.privacy"),
		Long:    i18n.T("cmd.privacy_long"),
		Example: "  omega privacy\n  omega privacy --json\n  omega privacy --clean",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if erase {
				if !yes {
					return errors.New("--erase-history requires --yes")
				}
				if info, err := os.Lstat(agent.RunsDir()); err == nil && !info.IsDir() {
					return errors.New("refusing to erase history through a linked runs directory")
				}
				logs, err := agent.ListRunLogs()
				if err != nil {
					return err
				}
				for _, log := range logs {
					if err := os.Remove(log.Path); err != nil {
						return errors.New(llm.ExportText(err.Error()))
					}
				}
				if err := telemetry.Erase(); err != nil {
					return err
				}
				remaining, err := agent.ListRunLogs()
				if err != nil || len(remaining) != 0 {
					return errors.New("could not verify transcript deletion")
				}
				if asJSON {
					return writeJSON(cmd.OutOrStdout(), map[string]int{"remaining_logs": 0, "remaining_telemetry": 0})
				}
				fmt.Fprintln(cmd.OutOrStdout(), "Verified deletion of local agent transcripts and telemetry.")
				return nil
			}
			audit, err := secscan.AuditPrivacy()
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			notice := fmt.Sprintf("Models receive tasks, notes, system context and tool results. MCP clients receive requested reports. Support exports may contain diagnostics. Local retention: %d transcripts, %d bytes of telemetry (event, OS, architecture, version, time). Delete with omega privacy --erase-history --yes.", agent.MaxRunLogs, telemetry.MaxBytes)
			for i, t := range audit.TelemetryFindings {
				audit.TelemetryFindings[i] = llm.ExportText(t)
			}
			if asJSON {
				for i, b := range audit.BrowserCaches {
					audit.BrowserCaches[i].Path = llm.ExportText(tildePath(b.Path))
				}
				if audit.BrowserCaches == nil {
					audit.BrowserCaches = []secscan.BrowserCache{}
				}
				if audit.TelemetryFindings == nil {
					audit.TelemetryFindings = []string{}
				}
				return writeJSON(w, struct {
					*secscan.PrivacyAudit
					Disclosure string `json:"disclosure"`
				}{audit, notice})
			}

			r := ui.NewReport(w)
			r.Title("omega privacy", "")
			r.Line(notice)
			if len(audit.TelemetryFindings) > 0 {
				r.Section(i18n.T("privacy.telemetry"), -1)
				for _, t := range audit.TelemetryFindings {
					r.Check(ui.MarkInfo, t, 0, "")
				}
			}
			r.Section(i18n.T("privacy.caches"), len(audit.BrowserCaches))
			if len(audit.BrowserCaches) == 0 {
				r.Check(ui.MarkOK, i18n.T("privacy.no_caches"), 0, "")
				return nil
			}
			var total int64
			var rows [][]string
			for _, b := range audit.BrowserCaches {
				size := b.SizeMB << 20
				total += size
				rows = append(rows, []string{b.Browser, ui.Bytes(size), r.Muted(tildePath(b.Path))})
			}
			r.Table([]ui.Column{{Title: i18n.T("privacy.col_browser")}, {Title: i18n.T("disk.col_size"), Right: true},
				{Title: i18n.T("disk.col_path"), Wrap: true}}, rows, nil)
			r.Blank()
			r.Line(i18n.T("privacy.total", ui.Bytes(total)))
			if !clean {
				r.Hint(i18n.T("privacy.hint"))
				return nil
			}
			if !yes {
				if !stdinIsTerminal() {
					return errors.New(i18n.T("privacy.need_yes"))
				}
				if !askYesNo(i18n.T("privacy.confirm")) {
					fmt.Fprintln(w, r.Glyph(ui.MarkSkip)+" "+i18n.T("tools.nothing_done"))
					return nil
				}
			}
			journal, _ := quarantine.OpenDefault()
			failed := 0
			for _, b := range audit.BrowserCaches {
				// Move the cache folder to Trash (journaled) and recreate
				// an empty one. A browser that is open keeps files in use.
				err := privacyClearCache(journal, b.Path)
				if err != nil {
					failed++
					r.Check(ui.MarkWarn, b.Browser, 0, i18n.T("privacy.not_cleared", err))
					continue
				}
				r.Check(ui.MarkOK, b.Browser, 0, i18n.T("privacy.cleared"))
			}
			if failed > 0 {
				return fmt.Errorf("%s", i18n.T("privacy.failed", failed, len(audit.BrowserCaches)))
			}
			return nil
		},
	}
	c.Flags().BoolVar(&clean, "clean", false, i18n.T("flag.privacy_clean"))
	c.Flags().BoolVarP(&yes, "yes", "y", false, i18n.T("flag.tools_yes"))
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))
	c.Flags().BoolVar(&erase, "erase-history", false, "Delete local agent transcripts and telemetry (requires --yes)")
	c.MarkFlagsMutuallyExclusive("clean", "erase-history")
	return c
}
