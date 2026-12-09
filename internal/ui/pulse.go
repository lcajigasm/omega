package ui

import (
	"strconv"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/sysstats"
)

// The pulse is what the mascot knows about the work as it happens: what kind
// of work it is (read from the tool and the command that really run), how
// busy the run has been in the last seconds, and a reaction to the last
// thing that happened: a failure, a refusal, a command that takes long, a
// stage that ended. Nothing here is decoration: every word comes from an
// event of the run.

// doing is the kind of work going on.
type doing int

const (
	doIdle doing = iota
	doThink
	doScan   // reading: inventories, sizes, listings
	doClean  // removing: caches, trash, prunes
	doUpdate // installing and upgrading
	doNet    // talking to the network
	doBox    // containers
	doBuild  // compiling and testing
	doSystem // the system itself: services, privacy, disks, sudo
	doWork   // anything else that runs
	doDone
)

var doKeys = map[doing]string{
	doIdle: "idle", doThink: "think", doScan: "scan", doClean: "clean", doUpdate: "update",
	doNet: "net", doBox: "box", doBuild: "build", doSystem: "system", doWork: "work", doDone: "done",
}

// label is the word for the work, in the user's language.
func (d doing) label() string { return i18n.T("pulse.do." + doKeys[d]) }

// has reports whether the command, split in words, has any of the words.
func hasWord(words []string, any ...string) bool {
	for _, w := range words {
		for _, a := range any {
			if w == a {
				return true
			}
		}
	}
	return false
}

// classify says what kind of work a tool call is, from the tool's name and
// the command it runs.
func classify(tool, command string) doing {
	switch {
	case strings.HasPrefix(tool, "run_step:"):
		return classifyText(strings.TrimPrefix(tool, "run_step:") + " " + command)
	case tool == "read_file", tool == "disk_usage", tool == "system_info", tool == "mac_inventory",
		tool == "dev_inventory", tool == "mac_history", tool == "run_history", tool == "notes", tool == "remember":
		return doScan
	case tool == "web_search", tool == "fetch_url":
		return doNet
	case tool == "dev_install", tool == "dev_activate":
		return doUpdate
	case tool == "mac_change", tool == "mac_policy", tool == "mac_undo":
		return doSystem
	case tool == "write_file":
		return doWork
	}
	return classifyText(command)
}

// classifyText reads a command line. The first match wins, from the most
// specific kind to the most general.
func classifyText(command string) doing {
	words := strings.FieldsFunc(strings.ToLower(command), func(r rune) bool {
		return r == ' ' || r == '\t' || r == ';' || r == '|' || r == '&' || r == '(' || r == ')' || r == '\'' || r == '"' || r == '/' || r == ':' || r == '='
	})
	if len(words) == 0 {
		return doWork
	}
	switch {
	case hasWord(words, "docker", "podman", "orbctl", "orb", "kubectl", "colima", "containers", "docker-images", "docker-volumes", "docker-build-cache"):
		return doBox
	case hasWord(words, "rm", "trash", "prune", "purge", "unlink", "rmdir", "delete", "clean", "cleanup", "clear-cache", "forget"):
		return doClean
	case hasWord(words, "upgrade", "update", "install", "softwareupdate", "outdated", "mas") && !hasWord(words, "history"):
		return doUpdate
	case hasWord(words, "curl", "wget", "fetch", "pull", "clone", "ssh", "scp", "rsync", "ping", "web_search"):
		return doNet
	case hasWord(words, "make", "cargo", "xcodebuild", "gradle", "tsc", "build", "test", "vet", "lint"):
		return doBuild
	case hasWord(words, "launchctl", "defaults", "tccutil", "diskutil", "pmset", "sudo", "systemsetup", "scutil", "csrutil", "spctl", "login-items"):
		return doSystem
	case hasWord(words, "du", "find", "ls", "df", "mdfind", "stat", "cat", "grep", "rg", "lsof", "ps", "top", "sqlite3", "wc", "head", "tail",
		"scan", "list", "inventory", "audit", "analyze", "analyse", "usage", "size", "sizes", "report", "info", "status", "doctor", "which", "uname", "sw_vers", "system_profiler"):
		return doScan
	}
	return doWork
}

// pulseSpan is how many seconds of activity the readout remembers.
const pulseSpan = 24

// Tones of a reaction.
const (
	toneInfo = iota
	toneGood
	toneWarn
	toneBad
)

// reaction is what the mascot says about the last thing that happened,
// until it is old.
type reaction struct {
	text  string
	tone  int
	until time.Time
}

// pulse is the live readout of a run.
type pulse struct {
	beats    [pulseSpan]int // events in each of the last seconds, newest at head
	head     int64          // the unix second the newest bucket stands for
	doing    doing
	streak   int       // failures in a row
	said     reaction  // the reaction on show
	found    int64     // bytes found when the last reaction about them was made
	lastBeat time.Time // when the run last did or printed anything
	slowSaid time.Time // the command the "slow" reaction was about
	silent   time.Time // idem for the "silent" reaction
}

// beat counts one event: a command that began or ended, a line printed.
func (p *pulse) beat(now time.Time) {
	p.advance(now)
	p.beats[0]++
	p.lastBeat = now
}

// advance moves the window to the second of now.
func (p *pulse) advance(now time.Time) {
	sec := now.Unix()
	if p.head == 0 {
		p.head = sec
		return
	}
	gap := int(sec - p.head)
	if gap <= 0 {
		return
	}
	if gap >= pulseSpan {
		p.beats = [pulseSpan]int{}
	} else {
		copy(p.beats[gap:], p.beats[:pulseSpan-gap])
		for i := 0; i < gap; i++ {
			p.beats[i] = 0
		}
	}
	p.head = sec
}

// level is the activity of each second, oldest first, from 0 to 8.
func (p *pulse) level(now time.Time) []int {
	q := *p
	q.advance(now)
	peak := 1
	for _, b := range q.beats {
		peak = max(peak, b)
	}
	out := make([]int, pulseSpan)
	for i, b := range q.beats {
		v := 0
		if b > 0 {
			v = 1 + (b*7+peak-1)/peak // 2..8, never zero when something happened
			v = min(v, 8)
		}
		out[pulseSpan-1-i] = v
	}
	return out
}

// say puts a reaction on show for d, unless a stronger one is still on.
func (p *pulse) say(now time.Time, tone int, text string, d time.Duration) {
	if p.said.text != "" && now.Before(p.said.until) && p.said.tone > tone {
		return
	}
	p.said = reaction{text: text, tone: tone, until: now.Add(d)}
}

// current is the reaction on show, if it is not old.
func (p *pulse) current(now time.Time) (reaction, bool) {
	if p.said.text == "" || !now.Before(p.said.until) {
		return reaction{}, false
	}
	return p.said, true
}

// sparkRunes are the levels of the activity trace.
var sparkRunes = []rune("▁▁▂▃▄▅▆▇█")
var sparkASCII = []rune("..:-=+*##")

// spark draws the activity of the last seconds.
func (p *pulse) spark(now time.Time) string {
	set := sparkRunes
	if asciiMode() {
		set = sparkASCII
	}
	var b strings.Builder
	for _, v := range p.level(now) {
		if v == 0 {
			b.WriteRune(set[0])
			continue
		}
		b.WriteRune(set[v])
	}
	return b.String()
}

// ---------- the pilot's use of it ----------

// react updates the readout after an event of the run, and the mascot's
// reaction to it.
func (m *pilotModel) react(now time.Time, what string, a *pilotAct) {
	p := &m.pulse
	switch what {
	case "start":
		p.beat(now)
		p.doing = classify(a.tool, a.cmd)
	case "out":
		p.beat(now)
	case "think":
		p.beat(now)
		p.doing = doThink
	case "ok":
		p.beat(now)
		p.streak = 0
	case "fail":
		p.beat(now)
		p.streak++
		name := a.name
		if a.arg != "" {
			name += "(" + truncate(a.arg, 28) + ")"
		}
		if p.streak >= 2 {
			p.say(now, toneBad, i18n.T("pulse.fail_streak", p.streak), 9*time.Second)
		} else {
			p.say(now, toneBad, i18n.T("pulse.fail", name, a.exit), 8*time.Second)
		}
	case "denied":
		p.beat(now)
		name := a.name
		if a.arg != "" {
			name += "(" + truncate(a.arg, 28) + ")"
		}
		p.say(now, toneWarn, i18n.T("pulse.denied", name), 9*time.Second)
	}
}

// reactToStage is the reaction to the end of a stage.
func (m *pilotModel) reactToStage(now time.Time, idx int, failed bool) {
	p := &m.pulse
	p.beat(now)
	p.doing = doIdle
	title := m.stages[idx].Title
	ok, bad, _ := m.tally(idx)
	if failed {
		p.say(now, toneBad, i18n.T("pulse.stage_bad", title), 8*time.Second)
		return
	}
	p.say(now, toneGood, i18n.T("pulse.stage_ok", title, ok+bad, bad), 8*time.Second)
}

// pulseTick is called on every tick of the screen: it notices what is
// slow, quiet or found, which no event announces.
func (m *pilotModel) pulseTick(now time.Time) {
	p := &m.pulse
	if run := m.running(); run >= 0 {
		a := m.acts[run]
		age := now.Sub(a.began)
		since := now.Sub(p.lastBeat)
		name := a.name
		switch {
		case since >= 25*time.Second && p.silent.Before(a.began):
			p.silent = now
			p.say(now, toneInfo, i18n.T("pulse.silent", name, humanDuration(since)), 8*time.Second)
		case age >= 30*time.Second && p.slowSaid.Before(a.began):
			p.slowSaid = now
			p.say(now, toneInfo, i18n.T("pulse.slow", name, humanDuration(age)), 8*time.Second)
		}
	}
	if m.info.Found != nil && m.frame%10 == 0 {
		if _, bytes := m.info.Found(); bytes-p.found >= 100<<20 {
			p.say(now, toneGood, i18n.T("pulse.found_react", Bytes(bytes-p.found)), 7*time.Second)
			p.found = bytes
		}
	}
}

// pulseLines are the activity trace and the counters, w columns wide.
func (m *pilotModel) pulseLines(w int) []string {
	now := time.Now()
	p := &m.pulse
	d := p.doing
	switch {
	case m.finished:
		d = doDone
	case m.cur < 0 && !m.thinking:
		d = doIdle
	}
	mark := dimStyle
	switch {
	case m.oops > 0:
		mark = errStyle
	case d == doDone:
		mark = okStyle
	case d != doIdle:
		mark = accentStyle
	}
	spark := mark.Render(p.spark(now))
	line := "  " + spark + "  " + mark.Bold(true).Render(strings.ToUpper(d.label()))

	ok, failed, denied := m.tally(-1)
	parts := []string{
		okStyle.Render(gl.Check) + " " + mutedStyle.Render(strconv.Itoa(ok)),
		errStyle.Render(gl.Cross) + " " + mutedStyle.Render(strconv.Itoa(failed)),
	}
	if denied > 0 {
		parts = append(parts, warnPlainStyle.Render(gl.Denied)+" "+mutedStyle.Render(strconv.Itoa(denied)))
	}
	if m.info.Found != nil {
		if n, bytes := m.info.Found(); n > 0 {
			parts = append(parts, accentStyle.Render(gl.Up)+" "+mutedStyle.Render(i18n.T("pulse.found", Bytes(bytes))))
		}
	}
	if eta, known := m.eta(); known && !m.finished {
		parts = append(parts, faintStyle.Render(i18n.T("pulse.eta", humanDuration(eta))))
	}
	stats := "  " + strings.Join(parts, faintStyle.Render("  "+gl.Sep+"  "))
	return []string{truncateANSI(line, w), truncateANSI(stats, w)}
}

// ---------- the companion in the other screens ----------

// companion is the mascot at one line, for the screens that have no room
// for the big one: the Ω in the colour of how things are, a visor that
// moves with the work, and a few words about it.
func companion(tone int, do doing, frame int) string {
	style := accentStyle
	switch tone {
	case toneGood:
		style = okStyle
	case toneWarn:
		style = warnPlainStyle
	case toneBad:
		style = errStyle
	}
	if do == doIdle && tone == toneInfo {
		style = dimStyle
	}
	mark := "Ω"
	if asciiMode() {
		mark = "O"
	}
	return style.Render(mark) + " " + style.Render(visor(tone, do, frame))
}

// visor is the Ω's eyes at one line, five cells wide.
func visor(tone int, do doing, frame int) string { return visorN(tone, do, frame, 5) }

// visorN is a gauge n cells wide: a narrow bar that sweeps while the work
// reads, fills while it cleans, pulses while it thinks, runs round while it
// updates, and goes solid when something went well or badly.
func visorN(tone int, do doing, frame, n int) string {
	on, off := "▮", "▯"
	if asciiMode() {
		on, off = "#", "."
	}
	still := frame < 0 || reducedMotion()
	if still {
		frame = 0
	}
	row := func(at int) string {
		var b strings.Builder
		for i := 0; i < n; i++ {
			if i == at {
				b.WriteString(on)
			} else {
				b.WriteString(off)
			}
		}
		return b.String()
	}
	switch {
	case tone == toneBad:
		if frame/3%2 == 0 {
			return strings.Repeat(on, n)
		}
		return strings.Repeat(off, n)
	case tone == toneGood:
		// A bar that fills, holds, and fills again: it ding-s.
		k := min(n, frame/2%(n+8))
		if still {
			k = n
		}
		return strings.Repeat(on, k) + strings.Repeat(off, n-k)
	}
	sweep := func(speed int) int {
		span := 2*(n-1) + 0
		at := frame / speed % max(1, span)
		if at > n-1 {
			at = span - at
		}
		return at
	}
	switch do {
	case doScan, doWork, doBuild:
		return row(sweep(2))
	case doClean:
		k := frame / 3 % (n + 1)
		return strings.Repeat(on, n-k) + strings.Repeat(off, k)
	case doNet:
		return row(n - 1 - frame/3%n)
	case doUpdate, doBox, doSystem:
		return row(frame / 3 % n)
	case doThink:
		var b strings.Builder
		for i := 0; i < n; i++ {
			if (i+frame/5)%2 == 0 {
				b.WriteString(on)
			} else {
				b.WriteString(off)
			}
		}
		return b.String()
	}
	return row(n / 2)
}

// companionNote is the companion's line for a screen: the visor and what it
// has to say, w columns wide.
func companionNote(tone int, do doing, frame int, text string, w int) string {
	c := companion(tone, do, frame)
	return truncateANSI(" "+c+"  "+mutedStyle.Render(text), w)
}

// machineNote is what the mascot says about the machine right now, for the
// menu: a warning when the disk, the memory or the processor ask for it,
// and a calm line when they do not.
func machineNote(s sysstats.Sample) (tone int, text string) {
	if len(s.Disks) > 0 && s.Disks[0].Total > 0 {
		used := int(s.Disks[0].UsedShare() * 100)
		if used >= 90 {
			return toneBad, i18n.T("pulse.menu_disk", used)
		}
		if used >= 80 {
			return toneWarn, i18n.T("pulse.menu_disk", used)
		}
	}
	if s.MemKnown && s.MemShare() >= 0.9 {
		return toneWarn, i18n.T("pulse.menu_mem", int(s.MemShare()*100))
	}
	if s.CPUKnown && s.CPU >= 0.85 {
		return toneWarn, i18n.T("pulse.menu_cpu", int(s.CPU*100))
	}
	if len(s.Disks) > 0 && s.Disks[0].Total > 0 {
		return toneGood, i18n.T("pulse.menu_calm", Bytes(int64(s.Disks[0].Total-s.Disks[0].Used)))
	}
	return toneInfo, ""
}

// sessionPulse is what the session is doing, as the companion shows it: the
// tone (a failure, a question waiting for the user, a finished run) and the
// kind of work, read from the command that really runs.
func (m *model) sessionPulse() (tone int, do doing) {
	switch m.state {
	case stConfirm, stChoice, stPassword:
		return toneWarn, doIdle
	case stDone:
		return toneGood, doDone
	case stIdle, stPlan, stBetween, stSummary:
		do = doIdle
	default:
		do = doThink
		if m.current != nil {
			do = classify(m.current.tool, m.current.command)
		} else if !m.thinking {
			do = doWork
		}
	}
	for i := len(m.entries) - 1; i >= 0; i-- {
		e := m.entries[i]
		if e.kind != enTool || e.running {
			continue
		}
		if e.failed && time.Since(e.started.Add(e.duration)) < 8*time.Second {
			return toneBad, do
		}
		break
	}
	return toneInfo, do
}

// companionChip is the mascot at one line for the session's status bar:
// the Ω and its visor, and, when there is room, what it is doing.
func (m *model) companionChip(wide bool) string {
	tone, do := m.sessionPulse()
	frame := m.frame
	if m.state == stDone {
		frame = -1 // the run is over: a full, still bar
	}
	chip := companion(tone, do, frame)
	if wide {
		word := do.label()
		if m.state == stConfirm || m.state == stChoice || m.state == stPassword {
			word = i18n.T("uix.waiting_you")
		}
		chip += " " + mutedStyle.Render(word)
	}
	return chip
}
