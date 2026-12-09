package ui

import (
	"os"

	"github.com/charmbracelet/lipgloss"
)

// The palette: every colour the interface uses, for light and dark
// backgrounds. Nothing else in the package names a colour.
var (
	accent    = lipgloss.AdaptiveColor{Light: "#5B4CE6", Dark: "#A78BFA"}
	accentDim = lipgloss.AdaptiveColor{Light: "#A8A2E8", Dark: "#524B85"}
	// ultraHue marks omega ultra: a warmer colour than the everyday accent.
	ultraHue = lipgloss.AdaptiveColor{Light: "#C2410C", Dark: "#FB923C"}
	// magicHue marks omega magic: a crisp teal-emerald accent.
	magicHue  = lipgloss.AdaptiveColor{Light: "#0D9488", Dark: "#2DD4BF"}
	infoColor = lipgloss.AdaptiveColor{Light: "#0369A1", Dark: "#38BDF8"}
	badgeFg   = lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#11131C"}
	barBg     = lipgloss.AdaptiveColor{Light: "#F1F0FB", Dark: "#181A26"}
	activeBg  = lipgloss.AdaptiveColor{Light: "#E8E5FC", Dark: "#26233E"}
	keyBg     = lipgloss.AdaptiveColor{Light: "#E2E4EE", Dark: "#2A2E42"}
	pillBg    = lipgloss.AdaptiveColor{Light: "#E5E7EB", Dark: "#262A3B"}
	okBg      = lipgloss.AdaptiveColor{Light: "#DCFCE7", Dark: "#143524"}
	warnBg    = lipgloss.AdaptiveColor{Light: "#FEF3C7", Dark: "#3B2A12"}
	errBg     = lipgloss.AdaptiveColor{Light: "#FEE2E2", Dark: "#3C1A1E"}
	infoBg    = lipgloss.AdaptiveColor{Light: "#E0F2FE", Dark: "#132E42"}
	bright    = lipgloss.AdaptiveColor{Light: "#1E1B4B", Dark: "#F8FAFC"}
	muted     = lipgloss.AdaptiveColor{Light: "#64748B", Dark: "#94A3B8"}
	faint     = lipgloss.AdaptiveColor{Light: "#94A3B8", Dark: "#5B6378"}
	okColor   = lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#4ADE80"}
	errColor  = lipgloss.AdaptiveColor{Light: "#B91C1C", Dark: "#F87171"}
	warnColor = lipgloss.AdaptiveColor{Light: "#B45309", Dark: "#FBBF24"}
)

// styles is every text style, built on one renderer: the terminal's for the
// interface, the output's own for a report written to a file or a buffer.
type styles struct {
	title     lipgloss.Style // bold accent: headings, the brand, pointers
	accent    lipgloss.Style // accent without bold: bars, the mascot
	dim       lipgloss.Style // the dimmed accent: a blinking dot, rules
	magic     lipgloss.Style // bold magic teal: magic headings and highlights
	info      lipgloss.Style // informational sky accent
	muted     lipgloss.Style // secondary text, and hints
	faint     lipgloss.Style // decoration only: rules, column labels
	ok        lipgloss.Style
	err       lipgloss.Style
	warn      lipgloss.Style // bold: needs attention
	warnPlain lipgloss.Style // the warning colour without bold
	bold      lipgloss.Style // commands, names, primary labels
	hintKey   lipgloss.Style // the key of a hint: crisp keycap badge
	activeRow lipgloss.Style // subtle highlight behind the focused list row
	bar       lipgloss.Style // full-width elevated header surface
	brandTag  lipgloss.Style // Ω omega brand pill in the top bar
	pill      lipgloss.Style // neutral status/tag pill
	okTag     lipgloss.Style // semantic green status chip
	warnTag   lipgloss.Style // semantic amber status chip
	errTag    lipgloss.Style // semantic red status chip
	infoTag   lipgloss.Style // semantic sky status chip
	ultraTag  lipgloss.Style // ULTRA badge
	magicTag  lipgloss.Style // MAGIC badge

	shimBright, shimMid, shimDim lipgloss.Style // the shimmer of the thinking line
}

func newStyles(re *lipgloss.Renderer) styles {
	return styles{
		title:      re.NewStyle().Bold(true).Foreground(accent),
		accent:     re.NewStyle().Foreground(accent),
		dim:        re.NewStyle().Foreground(accentDim),
		magic:      re.NewStyle().Bold(true).Foreground(magicHue),
		info:       re.NewStyle().Foreground(infoColor),
		muted:      re.NewStyle().Foreground(muted),
		faint:      re.NewStyle().Foreground(faint),
		ok:         re.NewStyle().Foreground(okColor),
		err:        re.NewStyle().Foreground(errColor),
		warn:       re.NewStyle().Foreground(warnColor).Bold(true),
		warnPlain:  re.NewStyle().Foreground(warnColor),
		bold:       re.NewStyle().Bold(true).Foreground(bright),
		hintKey:    re.NewStyle().Bold(true).Foreground(bright).Background(keyBg),
		activeRow:  re.NewStyle().Background(activeBg),
		bar:        re.NewStyle().Background(barBg),
		brandTag:   re.NewStyle().Bold(true).Foreground(badgeFg).Background(accent),
		pill:       re.NewStyle().Foreground(bright).Background(pillBg).Padding(0, 1),
		okTag:      re.NewStyle().Bold(true).Foreground(okColor).Background(okBg),
		warnTag:    re.NewStyle().Bold(true).Foreground(warnColor).Background(warnBg),
		errTag:     re.NewStyle().Bold(true).Foreground(errColor).Background(errBg),
		infoTag:    re.NewStyle().Foreground(infoColor).Background(infoBg),
		ultraTag:   re.NewStyle().Bold(true).Foreground(badgeFg).Background(ultraHue),
		magicTag:   re.NewStyle().Bold(true).Foreground(badgeFg).Background(magicHue),
		shimBright: re.NewStyle().Bold(true).Foreground(bright),
		shimMid:    re.NewStyle().Foreground(accent),
		shimDim:    re.NewStyle().Foreground(accentDim),
	}
}

// th is the interface's set, on the terminal's renderer.
var th = newStyles(lipgloss.DefaultRenderer())

// The names the screens use.
var (
	titleStyle     = th.title
	accentStyle    = th.accent
	dimStyle       = th.dim
	magicStyle     = th.magic
	infoStyle      = th.info
	mutedStyle     = th.muted
	faintStyle     = th.faint
	okStyle        = th.ok
	errStyle       = th.err
	warnStyle      = th.warn
	warnPlainStyle = th.warnPlain
	cmdStyle       = th.bold
	hintKeyStyle   = th.hintKey
	activeRowStyle = th.activeRow
	barStyle       = th.bar
	brandBadge     = th.brandTag
	pillStyle      = th.pill
	okChipStyle    = th.okTag
	warnChipStyle  = th.warnTag
	errChipStyle   = th.errTag
	infoChipStyle  = th.infoTag
	// ultraBadge is the ULTRA tag of omega ultra's top bar.
	ultraBadge = th.ultraTag
	// magicBadge is the MAGIC tag of omega magic's top bar.
	magicBadge = th.magicTag
)

// Framed styles: cards, boxes and the input. applyBorder builds them, so
// the ASCII set can swap the frame.
var (
	cardStyle        lipgloss.Style // a card: the picker, the help, the panel
	magicCardStyle   lipgloss.Style // a card accented for omega magic
	confirmStyle     lipgloss.Style // an approval of a normal command
	confirmWarnStyle lipgloss.Style // an approval of a dangerous command, or password
	confirmErrStyle  lipgloss.Style // a blocked command, or wrong password
	inputStyle       lipgloss.Style // active text input box
	welcomeStyle     lipgloss.Style
)

func init() { applyBorder(border()) }

func applyBorder(b lipgloss.Border) {
	cardStyle = lipgloss.NewStyle().Border(b).BorderForeground(accentDim).Padding(0, 1)
	magicCardStyle = lipgloss.NewStyle().Border(b).BorderForeground(magicHue).Padding(0, 1)
	confirmStyle = lipgloss.NewStyle().Border(b).BorderForeground(accent).Padding(0, 1)
	confirmWarnStyle = lipgloss.NewStyle().Border(b).BorderForeground(warnColor).Padding(0, 1)
	confirmErrStyle = lipgloss.NewStyle().Border(b).BorderForeground(errColor).Padding(0, 1)
	inputStyle = lipgloss.NewStyle().Border(b).BorderForeground(accent).Padding(0, 1)
	welcomeStyle = lipgloss.NewStyle().Border(b).BorderForeground(accentDim).Padding(0, 2)
}

// reducedMotion is true when the user asked for less animation
// (OMEGA_REDUCED_MOTION=1) or for no colour (NO_COLOR): the spinner stands
// still, the thinking line does not shimmer and the mascot does not move.
func reducedMotion() bool {
	if v := os.Getenv("OMEGA_REDUCED_MOTION"); v != "" && v != "0" {
		return true
	}
	return os.Getenv("NO_COLOR") != ""
}

// compactWidth is the width below which screens drop borders and label
// columns so nothing runs off the right edge.
const compactWidth = 50
