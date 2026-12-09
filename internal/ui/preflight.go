package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/lcajigasm/omega/internal/i18n"
)

// Preflight states for omega magic's permission check screen.
const (
	PreflightOK       = "granted"
	PreflightMissing  = "missing"
	PreflightStale    = "stale"
	PreflightUnknown  = "unknown"
	PreflightOptional = "optional"
)

// PreflightItem is one permission or prerequisite checked before omega magic.
type PreflightItem struct {
	ID           string
	Group        string // holder or section heading
	Name         string
	State        string // PreflightOK, PreflightMissing, PreflightStale, PreflightUnknown, PreflightOptional
	StateStr     string // optional custom state label (e.g. "will prompt once")
	Required     bool
	Fixable      bool
	CanOpen      bool   // 'o' opens System Settings pane or provider URL
	CanReset     bool   // 'x' resets a macOS TCC entry (tccutil reset)
	PromptSecret bool   // 'f'/enter prompts inline for a secret (e.g. API key)
	SecretHint   string // label shown above inline secret input
	Holder       string
	Path         string // .app or binary path shown in detail pane
	Why          string
	How          string
}

// PreflightInfo carries metadata and callbacks for RunPreflight.
type PreflightInfo struct {
	Version string
	Flags   []string
	// Fix attempts to grant/configure the selected item (e.g. opens System
	// Settings or triggers macOS Automation dialog) and returns a short status
	// notice plus refreshed items.
	Fix func(item PreflightItem) (note string, items []PreflightItem, err error)
	// FixAll guides through all unready required items (triggers automatic
	// dialogs and opens Settings for the first remaining pane permission).
	FixAll func() (note string, items []PreflightItem, focusID string, err error)
	// Open opens the System Settings pane (or provider URL) for any item.
	Open func(item PreflightItem) (note string, err error)
	// Reset forgets an earlier macOS TCC answer so macOS can ask again.
	Reset func(item PreflightItem) (note string, items []PreflightItem, err error)
	// SaveSecret stores an inline-entered secret (e.g. API key) and refreshes.
	SaveSecret func(item PreflightItem, secret string) (note string, items []PreflightItem, err error)
	// Recheck refreshes all items without modifying anything.
	Recheck func() []PreflightItem
	// PollInterval enables live background rechecking while the screen is open.
	// When zero and Recheck is set, RunPreflight defaults to 2 seconds.
	PollInterval time.Duration
}

type preflightPollTickMsg struct{}
type preflightPollResultMsg struct{ items []PreflightItem }

type preflightModel struct {
	info         PreflightInfo
	items        []PreflightItem
	cursor       int
	width        int
	height       int
	help         bool
	entering     bool
	secretBuf    string
	note         string
	noteErr      bool
	done         bool
	proceed      bool
	pollInterval time.Duration
	polling      bool
	rowItems     []int // maps visible list line index -> item index (-1 for headers/blanks)
}

func newPreflightModel(info PreflightInfo, items []PreflightItem) *preflightModel {
	m := &preflightModel{
		info:         info,
		items:        items,
		pollInterval: info.PollInterval,
	}
	// Focus the first missing/unready required check so the user can press
	// enter immediately to fix it.
	for i, it := range items {
		if it.Required && it.State != PreflightOK {
			m.cursor = i
			break
		}
	}
	return m
}

// RunPreflight shows omega magic's interactive permissions preflight screen.
// proceed is true when the user launches the suite, false when they cancel.
func RunPreflight(info PreflightInfo, items []PreflightItem) (proceed bool, final []PreflightItem, err error) {
	if len(items) == 0 {
		return true, items, nil
	}
	if info.Recheck != nil && info.PollInterval == 0 {
		info.PollInterval = 2 * time.Second
	}
	hostMu.Lock()
	defer hostMu.Unlock()
	lipgloss.HasDarkBackground()
	defer watchStats()()
	m := newPreflightModel(info, items)
	opts := []tea.ProgramOption{tea.WithAltScreen(), tea.WithOutput(os.Stdout)}
	if mouseWanted() {
		opts = append(opts, tea.WithMouseCellMotion())
	}
	if _, err := tea.NewProgram(m, opts...).Run(); err != nil {
		return false, m.items, err
	}
	return m.proceed, m.items, nil
}

func preflightPollTick(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return preflightPollTickMsg{} })
}

func (m *preflightModel) Init() tea.Cmd {
	cmds := []tea.Cmd{
		statsTick(),
		tea.SetWindowTitle(gl.Brand + " magic " + gl.Sep + " " + i18n.T("magic.preflight_title")),
	}
	if m.info.Recheck != nil && m.pollInterval > 0 {
		cmds = append(cmds, preflightPollTick(m.pollInterval))
	}
	return tea.Batch(cmds...)
}

func (m *preflightModel) counts() (reqTotal, reqOK, missing, stale, unknown int) {
	for _, it := range m.items {
		if !it.Required {
			continue
		}
		reqTotal++
		switch it.State {
		case PreflightOK:
			reqOK++
		case PreflightMissing:
			missing++
		case PreflightStale:
			stale++
		case PreflightUnknown:
			unknown++
		}
	}
	return
}

func (m *preflightModel) allReady() bool {
	reqTotal, reqOK, _, _, _ := m.counts()
	return reqTotal == reqOK
}

func (m *preflightModel) focusID(id string) {
	if id == "" {
		return
	}
	for i, it := range m.items {
		if it.ID == id {
			m.cursor = i
			return
		}
	}
}

func (m *preflightModel) focusNextUnready() {
	if len(m.items) == 0 {
		return
	}
	for off := 1; off <= len(m.items); off++ {
		idx := (m.cursor + off) % len(m.items)
		if m.items[idx].Required && m.items[idx].State != PreflightOK {
			m.cursor = idx
			return
		}
	}
}

func (m *preflightModel) applyItems(updated []PreflightItem) {
	if len(updated) == 0 {
		return
	}
	curID := ""
	if m.cursor >= 0 && m.cursor < len(m.items) {
		curID = m.items[m.cursor].ID
	}
	m.items = updated
	if curID != "" {
		for i, it := range m.items {
			if it.ID == curID {
				m.cursor = i
				return
			}
		}
	}
	if m.cursor >= len(m.items) {
		m.cursor = max(0, len(m.items)-1)
	}
}

func (m *preflightModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case statsTickMsg:
		return m, statsTick()
	case preflightPollTickMsg:
		if m.done || m.info.Recheck == nil || m.pollInterval <= 0 {
			return m, nil
		}
		if m.entering || m.polling {
			return m, preflightPollTick(m.pollInterval)
		}
		m.polling = true
		recheck := m.info.Recheck
		return m, func() tea.Msg {
			return preflightPollResultMsg{items: recheck()}
		}
	case preflightPollResultMsg:
		m.polling = false
		if m.done {
			return m, nil
		}
		wasReady := m.allReady()
		m.applyItems(msg.items)
		if !wasReady && m.allReady() {
			m.note, m.noteErr = i18n.T("preflight.all_ready_ok"), false
		}
		if m.pollInterval > 0 {
			return m, preflightPollTick(m.pollInterval)
		}
		return m, nil
	case tea.MouseMsg:
		if m.help || m.entering || len(m.items) == 0 {
			return m, nil
		}
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			m.cursor = max(0, m.cursor-1)
		case tea.MouseButtonWheelDown:
			m.cursor = min(len(m.items)-1, m.cursor+1)
		case tea.MouseButtonLeft:
			if msg.Action == tea.MouseActionPress {
				// Top chrome is 4 lines + 1 list header line = 5 lines before first list row.
				row := msg.Y - 5
				if row >= 0 && row < len(m.rowItems) && m.rowItems[row] >= 0 && m.rowItems[row] < len(m.items) {
					m.cursor = m.rowItems[row]
				}
			}
		}
	case tea.KeyMsg:
		if m.entering {
			return m.secretKey(msg)
		}
		return m.key(msg.String())
	}
	return m, nil
}

func (m *preflightModel) secretKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.done = true
		return m, tea.Quit
	case "esc":
		m.entering = false
		m.secretBuf = ""
		return m, nil
	case "ctrl+u":
		m.secretBuf = ""
		return m, nil
	case "backspace":
		r := []rune(m.secretBuf)
		if len(r) > 0 {
			m.secretBuf = string(r[:len(r)-1])
		}
		return m, nil
	case "enter":
		val := strings.TrimSpace(m.secretBuf)
		m.entering = false
		m.secretBuf = ""
		if val == "" || m.info.SaveSecret == nil || len(m.items) == 0 {
			return m, nil
		}
		it := m.items[m.cursor]
		note, updated, err := m.info.SaveSecret(it, val)
		m.applyItems(updated)
		if err != nil {
			m.note, m.noteErr = err.Error(), true
			return m, nil
		}
		m.note, m.noteErr = note, false
		if m.allReady() {
			m.note = i18n.T("preflight.all_ready_ok")
		} else if m.cursor < len(m.items) && m.items[m.cursor].State == PreflightOK {
			m.focusNextUnready()
		}
		return m, nil
	default:
		if len(msg.Runes) > 0 {
			m.secretBuf += string(msg.Runes)
		}
	}
	return m, nil
}

func (m *preflightModel) runFix() {
	if len(m.items) == 0 {
		return
	}
	it := m.items[m.cursor]
	if it.PromptSecret && m.info.SaveSecret != nil {
		m.entering = true
		m.secretBuf = ""
		m.note, m.noteErr = "", false
		return
	}
	if m.info.Fix == nil || !it.Fixable {
		return
	}
	note, updated, err := m.info.Fix(it)
	m.applyItems(updated)
	if err != nil {
		m.note, m.noteErr = err.Error(), true
		return
	}
	m.note, m.noteErr = note, false
	if m.allReady() {
		m.note = i18n.T("preflight.all_ready_ok")
	} else if m.cursor < len(m.items) && m.items[m.cursor].State == PreflightOK {
		m.focusNextUnready()
	}
}

func (m *preflightModel) runFixAll() {
	if m.info.FixAll == nil || m.allReady() {
		return
	}
	note, updated, focusID, err := m.info.FixAll()
	m.applyItems(updated)
	if focusID != "" {
		m.focusID(focusID)
	}
	if err != nil {
		m.note, m.noteErr = err.Error(), true
		return
	}
	m.note, m.noteErr = note, false
	if m.allReady() {
		m.note = i18n.T("preflight.all_ready_ok")
	}
}

func (m *preflightModel) runOpen() {
	if m.info.Open == nil || len(m.items) == 0 {
		return
	}
	it := m.items[m.cursor]
	if !it.CanOpen {
		return
	}
	note, err := m.info.Open(it)
	if err != nil {
		m.note, m.noteErr = err.Error(), true
		return
	}
	m.note, m.noteErr = note, false
}

func (m *preflightModel) runReset() {
	if m.info.Reset == nil || len(m.items) == 0 {
		return
	}
	it := m.items[m.cursor]
	if !it.CanReset {
		return
	}
	note, updated, err := m.info.Reset(it)
	m.applyItems(updated)
	if err != nil {
		m.note, m.noteErr = err.Error(), true
		return
	}
	m.note, m.noteErr = note, false
}

func (m *preflightModel) key(k string) (tea.Model, tea.Cmd) {
	if k == "ctrl+c" {
		m.done = true
		return m, tea.Quit
	}
	if m.help {
		switch k {
		case "?", "esc", "q", "enter":
			m.help = false
		}
		return m, nil
	}
	switch k {
	case "?":
		m.help = true
	case "up", "k":
		m.cursor = max(0, m.cursor-1)
	case "down", "j":
		m.cursor = min(max(0, len(m.items)-1), m.cursor+1)
	case "home", "g":
		m.cursor = 0
	case "end", "G":
		m.cursor = max(0, len(m.items)-1)
	case "f":
		m.runFix()
	case "a":
		m.runFixAll()
	case "o":
		m.runOpen()
	case "x":
		m.runReset()
	case "r":
		if m.info.Recheck != nil {
			m.applyItems(m.info.Recheck())
			m.noteErr = false
			if m.allReady() {
				m.note = i18n.T("preflight.all_ready_ok")
			} else {
				m.note = i18n.T("preflight.rechecked")
			}
		}
	case "c":
		m.proceed, m.done = true, true
		return m, tea.Quit
	case "enter":
		if m.allReady() {
			m.proceed, m.done = true, true
			return m, tea.Quit
		}
		if len(m.items) > 0 {
			it := m.items[m.cursor]
			if (it.PromptSecret && m.info.SaveSecret != nil) || (it.Fixable && m.info.Fix != nil) {
				m.runFix()
				return m, nil
			}
			if it.CanOpen && m.info.Open != nil {
				m.runOpen()
				return m, nil
			}
			m.focusNextUnready()
		}
		return m, nil
	case "q", "esc":
		m.done = true
		return m, tea.Quit
	}
	return m, nil
}

func preflightMark(it PreflightItem) string {
	switch it.State {
	case PreflightOK:
		return okStyle.Render(gl.Check)
	case PreflightMissing:
		return errStyle.Render(gl.Cross)
	case PreflightStale:
		return warnStyle.Render(gl.Warn)
	case PreflightOptional:
		return faintStyle.Render(gl.Pending)
	}
	return warnPlainStyle.Render(gl.Error)
}

func preflightStateText(it PreflightItem) string {
	if it.StateStr != "" {
		switch it.State {
		case PreflightOK:
			return okChipStyle.Render(" " + it.StateStr + " ")
		case PreflightMissing:
			return errChipStyle.Render(" " + it.StateStr + " ")
		case PreflightStale:
			return warnChipStyle.Render(" " + it.StateStr + " ")
		}
		return pillStyle.Render(it.StateStr)
	}
	switch it.State {
	case PreflightOK:
		return okChipStyle.Render(" " + i18n.T("access.state.granted") + " ")
	case PreflightMissing:
		return errChipStyle.Render(" " + i18n.T("access.state.missing") + " ")
	case PreflightStale:
		return warnChipStyle.Render(" " + i18n.T("preflight.stale_tag", 1) + " ")
	case PreflightOptional:
		return faintStyle.Render(i18n.T("access.state.optional"))
	}
	return warnPlainStyle.Render(i18n.T("access.state.unknown"))
}

func (m *preflightModel) headLine(w int) string {
	var info []string
	if m.info.Version != "" {
		info = append(info, m.info.Version)
	}
	info = append(info, m.info.Flags...)
	right := ""
	if w >= 84 {
		right = rightInfo(i18n.T("magic.preflight_sub"))
	}
	return topBar(i18n.T("magic.preflight_title")+" "+magicBadge.Render(" MAGIC "), info, right, w)
}

func (m *preflightModel) summaryLine(w int) string {
	reqTotal, reqOK, missing, stale, unknown := m.counts()
	var left string
	if reqTotal == reqOK {
		left = " " + okStyle.Render(gl.Check+" "+i18n.T("preflight.ready_all", reqTotal))
	} else {
		left = " " + magicStyle.Render(i18n.T("preflight.ready_some", reqOK, reqTotal))
		if missing > 0 {
			left += faintStyle.Render(" "+gl.Sep+" ") + errStyle.Render(gl.Cross+" "+i18n.T("preflight.missing_tag", missing))
		}
		if stale > 0 {
			left += faintStyle.Render(" "+gl.Sep+" ") + warnStyle.Render(gl.Warn+" "+i18n.T("preflight.stale_tag", stale))
		}
		if unknown > 0 {
			left += faintStyle.Render(" "+gl.Sep+" ") + warnPlainStyle.Render(gl.Error+" "+i18n.T("preflight.unknown_tag", unknown))
		}
		if m.pollInterval > 0 && w >= 92 {
			left += faintStyle.Render(" "+gl.Sep+" ") + faintStyle.Render(i18n.T("preflight.watching"))
		}
	}
	barW := 14
	if w < 90 {
		barW = 8
	}
	share := 1.0
	if reqTotal > 0 {
		share = float64(reqOK) / float64(reqTotal)
	}
	fill := int(float64(barW)*share + 0.5)
	barColor := magicStyle
	if reqTotal == reqOK {
		barColor = okStyle
	}
	bar := barColor.Render(strings.Repeat(gl.Heavy, fill)) + faintStyle.Render(strings.Repeat(gl.Rule, barW-fill)) + " "
	return spread(left, bar, w)
}

func (m *preflightModel) listLines(w, h int) []string {
	type lineItem struct {
		text string
		item int
	}
	var all []lineItem
	lastGroup := ""
	curLine := 0
	for i, it := range m.items {
		if it.Group != lastGroup {
			lastGroup = it.Group
			if len(all) > 0 {
				all = append(all, lineItem{text: "", item: -1})
			}
			if lastGroup != "" {
				all = append(all, lineItem{text: " " + panelHead(strings.ToUpper(lastGroup), "", max(12, w-2)), item: -1})
			}
		}
		focus := i == m.cursor
		name := it.Name
		if focus {
			name = cmdStyle.Render(name)
			curLine = len(all)
		}
		right := preflightStateText(it) + " "
		var line string
		if focus {
			content := spread(preflightMark(it)+" "+name, right, max(10, w-2))
			line = focusRow(true, magicStyle, content, w)
		} else {
			line = spread("  "+preflightMark(it)+" "+name, right, w)
		}
		all = append(all, lineItem{text: line, item: i})
	}
	out := []string{" " + faintStyle.Render(i18n.T("preflight.list_head"))}
	room := max(1, h-1)
	start := 0
	if len(all) > room {
		start = min(max(0, curLine-room/2), len(all)-room)
	}
	end := min(len(all), start+room)
	m.rowItems = m.rowItems[:0]
	for i := start; i < end; i++ {
		out = append(out, all[i].text)
		m.rowItems = append(m.rowItems, all[i].item)
	}
	return out
}

func (m *preflightModel) detailLines(w int) []string {
	if len(m.items) == 0 || m.cursor < 0 || m.cursor >= len(m.items) {
		return nil
	}
	it := m.items[m.cursor]
	tw := max(12, w-1)
	var out []string
	out = append(out, cmdStyle.Render(truncate(it.Name, tw)))
	out = append(out, preflightMark(it)+" "+preflightStateText(it))
	if it.Holder != "" {
		out = append(out, "", faintStyle.Render(i18n.T("preflight.holder_head")), mutedStyle.Render(truncate(it.Holder, tw)))
	}
	if it.Path != "" {
		out = append(out, faintStyle.Render(truncate(it.Path, tw)))
	}
	if it.Why != "" {
		out = append(out, "", faintStyle.Render(i18n.T("preflight.why_head")))
		for _, l := range wrapText(it.Why, tw) {
			out = append(out, l)
		}
	}
	if it.How != "" {
		out = append(out, "", faintStyle.Render(i18n.T("preflight.how_head")))
		for _, l := range wrapText(it.How, tw) {
			out = append(out, mutedStyle.Render(l))
		}
	}
	if m.entering {
		label := it.SecretHint
		if label == "" {
			label = i18n.T("preflight.secret_prompt")
		}
		mask := strings.Repeat("•", len([]rune(m.secretBuf)))
		if mask == "" {
			mask = faintStyle.Render(i18n.T("preflight.secret_placeholder"))
		} else {
			mask = cmdStyle.Render(truncate(mask, max(6, tw-4)))
		}
		out = append(out, "", magicStyle.Render(truncate(label, tw)))
		out = append(out, magicStyle.Render(gl.Pointer)+" "+mask+magicStyle.Render("▏"))
		out = append(out, faintStyle.Render(i18n.T("preflight.secret_keys")))
	}
	if m.note != "" {
		out = append(out, "")
		st := okStyle
		mark := gl.Check
		if m.noteErr {
			st = errStyle
			mark = gl.Cross
		}
		for i, l := range wrapText(m.note, tw-2) {
			if i == 0 {
				out = append(out, st.Render(mark+" "+l))
			} else {
				out = append(out, st.Render("  "+l))
			}
		}
	}
	return out
}

func (m *preflightModel) footer(w int) []string {
	if m.help {
		return chromeFooter(w, "", hk("?/esc", "uix.close_help").must())
	}
	if m.entering {
		return chromeFooter(w, "", hk("enter", "preflight.k_save").must(), hk("esc", "preflight.k_cancel").must())
	}
	var keys []hint
	keys = append(keys, hk("↑↓", "uix.move"))
	if len(m.items) > 0 {
		it := m.items[m.cursor]
		if it.PromptSecret && m.info.SaveSecret != nil {
			keys = append(keys, hk("f/enter", "preflight.k_configure").must())
		} else if it.Fixable && m.info.Fix != nil {
			keys = append(keys, hk("f/enter", "preflight.k_fix").must())
		}
		if it.CanOpen && m.info.Open != nil {
			keys = append(keys, hk("o", "preflight.k_open"))
		}
		if it.CanReset && m.info.Reset != nil {
			keys = append(keys, hk("x", "preflight.k_reset"))
		}
	}
	if !m.allReady() && m.info.FixAll != nil {
		keys = append(keys, hk("a", "preflight.k_fix_all").must())
	}
	if m.info.Recheck != nil {
		keys = append(keys, hk("r", "preflight.k_recheck"))
	}
	if m.allReady() {
		keys = append(keys, hk("enter", "preflight.k_start").must())
	} else {
		keys = append(keys, hk("c", "preflight.k_continue").must())
	}
	keys = append(keys, hk("?", "uix.help"), hk("q", "preflight.k_quit").must())
	return chromeFooter(w, "", keys...)
}

func (m *preflightModel) View() string {
	w, h := m.width, m.height
	if w <= 0 || h <= 0 || m.done {
		return ""
	}
	w = max(w, 30)
	top := []string{m.headLine(w), statsLine(w), m.summaryLine(w), chromeRule(w)}
	foot := m.footer(w)
	bodyH := max(4, h-len(top)-len(foot))
	var body []string
	switch {
	case m.help:
		card := renderHelpOverlay(i18n.T("slash.keys_title"), []helpSection{
			{title: i18n.T("uix.keys_nav"), items: []helpItem{
				{"↑↓/j/k", i18n.T("uix.move")},
				{"home/end", i18n.T("uix.move")},
			}},
			{title: i18n.T("uix.keys_actions"), items: []helpItem{
				{"f / enter", i18n.T("preflight.k_fix")},
				{"a", i18n.T("preflight.k_fix_all")},
				{"o", i18n.T("preflight.k_open")},
				{"x", i18n.T("preflight.k_reset")},
				{"r", i18n.T("preflight.k_recheck")},
				{"c", i18n.T("preflight.k_continue")},
				{"q / esc", i18n.T("preflight.k_quit")},
			}},
		}, w, bodyH)
		body = append(body, strings.Split(card, "\n")...)
	case w >= 96:
		listW := min(max(44, w*11/20), w-36)
		detW := w - listW - 3
		list := m.listLines(listW, bodyH)
		det := append([]string{faintStyle.Render(i18n.T("preflight.detail_head"))}, m.detailLines(detW)...)
		for i := 0; i < bodyH; i++ {
			l, d := "", ""
			if i < len(list) {
				l = list[i]
			}
			if i < len(det) {
				d = det[i]
			}
			body = append(body, fit(l, listW)+" "+faintStyle.Render(gl.VBar)+" "+d)
		}
	default:
		listH := max(3, bodyH/2)
		list := m.listLines(w-1, listH)
		for len(list) < listH {
			list = append(list, "")
		}
		body = append(body, list...)
		body = append(body, chromeRule(w))
		for i, d := range m.detailLines(w - 2) {
			if i >= bodyH-listH-1 {
				break
			}
			body = append(body, " "+d)
		}
	}
	for len(body) < bodyH {
		body = append(body, "")
	}
	lines := append(append(top, body[:bodyH]...), foot...)
	if len(lines) > h {
		lines = lines[:h]
	}
	for i := range lines {
		lines[i] = truncateANSI(strings.TrimRight(lines[i], " "), w)
	}
	return strings.Join(lines, "\n")
}

// PreflightSummary formats a concise one-line status for tests and plain output.
func PreflightSummary(items []PreflightItem) string {
	m := newPreflightModel(PreflightInfo{}, items)
	reqTotal, reqOK, _, _, _ := m.counts()
	return fmt.Sprintf("%d/%d", reqOK, reqTotal)
}
