package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"runtime"
	"time"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/orbmigrate"
	"github.com/lcajigasm/omega/internal/ui"
)

func dockerMigrateCmd() *cobra.Command {
	var (
		asJSON, yes, all, force, skipData, uninstall bool
		assessOnly                                   bool
	)
	c := &cobra.Command{
		Use:   "migrate",
		Short: i18n.T("cmd.docker_migrate"),
		Long:  i18n.T("cmd.docker_migrate_long"),
		Example: "  omega docker migrate --assess\n" +
			"  omega docker migrate\n" +
			"  omega docker migrate --all --uninstall-docker\n" +
			"  omega docker migrate --json",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			w := cmd.OutOrStdout()
			if runtime.GOOS != "darwin" {
				return errors.New(i18n.T("docker.migrate.macos_only"))
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Minute)
			defer cancel()

			rep := orbmigrate.Assess(ctx)
			if assessOnly {
				if asJSON {
					return writeJSON(w, rep)
				}
				writeMigrateAssess(w, rep)
				return nil
			}
			if !asJSON {
				writeMigrateAssess(w, rep)
			}
			if len(rep.Blockers) > 0 {
				return errors.New(rep.Blockers[0])
			}
			tty := stdinIsTerminal()
			if !yes {
				if !tty {
					return errors.New(i18n.T("docker.migrate.need_yes"))
				}
				fmt.Fprintln(w)
				if !askYesNo(i18n.T("docker.migrate.ask")) {
					say(w, ui.MarkSkip, i18n.T("docker.migrate.cancelled"))
					return nil
				}
				if uninstall && !askYesNo(i18n.T("docker.migrate.ask_uninstall")) {
					uninstall = false
					say(w, ui.MarkInfo, i18n.T("docker.migrate.keep_desktop"))
				}
			}

			res := orbmigrate.Run(ctx, orbmigrate.Options{
				AllImages:       all,
				Force:           force,
				SkipMigrateData: skipData,
				UninstallDocker: uninstall,
				Yes:             yes,
			})
			if asJSON {
				return writeJSON(w, res)
			}
			return writeMigrateResult(w, res)
		},
	}
	c.Flags().BoolVar(&assessOnly, "assess", false, i18n.T("flag.docker_migrate_assess"))
	c.Flags().BoolVar(&all, "all", false, i18n.T("flag.docker_migrate_all"))
	c.Flags().BoolVar(&force, "force", false, i18n.T("flag.docker_migrate_force"))
	c.Flags().BoolVar(&skipData, "skip-data", false, i18n.T("flag.docker_migrate_skip_data"))
	c.Flags().BoolVar(&uninstall, "uninstall-docker", false, i18n.T("flag.docker_migrate_uninstall"))
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.tools_json"))
	c.Flags().BoolVarP(&yes, "yes", "y", false, i18n.T("flag.tools_yes"))
	return c
}

func writeMigrateAssess(w io.Writer, rep orbmigrate.Report) {
	r := ui.NewReport(w)
	r.Title("omega docker migrate", i18n.T("docker.migrate.assess_title"))
	r.Blank()
	check := func(ok bool, label, detail string) {
		mark := ui.MarkOff
		if ok {
			mark = ui.MarkOK
		}
		r.Check(mark, label, 22, detail)
	}
	check(rep.DockerDesktopApp, i18n.T("docker.migrate.desktop"), boolWord(rep.DockerDesktopApp))
	check(rep.OrbStackApp || rep.OrbCLI, i18n.T("docker.migrate.orbstack"), boolWord(rep.OrbStackApp || rep.OrbCLI))
	check(rep.DockerCLI, i18n.T("docker.migrate.docker_cli"), boolWord(rep.DockerCLI))
	if rep.ActiveContext != "" {
		r.Check(ui.MarkInfo, i18n.T("docker.migrate.context"), 22, rep.ActiveContext)
	}
	if rep.DockerHostEnv != "" {
		r.Check(ui.MarkWarn, "DOCKER_HOST", 22, rep.DockerHostEnv)
	}
	if rep.CredsStore != "" {
		r.Check(ui.MarkInfo, "credsStore", 22, rep.CredsStore)
	}
	r.Blank()
	r.Line(i18n.T("docker.migrate.inventory",
		rep.Containers, rep.RunningContainers, rep.Images, rep.Volumes))
	if rep.DesktopDiskBytes > 0 {
		r.Line(i18n.T("docker.migrate.desktop_disk", ui.Bytes(rep.DesktopDiskBytes)))
	}
	if rep.OrbDiskBytes > 0 {
		r.Line(i18n.T("docker.migrate.orb_disk", ui.Bytes(rep.OrbDiskBytes)))
	}
	if rep.FreeBytes > 0 {
		r.Line(i18n.T("docker.migrate.free_disk", ui.Bytes(rep.FreeBytes)))
	}
	r.Blank()
	r.Line(i18n.T("docker.migrate.implications"))
	for _, line := range rep.Implications {
		r.Check(ui.MarkInfo, "", 0, line)
	}
	for _, b := range rep.Blockers {
		r.Check(ui.MarkErr, i18n.T("docker.migrate.blocker"), 0, b)
	}
}

func writeMigrateResult(w io.Writer, res orbmigrate.Result) error {
	r := ui.NewReport(w)
	r.Blank()
	r.Line(i18n.T("docker.migrate.phases"))
	failed := 0
	for _, p := range res.Phases {
		switch {
		case p.Error != "":
			failed++
			r.Check(ui.MarkErr, p.Title, 0, p.Error)
		case p.Skipped:
			r.Check(ui.MarkSkip, p.Title, 0, p.Detail)
		case p.OK:
			r.Check(ui.MarkOK, p.Title, 0, p.Detail)
		default:
			failed++
			r.Check(ui.MarkErr, p.Title, 0, p.Detail)
		}
	}
	r.Blank()
	if failed > 0 {
		r.Check(ui.MarkErr, i18n.T("docker.migrate.failed", failed), 0, "")
		return exitCode(1)
	}
	r.Check(ui.MarkOK, i18n.T("docker.migrate.done"), 0, "")
	if !res.Report.AlreadyOnOrbStack {
		r.Hint(i18n.T("docker.migrate.next"))
	}
	return nil
}

func boolWord(ok bool) string {
	if ok {
		return i18n.T("docker.migrate.yes")
	}
	return i18n.T("docker.migrate.no")
}
