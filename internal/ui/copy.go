package ui

import (
	"os"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/aymanbagabas/go-osc52/v2"
	"github.com/charmbracelet/lipgloss"

	"github.com/lcajigasm/omega/internal/i18n"
)

// sanitize strips control characters, bidirectional control codes, ANSI
// escape sequences, and non-printable Unicode from text before writing it
// to the clipboard or sending OSC52 sequences.
func sanitize(text string) string {
	var out []rune
	inEscape := false
	for _, r := range text {
		switch {
		case r == '\x1b':
			inEscape = true
		case inEscape:
			if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
				inEscape = false
			}
		case r < '\x20' && r != '\t' && r != '\n' && r != '\r':
			out = append(out, '?')
		case r == '\x7f':
			out = append(out, '?')
		case r >= 0x200E && r <= 0x200F: // LRM, RLM
			out = append(out, '?')
		case r >= 0x202A && r <= 0x202E: // Bidi controls
			out = append(out, '?')
		case r >= 0xFFF0 && r <= 0xFFFF: // Non-characters
			out = append(out, '?')
		default:
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		return text
	}
	return string(out)
}

var copyClipboard = writeClipboard

// writeClipboard copies text with OSC 52 (so a remote terminal receives it)
// and with the OS clipboard when one is available. Either path is enough.
func writeClipboard(text string) error {
	text = sanitize(text)
	oscErr := writeOSC52(text)
	clipErr := clipboard.WriteAll(text)
	if oscErr == nil || clipErr == nil {
		return nil
	}
	return clipErr
}

func writeOSC52(text string) error {
	seq := osc52.New(text)
	f, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if err != nil {
		_, err = seq.WriteTo(os.Stdout)
		return err
	}
	defer f.Close()
	_, err = seq.WriteTo(f)
	return err
}

func (m *model) toolIndexes() []int {
	var idx []int
	for i, e := range m.entries {
		if e.kind == enTool {
			idx = append(idx, i)
		}
	}
	return idx
}

func (m *model) focusedEntry() *entry {
	if m.focus < 0 || m.focus >= len(m.entries) {
		return nil
	}
	e := m.entries[m.focus]
	if e.kind != enTool {
		return nil
	}
	return e
}

// focusedText is what ctrl+y copies: the tool's output, or the reason it
// was denied.
func (m *model) focusedText() (string, bool) {
	e := m.focusedEntry()
	if e == nil {
		return "", false
	}
	if e.denied != "" {
		return e.denied, true
	}
	if len(e.output) == 0 {
		return "", false
	}
	return strings.Join(e.output, "\n"), true
}

func (m *model) moveFocus(delta int) {
	idx := m.toolIndexes()
	if len(idx) == 0 {
		return
	}
	pos := 0
	found := false
	for i, at := range idx {
		if at == m.focus {
			pos = i
			found = true
		}
	}
	if !found {
		if delta < 0 {
			pos = len(idx) - 1
		}
	} else {
		pos += delta
		if pos < 0 {
			pos = 0
		}
		if pos >= len(idx) {
			pos = len(idx) - 1
		}
	}
	m.focus = idx[pos]
	m.refresh()
	m.scrollToFocus()
}

// scrollToFocus brings the focused tool card into the viewport when it lies
// above or below the visible lines.
func (m *model) scrollToFocus() {
	if !m.ready || m.focus < 0 || m.focus >= len(m.tparts) {
		return
	}
	row := 0
	for i := 0; i < m.focus; i++ {
		row += strings.Count(m.tparts[i], "\n") + 2
	}
	if row < m.vp.YOffset || row >= m.vp.YOffset+m.vp.Height {
		m.vp.SetYOffset(max(0, row-2))
	}
}

func (m *model) copyFocused() {
	text, ok := m.focusedText()
	if !ok {
		m.note(mutedStyle.Render(i18n.T("ui.copy_empty")), lipgloss.NewStyle())
		m.refresh()
		return
	}
	if err := copyClipboard(text); err != nil {
		m.note(errStyle.Render(gl.Error+" ")+mutedStyle.Render(i18n.T("ui.copy_failed")), lipgloss.NewStyle())
		m.refresh()
		return
	}
	m.note(okStyle.Render(gl.Check+" ")+mutedStyle.Render(i18n.T("ui.copied")), lipgloss.NewStyle())
	m.refresh()
}
