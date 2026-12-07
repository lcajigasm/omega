package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/i18n"
)

func samplePreflightItems() []PreflightItem {
	return []PreflightItem{
		{
			ID: "fda@term", Group: "Terminal", Name: "Full Disk Access",
			State: PreflightMissing, Required: true, Fixable: true,
			Holder: "Terminal", Why: "Reads Mail and Safari caches.", How: "Open System Settings.",
		},
		{
			ID: "ae@term", Group: "Terminal", Name: "Automation → System Events",
			State: PreflightOK, Required: true, Fixable: false,
			Holder: "Terminal", Why: "Lists login items.", How: "Ready.",
		},
		{
			ID: "sys:sudo", Group: "System and setup", Name: "Administrator (sudo)",
			State: PreflightOK, StateStr: "will prompt once", Required: false,
			Why: "Updates need sudo.", How: "Ready.",
		},
	}
}

func TestPreflightRendersAcrossWidthsAndHelp(t *testing.T) {
	stableLook(t)
	i18n.Init("en")
	m := newPreflightModel(PreflightInfo{Version: "v0.39.0"}, samplePreflightItems())
	if m.cursor != 0 {
		t.Fatalf("expected cursor on first missing item, got %d", m.cursor)
	}
	for _, w := range []int{60, 80, 120} {
		m.width, m.height = w, 24
		out := stripANSI(m.View())
		if !strings.Contains(out, "MAGIC") || !strings.Contains(out, "Full Disk Access") {
			t.Errorf("width %d missing expected content:\n%s", w, out)
		}
		for i, line := range strings.Split(out, "\n") {
			if len([]rune(line)) > w+2 {
				t.Errorf("width %d line %d too wide (%d): %q", w, i, len([]rune(line)), line)
			}
		}
	}
	// Help overlay opens and closes cleanly.
	m.width, m.height = 100, 24
	m.Update(runeKey('?'))
	if !m.help || !strings.Contains(stripANSI(m.View()), "Keyboard shortcuts") {
		t.Fatalf("expected help overlay:\n%s", stripANSI(m.View()))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.help {
		t.Fatal("esc should close help overlay")
	}
}

func TestPreflightFixRecheckAndLaunch(t *testing.T) {
	stableLook(t)
	i18n.Init("en")
	items := samplePreflightItems()
	fixed := false
	info := PreflightInfo{
		Fix: func(it PreflightItem) (string, []PreflightItem, error) {
			fixed = true
			items[0].State = PreflightOK
			items[0].Fixable = false
			return "Granted.", items, nil
		},
		Recheck: func() []PreflightItem { return items },
	}
	m := newPreflightModel(info, items)
	m.width, m.height = 100, 24

	// Press 'f' to grant the missing permission.
	m.Update(runeKey('f'))
	if !fixed || !m.allReady() {
		t.Fatalf("expected Fix to grant permission: fixed=%v ready=%v", fixed, m.allReady())
	}

	// Now Enter launches omega magic.
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.proceed || !m.done || cmd == nil {
		t.Fatalf("expected enter when ready to launch: proceed=%v done=%v", m.proceed, m.done)
	}
}

func TestPreflightInteractiveSecretOpenResetFixAllAndPoll(t *testing.T) {
	stableLook(t)
	i18n.Init("en")
	items := []PreflightItem{
		{
			ID: "fda@term", Group: "Terminal", Name: "Full Disk Access",
			State: PreflightMissing, Required: true, Fixable: true, CanOpen: true, CanReset: true,
			Holder: "Terminal", Path: "/System/Applications/Utilities/Terminal.app",
			Why: "Reads Mail and Safari caches.", How: "Open System Settings.",
		},
		{
			ID: "sys:provider", Group: "System and setup", Name: "AI provider (Anthropic)",
			State: PreflightMissing, Required: true, Fixable: true, CanOpen: true, PromptSecret: true,
			SecretHint: "Anthropic API key", Why: "Runs audit.", How: "Paste key.",
		},
		{
			ID: "sys:sudo", Group: "System and setup", Name: "Administrator (sudo)",
			State: PreflightOK, Required: false,
		},
	}

	var openedID, resetID, savedSecret string
	fixAllCalled := false
	info := PreflightInfo{
		Open: func(it PreflightItem) (string, error) {
			openedID = it.ID
			return "Opened Settings.", nil
		},
		Reset: func(it PreflightItem) (string, []PreflightItem, error) {
			resetID = it.ID
			return "Reset done.", items, nil
		},
		SaveSecret: func(it PreflightItem, secret string) (string, []PreflightItem, error) {
			savedSecret = secret
			items[1].State = PreflightOK
			items[1].Fixable = false
			items[1].PromptSecret = false
			return "Key saved.", items, nil
		},
		FixAll: func() (string, []PreflightItem, string, error) {
			fixAllCalled = true
			return "Opened Full Disk Access.", items, "fda@term", nil
		},
		Recheck: func() []PreflightItem { return items },
	}
	m := newPreflightModel(info, items)
	m.width, m.height = 110, 26

	// Pressing Enter on non-fixable sudo item while required items are missing
	// must NOT launch the suite; it should jump to an unready required item.
	m.cursor = 2
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.proceed || m.done {
		t.Fatal("enter on non-fixable item must not launch suite when required permissions are missing")
	}
	if m.cursor == 2 {
		t.Fatal("expected cursor to jump to an unready required item")
	}

	// Open ('o') and Reset ('x') on Full Disk Access.
	m.cursor = 0
	m.Update(runeKey('o'))
	if openedID != "fda@term" {
		t.Fatalf("expected Open on fda@term, got %q", openedID)
	}
	m.Update(runeKey('x'))
	if resetID != "fda@term" {
		t.Fatalf("expected Reset on fda@term, got %q", resetID)
	}

	// FixAll ('a').
	m.Update(runeKey('a'))
	if !fixAllCalled {
		t.Fatal("expected FixAll to be called on 'a'")
	}

	// Inline secret input on AI provider.
	m.cursor = 1
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.entering {
		t.Fatal("expected inline secret entry mode")
	}
	if view := stripANSI(m.View()); !strings.Contains(view, "Anthropic API key") {
		t.Fatalf("expected secret prompt in view:\n%s", view)
	}
	for _, r := range "sk-ant-123" {
		m.Update(runeKey(r))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.entering || savedSecret != "sk-ant-123" {
		t.Fatalf("expected secret saved, entering=%v secret=%q", m.entering, savedSecret)
	}
	if items[1].State != PreflightOK {
		t.Fatal("expected provider to be OK after saving key")
	}

	// Live poll updates state automatically when FDA is granted externally.
	items[0].State = PreflightOK
	m.Update(preflightPollResultMsg{items: items})
	if !m.allReady() {
		t.Fatal("expected allReady after live poll detected FDA grant")
	}
}

func TestPlanReviewFilterMagicBadgeAndCollapseEnter(t *testing.T) {
	stableLook(t)
	i18n.Init("en")
	acts := []agent.PlannedAction{
		{ID: "a", Category: "Cleanup", Title: "Clear Homebrew cache", Why: "Holds old tarballs", What: "Deletes cache", Risk: "normal", Bytes: 2 << 30, Recommended: true},
		{ID: "b", Category: "Docker", Title: "Prune unused volumes", Why: "Orphan volumes", What: "Deletes volumes", Risk: "dangerous", Bytes: 4 << 30, Recommended: false},
	}
	m := newReviewModel(PlanReviewInfo{Version: "v0.39.0", Magic: true}, acts)
	m.width, m.height = 110, 26

	view := stripANSI(m.View())
	if !strings.Contains(view, "MAGIC") {
		t.Fatalf("expected MAGIC badge:\n%s", view)
	}

	// Filter with '/' for "docker".
	m.Update(runeKey('/'))
	for _, r := range "docker" {
		m.Update(runeKey(r))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.rows()) != 2 { // 1 group header + 1 action
		t.Fatalf("expected 2 filtered rows, got %d", len(m.rows()))
	}

	// Clear filter with esc and cycle '!' to high risk.
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.filter != "" {
		t.Fatalf("expected filter cleared, got %q", m.filter)
	}
	m.Update(runeKey('!')) // recommended
	m.Update(runeKey('!')) // high risk
	if m.filterMode != 2 || len(m.rows()) != 2 {
		t.Fatalf("expected high-risk filter mode with 2 rows, mode=%d rows=%d", m.filterMode, len(m.rows()))
	}

	// Collapse group then press Enter: should expand, not confirm.
	m.Update(runeKey('h'))
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.confirming {
		t.Fatal("enter on collapsed group must expand it instead of confirming")
	}
}

func TestSearchAndPickerAllowSpaceAndCancelClick(t *testing.T) {
	i18n.Init("en")
	m := testModel(t)
	m.searchOn = true
	m.handleSearchKey(runeKey('a'))
	m.handleSearchKey(tea.KeyMsg{Type: tea.KeySpace})
	m.handleSearchKey(runeKey('b'))
	if m.searchQ != "a b" {
		t.Fatalf("search query = %q, want %q", m.searchQ, "a b")
	}
	m.handleSearchKey(tea.KeyMsg{Type: tea.KeyCtrlU})
	if m.searchQ != "" {
		t.Fatalf("ctrl+u did not clear search: %q", m.searchQ)
	}

	p := NewPicker("Pick", []Option{{ID: "a", Label: "alpha beta"}, {ID: "b", Label: "gamma"}}, false)
	p.HandleKey(runeKey('a'))
	p.HandleKey(tea.KeyMsg{Type: tea.KeySpace})
	p.HandleKey(runeKey('b'))
	if p.filter != "a b" {
		t.Fatalf("picker filter = %q, want %q", p.filter, "a b")
	}

	// Clicking the trailing "esc cancel" region cancels instead of confirming.
	p2 := NewPicker("Pick", []Option{{ID: "a", Label: "One"}}, false)
	_, lines := p2.layout(70)
	keyY := len(lines) // 1-based due to top border
	done, cancelled := p2.Click(60, keyY, 70)
	if !done || !cancelled {
		t.Fatalf("clicking esc hint: done=%v cancelled=%v, want true, true", done, cancelled)
	}
}
