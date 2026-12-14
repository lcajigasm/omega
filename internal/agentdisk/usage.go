// Package agentdisk measures on-disk data coding agents keep: transcripts,
// linked worktrees, Playwright browsers and local model weights.
package agentdisk

import (
	"context"
	"github.com/lcajigasm/omega/internal/cleaner"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/lcajigasm/omega/internal/aiagents"
	"github.com/lcajigasm/omega/internal/deepclean"
	"github.com/lcajigasm/omega/internal/gitops"
	"github.com/lcajigasm/omega/internal/ui"
)

// Breakdown is disk usage in one category, in bytes.
type Breakdown struct {
	Worktrees   int64 `json:"worktrees"`
	Transcripts int64 `json:"transcripts"`
	Browsers    int64 `json:"browsers"`
	Models      int64 `json:"models"`
	Total       int64 `json:"total"`
}

// Agent is one known coding agent's measured usage.
type Agent struct {
	ID   string    `json:"id"`
	Name string    `json:"name"`
	B    Breakdown `json:"bytes"`
	// Text fields for humans and MCP (same sizes, formatted).
	WorktreesText   string `json:"worktrees_text,omitempty"`
	TranscriptsText string `json:"transcripts_text,omitempty"`
	BrowsersText    string `json:"browsers_text,omitempty"`
	ModelsText      string `json:"models_text,omitempty"`
	TotalText       string `json:"total_text,omitempty"`
}

// Report is usage across agents plus shared Playwright cache.
type Report struct {
	StorageVolumes    map[string]*cleaner.VolumeUsage `json:"volumes,omitempty"`
	Agents            []Agent                         `json:"agents"`
	SharedBrowsers    int64                           `json:"shared_browsers,omitempty"`
	SharedBrowsersTxt string                          `json:"shared_browsers_text,omitempty"`
	Total             int64                           `json:"total"`
	TotalText         string                          `json:"total_text,omitempty"`
}

func text(b Breakdown) (w, t, br, m, tot string) {
	return ui.Bytes(b.Worktrees), ui.Bytes(b.Transcripts), ui.Bytes(b.Browsers), ui.Bytes(b.Models), ui.Bytes(b.Total)
}

// Scan measures agent disk usage. ctx may cancel worktree walks early.
func Scan(ctx context.Context) Report {
	home, _ := os.UserHomeDir()
	byID := map[string]*Breakdown{}
	ensure := func(id string) *Breakdown {
		if byID[id] == nil {
			byID[id] = &Breakdown{}
		}
		return byID[id]
	}

	var meter cleaner.Meter
	for _, id := range transcriptAgents(home) {
		ensure(id.aid).Transcripts += meter.Measure(ctx, id.root)
	}
	for _, id := range modelAgents(home) {
		ensure(id.aid).Models += meter.Measure(ctx, id.root)
	}

	playwright := playwrightCache(ctx, &meter, home)
	if playwright > 0 {
		// Playwright is shared; attribute equally among agents that left browsers running.
		for aid, n := range browserShare(playwright) {
			ensure(aid).Browsers += n
		}
	}

	addWorktrees(ctx, &meter, byID, gitops.DefaultRoots())

	var agents []Agent
	var total int64
	for _, a := range aiagents.Catalogue {
		b := byID[a.ID]
		if b == nil {
			continue
		}
		b.Total = b.Worktrees + b.Transcripts + b.Browsers + b.Models
		if b.Total == 0 {
			continue
		}
		wt, tr, br, mo, tt := text(*b)
		agents = append(agents, Agent{ID: a.ID, Name: a.Name, B: *b,
			WorktreesText: wt, TranscriptsText: tr, BrowsersText: br, ModelsText: mo, TotalText: tt})
		total += b.Total
	}
	slices.SortFunc(agents, func(a, b Agent) int {
		if c := cmp(b.B.Total, a.B.Total); c != 0 {
			return c
		}
		if a.Name < b.Name {
			return -1
		}
		if a.Name > b.Name {
			return 1
		}
		return 0
	})

	rep := Report{StorageVolumes: meter.Volumes, Agents: agents, Total: total, TotalText: ui.Bytes(total)}
	sharedBrowsers := playwright
	for _, b := range byID {
		sharedBrowsers -= b.Browsers
	}
	if sharedBrowsers > 0 {
		rep.SharedBrowsers = sharedBrowsers
		rep.SharedBrowsersTxt = ui.Bytes(sharedBrowsers)
		rep.Total += sharedBrowsers
		rep.TotalText = ui.Bytes(rep.Total)
	}
	return rep
}

func cmp(a, b int64) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

type rooted struct {
	aid, root string
}

func claudeDir(home string) string {
	if v := os.Getenv("CLAUDE_CONFIG_DIR"); v != "" {
		return v
	}
	return filepath.Join(home, ".claude")
}

func transcriptAgents(home string) []rooted {
	var out []rooted
	claude := claudeDir(home)
	for _, p := range []string{"projects", "todos", "shell-snapshots", "file-history"} {
		out = append(out, rooted{"claude", filepath.Join(claude, p)})
	}
	codex := filepath.Join(home, ".codex")
	for _, p := range []string{"sessions", "archives"} {
		out = append(out, rooted{"codex", filepath.Join(codex, p)})
	}
	for _, p := range []string{
		filepath.Join(home, ".cursor", "projects"),
		filepath.Join(home, ".cursor", "chats"),
	} {
		out = append(out, rooted{"cursor", p})
	}
	out = append(out, rooted{"gemini", filepath.Join(home, ".gemini", "tmp")})
	out = append(out, rooted{"opencode", filepath.Join(home, ".local", "share", "opencode")})
	out = append(out, rooted{"qwen", filepath.Join(home, ".qwen")})
	return out
}

func modelAgents(home string) []rooted {
	// Local weights agents pull in (not full Ollama catalogue — that stays in disk limits).
	return []rooted{
		{"opencode", filepath.Join(home, ".local", "share", "opencode", "models")},
	}
}

func playwrightCache(ctx context.Context, meter *cleaner.Meter, home string) int64 {
	var paths []string
	switch runtime.GOOS {
	case "darwin":
		paths = []string{filepath.Join(home, "Library", "Caches", "ms-playwright")}
	case "windows":
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			paths = []string{filepath.Join(d, "ms-playwright")}
		}
	default:
		paths = []string{filepath.Join(home, ".cache", "ms-playwright")}
	}
	var n int64
	for _, p := range paths {
		n += meter.Measure(ctx, p)
	}
	return n
}

func browserShare(total int64) map[string]int64 {
	r, err := aiagents.Scan()
	if err != nil || total == 0 {
		return nil
	}
	ids := map[string]bool{}
	for _, g := range r.Leftovers {
		for _, p := range g.Procs {
			if playwrightProc(p.Command, p.Short()) {
				ids[g.Agent] = true
			}
		}
	}
	for _, s := range r.Sessions {
		for _, p := range s.Procs {
			if playwrightProc(p.Command, p.Short()) {
				ids[s.Agent] = true
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	each := total / int64(len(ids))
	out := map[string]int64{}
	for id := range ids {
		out[id] = each
	}
	return out
}

func playwrightProc(parts ...string) bool {
	for _, s := range parts {
		if strings.Contains(strings.ToLower(s), "playwright") {
			return true
		}
	}
	return false
}

func addWorktrees(ctx context.Context, meter *cleaner.Meter, byID map[string]*Breakdown, roots []string) {
	repos := gitops.FindRepos(roots)
	if len(repos) == 0 {
		return
	}
	type job struct {
		repo string
		wt   string
		aid  string
	}
	var jobs []job
	for _, repo := range repos {
		if ctx.Err() != nil {
			break
		}
		list, err := gitops.ListWorktrees(ctx, repo)
		if err != nil {
			continue
		}
		for _, wt := range list {
			if aid := deepclean.WorktreeAgentID(wt); aid != "" {
				jobs = append(jobs, job{repo, wt, aid})
			}
		}
	}
	if len(jobs) == 0 {
		return
	}
	// A stable order gives a shared inode to just one owner.
	for _, j := range jobs {
		if ctx.Err() != nil {
			return
		}
		n := meter.Measure(ctx, j.wt)
		if n == 0 {
			continue
		}
		ensure := func(id string) *Breakdown {
			if byID[id] == nil {
				byID[id] = &Breakdown{}
			}
			return byID[id]
		}
		ensure(j.aid).Worktrees += n
	}
}
