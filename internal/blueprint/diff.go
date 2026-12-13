package blueprint

import (
	"slices"
	"strings"

	"github.com/lcajigasm/omega/internal/config"
)

// Change is one field that differs between two blueprints. OnlyA is what
// the first file has and the second does not. Hostname, export date and
// the export's own version are left out: they differ on every machine
// and are not the installed set.
type Change struct {
	Field string   `json:"field"`
	OnlyA []string `json:"only_a,omitempty"`
	OnlyB []string `json:"only_b,omitempty"`
}

// Diff compares the package lists and the settings a bootstrap would
// replay. The order of names does not matter.
func Diff(a, b *SystemBlueprint) []Change {
	if a == nil {
		a = &SystemBlueprint{}
	}
	if b == nil {
		b = &SystemBlueprint{}
	}
	var out []Change
	add := func(c Change, ok bool) {
		if ok {
			out = append(out, c)
		}
	}
	add(diffList("homebrew", a.Homebrew, b.Homebrew))
	add(diffList("casks", a.Casks, b.Casks))
	add(diffList("npm_global", a.NpmGlobal, b.NpmGlobal))
	add(diffList("pipx_packages", a.PipxPackages, b.PipxPackages))
	add(diffList("dev_tools", a.DevTools, b.DevTools))
	add(diffScalar("platform", a.Platform, b.Platform))
	add(diffText("custom_toml", a.Routines, b.Routines))
	ca, cb := cfgOf(a), cfgOf(b)
	add(diffScalar("config.provider", ca.Provider, cb.Provider))
	add(diffScalar("config.approval", ca.Approval, cb.Approval))
	add(diffScalar("config.language", ca.Language, cb.Language))
	add(diffList("config.skip_steps", ca.SkipSteps, cb.SkipSteps))
	return out
}

func cfgOf(bp *SystemBlueprint) config.Config {
	if bp.Config == nil {
		return config.Config{}
	}
	return *bp.Config
}

func diffList(field string, a, b []string) (Change, bool) {
	onlyA, onlyB := only(a, b)
	if len(onlyA) == 0 && len(onlyB) == 0 {
		return Change{}, false
	}
	return Change{Field: field, OnlyA: onlyA, OnlyB: onlyB}, true
}

func diffScalar(field, a, b string) (Change, bool) {
	if a == b {
		return Change{}, false
	}
	return Change{Field: field, OnlyA: one(a), OnlyB: one(b)}, true
}

// diffText reports that a body differs without copying it: custom.toml
// can be long, and the diff is about whether the two machines share it.
func diffText(field, a, b string) (Change, bool) {
	if a == b {
		return Change{}, false
	}
	label := func(s string) string {
		if strings.TrimSpace(s) == "" {
			return "absent"
		}
		return "present"
	}
	return Change{Field: field, OnlyA: []string{label(a)}, OnlyB: []string{label(b)}}, true
}

func one(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}

func only(a, b []string) (onlyA, onlyB []string) {
	sb := map[string]int{}
	for _, n := range b {
		sb[n]++
	}
	sa := map[string]int{}
	for _, n := range a {
		sa[n]++
	}
	for _, n := range a {
		if sb[n] == 0 {
			onlyA = append(onlyA, n)
			sb[n] = -1
		}
	}
	for _, n := range b {
		if sa[n] == 0 {
			onlyB = append(onlyB, n)
			sa[n] = -1
		}
	}
	slices.Sort(onlyA)
	slices.Sort(onlyB)
	return onlyA, onlyB
}
