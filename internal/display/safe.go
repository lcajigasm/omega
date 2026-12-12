// Package display neutralizes hostile text before it reaches terminals,
// JSON consumers, or MCP clients (ANSI/OSC escapes, control characters,
// bidirectional overrides).
package display

import "strings"

// SafeText strips or replaces content that can spoof terminals or mislead
// readers: ANSI and OSC escapes, C0/C1 controls (except tab, LF, CR),
// bidi control characters, and non-characters.
func SafeText(text string) string {
	if text == "" {
		return text
	}
	var out []rune
	out = make([]rune, 0, len(text))
	inEscape := false
	osc := false
	for _, r := range text {
		switch {
		case r == '\x1b':
			inEscape = true
			osc = false
		case inEscape:
			if osc {
				if r == '\x07' || r == '\x9c' { // BEL or ST (CSI)
					inEscape, osc = false, false
				} else if r == '\\' { // ESC \ string terminator
					inEscape, osc = false, false
				}
				continue
			}
			if r == ']' {
				osc = true
				continue
			}
			// CSI, DCS, etc.: end on final byte of a sequence.
			if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '@' && r <= '~') {
				inEscape = false
			}
		case r < '\x20' && r != '\t' && r != '\n' && r != '\r':
			out = append(out, '?')
		case r == '\x7f':
			out = append(out, '?')
		case r >= 0x80 && r <= 0x9f: // C1 controls
			out = append(out, '?')
		case r >= 0x200E && r <= 0x200F: // LRM, RLM
			out = append(out, '?')
		case r >= 0x202A && r <= 0x202E: // bidi embedding/overrides
			out = append(out, '?')
		case r >= 0x2066 && r <= 0x2069: // isolates
			out = append(out, '?')
		case r >= 0xFFF0 && r <= 0xFFFF:
			out = append(out, '?')
		default:
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		return ""
	}
	return string(out)
}

// SafePath is SafeText with newlines folded to '?' for single-line labels.
func SafePath(path string) string {
	s := SafeText(path)
	if strings.IndexByte(s, '\n') < 0 && strings.IndexByte(s, '\r') < 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			b.WriteByte('?')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
