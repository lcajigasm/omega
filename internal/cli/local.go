package cli

import (
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/customsteps"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/spf13/cobra"
)

// Keep this allowlist independent from the extensible step catalogue.
// Even a read-only shell command can contact a package repository.
func localCmd() *cobra.Command {
	var json bool
	c := &cobra.Command{Use: "local", Short: i18n.T("local.short"), Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
		free, total, ok := systemDisk()
		report := struct {
			Schema  int       `json:"schema_version"`
			OS      string    `json:"os"`
			Arch    string    `json:"arch"`
			Time    time.Time `json:"observed_at"`
			Free    *uint64   `json:"free_bytes"`
			Total   *uint64   `json:"total_bytes"`
			Updates string    `json:"updates"`
		}{Schema: 1, OS: runtime.GOOS, Arch: runtime.GOARCH, Time: time.Now().UTC(), Updates: "not_checked"}
		if ok {
			report.Free = &free
			report.Total = &total
		}
		w := c.OutOrStdout()
		if json {
			return writeJSON(w, report)
		}
		fmt.Fprintf(w, "Omega · %s/%s\n", report.OS, report.Arch)
		space := "?"
		if ok {
			space = fmt.Sprintf("%.1f / %.1f GiB", float64(free)/(1<<30), float64(total)/(1<<30))
		}
		fmt.Fprintf(w, "%s · %s\n%s\n", i18n.T("det.disk"), space, i18n.T("local.next"))
		return nil
	}}
	c.Flags().BoolVar(&json, "json", false, i18n.T("flag.json"))
	return c
}

func validateMaintenanceConfig(cmd *cobra.Command) error {
	top := cmd
	for top.Parent() != nil && top.Parent().Parent() != nil {
		top = top.Parent()
	}
	switch top.Name() {
	case "omega", "quick", "care", "update", "clean", "full", "ultra", "magic", "custom", "fix", "tune", "shell", "menu", "mcp":
	case "steps", "plan":
		if cmd.Name() != "run" && cmd.Name() != "apply" {
			return nil
		}
	default:
		return nil
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	if keys := config.UnknownKeys(); len(keys) > 0 {
		return fmt.Errorf("omega config check: %s", strings.Join(keys, ", "))
	}
	if _, problems := customsteps.Load(); len(problems) > 0 {
		return fmt.Errorf("omega config check: %v", problems)
	}
	return nil
}
