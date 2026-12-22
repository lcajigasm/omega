package ui

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/steps"
)

// answer waits for one read of the terminal, and stops waiting when the run
// is cancelled. A read of stdin cannot be interrupted, so it happens in a
// goroutine; ctrl+c then ends the run instead of leaving it stuck on a
// question nobody is going to answer. Once the run is cancelled no new read
// starts, so two never race for the same input. ok is false when the run
// was cancelled before an answer came.
func answer[T any](ctx context.Context, read func() T) (v T, ok bool) {
	if ctx.Err() != nil {
		return v, false
	}
	got := make(chan T, 1)
	go func() { got <- read() }()
	select {
	case v = <-got:
		return v, true
	case <-ctx.Done():
		return v, false
	}
}

// reply hands the agent an answer. A cancelled agent has stopped listening,
// and a plain send to it would never return.
func reply[T any](ctx context.Context, to chan<- T, v T) {
	select {
	case to <- v:
	case <-ctx.Done():
	}
}

// RunPlain prints events line by line and reads approvals, choices and
// follow-ups from stdin. Without a terminal on stdin every approval request
// is denied and every choice is left empty.
func RunPlain(ctx context.Context, ag *agent.Agent, in io.Reader, interactive bool) {
	reader := bufio.NewReader(in)
	if interactive {
		rep := NewReport(os.Stdout)
		if rep.Terminal() {
			rep.Title("omega", "")
		}
	}
	// readLine reads one line, or gives up when the run is cancelled.
	readLine := func() (string, bool) {
		return answer(ctx, func() string {
			s, _ := reader.ReadString('\n')
			return strings.TrimSpace(s)
		})
	}
	var stats agent.Stats
	tools := &plainTools{}
	for e := range ag.Events() {
		if e.Stats.Model != "" {
			stats = e.Stats
		}
		switch e.Kind {
		case agent.EvToolStart:
			name, arg := toolLabel(e.Tool, e.Command)
			if arg != "" {
				arg = "(" + arg + ")"
			}
			head := fmt.Sprintf("\n%s %s%s\n", titleStyle.Render(gl.Tool), cmdStyle.Render(name), arg)
			if strings.HasPrefix(e.Tool, "run_step:") {
				head += faintStyle.Render("  "+truncate(oneLine(steps.Brief(e.Command)), 120)) + "\n"
			}
			tools.start(e.Tool+"\x00"+e.Command, head)
			continue
		case agent.EvOutput:
			tools.out(e.Tool+"\x00"+e.Command, fmt.Sprintf("  %s\n", mutedStyle.Render(sanitize(e.Text))))
			continue
		case agent.EvToolEnd:
			var end string
			switch {
			case e.Failed && e.ExitCode != 0:
				end = errStyle.Render(fmt.Sprintf("  %s %s exit %d", gl.Result, gl.Cross, e.ExitCode))
			case e.Failed:
				end = errStyle.Render("  " + gl.Result + " " + gl.Cross)
			case e.Duration >= time.Second:
				end = okStyle.Render("  " + gl.Result + " " + gl.Check + " " + humanDuration(e.Duration))
			default:
				end = okStyle.Render("  " + gl.Result + " " + gl.Check)
			}
			tools.end(e.Tool+"\x00"+e.Command, end+"\n")
			continue
		}
		// Anything else is said between tool calls: what is held back
		// of the calls still running goes out first.
		tools.flush()
		switch e.Kind {
		case agent.EvAssistant:
			fmt.Printf("\n%s\n", plainMarkdown(e.Text))
		case agent.EvDenied:
			name, arg := toolLabel(e.Tool, e.Command)
			if arg != "" {
				arg = "(" + arg + ")"
			}
			fmt.Printf("\n%s %s%s\n  %s %s %s %s\n", warnStyle.Render(gl.Tool), name, arg, gl.Result, i18n.T("ui.denied"), gl.Sep, sanitize(firstSentence(e.Reason)))
		case agent.EvModel:
			fmt.Println(mutedStyle.Render("\n" + gl.Up + " " + i18n.T("ui.model_switch", e.Text)))
		case agent.EvMode:
			fmt.Println(mutedStyle.Render("\n" + gl.Lifted + " " + i18n.T("ui.mode_lifted")))
		case agent.EvConfirm:
			name, arg := toolLabel(e.Tool, e.Command)
			shown := name
			if arg != "" {
				shown += "(" + arg + ")"
			}
			fmt.Printf("\n%s (%s)\n  %s\n", warnStyle.Render(i18n.T("ui.confirm")), i18n.T("ui.risk", riskLabel(e.Risk)), cmdStyle.Render(shown))
			if e.Reason != "" {
				fmt.Println(mutedStyle.Render("  " + sanitize(strings.ReplaceAll(e.Reason, "\n", "\n  "))))
			}
			if e.Always {
				fmt.Println(warnStyle.Render("  "+gl.Warn+" ") + i18n.T("ui.always_note"))
			}
			if !interactive {
				fmt.Println(errStyle.Render(i18n.T("ui.no_tty")))
				reply(ctx, e.Reply, agent.Deny)
				continue
			}
			fmt.Print(titleStyle.Render(gl.Prompt+" ") + i18n.T("ui.confirm_line"))
			ans, ok := readLine()
			switch {
			case !ok:
				fmt.Println()
				reply(ctx, e.Reply, agent.Deny)
			case strings.EqualFold(ans, "a") && !e.Always:
				reply(ctx, e.Reply, agent.ApproveAll)
			case i18n.IsYes(ans):
				reply(ctx, e.Reply, agent.Approve)
			default:
				reply(ctx, e.Reply, agent.Deny)
			}
		case agent.EvPassword:
			if !interactive {
				reply(ctx, e.Secret, "")
				continue
			}
			if e.Failed {
				fmt.Println(errStyle.Render(i18n.T("ui.password_wrong")))
			}
			fmt.Println(mutedStyle.Render(i18n.T("ui.password_hint")))
			fmt.Print(warnStyle.Render(i18n.T("ui.password_title")) + " ")
			// Reading a password turns the echo off; a cancelled read
			// must not leave the terminal that way.
			fd := int(os.Stdin.Fd())
			state, _ := term.GetState(fd)
			pw, ok := answer(ctx, func() string {
				b, err := term.ReadPassword(fd)
				if err != nil {
					return ""
				}
				return string(b)
			})
			if !ok && state != nil {
				term.Restore(fd, state)
			}
			fmt.Println()
			reply(ctx, e.Secret, pw)
		case agent.EvChoice:
			if !interactive {
				reply(ctx, e.Picks, nil)
				continue
			}
			opts := make([]Option, len(e.Choices))
			for i, c := range e.Choices {
				opts[i] = Option{ID: c.ID, Label: c.Label, Detail: c.Detail, Badge: c.Impact, Risk: c.Risk}
			}
			fmt.Println()
			ids, _ := answer(ctx, func() []string {
				ids, _ := pickPlain(NewPicker(e.Text, opts, e.Multi), reader, os.Stdout)
				return ids
			})
			reply(ctx, e.Picks, ids)
		case agent.EvIdle:
			fmt.Print("\n" + i18n.T("ui.followup"))
			// Ctrl+C while the question is open cancels the run: the agent
			// then stops listening, and a send to it would never return.
			if text, ok := readLine(); ok {
				reply(ctx, ag.Input(), text)
			} else {
				fmt.Println()
			}
		case agent.EvError:
			fmt.Fprintln(os.Stderr, errStyle.Render("! "+e.Text))
		case agent.EvDone:
			if e.Text != "" {
				fmt.Println(plainMarkdown(e.Text))
			}
			cost := ""
			if stats.CostKnown {
				cost = FormatCost(stats.Cost)
			}
			fmt.Println()
			fmt.Println(mutedStyle.Render(summaryLine(stats.Elapsed, stats.Usage.Input()+stats.Usage.OutputTokens, cost)))
			fmt.Println(mutedStyle.Render(i18n.T("run.log", homeTilde(ag.LogPath()))))
		}
	}
}

// plainTools keeps the output of tool calls that run at the same time
// apart. One call prints as it goes; the lines of the others are held and
// printed under their own heading when the first one ends, so no line ends
// up under the wrong command.
type plainTools struct {
	active string // the call printing now, "" when none
	held   []*heldTool
}

type heldTool struct {
	key   string
	text  strings.Builder
	ended bool
}

func (p *plainTools) find(key string) *heldTool {
	for _, h := range p.held {
		if h.key == key {
			return h
		}
	}
	return nil
}

func (p *plainTools) start(key, head string) {
	if p.active == "" {
		p.active = key
		fmt.Print(head)
		return
	}
	h := &heldTool{key: key}
	h.text.WriteString(head)
	p.held = append(p.held, h)
}

func (p *plainTools) out(key, line string) {
	if h := p.find(key); h != nil && key != p.active {
		h.text.WriteString(line)
		return
	}
	fmt.Print(line)
}

func (p *plainTools) end(key, line string) {
	if h := p.find(key); h != nil && key != p.active {
		h.text.WriteString(line)
		h.ended = true
		return
	}
	fmt.Print(line)
	if key == p.active {
		p.active = ""
		p.next()
	}
}

// next prints the held calls in the order they started: the finished ones
// whole, and the first one still running becomes the one that prints.
func (p *plainTools) next() {
	for len(p.held) > 0 {
		h := p.held[0]
		p.held = p.held[1:]
		fmt.Print(h.text.String())
		if !h.ended {
			p.active = h.key
			return
		}
	}
}

// flush prints everything held, finished or not.
func (p *plainTools) flush() {
	for _, h := range p.held {
		fmt.Print(h.text.String())
	}
	p.held, p.active = nil, ""
}

var (
	mdBold   = regexp.MustCompile(`\*\*([^*\n]+)\*\*`)
	mdInline = regexp.MustCompile("`([^`\n]+)`")
)

// plainMarkdown is the model's markdown as plain text reads it: bold and
// inline code lose their marks; lists, headings and code blocks stay as
// they are, since they read well as they are.
func plainMarkdown(s string) string {
	s = sanitize(s)
	lines := strings.Split(s, "\n")
	fence := false
	for i, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
			continue
		}
		if fence {
			continue
		}
		l = mdBold.ReplaceAllString(l, "$1")
		lines[i] = mdInline.ReplaceAllString(l, "$1")
	}
	return strings.Join(lines, "\n")
}
