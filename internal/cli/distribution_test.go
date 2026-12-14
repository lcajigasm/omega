package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/quarantine"
	"github.com/lcajigasm/omega/internal/scheduler"
	"github.com/lcajigasm/omega/internal/steps"
	"github.com/spf13/cobra"
)

func TestLinuxManualCapabilities(t *testing.T) {
	b, err := os.ReadFile("../../docs/manual/linux.md")
	if err != nil {
		t.Fatal(err)
	}
	manual := strings.ToLower(string(b))
	for _, s := range steps.For("linux") {
		switch s.ID {
		case "apk":
			if !strings.Contains(manual, "apk") || strings.Contains(manual, "or zypper (alpine") {
				t.Error("document Alpine apk support")
			}
		case "firmware":
			if !strings.Contains(manual, "firmware") || !strings.Contains(manual, "fwupdmgr") {
				t.Error("document fwupdmgr")
			}
			if strings.Contains(s.Command, "fwupdmgr update") && strings.Contains(manual, "**firmware updates** (`fwupdmgr`) and release upgrades") {
				t.Error("manual excludes the firmware update step")
			}
			if !strings.Contains(s.Command, "fwupdmgr update") && !strings.Contains(manual, "native updater") {
				t.Error("explain where firmware installation happens")
			}
		}
	}
}

// OMEGA_GENERATE_DOCS points at a disposable output directory in release CI.
// Walk the same Cobra tree as Execute without running any maintenance commands.
func TestDistributionReference(t *testing.T) {
	dir := os.Getenv("OMEGA_GENERATE_DOCS")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	root := newRoot(&runFlags{})
	root.InitDefaultCompletionCmd()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	var reference, matrix strings.Builder
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		c.InitDefaultHelpFlag()
		usage := c.UsageString()
		fmt.Fprintf(&reference, "## %s\n\n%s\n\n```text\n%s\n```\n\n", c.CommandPath(), c.Short, usage)
		name := strings.ReplaceAll(c.CommandPath(), " ", "-")
		body := strings.NewReplacer("\\", "\\e", "\n.", "\n\\&.", "\n'", "\n\\&'").Replace(usage)
		write(name+".1", fmt.Sprintf(".TH %s 1\n.SH NAME\n%s \\- %s\n.SH USAGE\n.nf\n%s\n.fi\n", strings.ToUpper(name), name, c.Short, body))
		for _, sub := range c.Commands() {
			if sub.IsAvailableCommand() {
				walk(sub)
			}
		}
	}
	walk(root)
	write("reference.md", reference.String())
	matrix.WriteString("| Platform | Step | Category | Requires | Risk |\n|---|---|---|---|---|\n")
	for _, platform := range []string{"darwin", "linux", "windows"} {
		for _, s := range steps.For(platform) {
			fmt.Fprintf(&matrix, "| %s | %s | %s | %s | %v |\n", platform, s.ID, s.Category, strings.ReplaceAll(s.Requires, "|", "\\|"), s.Risk)
		}
	}
	write("capabilities.md", matrix.String())
	for _, shell := range []string{"bash", "fish", "zsh", "powershell"} {
		var out bytes.Buffer
		var err error
		switch shell {
		case "bash":
			err = root.GenBashCompletionV2(&out, true)
		case "fish":
			err = root.GenFishCompletion(&out, true)
		case "zsh":
			err = root.GenZshCompletion(&out)
		case "powershell":
			err = root.GenPowerShellCompletionWithDesc(&out)
		}
		if err != nil || out.Len() == 0 {
			t.Fatalf("%s completion: %v", shell, err)
		}
		write("omega."+shell, out.String())
	}
}

func TestSelfUninstallPreservesRecovery(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_STATE_HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	keys := filepath.Join(home, "omega", "keys")
	copyPath := filepath.Join(home, "copy")
	j, err := quarantine.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(filepath.Dir(keys), 0700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{keys, copyPath} {
		if err = os.WriteFile(path, []byte("preserved"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err = j.Add(quarantine.Entry{Original: filepath.Join(home, "original"), Moved: copyPath, MovedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	cmd := uninstallWithStatus(func() (*scheduler.ScheduleStatus, error) { return &scheduler.ScheduleStatus{Installed: true}, nil })
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"Omega", "--yes"})
	if err = cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"schedule uninstall", "auth remove", "1 pending", "restore --id"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %s: %s", want, out.String())
		}
	}
	for _, path := range []string{keys, copyPath} {
		if data, err := os.ReadFile(path); err != nil || string(data) != "preserved" {
			t.Fatalf("changed %s", path)
		}
	}
	j, err = quarantine.OpenDefault()
	if err != nil || len(j.Pending()) != 1 {
		t.Fatal("journal changed", err)
	}
}
