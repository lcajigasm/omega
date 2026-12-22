package ui

import (
	"bytes"
	"flag"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/safety"
	"github.com/lcajigasm/omega/internal/sysstats"
)

// update rewrites the snapshots under testdata instead of comparing them:
// go test ./internal/ui -run Snap -update (OMEGA_UPDATE_SNAPS=1 does the same).
var update = flag.Bool("update", false, "rewrite the snapshots under testdata")

// snapWidths are the terminal widths every screen is checked at.
var snapWidths = []int{60, 80, 120}

// stableLook turns off what would make a snapshot depend on the machine:
// the ASCII set, reduced motion.
func stableLook(t *testing.T) {
	t.Helper()
	terminalProfile(t, "xterm-256color", "")
	t.Setenv("OMEGA_REDUCED_MOTION", "")
	t.Setenv("NO_COLOR", "")
	// The snapshots are of the Mac texts; elsewhere a few say "machine".
	os := i18n.OS
	i18n.OS = "darwin"
	t.Cleanup(func() { i18n.OS = os })
	i18n.Init("en")
	pinStats(t)
}

// pinStats draws a fixed machine on the stats line.
func pinStats(t *testing.T) {
	t.Helper()
	was := statsNow
	statsNow = func() sysstats.Sample {
		return sysstats.Sample{
			CPU: 0.23, CPUKnown: true, Cores: 8,
			MemUsed: 10 << 30, MemTotal: 16 << 30, MemKnown: true,
			Disks:  []sysstats.Disk{{Mount: "/", Used: 400 << 30, Total: 500 << 30}, {Mount: "/Volumes/Backup", Used: 100 << 30, Total: 1000 << 30}},
			RxRate: 1.5 * (1 << 20), TxRate: 40 << 10, NetKnown: true,
		}
	}
	t.Cleanup(func() { statsNow = was })
}

func TestMenuSnapshots(t *testing.T) {
	testModel(t)
	stableLook(t)
	items := []MenuItem{
		{Group: "MAINTENANCE", Label: "omega", Detail: "Full maintenance"},
		{Group: "MAINTENANCE", Label: "omega update", Detail: "Update all installed software", Args: []string{"update"},
			Options: []MenuItem{{Label: "omega update --dry-run", Args: []string{"update", "--dry-run"}}}},
		{Group: "MAINTENANCE", Label: `omega -p "…"`, Detail: "Ask in words", Args: []string{"-p"}, Ask: "what you want"},
		{Group: "YOUR MAC", Label: "omega mac", Detail: "Review your Mac", Children: []MenuItem{
			{Label: "omega mac permissions", Detail: "Remove privacy permissions", Args: []string{"mac", "permissions"}},
		}},
	}
	for _, w := range snapWidths {
		m := newMenu(MenuInfo{Version: "1.0", Provider: "anthropic", Model: "auto", LastRun: "2 days ago"}, items)
		m.Update(tea.WindowSizeMsg{Width: w, Height: 30})
		assertSnap(t, fmt.Sprintf("menu_%d", w), m.View())
	}
}

func TestSessionSnapshots(t *testing.T) {
	for _, w := range snapWidths {
		m := testModel(t)
		stableLook(t)
		m.started = time.Now()
		m.panel = true
		m.header.Task = "update"
		m.handleEvent(agent.Event{Kind: agent.EvToolStart, Tool: "run_step:brew", Command: "brew upgrade"})
		m.handleEvent(agent.Event{Kind: agent.EvToolEnd, Tool: "run_step:brew", Command: "brew upgrade", Duration: 41 * time.Second, Lines: 3})
		m.handleEvent(agent.Event{Kind: agent.EvDenied, Tool: "run_command", Command: "rm -rf ~/x", Reason: "outside what omega may delete. More."})
		m.state = stDone
		m.Update(tea.WindowSizeMsg{Width: w, Height: 24})
		m.refresh()
		assertSnap(t, fmt.Sprintf("session_%d", w), m.View())
	}
}

func TestGuidePlanSnapshots(t *testing.T) {
	for _, w := range snapWidths {
		m := testGuide(t, w, 30, nil)
		stableLook(t)
		assertSnap(t, fmt.Sprintf("guide_plan_%d", w), m.View())
	}
}

func TestRoutineEditorSnapshots(t *testing.T) {
	testModel(t)
	stableLook(t)
	for _, w := range snapWidths {
		e := NewRoutineEditor(RoutineSetup{Steps: routineSteps(), Current: []string{"brew", "disk"}, StopOnFail: []string{"brew"}, OnlyBelowFreeGB: 30})
		e.Update(tea.WindowSizeMsg{Width: w, Height: 24})
		assertSnap(t, fmt.Sprintf("routine_%d", w), e.View())
	}
}

func TestReportSnapshots(t *testing.T) {
	testModel(t)
	stableLook(t)
	for _, w := range snapWidths {
		var buf bytes.Buffer
		r := NewReport(&buf)
		r.width = w
		r.Title("omega doctor", "v1.2.3")
		r.Section("Setup", 3)
		r.Check(MarkOK, "config", 8, "~/.config/omega/config.toml")
		r.Check(MarkWarn, "key", 8, "the key for anthropic is in the environment, not in the keychain; omega config set-key moves it")
		r.Check(MarkErr, "brew", 8, "not installed")
		r.Section("Steps", -1)
		r.Table([]Column{{Title: "STEP"}, {Title: "SIZE", Right: true}, {Title: "WHAT", Wrap: true}},
			[][]string{
				{"brew", Bytes(3 << 30), "Updates Homebrew formulae and casks, then cleans the old versions it leaves behind"},
				{"npm", Bytes(12 << 20), "Updates global npm packages"},
			}, []Mark{MarkOK, MarkOff})
		r.Blank()
		r.Hint("Run omega doctor --fix to repair what can be repaired without asking.")
		assertSnap(t, fmt.Sprintf("report_%d", w), buf.String())
	}
}

// The approval card's frame and key line follow the risk: a dangerous
// command gets the warning frame and a line saying Enter does not approve.
func TestDangerousConfirmSnapshot(t *testing.T) {
	m := testModel(t)
	stableLook(t)
	m.width = 72
	m.state = stConfirm
	m.pending = &agent.Event{Tool: "run_command", Command: "rm -rf ~/Library/Caches/old", Risk: safety.Dangerous}
	assertSnap(t, "card_confirm_dangerous", m.confirmView())
}

// snapPilot builds a mid-run unattended screen with fixed clocks so the
// golden files do not depend on wall time or animation frames.
func snapPilot(t *testing.T, width, height int) *pilotModel {
	t.Helper()
	stableLook(t)
	m := testPilot(t, width, height)
	m.Update(pilotStageMsg{idx: 0, ord: 1, of: 3})
	m.Update(stageOutMsg("omega is set up"))
	m.Update(pilotEndMsg{idx: 0, dur: 2 * time.Second})
	m.Update(pilotStageMsg{idx: 1, ord: 2, of: 3})
	m.Update(pilotAttachMsg{cancel: func() {}, header: Header{Model: "claude-haiku-5-5"}, log: "/tmp/run.md"})
	ev(m, agent.Event{Kind: agent.EvThinking})
	ev(m, agent.Event{Kind: agent.EvAssistant, Text: "## Plan\n\nI will **update Homebrew** first."})
	ev(m, agent.Event{Kind: agent.EvToolStart, Tool: "bash", Command: "brew update"})
	ev(m, agent.Event{Kind: agent.EvToolEnd, Tool: "bash", Command: "brew update", Duration: 3 * time.Second})
	ev(m, agent.Event{Kind: agent.EvToolEnd, Tool: "bash", Command: "softwareupdate -ia", Failed: true, ExitCode: 2})
	ev(m, agent.Event{Kind: agent.EvDenied, Tool: "bash", Command: "docker volume prune -f", Reason: "Unattended run: this needs a person."})
	ev(m, agent.Event{Kind: agent.EvToolStart, Tool: "bash", Command: "brew upgrade"})
	ev(m, agent.Event{Kind: agent.EvOutput, Text: "==> Upgrading 4 outdated packages", Stats: agent.Stats{Model: "claude-haiku-5-5", Cost: 0.0123, CostKnown: true}})

	now := time.Now()
	m.began = now.Add(-42 * time.Second)
	m.st[0].began = now.Add(-40 * time.Second)
	m.st[1].began = now.Add(-30 * time.Second)
	m.frame = 10
	m.thinking = false
	m.oops = 0
	m.cheer = 0
	// Empty activity window + a lasting reaction: spark and bubble stay fixed.
	m.pulse.beats = [pulseSpan]int{}
	m.pulse.head = now.Unix()
	m.pulse.lastBeat = now
	m.pulse.doing = doUpdate
	m.pulse.say(now, toneBad, "Bash(softwareupdate -ia) failed (exit 2). I note it and keep going.", time.Hour)
	if i := m.running(); i >= 0 {
		m.acts[i].began = now.Add(-3 * time.Second)
	}
	return m
}

func TestPilotSnapshots(t *testing.T) {
	for _, w := range snapWidths {
		m := snapPilot(t, w, 30)
		assertSnap(t, fmt.Sprintf("pilot_%d", w), m.View())
	}
}

// Pulse is the live readout under the mascot: kind of work, spark, counters.
func TestPulseSnapshots(t *testing.T) {
	stableLook(t)
	m := snapPilot(t, 80, 30)
	assertSnap(t, "pulse_lines", strings.Join(m.pulseLines(72), "\n"))

	var b strings.Builder
	for _, c := range []struct {
		tone int
		do   doing
		name string
	}{
		{toneInfo, doScan, "scan"},
		{toneGood, doDone, "done"},
		{toneWarn, doUpdate, "update"},
		{toneBad, doClean, "clean"},
	} {
		fmt.Fprintf(&b, "%s %s\n", c.name, companion(c.tone, c.do, 10))
	}
	assertSnap(t, "pulse_companion", b.String())
}

func TestPreflightSnapshots(t *testing.T) {
	stableLook(t)
	for _, w := range snapWidths {
		m := newPreflightModel(PreflightInfo{Version: "v0.39.0"}, samplePreflightItems())
		m.width, m.height = w, 24
		assertSnap(t, fmt.Sprintf("preflight_%d", w), m.View())
	}
}

func TestTerminalHelpSnapshots(t *testing.T) {
	testModel(t)
	stableLook(t)
	for _, w := range []int{40, 80, 120} {
		var out bytes.Buffer
		r := NewReport(&out)
		r.width, r.terminal = w, true
		r.Title("omega doctor", "v1.2.3")
		r.HelpBody("Usage:\n  omega doctor [options]\n\nOptions:\n      --no-ai      run built-in checks without\n                   using a model\n  -h, --help       show help")
		assertSnap(t, fmt.Sprintf("help_%d", w), out.String())
	}
}
