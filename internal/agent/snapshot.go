package agent

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/runner"
)

// SnapshotBudget is how long the pre-LLM machine snapshot may take.
const SnapshotBudget = 20 * time.Second

// MachineSnapshot is a cheap, deterministic read of the tools ultra used to
// rediscover with the model (topgrade flags, mole dry-run, brew outdated,
// docker state). Injected into the audit prompt so stages can early-exit.
type MachineSnapshot struct {
	TopgradeOK    bool
	TopgradeNote  string
	MoleOK        bool
	MoleNote      string
	BrewOutdated  string
	DockerRunning bool
	DockerNote    string
	Text          string
}

// BuildSnapshot is the seam runSuite calls; tests replace it with a stub so
// they do not wait on a real topgrade/Mole dry-run.
var BuildSnapshot = BuildMachineSnapshot

// BuildMachineSnapshot runs the quick checks. Failures become notes; the
// snapshot never blocks the run. It must stay cheap: a full topgrade
// --dry-run can take minutes and must not run here.
func BuildMachineSnapshot(ctx context.Context) MachineSnapshot {
	ctx, cancel := context.WithTimeout(ctx, SnapshotBudget)
	defer cancel()
	var s MachineSnapshot
	var b strings.Builder
	b.WriteString("\nMACHINE SNAPSHOT (measured by omega before the model; treat as authoritative):\n")

	s.TopgradeOK, s.TopgradeNote = snapTopgrade(ctx)
	fmt.Fprintf(&b, "- topgrade: %s\n", s.TopgradeNote)
	s.MoleOK, s.MoleNote = snapMole(ctx)
	fmt.Fprintf(&b, "- mole: %s\n", s.MoleNote)
	s.BrewOutdated = snapBrewOutdated(ctx)
	fmt.Fprintf(&b, "- brew outdated: %s\n", s.BrewOutdated)
	s.DockerRunning, s.DockerNote = snapDocker(ctx)
	fmt.Fprintf(&b, "- docker: %s\n", s.DockerNote)
	b.WriteString("If topgrade is OK, do not diagnose topgrade flags or re-run topgrade-preview. " +
		"If mole is OK, do not dig into Mole logs unless the user asked. " +
		"If docker is not running, do not plan docker.disk or prune steps that need the daemon; " +
		"offer docker-start only when measuring images/volumes matters.\n" +
		"Do not install Homebrew formulae marked deprecated; prefer the documented replacement.\n" +
		"Surfaces marked MANUAL-ONLY or sealed (TCC on macOS 27+, login background toggles, some hotkeys) " +
		"go to pending once, never as plan_actions that pretend to apply them.\n")
	s.Text = b.String()
	return s
}

func snapCmd(ctx context.Context, name string, args ...string) (string, error) {
	cmd := runner.ProbeCommand(ctx, name, args...)
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	return strings.TrimSpace(buf.String()), err
}

func snapTopgrade(ctx context.Context) (ok bool, note string) {
	if _, err := exec.LookPath("topgrade"); err != nil {
		return false, "not installed"
	}
	help, _ := snapCmd(ctx, "topgrade", "--help")
	modern := strings.Contains(help, "--no-ask-retry")
	if !modern && strings.Contains(help, "--no-retry") {
		// Legacy binary: catalogue POSIX step falls back; treat as OK for flags.
		return true, "installed (legacy flags; catalogue probes --help at runtime)"
	}
	if !modern {
		return false, "installed but --help has neither --no-ask-retry nor --no-retry"
	}
	// Probe that modern flags are accepted without running every step:
	// --only self_update is the lightest dry-run topgrade allows.
	out, err := snapCmd(ctx, "topgrade", "--dry-run", "--no-ask-retry", "--notify-end", "never", "--only", "self_update")
	if err == nil {
		return true, "flags OK (topgrade 18+; self_update dry-run OK)"
	}
	if strings.Contains(out, "unexpected argument") {
		return false, "dry-run FAILED: unexpected argument (catalog/flag mismatch) — do not investigate; use brew/mole instead"
	}
	// Some installs disable self_update; flag acceptance still matters.
	if !strings.Contains(out, "unexpected argument") {
		return true, "flags OK (topgrade 18+; self_update skipped or failed for other reasons)"
	}
	return false, firstSnapLine(out, "flag probe failed")
}

func snapMole(ctx context.Context) (ok bool, note string) {
	if _, err := exec.LookPath("mo"); err != nil {
		return false, "not installed"
	}
	// --help is enough to know Mole answers; a full clean --dry-run can take
	// tens of seconds and is already a catalogue step the model can run.
	out, err := snapCmd(ctx, "mo", "--help")
	if err == nil && (strings.Contains(out, "clean") || strings.Contains(out, "Usage") || strings.Contains(out, "mole")) {
		return true, "installed (mo --help OK)"
	}
	if err == nil {
		return true, "installed"
	}
	return false, firstSnapLine(out, "mo --help failed")
}

func snapBrewOutdated(ctx context.Context) string {
	if _, err := exec.LookPath("brew"); err != nil {
		return "brew not installed"
	}
	out, err := snapCmd(ctx, "brew", "outdated", "--quiet")
	if err != nil && out == "" {
		return "brew outdated failed"
	}
	lines := nonEmptyLines(out)
	if len(lines) == 0 {
		return "none"
	}
	if len(lines) > 12 {
		return fmt.Sprintf("%d formulae/casks (showing 12): %s …", len(lines), strings.Join(lines[:12], ", "))
	}
	return strings.Join(lines, ", ")
}

func snapDocker(ctx context.Context) (running bool, note string) {
	if _, err := exec.LookPath("docker"); err != nil {
		return false, "docker not installed"
	}
	if _, err := snapCmd(ctx, "docker", "info"); err == nil {
		return true, "daemon responding"
	}
	return false, "daemon not running (do not plan prune/disk cap until started or explicitly quit)"
}

func nonEmptyLines(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func firstSnapLine(out, fallback string) string {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			if len(line) > 160 {
				line = line[:160] + "…"
			}
			return line
		}
	}
	return fallback
}

// SnapshotSuffix returns the prompt appendix for an audit stage.
func SnapshotSuffix(s MachineSnapshot) string {
	if strings.TrimSpace(s.Text) == "" {
		return ""
	}
	return s.Text
}
