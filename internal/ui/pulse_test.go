package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/sysstats"
)

// What kind of work a command is comes from the command itself.
func TestClassify(t *testing.T) {
	for _, c := range []struct {
		tool, cmd string
		want      doing
	}{
		{"bash", "du -sh ~/Library/Caches", doScan},
		{"bash", "find / -name '*.log' | head", doScan},
		{"bash", "rm -rf ~/.cache/foo", doClean},
		{"bash", "brew cleanup --prune=all", doClean},
		{"bash", "brew upgrade", doUpdate},
		{"bash", "softwareupdate -ia", doUpdate},
		{"bash", "docker system prune -af", doBox},
		{"bash", "curl -fsSL https://example.com", doNet},
		{"bash", "git pull --rebase", doNet},
		{"bash", "go test ./...", doBuild},
		{"bash", "sudo launchctl list", doSystem},
		{"bash", "tccutil reset All", doSystem},
		{"bash", "frobnicate --now", doWork},
		{"bash", "", doWork},
		{"disk_usage", "", doScan},
		{"web_search", "", doNet},
		{"dev_install", "", doUpdate},
		{"mac_change", "", doSystem},
		{"run_step:docker-images", "", doBox},
		{"run_step:go-cache", "go clean -cache", doClean},
	} {
		if got := classify(c.tool, c.cmd); got != c.want {
			t.Errorf("%s %q: %s, want %s", c.tool, c.cmd, doKeys[got], doKeys[c.want])
		}
	}
}

// The activity trace counts events per second and forgets them after a while.
func TestPulseWindow(t *testing.T) {
	terminalProfile(t, "xterm-256color", "")
	var p pulse
	t0 := time.Unix(1_700_000_000, 0)
	for i := 0; i < 5; i++ {
		p.beat(t0)
	}
	p.beat(t0.Add(2 * time.Second))
	lv := p.level(t0.Add(2 * time.Second))
	if len(lv) != pulseSpan || lv[pulseSpan-1] == 0 || lv[pulseSpan-3] <= lv[pulseSpan-1] || lv[pulseSpan-2] != 0 {
		t.Errorf("levels: %v", lv)
	}
	for _, v := range lv {
		if v < 0 || v > 8 {
			t.Errorf("level out of range: %v", lv)
		}
	}
	if s := []rune(p.spark(t0.Add(2 * time.Second))); len(s) != pulseSpan {
		t.Errorf("spark is %d cells", len(s))
	}
	// Long after, nothing is left.
	for _, v := range p.level(t0.Add(time.Minute)) {
		if v != 0 {
			t.Fatalf("old activity still shows")
		}
	}
	if !strings.ContainsAny(p.spark(t0.Add(2*time.Second)), "▃▄▅▆▇█") {
		t.Errorf("a busy second does not rise: %s", p.spark(t0.Add(2*time.Second)))
	}
}

// A stronger reaction is not overwritten by a weaker one that comes right after.
func TestPulseSay(t *testing.T) {
	var p pulse
	now := time.Now()
	p.say(now, toneBad, "bad", 5*time.Second)
	p.say(now, toneInfo, "info", 5*time.Second)
	if r, ok := p.current(now); !ok || r.text != "bad" {
		t.Errorf("%+v", r)
	}
	if _, ok := p.current(now.Add(6 * time.Second)); ok {
		t.Error("an old reaction is still on")
	}
	p.say(now.Add(6*time.Second), toneInfo, "info", 5*time.Second)
	if r, _ := p.current(now.Add(7 * time.Second)); r.text != "info" {
		t.Errorf("%+v", r)
	}
}

// The mascot reacts to what really happens in the run.
func TestPilotReactions(t *testing.T) {
	m := testPilot(t, 100, 30)
	m.Update(pilotStageMsg{idx: 1, ord: 2, of: 3})
	say := func() string {
		r, _ := m.pulse.current(time.Now())
		return r.text
	}
	ev(m, agent.Event{Kind: agent.EvToolStart, Tool: "bash", Command: "docker system prune -af"})
	if m.pulse.doing != doBox {
		t.Errorf("a docker command is %s", doKeys[m.pulse.doing])
	}
	ev(m, agent.Event{Kind: agent.EvToolEnd, Tool: "bash", Command: "docker system prune -af", Failed: true, ExitCode: 125})
	if got := say(); !strings.Contains(got, "failed (exit 125)") {
		t.Errorf("first failure: %q", got)
	}
	ev(m, agent.Event{Kind: agent.EvToolStart, Tool: "bash", Command: "rm -rf /nope"})
	ev(m, agent.Event{Kind: agent.EvToolEnd, Tool: "bash", Command: "rm -rf /nope", Failed: true, ExitCode: 1})
	if got := say(); !strings.Contains(got, "2 failures in a row") {
		t.Errorf("second failure: %q", got)
	}
	ev(m, agent.Event{Kind: agent.EvToolStart, Tool: "bash", Command: "du -sh ~"})
	ev(m, agent.Event{Kind: agent.EvToolEnd, Tool: "bash", Command: "du -sh ~"})
	if m.pulse.streak != 0 {
		t.Error("a command that worked must end the streak")
	}
	if m.mood() != moodOops {
		t.Errorf("mood %d after failures", m.mood())
	}

	// A command that is slow, then silent, is said to be still going.
	m.pulse = pulse{}
	m.oops = 0
	ev(m, agent.Event{Kind: agent.EvToolStart, Tool: "bash", Command: "brew upgrade"})
	i := m.running()
	m.acts[i].began = time.Now().Add(-40 * time.Second)
	m.pulse.lastBeat = time.Now().Add(-10 * time.Second)
	m.pulseTick(time.Now())
	if got := say(); !strings.Contains(got, "still going after 40s") {
		t.Errorf("slow command: %q", got)
	}
	m.pulse = pulse{lastBeat: time.Now().Add(-30 * time.Second)}
	m.pulseTick(time.Now())
	if got := say(); !strings.Contains(got, "printed nothing for 30s") {
		t.Errorf("silent command: %q", got)
	}

	// Space found.
	m.pulse = pulse{}
	m.pulse.lastBeat = time.Now()
	found := int64(0)
	m.info.Found = func() (int, int64) { return 3, found }
	m.frame = 10
	found = 2 << 30
	m.pulseTick(time.Now())
	if got := say(); !strings.Contains(got, "+2.0 GB found") {
		t.Errorf("found: %q", got)
	}

	// A stage that ends well is summed up.
	m.pulse = pulse{}
	m.Update(pilotEndMsg{idx: 1, dur: time.Second})
	if got := say(); !strings.Contains(got, "Update done") {
		t.Errorf("stage end: %q", got)
	}
}

// The readout under the mascot shows the work, the counts and the estimate.
func TestPulseLines(t *testing.T) {
	m := testPilot(t, 100, 30)
	m.Update(pilotStageMsg{idx: 1, ord: 2, of: 3})
	ev(m, agent.Event{Kind: agent.EvToolStart, Tool: "bash", Command: "du -sh ~"})
	ev(m, agent.Event{Kind: agent.EvToolEnd, Tool: "bash", Command: "du -sh ~"})
	ev(m, agent.Event{Kind: agent.EvToolStart, Tool: "bash", Command: "rm -rf x"})
	got := stripANSI(strings.Join(m.pulseLines(80), "\n"))
	for _, want := range []string{strings.ToUpper(doClean.label()), "✓ 1", "✗ 0"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q:\n%s", want, got)
		}
	}
}

// The companion and the machine note for the menu.
func TestCompanionAndMachineNote(t *testing.T) {
	for _, do := range []doing{doIdle, doScan, doClean, doNet, doThink} {
		for _, tone := range []int{toneInfo, toneGood, toneWarn, toneBad} {
			for frame := 0; frame < 30; frame++ {
				if w := len([]rune(stripANSI(visorN(tone, do, frame, 5)))); w != 5 {
					t.Fatalf("visor is %d wide (tone %d, work %d, frame %d)", w, tone, do, frame)
				}
			}
		}
	}
	disk := func(used, total uint64) sysstats.Sample {
		return sysstats.Sample{Disks: []sysstats.Disk{{Mount: "/", Used: used, Total: total}}}
	}
	if tone, text := machineNote(disk(95, 100)); tone != toneBad || !strings.Contains(text, "95%") {
		t.Errorf("full disk: %d %q", tone, text)
	}
	if tone, _ := machineNote(disk(82, 100)); tone != toneWarn {
		t.Errorf("fairly full disk: %d", tone)
	}
	if tone, text := machineNote(disk(40, 100)); tone != toneGood || !strings.Contains(text, "free") {
		t.Errorf("calm: %d %q", tone, text)
	}
	s := disk(40, 100)
	s.MemKnown, s.MemUsed, s.MemTotal = true, 95, 100
	if tone, text := machineNote(s); tone != toneWarn || !strings.Contains(text, "95%") {
		t.Errorf("memory: %d %q", tone, text)
	}
	s = disk(40, 100)
	s.CPUKnown, s.CPU = true, 0.93
	if tone, text := machineNote(s); tone != toneWarn || !strings.Contains(text, "93%") {
		t.Errorf("cpu: %d %q", tone, text)
	}
	if _, text := machineNote(sysstats.Sample{}); text != "" {
		t.Errorf("nothing measured: %q", text)
	}
}
