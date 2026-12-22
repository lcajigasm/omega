// Package appupdate finds outdated macOS apps that update outside Homebrew
// (Sparkle appcasts, Electron auto-update metadata, GitHub Releases).
package appupdate

import (
	"context"
	"runtime"
)

// Entry is one installed app with an update signal (report-only; no in-place upgrade).
type Entry struct {
	Bundle    string `json:"bundle,omitempty"`
	Channel   string `json:"channel,omitempty"`
	Team      string `json:"installed_team,omitempty"`
	Signed    bool   `json:"installed_signature_verified"`
	MinimumOS string `json:"minimum_os,omitempty"`
	// Provenance is where the update would come from: the feed's scheme
	// and host, or the GitHub repository.
	Provenance string `json:"provenance,omitempty"`
	// UpdateSignature is how the offered update is signed: ed25519 (Sparkle
	// EdDSA), dsa, none, or github-release (TLS only).
	UpdateSignature string `json:"update_signature,omitempty"`
	// RemoteTeam is the developer team the feed announces, when it does.
	RemoteTeam string `json:"remote_team,omitempty"`
	// Blocked explains why the update must not be applied yet. Every
	// reason keeps the installed, working copy untouched.
	Blocked   string `json:"blocked,omitempty"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	Installed string `json:"installed"`
	Latest    string `json:"latest,omitempty"`
	Source    string `json:"source"` // sparkle | electron | github
	Handoff   string `json:"handoff,omitempty"`
	Outdated  bool   `json:"outdated"`
	Note      string `json:"note,omitempty"`
}

// Ownership names the one manager responsible for an app copy, or leaves
// the choice to the user when several claim it.
type Ownership struct {
	Architectures []string `json:"architectures,omitempty"`
	Bundle        string   `json:"bundle"`
	Path          string   `json:"path"`
	Owner         string   `json:"owner"` // app-store | homebrew | macports | installer-receipt | sparkle | electron | github | unknown | choose manually
	Evidence      []string `json:"evidence,omitempty"`
	// Candidates lists the managers (or copies) that compete when Owner is
	// "choose manually"; nothing updates the app until the user picks one.
	Candidates []string `json:"candidates,omitempty"`
}

// BrewRoot is one Homebrew installation. Apple silicon Macs can have the
// native one in /opt/homebrew and an Intel one in /usr/local under Rosetta.
type BrewRoot struct {
	Path  string `json:"path"`
	Arch  string `json:"arch"` // arm64 | x86_64
	Casks int    `json:"casks"`
}

// Report is the result of Scan (dry-run by default).
type Report struct {
	Apps           []Ownership `json:"ownership,omitempty"`
	BrewRoots      []string    `json:"brew_roots,omitempty"`
	Brews          []BrewRoot  `json:"brew_installations,omitempty"`
	MixedBrew      bool        `json:"mixed_homebrew"`
	RosettaReceipt bool        `json:"rosetta_receipt"`
	Rosetta        bool        `json:"rosetta_installed"`
	OS             string      `json:"os"`
	DryRun         bool        `json:"dry_run"`
	Limitation     string      `json:"limitation,omitempty"`
	Scanned        int         `json:"scanned"`
	Feeds          int         `json:"feeds_found"`
	Outdated       []Entry     `json:"outdated,omitempty"`
	Current        []Entry     `json:"current,omitempty"`
	Unverified     []Entry     `json:"unverified,omitempty"`
}

// Options tunes Scan. DryRun defaults to true (report + handoff only).
type Options struct {
	OwnershipOnly bool   // Local inventory without contacting release feeds.
	Channel       string // stable (default) or beta (Sparkle channel, GitHub prereleases)
	DryRun        bool
	MaxChecks     int // ponytail: cap network checks per run (0 = 20)
}

// Scan lists non-brew app updates where metadata allows a read-only check.
func Scan(ctx context.Context, opt Options) Report {
	if opt.MaxChecks <= 0 {
		opt.MaxChecks = 20
	}
	if opt.Channel == "" {
		opt.Channel = "stable"
	}
	rep := Report{OS: goos, DryRun: true}
	if opt.Channel != "stable" && opt.Channel != "beta" {
		rep.Limitation = "unknown release channel"
		return rep
	}
	return scanPlatform(ctx, opt, rep)
}

var goos = runtime.GOOS
