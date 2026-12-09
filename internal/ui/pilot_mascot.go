package ui

import (
	"math"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/lcajigasm/omega/internal/i18n"
)

// ---------- the mascot ----------

// Moods of the mascot.
const (
	moodIdle = iota
	moodWork
	moodThink
	moodOops
	moodHappy
	moodSad
	moodStop
)

// The mark is drawn on a small canvas of cells, each with its own colour:
// the body core, a soft edge halo, the glint, the meter, and HUD chrome.
const (
	inkNone = iota
	inkBody
	inkEdge     // soft halo around the arc
	inkGlint    // the head of the glint
	inkGlintMid // its trail
	inkFace     // the readout meter
	inkChrome   // corner brackets and hairlines
	inkBlush
	inkSpark // the status label above the mark
	inkJoy   // success mark
	inkGold
	inkAlarm // a failure: the "!" and edge flash
	inkTear
)

type cell struct {
	r   rune
	ink int
}

type canvas struct {
	w, h  int
	cells [][]cell
}

func newCanvas(w, h int) *canvas {
	c := &canvas{w: w, h: h, cells: make([][]cell, h)}
	for y := range c.cells {
		c.cells[y] = make([]cell, w)
		for x := range c.cells[y] {
			c.cells[y][x] = cell{r: ' '}
		}
	}
	return c
}

// put writes s from (x, y); spaces in s leave the canvas as it was.
func (c *canvas) put(x, y int, s string, ink int) {
	if y < 0 || y >= c.h {
		return
	}
	for _, r := range s {
		if x >= 0 && x < c.w && r != ' ' {
			c.cells[y][x] = cell{r: r, ink: ink}
		}
		x++
	}
}

// erase blanks n cells from (x, y).
func (c *canvas) erase(x, y, n int) {
	if y < 0 || y >= c.h {
		return
	}
	for i := x; i < x+n && i < c.w; i++ {
		if i >= 0 {
			c.cells[y][i] = cell{r: ' '}
		}
	}
}

// lines renders the canvas, one style per run of cells of the same ink.
func (c *canvas) lines(body lipgloss.Style) []string {
	style := func(ink int) lipgloss.Style {
		switch ink {
		case inkBody:
			return body
		case inkEdge:
			return dimStyle
		case inkGlint:
			return th.shimBright
		case inkGlintMid:
			return th.shimMid
		case inkFace:
			return th.shimBright
		case inkChrome:
			return faintStyle
		case inkBlush:
			return errStyle
		case inkSpark:
			return th.title
		case inkJoy:
			return okStyle
		case inkGold:
			return warnPlainStyle
		case inkAlarm:
			return errStyle.Bold(true)
		case inkTear:
			return mutedStyle
		}
		return lipgloss.NewStyle()
	}
	out := make([]string, c.h)
	for y, row := range c.cells {
		var b strings.Builder
		for x := 0; x < len(row); {
			ink := row[x].ink
			var run strings.Builder
			for x < len(row) && row[x].ink == ink {
				run.WriteRune(row[x].r)
				x++
			}
			if ink == inkNone {
				b.WriteString(run.String())
			} else {
				b.WriteString(style(ink).Render(run.String()))
			}
		}
		out[y] = b.String()
	}
	return out
}

// ---------- the big Ω ----------

// avatarWidth and avatarHeight are the size of the big mark.
const (
	avatarWidth  = 36
	avatarHeight = 12
	omegaCols    = 32
)

// omegaCoreRich / omegaEdgeRich are the sculpted Ω: a dense core with a soft
// halo so the letter reads as a precision instrument, not a sticker.
var omegaCoreRich = []string{
	"          ████████████          ",
	"        ███          ███        ",
	"     ██                  ██     ",
	"    ██                    ██    ",
	"   ██                      ██   ",
	"   ██                      ██   ",
	"    ██                    ██    ",
	"     ███                ███     ",
	"  ████████            ████████  ",
	"  ████████            ████████  ",
}

var omegaEdgeRich = []string{
	"         ░░░░░░░░░░░░░░         ",
	"       ░░░░          ░░░░       ",
	"    ░░░                  ░░░    ",
	"   ░░░                    ░░░   ",
	"  ░░░                      ░░░  ",
	"  ░░░                      ░░░  ",
	"   ░░░                    ░░░   ",
	"    ░░░░                ░░░░    ",
	" ░░░░░░░░░            ░░░░░░░░░ ",
	" ░░░░░░░░░            ░░░░░░░░░ ",
}

// omegaCoreASCII / omegaEdgeASCII are the same silhouette for terminals
// without block characters: # for mass, . for the halo.
var omegaCoreASCII = []string{
	"          ############          ",
	"        ###          ###        ",
	"     ##                  ##     ",
	"    ##                    ##    ",
	"   ##                      ##   ",
	"   ##                      ##   ",
	"    ##                    ##    ",
	"     ###                ###     ",
	"  ########            ########  ",
	"  ########            ########  ",
}

var omegaEdgeASCII = []string{
	"         ..............         ",
	"       ....          ....       ",
	"    ...                  ...    ",
	"   ...                    ...   ",
	"  ...                      ...  ",
	"  ...                      ...  ",
	"   ...                    ...   ",
	"    ....                ....    ",
	" .........            ......... ",
	" .........            ......... ",
}

func omegaLayers() (core, edge []string) {
	if asciiMode() {
		return omegaCoreASCII, omegaEdgeASCII
	}
	return omegaCoreRich, omegaEdgeRich
}

// omegaPathAlong builds the glint order for a core silhouette.
func omegaPathAlong(core []string) [][2]int {
	type pt struct {
		x, y int
		k    float64
	}
	var pts []pt
	cx, cy := float64(omegaCols-1)/2, 4.5
	for y, row := range core {
		for x, r := range []rune(row) {
			if r == ' ' {
				continue
			}
			a := math.Atan2(-(float64(y)-cy), float64(x)-cx) * 180 / math.Pi
			if a < -90 {
				a += 360
			}
			pts = append(pts, pt{x, y, 225 - a})
		}
	}
	sort.SliceStable(pts, func(i, j int) bool { return pts[i].k < pts[j].k })
	out := make([][2]int, len(pts))
	for i, p := range pts {
		out[i] = [2]int{p.x, p.y}
	}
	return out
}

var (
	omegaPathRich  = omegaPathAlong(omegaCoreRich)
	omegaPathASCII = omegaPathAlong(omegaCoreASCII)
)

func omegaPath() [][2]int {
	if asciiMode() {
		return omegaPathASCII
	}
	return omegaPathRich
}

// brightenGlyph lifts a body cell for the glint head.
func brightenGlyph(r rune) rune {
	switch r {
	case '#':
		return '@'
	case '.':
		return ':'
	case '█':
		return '▓'
	case '░':
		return '▒'
	}
	return r
}

// avatar draws the big Ω as a status instrument: hairline chrome, a soft
// halo, a meter in the hollow, and a glint on the arc. Colour carries mood.
func avatar(mood int, do doing, frame int) []string { return drawAvatar(mood, do, frame, true) }

// drawAvatar is avatar, with or without the glint: the portrait left on
// the terminal at the end is a still picture.
func drawAvatar(mood int, do doing, frame int, glint bool) []string {
	c := newCanvas(avatarWidth, avatarHeight)
	core, edge := omegaLayers()
	x0, y0 := 2, 1

	edgeInk := inkEdge
	if mood == moodOops && frame%6 < 3 {
		edgeInk = inkAlarm
	}
	for y, row := range edge {
		c.put(x0, y0+y, row, edgeInk)
	}
	for y, row := range core {
		c.put(x0, y0+y, row, inkBody)
	}

	// Hairline HUD corners: the mark sits in a frame, not on bare glass.
	tl, tr, bl, br := "╭", "╮", "╰", "╯"
	if asciiMode() {
		tl, tr, bl, br = "+", "+", "+", "+"
	}
	c.put(0, 0, tl, inkChrome)
	c.put(avatarWidth-1, 0, tr, inkChrome)
	c.put(0, avatarHeight-1, bl, inkChrome)
	c.put(avatarWidth-1, avatarHeight-1, br, inkChrome)

	// The glint along the arc; success keeps the head only.
	path := omegaPath()
	switch mood {
	case moodWork, moodThink, moodHappy, moodIdle:
		if !glint {
			break
		}
		speed := map[int]int{moodWork: 1, moodThink: 2, moodHappy: 1, moodIdle: 4}[mood]
		n := len(path)
		at := frame / speed % (n + 12)
		for i, p := range path {
			ink := -1
			switch d := at - i; {
			case d == 0:
				ink = inkGlint
			case d > 0 && d <= 4 && mood != moodHappy:
				ink = inkGlintMid
			}
			if ink >= 0 {
				cl := &c.cells[y0+p[1]][x0+p[0]]
				if cl.r != ' ' {
					cl.ink = ink
					if ink == inkGlint {
						cl.r = brightenGlyph(cl.r)
					}
				}
			}
		}
	}

	// Think: a soft scan sweeps the hollow, behind the meter.
	if mood == moodThink && glint && !reducedMotion() {
		scan := "│"
		if asciiMode() {
			scan = "|"
		}
		sx := x0 + 6 + (frame/2)%(omegaCols-12)
		for dy := 2; dy <= 6; dy++ {
			cl := &c.cells[y0+dy][sx]
			if cl.r == ' ' {
				cl.r = []rune(scan)[0]
				cl.ink = inkChrome
			}
		}
	}

	// Readout meter in the hollow.
	tone := toneInfo
	switch mood {
	case moodOops, moodSad:
		tone = toneBad
	case moodHappy:
		tone = toneGood
	}
	gf := frame
	if !glint {
		gf = -1
	}
	const stripN = 12
	g := visorN(tone, do, gf, stripN)
	if mood == moodStop || mood == moodSad {
		if asciiMode() {
			g = strings.Repeat("-", stripN)
		} else {
			g = strings.Repeat("─", stripN)
		}
	}
	open, close := "[", "]"
	if !asciiMode() {
		open, close = "╺", "╸"
	}
	strip := open + g + close
	c.put(x0+(omegaCols-len([]rune(strip)))/2, y0+4, strip, inkFace)

	// Status word, tracked with hairline dots.
	label := strings.ToUpper(do.label())
	switch mood {
	case moodHappy:
		label = strings.ToUpper(doDone.label())
	case moodIdle:
		label = strings.ToUpper(doIdle.label())
	case moodThink:
		label = strings.ToUpper(doThink.label())
	case moodStop:
		label = strings.ToUpper(i18n.T("full.stopping"))
	case moodSad:
		label = ""
	}
	if label != "" {
		dot := "·"
		if asciiMode() {
			dot = "."
		}
		caption := dot + " " + label + " " + dot
		if r := []rune(caption); len(r) > avatarWidth-4 {
			caption = string(r[:avatarWidth-4])
		}
		c.put((avatarWidth-len([]rune(caption)))/2, 0, caption, inkSpark)
	}
	switch mood {
	case moodOops:
		if frame%6 < 4 {
			c.put(avatarWidth-2, 1, "!", inkAlarm)
		}
	case moodHappy:
		mark := gl.Check
		if frame/10%2 == 1 {
			mark = "·"
			if asciiMode() {
				mark = "*"
			}
		}
		c.put(avatarWidth-2, 1, mark, inkJoy)
	}

	body := accentStyle
	switch mood {
	case moodOops:
		body = errStyle
	case moodSad:
		body = mutedStyle
	case moodStop:
		body = dimStyle
	case moodHappy:
		body = okStyle
	case moodIdle:
		body = dimStyle
		if frame/20%2 == 1 {
			body = accentStyle
		}
	}
	return c.lines(body)
}

// ---------- the small one ----------

// mascotWidth and mascotHeight are the size of the small mascot.
const (
	mascotWidth  = 10
	mascotHeight = 4
)

// mascot draws the Ω small, for a terminal without room for the big one:
// a compact silhouette with a short meter.
func mascot(mood int, do doing, frame int) []string {
	c := newCanvas(mascotWidth, mascotHeight)
	if asciiMode() {
		c.put(0, 0, "  ......  ", inkEdge)
		c.put(0, 0, "   ####   ", inkBody)
		c.put(0, 1, "  ##  ##  ", inkBody)
		c.put(0, 2, "  #    #  ", inkBody)
		c.put(0, 3, " ##    ## ", inkBody)
	} else {
		c.put(0, 0, "  ░░░░░░  ", inkEdge)
		c.put(0, 0, "   ███▄   ", inkBody)
		c.put(0, 1, "  ██  ██  ", inkBody)
		c.put(0, 2, "  █    █  ", inkBody)
		c.put(0, 3, " ██    ██ ", inkBody)
	}
	tone := toneInfo
	switch mood {
	case moodOops, moodSad:
		tone = toneBad
	case moodHappy:
		tone = toneGood
	}
	g := visorN(tone, do, frame, 4)
	if mood == moodStop || mood == moodSad {
		if asciiMode() {
			g = "----"
		} else {
			g = "────"
		}
	}
	c.put(3, 2, g, inkFace)
	body := accentStyle
	switch mood {
	case moodOops:
		body = errStyle
	case moodSad:
		body = mutedStyle
	case moodStop:
		body = dimStyle
	case moodHappy:
		body = okStyle
	case moodIdle:
		body = dimStyle
		if frame/20%2 == 1 {
			body = accentStyle
		}
	}
	return c.lines(body)
}

func (m *pilotModel) mood() int {
	switch {
	case m.finished:
		for _, r := range m.res {
			if r.Status == StageFailed {
				return moodSad
			}
		}
		if m.stopping {
			return moodStop
		}
		return moodHappy
	case m.stopping:
		return moodStop
	case m.oops > 0:
		return moodOops
	case m.cheer > 0:
		return moodHappy // a stage just ended well
	case m.thinking:
		return moodThink
	case m.cur >= 0:
		return moodWork // a stage is running: the mascot never sits still
	}
	return moodIdle
}
