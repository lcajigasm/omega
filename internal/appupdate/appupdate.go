// Package appupdate finds outdated macOS apps that update outside Homebrew
// (Sparkle appcasts, Electron auto-update metadata, GitHub Releases).
package appupdate

import (
	"context"
	"runtime"
)

// Entry is one installed app with an update signal (report-only; no in-place upgrade).
type Entry struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	Installed string `json:"installed"`
	Latest    string `json:"latest,omitempty"`
	Source    string `json:"source"` // sparkle | electron | github
	Handoff   string `json:"handoff,omitempty"`
	Outdated  bool   `json:"outdated"`
	Note      string `json:"note,omitempty"`
}

// Report is the result of Scan (dry-run by default).
type Report struct {
	OS         string  `json:"os"`
	DryRun     bool    `json:"dry_run"`
	Limitation string  `json:"limitation,omitempty"`
	Scanned    int     `json:"scanned"`
	Feeds      int     `json:"feeds_found"`
	Outdated   []Entry `json:"outdated,omitempty"`
	Current    []Entry `json:"current,omitempty"`
	Unverified []Entry `json:"unverified,omitempty"`
}

// Options tunes Scan. DryRun defaults to true (report + handoff only).
type Options struct {
	DryRun    bool
	MaxChecks int // ponytail: cap network checks per run (0 = 20)
}

// Scan lists non-brew app updates where metadata allows a read-only check.
func Scan(ctx context.Context, opt Options) Report {
	if opt.MaxChecks <= 0 {
		opt.MaxChecks = 20
	}
	dry := true
	if opt.DryRun == false {
		dry = false
	}
	rep := Report{OS: goos, DryRun: dry}
	return scanPlatform(ctx, opt, rep)
}

var goos = runtime.GOOS
