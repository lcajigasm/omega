package cli

import (
	"context"
	"time"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/sysdata"
	"github.com/lcajigasm/omega/internal/ui"
)

func diskSystemDataCmd() *cobra.Command {
	var asJSON bool
	c := &cobra.Command{
		Use:     "system-data",
		Short:   i18n.T("cmd.disk_system_data"),
		Long:    i18n.T("cmd.disk_system_data_long"),
		Example: "  omega disk system-data\n  omega disk system-data --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithTimeout(cmd.Context(), 2*time.Minute)
			defer cancel()
			rep := sysdata.Assess(ctx)
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), rep)
			}
			w := cmd.OutOrStdout()
			r := ui.NewReport(w)
			r.Title("omega disk system-data", i18n.T("sysdata.title"))
			r.Blank()
			if rep.ContainerFree != nil {
				r.Line("Data APFS container available · " + ui.Bytes(*rep.ContainerFree))
			}
			for _, v := range []struct {
				path  string
				count *int
			}{{"/", rep.SystemSnapshots}, {"/System/Volumes/Data", rep.DataSnapshots}} {
				if v.count != nil {
					r.Line(i18n.T("sysdata.apfs_count", v.path, *v.count))
				}
			}
			if rep.VolumeTotal > 0 {
				r.Line(i18n.T("sysdata.volume", ui.Bytes(rep.VolumeFree), ui.Bytes(rep.VolumeTotal)))
			}
			r.Blank()
			r.Line(i18n.T("sysdata.measured", ui.Bytes(rep.MeasuredTotal)))
			for _, b := range rep.Measured {
				detail := tildePath(b.Path)
				if b.Note != "" {
					detail += " — " + b.Note
				}
				r.Check(ui.MarkInfo, b.Title, 0, ui.Bytes(b.Bytes)+" · "+detail)
			}
			if rep.LocalSnapshots > 0 {
				r.Blank()
				r.Check(ui.MarkWarn, i18n.T("sysdata.snapshots", rep.LocalSnapshots), 0, rep.SnapshotNote)
			}
			r.Blank()
			r.Line(i18n.T("sysdata.honesty"))
			for _, line := range rep.Honesty {
				r.Check(ui.MarkInfo, "", 0, line)
			}
			return nil
		},
	}
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))
	return c
}
