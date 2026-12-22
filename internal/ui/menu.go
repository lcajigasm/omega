package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/lcajigasm/omega/internal/i18n"
)

// MenuItem is one row of the home screen. A row either runs a command
// (Args), opens another list (Children), or asks for a value first (Ask).
type MenuItem struct {
	Group  string // heading the item sits under
	Label  string // the command it runs, as the user would type it
	Detail string
	// Args is the command line after "omega". A row with no Children runs it.
	Args []string
	// Children opens a list instead of running: the subcommands of a
	// command, or the values a setting can take.
	Children []MenuItem
	// Options are other ways to run the same thing (read-only, automatic…),
	// opened with the right arrow.
	Options []MenuItem
	// Ask is the name of a value the user types; it is appended to Args.
	Ask string
}

// MenuInfo is the state shown above the list.
type MenuInfo struct {
	Version  string
	Provider string
	Model    string
	LastRun  string // "" when omega has not run yet
	Notes    []string
}

// menuLevel is one list the user has opened, with its place in it.
type menuLevel struct {
	title  string
	items  []MenuItem
	cursor int
}

type menuModel struct {
	info          MenuInfo
	stack         []menuLevel // the lists opened so far; the last is on screen
	all           []MenuItem  // every row that runs something, for the search
	hits          []MenuItem  // rows matching the filter
	hitCursor     int
	filter        string
	asking        *MenuItem // the row whose value is being typed
	value         string
	width, height int
	help          bool
	picked        []string
	started       bool
}

func newMenu(info MenuInfo, items []MenuItem) *menuModel {
	m := &menuModel{info: info, stack: []menuLevel{{items: items}}}
	m.all = flattenMenu(items, "")
	return m
}

// flattenMenu lists every row that runs something, at any depth, each under
// the path that leads to it. Typing searches this list, so nothing is more
// than a few letters away.
func flattenMenu(items []MenuItem, path string) []MenuItem {
	var out []MenuItem
	seen := map[string]bool{}
	var walk func(items []MenuItem, path, about string)
	walk = func(items []MenuItem, path, about string) {
		for _, it := range items {
			here := it.Group
			if path != "" {
				here = path
			}
			if len(it.Children) == 0 {
				if key := it.Label + "\x00" + it.Ask; !seen[key] {
					seen[key] = true
					leaf := it
					leaf.Group = here
					// A bare value ("… language es") is found by what its
					// setting is for.
					if leaf.Detail == "" {
						leaf.Detail = about
					}
					out = append(out, leaf)
				}
			} else {
				walk(it.Children, it.Label, it.Detail)
			}
			walk(it.Options, it.Label, it.Detail)
		}
	}
	walk(items, path, "")
	return out
}

func (m *menuModel) Init() tea.Cmd { return statsTick() }

func (m *menuModel) top() *menuLevel { return &m.stack[len(m.stack)-1] }

// rows are the rows on screen and the index of the highlighted one.
func (m *menuModel) rows() ([]MenuItem, *int) {
	if m.filter != "" {
		return m.hits, &m.hitCursor
	}
	return m.top().items, &m.top().cursor
}

func (m *menuModel) refilter() {
	m.hits = m.hits[:0]
	q := strings.ToLower(m.filter)
	for _, it := range m.all {
		if strings.Contains(strings.ToLower(it.Label+" "+it.Detail+" "+it.Group), q) {
			m.hits = append(m.hits, it)
		}
	}
	if m.hitCursor >= len(m.hits) {
		m.hitCursor = max(0, len(m.hits)-1)
	}
}

func (m *menuModel) open(title string, items []MenuItem) {
	m.filter, m.hitCursor = "", 0
	m.stack = append(m.stack, menuLevel{title: title, items: items})
}

func (m *menuModel) back() bool {
	if len(m.stack) > 1 {
		m.stack = m.stack[:len(m.stack)-1]
		return true
	}
	return false
}

// choose acts on the highlighted row: open its list, ask for its value, or
// run it.
func (m *menuModel) choose(it MenuItem) tea.Cmd {
	switch {
	case len(it.Children) > 0:
		m.open(it.Label, it.Children)
	case it.Ask != "":
		m.asking, m.value = &it, ""
	default:
		m.picked, m.started = it.Args, true
		return tea.Quit
	}
	return nil
}

func (m *menuModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case statsTickMsg:
		return m, statsTick()
	case tea.MouseMsg:
		if m.asking != nil || m.help {
			return m, nil
		}
		rows, cursor := m.rows()
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			*cursor = wrap(*cursor, -1, len(rows))
		case tea.MouseButtonWheelDown:
			*cursor = wrap(*cursor, 1, len(rows))
		}
		return m, nil
	case tea.KeyMsg:
		if m.help {
			switch msg.String() {
			case "?", "esc", "q", "enter":
				m.help = false
			case "ctrl+c":
				return m, tea.Quit
			}
			return m, nil
		}
		if m.asking != nil {
			return m, m.updateAsking(msg)
		}
		rows, cursor := m.rows()
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "?":
			if m.filter == "" {
				m.help = true
				return m, nil
			}
			m.filter += "?"
			m.refilter()
		case "esc":
			if m.filter != "" {
				m.filter = ""
				return m, nil
			}
			if !m.back() {
				return m, tea.Quit
			}
		case "left":
			if m.filter == "" {
				m.back()
			}
		case "up", "shift+tab":
			*cursor = wrap(*cursor, -1, len(rows))
		case "down":
			*cursor = wrap(*cursor, 1, len(rows))
		case "home", "pgup":
			*cursor = 0
		case "end", "pgdown":
			*cursor = max(0, len(rows)-1)
		case "enter":
			if len(rows) > 0 {
				return m, m.choose(rows[*cursor])
			}
		case "right", "tab":
			if len(rows) == 0 {
				break
			}
			if it := rows[*cursor]; len(it.Options) > 0 {
				m.open(it.Label, it.Options)
			} else if len(it.Children) > 0 {
				m.open(it.Label, it.Children)
			}
		case "backspace":
			if r := []rune(m.filter); len(r) > 0 {
				m.filter = string(r[:len(r)-1])
				m.refilter()
			} else {
				m.back()
			}
		default:
			if msg.Type == tea.KeyRunes && !msg.Alt {
				if m.filter == "" && len(m.stack) == 1 && string(msg.Runes) == "q" {
					return m, tea.Quit
				}
				m.filter += string(msg.Runes)
				m.refilter()
			}
		}
	}
	return m, nil
}

// updateAsking handles the keys while a value is being typed.
func (m *menuModel) updateAsking(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "ctrl+c":
		return tea.Quit
	case "esc":
		m.asking = nil
	case "enter":
		if v := strings.TrimSpace(m.value); v != "" {
			m.picked, m.started = append(append([]string(nil), m.asking.Args...), v), true
			return tea.Quit
		}
	case "backspace":
		if r := []rune(m.value); len(r) > 0 {
			m.value = string(r[:len(r)-1])
		}
	default:
		if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
			m.value += string(msg.Runes)
		}
	}
	return nil
}

func (m *menuModel) previewPane(it *MenuItem, pw, h int) []string {
	var out []string
	inner := max(16, pw-2)
	out = append(out, panelHead(i18n.T("uix.preview"), "", inner))
	if it != nil {
		out = append(out, "", titleStyle.Render("$ ")+cmdStyle.Render(truncate(it.Label, inner-2)))
		if it.Detail != "" {
			out = append(out, "")
			for _, l := range wrapText(it.Detail, inner) {
				out = append(out, mutedStyle.Render(l))
			}
		}
		if len(it.Children) > 0 {
			out = append(out, "", faintStyle.Render(i18n.T("uix.subcommands")))
			for i, ch := range it.Children {
				if i >= 6 {
					out = append(out, faintStyle.Render("  "+gl.Ellipsis))
					break
				}
				out = append(out, "  "+accentStyle.Render(gl.Crumb)+" "+cmdStyle.Render(truncate(ch.Label, inner-4)))
			}
		} else if len(it.Options) > 0 {
			out = append(out, "", faintStyle.Render(i18n.T("uix.variants")))
			for i, op := range it.Options {
				if i >= 5 {
					out = append(out, faintStyle.Render("  "+gl.Ellipsis))
					break
				}
				out = append(out, "  "+dimStyle.Render("+")+" "+mutedStyle.Render(truncate(op.Label, inner-4)))
			}
		}
	}
	if it != nil {
		out = append(out, "", hk("enter", "uix.open_run").render())
		if len(it.Options) > 0 || len(it.Children) > 0 {
			out = append(out, hk("→", "uix.options").render())
		}
	}
	if m.info.Provider != "" || m.info.LastRun != "" {
		out = append(out, "", panelHead(i18n.T("uix.session_info"), "", inner))
		if m.info.Provider != "" {
			v := m.info.Provider
			if m.info.Model != "" {
				v += " " + gl.Sep + " " + m.info.Model
			}
			out = append(out, "  "+mutedStyle.Render(truncate(v, inner-2)))
		}
		if m.info.LastRun != "" {
			out = append(out, "  "+faintStyle.Render(i18n.T("menu.last_run")+" "+m.info.LastRun))
		}
	}
	if len(out) > h {
		out = out[:h]
	}
	return out
}

func (m *menuModel) View() string {
	full := max(m.width, 20)
	compact := m.width > 0 && m.width < compactWidth
	split := full >= 80 && m.asking == nil
	listW := min(full-2, 108)
	paneW := 0
	if split {
		paneW = min(40, max(30, full/3))
		listW = full - paneW - 4
	}
	w := listW
	var info []string
	if m.info.Version != "" {
		info = append(info, m.info.Version)
	}
	if m.info.Model != "" {
		info = append(info, m.info.Provider+" "+gl.Sep+" "+m.info.Model)
	}
	title := i18n.T("ui.welcome_tagline")
	if compact {
		title = ""
	}
	right := ""
	if m.info.LastRun != "" {
		right = rightInfo(i18n.T("menu.last_run") + " " + m.info.LastRun)
	}
	headLines := []string{topBar(title, info, right, full), statsLine(full)}
	if tone, note := machineNote(statsNow()); note != "" && !compact {
		// The mascot says how the machine is, from the same sample the
		// line above draws; its visor moves once a second with the stats.
		headLines = append(headLines, companionNote(tone, doIdle, int(time.Now().Unix())*3, note, full))
	}
	rows, cursor := m.rows()
	search := m.height >= 14 && m.asking == nil && !m.help
	if search {
		query := mutedStyle.Render(i18n.T("uix.type_search"))
		if m.filter != "" {
			query = cmdStyle.Render(m.filter) + titleStyle.Render(gl.Cursor)
		}
		position := fmt.Sprintf("%d / %d", min(*cursor+1, len(rows)), len(rows))
		headLines = append(headLines, spread(" "+titleStyle.Render(gl.Prompt)+" "+query, mutedStyle.Render(position)+" ", full))
	}
	headLines = append(headLines, chromeRule(full))
	for _, n := range m.info.Notes {
		headLines = append(headLines, " "+warnChipStyle.Render(" "+gl.Error+" ")+" "+mutedStyle.Render(truncate(n, full-7)))
	}
	head := strings.Join(headLines, "\n")

	if m.help {
		foot := strings.Join(chromeFooter(full, "", hk("?/esc", "uix.close_help").must()), "\n")
		bodyH := max(8, m.height-lipgloss.Height(head)-lipgloss.Height(foot)-2)
		card := renderHelpOverlay(i18n.T("slash.keys_title"), []helpSection{
			{title: i18n.T("uix.keys_nav"), items: []helpItem{
				{"↑↓", i18n.T("uix.move")},
				{"home/end", i18n.T("uix.move")},
				{"←/esc", i18n.T("uix.back")},
			}},
			{title: i18n.T("uix.keys_actions"), items: []helpItem{
				{"enter", i18n.T("uix.open_run")},
				{"→/tab", i18n.T("uix.options")},
				{"a-z", i18n.T("uix.type_search")},
				{"q", i18n.T("uix.quit")},
			}},
		}, full, bodyH)
		return head + "\n\n" + card + "\n" + foot
	}

	// Where the user is: omega › config › set language.
	var crumbs []string
	for _, l := range m.stack[1:] {
		crumbs = append(crumbs, l.title)
	}
	labelW := 0
	for _, it := range rows {
		labelW = max(labelW, lipgloss.Width(it.Label))
	}
	labelW = min(labelW+4, max(20, w/2))
	if compact {
		labelW = w - 2 // the label takes the line; the detail goes
	}
	// The group rules run as far as the rows under them (or the pane width in split view).
	ruleW := labelW
	if split {
		ruleW = w - 3
	} else {
		for _, it := range rows {
			if !compact {
				ruleW = max(ruleW, labelW+min(lipgloss.Width(it.Detail), max(10, w-labelW-6)))
			}
		}
		ruleW = min(ruleW, w-2)
	}
	var lines []string
	if len(crumbs) > 0 && m.filter == "" {
		lines = append(lines, "  "+faintStyle.Render(gl.Back+" ")+mutedStyle.Render(strings.Join(crumbs, faintStyle.Render("  "+gl.Crumb+"  "))), "")
	}
	cursorLine := 0
	group := ""
	for n, it := range rows {
		if it.Group != group {
			group = it.Group
			if len(lines) > 0 && lines[len(lines)-1] != "" {
				lines = append(lines, "")
			}
			if group != "" {
				lines = append(lines, "  "+panelHead(group, "", ruleW))
			}
		}
		mark := "  "
		switch {
		case len(it.Children) > 0:
			mark = " " + gl.Crumb
		case it.Ask != "":
			mark = " " + gl.Ellipsis
		case len(it.Options) > 0:
			mark = " +"
		}
		label := pad(truncate(it.Label, labelW-3)+mark, labelW)
		detail := ""
		if !compact {
			detail = truncate(it.Detail, max(10, w-labelW-6))
		}
		if n == *cursor {
			cursorLine = len(lines)
			rowLine := titleStyle.Render(label) + detail
			lines = append(lines, focusRow(true, titleStyle, rowLine, w))
		} else {
			lines = append(lines, "  "+cmdStyle.Render(label)+mutedStyle.Render(detail))
		}
	}
	if len(rows) == 0 {
		lines = append(lines, "  "+mutedStyle.Render(i18n.T("menu.no_match", m.filter)))
	}

	var curItem *MenuItem
	if *cursor >= 0 && *cursor < len(rows) {
		curItem = &rows[*cursor]
	}
	var hints []hint
	switch {
	case m.asking != nil:
		ask := "  " + titleStyle.Render(m.asking.Label) + "\n  " + mutedStyle.Render(m.asking.Ask+": ") + m.value + titleStyle.Render(gl.Cursor)
		foot := strings.Join(chromeFooter(full, "", hint{action: i18n.T("uix.type_value")}, hk("enter", "uix.run").must(), hk("esc", "uix.back").must()), "\n")
		gap := max(1, m.height-lipgloss.Height(head)-lipgloss.Height(ask)-lipgloss.Height(foot)-2)
		return head + "\n\n" + ask + strings.Repeat("\n", gap) + foot
	case m.filter != "":
		hints = []hint{hint{key: "/" + m.filter}.must(), hk("↑↓", "uix.move"), hk("enter", "uix.run").must(), hk("esc", "uix.clear").must()}
	case len(m.stack) > 1:
		hints = []hint{hk("↑↓", "uix.move"), hk("enter", "uix.open_run"), hk("←/esc", "uix.back").must(), hint{action: i18n.T("uix.type_search")}, hk("?", "uix.help")}
	default:
		hints = []hint{hk("↑↓", "uix.move"), hk("enter", "uix.open_run")}
		if curItem != nil && (len(curItem.Options) > 0 || len(curItem.Children) > 0) {
			hints = append(hints, hk("→", "uix.options"))
		}
		hints = append(hints, hint{action: i18n.T("uix.type_search")}, hk("?", "uix.help"), hk("q", "uix.quit").must())
	}
	if search {
		var visible []hint
		for _, h := range hints {
			if h.action == i18n.T("uix.type_search") || (m.filter != "" && h.key == "/"+m.filter) {
				continue
			}
			visible = append(visible, h)
		}
		hints = visible
	}
	keyLine := strings.Join(chromeFooter(full, "", hints...), "\n")
	// The whole description of the row under the cursor, when not in split preview.
	if !split && curItem != nil {
		if d := curItem.Detail; d != "" && (compact || lipgloss.Width(d) > max(10, w-labelW-6)) {
			var desc []string
			for i, l := range wrapText(d, max(10, full-4)) {
				if i == 2 {
					break
				}
				desc = append(desc, "  "+mutedStyle.Render(l))
			}
			keyLine = strings.Join(desc, "\n") + "\n" + keyLine
		}
	}

	// Keep the highlighted row on screen when the list is taller than the
	// terminal, and say what is out of sight.
	room := max(3, m.height-lipgloss.Height(head)-lipgloss.Height(keyLine))
	if m.height <= 0 {
		room = len(lines)
	}
	if len(lines) > room {
		start := min(max(0, cursorLine-room/2), len(lines)-room)
		end := start + room
		view := append([]string(nil), lines[start:end]...)
		if start > 0 {
			view[0] = "  " + moreAbove(start+1)
		}
		if end < len(lines) {
			view[len(view)-1] = "  " + moreBelow(len(lines)-end+1)
		}
		lines = view
	}
	for m.height > 0 && len(lines) < room {
		lines = append(lines, "")
	}
	if split {
		pane := m.previewPane(curItem, paneW, len(lines))
		sep := faintStyle.Render(gl.VBar)
		joined := make([]string, len(lines))
		for i := range lines {
			r := ""
			if i < len(pane) {
				r = pane[i]
			}
			joined[i] = fit(lines[i], listW) + " " + sep + " " + fit(r, paneW)
		}
		lines = joined
	}
	return head + "\n" + strings.Join(lines, "\n") + "\n" + keyLine
}

// RunMenu shows the home screen and returns the command line of the row
// the user started. ok is false when they left without starting anything.
func RunMenu(info MenuInfo, items []MenuItem) (args []string, ok bool, err error) {
	// Resolve the background query first: its reply would arrive as Esc,
	// and Esc on the top level leaves the home screen.
	lipgloss.HasDarkBackground()
	defer watchStats()()
	m := newMenu(info, items)
	opts := []tea.ProgramOption{tea.WithAltScreen()}
	if mouseWanted() {
		opts = append(opts, tea.WithMouseCellMotion())
	}
	final, err := tea.NewProgram(m, opts...).Run()
	if err != nil {
		return nil, false, err
	}
	fm := final.(*menuModel)
	return fm.picked, fm.started, nil
}
