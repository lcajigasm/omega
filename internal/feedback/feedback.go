// Package feedback occasionally offers to open a GitHub issue after a run.
// It is quiet by default: only when the outcome looks worth sharing, and
// never more often than the cooldown. Nothing is sent without the person's
// yes; the issue body never includes prompts, home paths or secrets.
package feedback

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/config"
)

const (
	// Off disables the prompt entirely.
	Off = "off"
	// Ask is the default: offer sometimes when relevant.
	Ask = "ask"

	issuesNew = "https://github.com/lcajigasm/omega/issues/new"
	cooldown  = 14 * 24 * time.Hour
	minRuns   = 3 // quiet for the first few suite ends
)

// Outcome is what a finished suite (or similar) looked like.
type Outcome struct {
	Command string // e.g. "omega magic"
	Task    string // e.g. "ultra-plan"
	Version string
	Done    int
	Failed  int
	Total   int
	// Relevant forces the offer even on a clean run (e.g. user asked).
	Relevant bool
}

// state is stored under StateDir; times are UTC RFC3339.
type state struct {
	AskedAt  string `json:"asked_at,omitempty"`
	SharedAt string `json:"shared_at,omitempty"`
	Runs     int    `json:"runs,omitempty"`
}

// Path is the local state file.
func Path() string {
	return filepath.Join(config.StateDir(), "feedback.json")
}

// Enabled reports whether prompts are allowed (empty and "ask" are on).
func Enabled(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	return v == "" || v == Ask
}

// ShouldAsk decides whether to show the prompt this time. It never asks when
// feedback is off, when the cooldown has not elapsed, or when the outcome is
// uneventful (everything done, nothing failed) unless Relevant is set.
func ShouldAsk(consent string, out Outcome, now time.Time) bool {
	if !Enabled(consent) {
		return false
	}
	if out.Total <= 0 && !out.Relevant {
		return false
	}
	interesting := out.Relevant || out.Failed > 0 || (out.Done == 0 && out.Total > 0)
	if !interesting {
		// Quiet success: still offer rarely after many quiet runs.
		st := load()
		if st.Runs+1 < minRuns*4 {
			_ = bumpRuns(st)
			return false
		}
	}
	st := load()
	if st.Runs < minRuns && !out.Relevant {
		_ = bumpRuns(st)
		return false
	}
	if t, err := time.Parse(time.RFC3339, st.AskedAt); err == nil && now.Sub(t) < cooldown {
		_ = bumpRuns(st)
		return false
	}
	if t, err := time.Parse(time.RFC3339, st.SharedAt); err == nil && now.Sub(t) < cooldown {
		_ = bumpRuns(st)
		return false
	}
	return true
}

// MarkAsked records that a prompt was shown (whether or not they said yes).
func MarkAsked(now time.Time) error {
	st := load()
	st.AskedAt = now.UTC().Format(time.RFC3339)
	st.Runs++
	return save(st)
}

// MarkShared records that they opened the issue form.
func MarkShared(now time.Time) error {
	st := load()
	st.SharedAt = now.UTC().Format(time.RFC3339)
	st.AskedAt = st.SharedAt
	st.Runs++
	return save(st)
}

// IssueURL builds the pre-filled new-issue link. Title and body stay free of
// absolute home paths; only the tally and version go in.
func IssueURL(out Outcome) string {
	title := "feedback: " + strings.TrimSpace(out.Command)
	if title == "feedback:" {
		title = "feedback: omega run"
	}
	var b strings.Builder
	b.WriteString("<!-- omega filled this template. Remove anything you do not want public. -->\n\n")
	fmt.Fprintf(&b, "**omega** %s · %s/%s\n", safe(out.Version), runtime.GOOS, runtime.GOARCH)
	if out.Task != "" {
		fmt.Fprintf(&b, "**task** %s\n", safe(out.Task))
	}
	if out.Total > 0 {
		fmt.Fprintf(&b, "**plan** %d done · %d failed · %d total\n", out.Done, out.Failed, out.Total)
	}
	b.WriteString("\n## What happened\n\n")
	b.WriteString("(a few lines; no prompts, no home paths, no secrets)\n\n")
	b.WriteString("## What you expected\n\n")
	b.WriteString("\n")
	q := url.Values{}
	q.Set("title", title)
	q.Set("body", b.String())
	q.Set("labels", "feedback")
	return issuesNew + "?" + q.Encode()
}

func safe(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\n", " ")
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		s = strings.ReplaceAll(s, home, "~")
	}
	if len(s) > 120 {
		s = s[:120] + "…"
	}
	return s
}

func load() state {
	b, err := os.ReadFile(Path())
	if err != nil {
		return state{}
	}
	var st state
	_ = json.Unmarshal(b, &st)
	return st
}

func save(st state) error {
	if err := os.MkdirAll(config.StateDir(), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := Path() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, Path())
}

func bumpRuns(st state) error {
	st.Runs++
	return save(st)
}
