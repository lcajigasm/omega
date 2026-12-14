package steps

import (
	"github.com/lcajigasm/omega/internal/runner"
	"strings"
)

// A multi-manager backend may contend with any package manager. Serialize
// all package writes, including cache eviction, under one user-wide lock.
func Resource(s Step) string {
	if s.Category == Check {
		return ""
	}
	switch {
	case strings.HasPrefix(s.ID, "docker"):
		return "docker"
	case s.ID == "temp-files" || s.ID == "thumbnail-cache":
		return "temporary-files"
	default:
		return "packages"
	}
}
func init() {
	for _, s := range All {
		runner.RegisterMutation(s.Command, Resource(s))
	}
}
