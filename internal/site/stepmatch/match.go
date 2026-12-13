// Package stepmatch finds the catalogue step a typed command is.
// The website calls it from WebAssembly, next to the risk classifier.
package stepmatch

import (
	"strings"

	"github.com/lcajigasm/omega/internal/steps"
)

// Match returns the id and name of the catalogue step whose command is
// the typed text, or whose command and the typed text share a prefix
// (the visitor omitted flags, or added some). The longest command wins.
// goos is darwin, linux or windows; anything else uses darwin, which is
// the catalogue the page shows before it knows the visitor's system.
func Match(goos, cmd string) (id, name string) {
	switch goos {
	case "darwin", "linux", "windows":
	default:
		goos = "darwin"
	}
	best := 0
	for _, part := range parts(cmd) {
		for _, s := range steps.For(goos) {
			c := strings.TrimSpace(s.Command)
			if !covers(part, c) || len(c) <= best {
				continue
			}
			best = len(c)
			id, name = s.ID, s.Name
		}
	}
	return id, name
}

func covers(typed, command string) bool {
	if len(typed) < 8 || len(command) < 8 {
		return false
	}
	return typed == command || strings.HasPrefix(typed, command+" ") || strings.HasPrefix(command, typed+" ")
}

func parts(cmd string) []string {
	cmd = strings.ReplaceAll(cmd, "&&", "\n")
	cmd = strings.ReplaceAll(cmd, "||", "\n")
	cmd = strings.ReplaceAll(cmd, ";", "\n")
	var out []string
	for _, p := range strings.Split(cmd, "\n") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
