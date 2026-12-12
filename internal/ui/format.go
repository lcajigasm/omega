package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/lcajigasm/omega/internal/display"
	"github.com/lcajigasm/omega/internal/i18n"
)

func toolLabel(tool, command string) (string, string) {
	name, arg := "Bash", command
	switch {
	case strings.HasPrefix(tool, "run_step:"):
		name, arg = "Step", strings.TrimPrefix(tool, "run_step:")
	case tool == "disk_usage":
		name = "Disk"
		if i, j := strings.Index(command, "'"), strings.LastIndex(command, "'"); i >= 0 && j > i {
			arg = command[i+1 : j]
		}
	case tool == "read_file":
		name = "Read"
	case tool == "write_file":
		name = "Write"
	case tool == "system_info":
		name, arg = "System", ""
	case tool == "remember":
		name = "Remember"
	case tool == "web_search":
		name = "Search"
	case tool == "fetch_url":
		name = "Fetch"
	case tool == "mac_inventory":
		name, arg = "Mac", strings.TrimSpace(strings.TrimPrefix(command, "mac_inventory"))
	case tool == "mac_change":
		name = "Change"
	case tool == "mac_policy":
		name = "Rule"
	case tool == "dev_inventory":
		name, arg = "Dev", ""
	case tool == "dev_install":
		name = "Install"
	case tool == "dev_activate":
		name = "Activate"
	case tool == "mac_history":
		name, arg = "History", "mac"
	case tool == "mac_undo":
		name = "Undo"
	case tool == "run_history":
		name, arg = "History", strings.TrimSpace(strings.TrimPrefix(command, "run_history"))
	case tool == "notes":
		name = "Notes"
	case tool == "omega_settings":
		name = "Settings"
	case tool == "omega_doctor":
		name, arg = "Doctor", ""
	case tool == "model_ranking":
		name, arg = "Models", ""
	case tool == "plan_actions":
		name = "Plan"
	case tool == "deep_scan":
		name, arg = "Scan", ""
	case tool == "deep_inspect":
		name = "Inspect"
	case tool == "deep_clean":
		name = "Remove"
	case tool == "omega_cmd":
		name = "omega"
		arg = strings.TrimPrefix(command, "omega ")
	}
	arg = display.SafePath(homeTilde(arg))
	return name, arg
}

// ToolLabel names a tool call the way the interface shows it: a short name
// and its argument. The desktop app uses the same names as the terminal.
func ToolLabel(tool, command string) (name, arg string) { return toolLabel(tool, command) }

// homeTilde shortens paths under the home directory to ~.
func homeTilde(s string) string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return strings.ReplaceAll(s, home, "~")
	}
	return s
}

func humanTokens(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 1000:
		return fmt.Sprintf("%.1fk", float64(n)/1e3)
	}
	return fmt.Sprintf("%d", n)
}

func humanDuration(d time.Duration) string {
	d = d.Round(time.Second)
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
}

// Bytes writes a size the way people read it: 812 B, 34 KB, 512 MB, 3.4 GB,
// with the decimal comma of the languages that use one (3,4 GB). It is the
// one size formatter of the interface and of the reports.
func Bytes(n int64) string {
	var s string
	switch {
	case n >= 1<<40:
		s = fmt.Sprintf("%.1f TB", float64(n)/(1<<40))
	case n >= 1<<30:
		s = fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		s = fmt.Sprintf("%.0f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		s = fmt.Sprintf("%.0f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
	if decimalComma() {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s
}

// decimalComma reports whether the active language writes 3,4 for 3.4.
func decimalComma() bool {
	switch i18n.Lang() {
	case "es", "fr", "de", "pt":
		return true
	}
	return false
}

// Duration writes how long something took: 4s, 1m05s.
func Duration(d time.Duration) string { return humanDuration(d) }

func (m *model) costText() string {
	if !m.stats.CostKnown {
		return ""
	}
	return FormatCost(m.stats.Cost)
}

// FormatCost writes a session's cost the same way on every screen: four
// decimals for the cents a cheap model costs, two from ten cents up.
func FormatCost(c float64) string {
	if c < 0.10 {
		return fmt.Sprintf("$%.4f", c)
	}
	return fmt.Sprintf("$%.2f", c)
}

func firstSentence(s string) string {
	if i := strings.Index(s, ". "); i > 0 {
		return s[:i+1]
	}
	return s
}

func tail(lines []string, n int) []string {
	if len(lines) <= n {
		return lines
	}
	return lines[len(lines)-n:]
}

// truncate cuts s to n terminal columns, ending in "…". It counts what the
// terminal shows: a wide character takes two columns, colour takes none.
func truncate(s string, n int) string {
	if n < 10 {
		n = 10
	}
	if ansi.StringWidth(s) <= n {
		return s
	}
	return ansi.Truncate(s, n, gl.Ellipsis)
}

// truncateANSI cuts a coloured line to n columns without an ellipsis.
func truncateANSI(s string, n int) string {
	if lipgloss.Width(s) <= n {
		return s
	}
	return lipgloss.NewStyle().MaxWidth(n).Render(s)
}

// summaryLine is the closing line of a session: time, tokens and, when it
// is known, the cost. Nothing is left dangling when the cost is not known.
func summaryLine(elapsed time.Duration, tokens int64, cost string) string {
	parts := []string{i18n.T("ui.summary_time", humanDuration(elapsed))}
	if tokens > 0 {
		parts = append(parts, i18n.T("ui.summary_tokens", humanTokens(tokens)))
	}
	if cost != "" {
		parts = append(parts, cost)
	}
	return strings.Join(parts, " "+gl.Sep+" ")
}

// helpItem is one shortcut entry for a screen's ? overlay.
type helpItem struct {
	key, desc string
}

// helpSection groups related shortcuts under a heading in a ? overlay.
type helpSection struct {
	title string
	items []helpItem
}

// renderHelpOverlay renders a framed keyboard-shortcuts card centered to fit
// within w×h columns and rows.
func renderHelpOverlay(title string, sections []helpSection, w, h int) string {
	cw := min(max(36, w-6), 86)
	if w < compactWidth {
		cw = max(20, w-2)
	}
	inner := cw - 4
	if w < compactWidth {
		inner = cw
	}
	var lines []string
	lines = append(lines, brandBadge.Render(" "+gl.Brand+" ")+"  "+titleStyle.Render(title))
	lines = append(lines, faintStyle.Render(strings.Repeat(gl.Rule, max(10, inner))))
	for _, sec := range sections {
		if len(sec.items) == 0 {
			continue
		}
		lines = append(lines, "", titleStyle.Render(strings.ToUpper(sec.title)))
		keyW := 0
		for _, it := range sec.items {
			keyW = max(keyW, lipgloss.Width(keyLabel(it.key)))
		}
		keyW = min(max(keyW, 10), max(12, inner/3))
		for _, it := range sec.items {
			k := pad(keyLabel(it.key), keyW)
			d := truncate(it.desc, max(10, inner-keyW-4))
			lines = append(lines, "  "+hintKeyStyle.Render(k)+"  "+mutedStyle.Render(d))
		}
	}
	lines = append(lines, "", faintStyle.Render(strings.Repeat(gl.Rule, max(10, inner))), cardHints(inner, hk("?/esc", "uix.close_help").must()))
	maxBody := max(6, h-6)
	if len(lines) > maxBody {
		lines = append(lines[:maxBody-1], lines[len(lines)-1])
	}
	body := strings.Join(lines, "\n")
	if w < compactWidth {
		return body
	}
	return lipgloss.Place(w, max(h, lipgloss.Height(body)+2), lipgloss.Center, lipgloss.Center, cardStyle.Width(cw).Render(body))
}

// markdownStyle is glamour's style for the background. Colour itself
// follows the terminal through WithColorProfile: with NO_COLOR or piped
// output the same layout is drawn without escapes.
func markdownStyle(style string) glamour.TermRendererOption {
	return glamour.WithStandardStyle(style)
}

// flow lays styled parts out on as many lines of width w as they need,
// joined by sep, instead of cutting the line at the edge. A part wider than
// w is cut on its own line.
func flow(parts []string, sep string, w int) []string {
	var out []string
	line := ""
	for _, p := range parts {
		switch {
		case line == "":
			line = p
		case lipgloss.Width(line)+lipgloss.Width(sep)+lipgloss.Width(p) <= w:
			line += sep + p
		default:
			out = append(out, truncateANSI(line, w))
			line = p
		}
	}
	if line != "" {
		out = append(out, truncateANSI(line, w))
	}
	return out
}
