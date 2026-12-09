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

// The mascot is drawn on a small canvas of cells, each with its own
// colour: the body, the glint that runs along it, the face and what floats
// around it.
const (
	inkNone = iota
	inkBody
	inkGlint    // the head of the glint
	inkGlintMid // its trail
	inkFace     // eyes and mouth
	inkBlush
	inkSpark // sparkles, thought bubbles
	inkJoy   // confetti in the colour of success
	inkGold  // confetti in the warning colour
	inkAlarm // a failure: the "!" and the flash of the body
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
		case inkGlint:
			return th.shimBright
		case inkGlintMid:
			return th.shimMid
		case inkFace:
			return th.shimBright
		case inkBlush:
			return errStyle
		case inkSpark:
			return accentStyle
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

// avatarWidth and avatarHeight are the size of the big mascot.
const (
	avatarWidth  = 26
	avatarHeight = 10
)

// omegaBody is the letter Ω drawn in blocks, 22 columns wide: a thick arc
// that ends in two legs with their feet turned out.
var omegaBody = []string{
	"      ▄▄██████▄▄      ",
	"   ▄█▀▀        ▀▀█▄   ",
	"  ██              ██  ",
	" ██                ██ ",
	" ██                ██ ",
	"  ██              ██  ",
	"   ▀█▄          ▄█▀   ",
	"▄▄▄▄▄██        ██▄▄▄▄▄",
	"▀▀▀▀▀▀▀        ▀▀▀▀▀▀▀",
}

// omegaPath is every cell of the body in the order a glint runs along it:
// from the left foot, up and over the arc, down to the right foot.
var omegaPath = func() [][2]int {
	type pt struct {
		x, y int
		k    float64
	}
	var pts []pt
	for y, row := range omegaBody {
		for x, r := range []rune(row) {
			if r == ' ' {
				continue
			}
			a := math.Atan2(-(float64(y)-4), float64(x)-10.5) * 180 / math.Pi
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
}()

// eye is one eye over two rows of the face.
type eye struct{ top, bot string }

var (
	eyeOpen   = eye{"▄▄", "██"} // tall and round
	eyeShut   = eye{"  ", "▄▄"} // the lid down
	eyeLow    = eye{"  ", "██"} // looking down at what it removes
	eyeHappy  = eye{"╭╮", "  "}
	eyeCalm   = eye{"──", "  "}
	eyeLeftX  = eye{"▀▄", "▄▀"} // >
	eyeRightX = eye{"▄▀", "▀▄"} // <
)

// avatar draws the mascot big: the letter Ω itself, with a face inside it.
// It is a readout more than a toy: the eyes look where the work is (along
// the list while it reads, down while it removes, up while it waits for the
// network), the gauge under them moves with the kind of work, the word
// above says what it is, and a glint runs along the arc. A failure turns
// it red, a finished stage lights the "✓". frame counts ticks of the
// screen. A terminal without block characters gets plain ASCII.
func avatar(mood int, do doing, frame int) []string { return drawAvatar(mood, do, frame, true) }

// drawAvatar is avatar, with or without the glint: the portrait left on
// the terminal at the end is a still picture.
func drawAvatar(mood int, do doing, frame int, glint bool) []string {
	if asciiMode() {
		return asciiAvatar(mood, do, frame)
	}
	c := newCanvas(avatarWidth, avatarHeight)
	x0, y0 := 2, 1
	for y, row := range omegaBody {
		c.put(x0, y0+y, row, inkBody)
	}

	// The glint along the arc; on the green of a success, without the
	// accent-coloured trail.
	switch mood {
	case moodWork, moodThink, moodHappy, moodIdle:
		if !glint {
			break
		}
		speed := map[int]int{moodWork: 1, moodThink: 2, moodHappy: 1, moodIdle: 4}[mood]
		n := len(omegaPath)
		at := frame / speed % (n + 12)
		for i, p := range omegaPath {
			ink := -1
			switch d := at - i; {
			case d == 0:
				ink = inkGlint
			case d > 0 && d <= 3 && mood != moodHappy:
				ink = inkGlintMid
			}
			if ink >= 0 {
				cl := &c.cells[y0+p[1]][x0+p[0]]
				if cl.r != ' ' {
					cl.ink = ink
				}
			}
		}
	}

	// The eyes: on rows 4 and 5 of the canvas (3 and 4 when it looks up).
	left, right := eyeOpen, eyeOpen
	look, up := 0, 0
	blink := frame%52 < 2
	switch mood {
	case moodIdle:
		if blink {
			left, right = eyeShut, eyeShut
		}
	case moodWork:
		switch do {
		case doScan, doBuild:
			look = []int{-2, -1, 0, 1, 2, 1, 0, -1}[frame/4%8] // reading along the list
		case doClean:
			left, right = eyeLow, eyeLow
			look = []int{0, 0, 1, 0}[frame/6%4]
		case doNet:
			up = 1
			look = []int{0, 1, 0, -1}[frame/8%4]
		case doBox, doUpdate, doSystem:
			look = []int{0, -1, 0, 1, 0, 0}[frame/9%6]
		default:
			look = []int{0, -1, 0, 1, 0, 0}[frame/9%6]
		}
		if blink {
			left, right = eyeShut, eyeShut
		}
	case moodThink:
		up = 1
		look = []int{-1, -1, 0, 1, 1, 0}[frame/7%6]
	case moodOops:
		left, right = eyeLeftX, eyeRightX
	case moodHappy:
		left, right = eyeHappy, eyeHappy
	case moodSad:
		left, right = eyeShut, eyeShut
	case moodStop:
		left, right = eyeCalm, eyeCalm
	}
	// A narrow eye sits at columns 7 and 14 of the body, a wide one at 6-7
	// and 14-15: the face stays symmetric.
	ey := y0 + 3 - up
	lx := x0 + 8 - len([]rune(left.top)) + look
	c.put(lx, ey, left.top, inkFace)
	c.put(lx, ey+1, left.bot, inkFace)
	c.put(x0+14+look, ey, right.top, inkFace)
	c.put(x0+14+look, ey+1, right.bot, inkFace)

	// The gauge where a mouth would be: the work, as it moves.
	tone := toneInfo
	switch mood {
	case moodOops, moodSad:
		tone = toneBad
	case moodHappy:
		tone = toneGood
	}
	gf := frame
	if !glint {
		gf = -1 // the still portrait shows a full bar
	}
	g := visorN(tone, do, gf, 5)
	gauge := strings.Join(strings.Split(g, ""), " ")
	if mood == moodStop || mood == moodSad {
		gauge = "─ ─ ─ ─ ─"
	}
	c.put(x0+11-len([]rune(gauge))/2, y0+5, gauge, inkFace)

	// The word above it, and the mark of how it went.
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
		if r := []rune(label); len(r) > avatarWidth-2 {
			label = string(r[:avatarWidth-2])
		}
		c.put((avatarWidth-len([]rune(label)))/2, 0, label, inkSpark)
	}
	switch mood {
	case moodOops:
		if frame%6 < 4 {
			c.put(24, 1, "!", inkAlarm)
		}
	case moodHappy:
		c.put(24, 1, gl.Check, inkJoy)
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
			body = accentStyle // it breathes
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

// mascot draws the mascot small, for a terminal without room for its big
// Ω: the same letter in four rows, with the same eyes and gauge.
func mascot(mood int, do doing, frame int) []string {
	if asciiMode() {
		return asciiMascot(mood, do, frame)
	}
	c := newCanvas(mascotWidth, mascotHeight)
	c.put(0, 0, " ▄█▀▀▀▀█▄ ", inkBody)
	c.put(0, 1, "██      ██", inkBody)
	c.put(0, 2, " ▀▄    ▄▀ ", inkBody)
	c.put(0, 3, "▄▄█    █▄▄", inkBody)
	l, r, look := "▪", "▪", 0
	tone := toneInfo
	switch mood {
	case moodIdle:
		if frame%52 < 2 {
			l, r = "─", "─"
		}
	case moodWork:
		if frame%52 < 2 {
			l, r = "─", "─"
		}
		look = []int{0, -1, 0, 1, 0, 0}[frame/9%6]
	case moodThink:
		look = []int{-1, 0, 1, 0}[frame/7%4]
	case moodOops:
		l, r, tone = ">", "<", toneBad
	case moodHappy:
		l, r, tone = "^", "^", toneGood
	case moodSad:
		l, r, tone = "─", "─", toneBad
	case moodStop:
		l, r = "─", "─"
	}
	c.put(3+look, 1, l, inkFace)
	c.put(6+look, 1, r, inkFace)
	g := visorN(tone, do, frame, 4)
	if mood == moodStop || mood == moodSad {
		g = "────"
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

// ---------- in plain ASCII ----------

// mid centres s in a field w wide.
func mid(s string, w int) string {
	gap := w - len([]rune(s))
	if gap <= 0 {
		return s
	}
	return strings.Repeat(" ", gap/2) + s + strings.Repeat(" ", gap-gap/2)
}

// asciiAvatar is the big mascot for a terminal without block characters.
func asciiAvatar(mood int, do doing, frame int) []string {
	spark, left, right := strings.ToUpper(do.label()), " o ", " o "
	arc, footL, footR := "=========", "'=====:", ":====='"
	look := func(n int) string { return []string{" o ", "o  ", " o ", "  o"}[n%4] }
	glint := func(at int, with string) string {
		at %= len(arc) + 3
		if at >= len(arc) {
			return arc
		}
		return arc[:at] + with + arc[at+1:]
	}
	tone := toneInfo
	switch mood {
	case moodIdle:
		spark = strings.ToUpper(doIdle.label())
		if frame%40 < 2 {
			left, right = " - ", " - "
		}
	case moodWork:
		arc = glint(frame/2, "*")
		left = look(frame / 10)
		right = left
	case moodThink:
		spark = strings.ToUpper(doThink.label())
		arc = glint(frame/5, "~")
		left = []string{"o  ", " o ", "  o", " o "}[frame/6%4]
		right = left
	case moodOops:
		spark, left, right, tone = "!", " > ", " < ", toneBad
	case moodHappy:
		spark = strings.ToUpper(doDone.label())
		left, right, tone = " ^ ", " ^ ", toneGood
	case moodSad:
		spark, left, right, tone = "", " - ", " - ", toneBad
	case moodStop:
		spark, left, right = strings.ToUpper(i18n.T("full.stopping")), " - ", " - "
	}
	mouth := " " + visorN(tone, do, frame, 5) + " "
	if mood == moodStop || mood == moodSad {
		mouth = " ----- "
	}
	rows := []string{
		mid(spark, 23),
		mid(".-"+arc+"-.", 23),
		"   .'" + strings.Repeat(" ", 13) + "'.   ",
		"  /" + strings.Repeat(" ", 17) + `\  `,
		" |" + mid("("+left+")   ("+right+")", 19) + "| ",
		" |" + strings.Repeat(" ", 19) + "| ",
		`  \` + mid(mouth, 17) + "/  ",
		"   '." + strings.Repeat(" ", 13) + ".'   ",
		mid("'.         .'", 23),
		" " + footL + strings.Repeat(" ", 7) + footR + " ",
	}
	ink := asciiMoodStyle(mood)
	for i := range rows {
		rows[i] = ink.Render(mid(rows[i], avatarWidth))
	}
	return rows
}

func asciiMoodStyle(mood int) lipgloss.Style {
	switch mood {
	case moodOops, moodSad:
		return errStyle
	case moodHappy:
		return okStyle
	case moodStop:
		return mutedStyle
	}
	return accentStyle
}

// asciiMascot is the small mascot for a terminal without block characters.
func asciiMascot(mood int, do doing, frame int) []string {
	eyes := " o o "
	switch mood {
	case moodIdle, moodWork:
		if frame%40 < 2 {
			eyes = " - - "
		}
	case moodThink:
		eyes = []string{" o o ", "o o  ", " o o ", "  o o"}[frame/6%4]
	case moodOops:
		eyes = " > < "
	case moodHappy:
		eyes = " ^ ^ "
	case moodSad, moodStop:
		eyes = " - - "
	}
	rows := []string{" .---.  ", "(" + eyes + ") ", "/| O |\\ ", " '---'  "}
	ink := asciiMoodStyle(mood)
	for i := range rows {
		rows[i] = ink.Render(mid(rows[i], mascotWidth))
	}
	return rows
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
