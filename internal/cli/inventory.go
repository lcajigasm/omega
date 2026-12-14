package cli

import (
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/policy"
	"github.com/lcajigasm/omega/internal/steps"
)

// StepFacts describes the resolved action without executing an untrusted
// binary to ask for its version. Unknown capabilities stay explicit.
type StepFacts struct {
	Source     string `json:"source"`
	Reason     string `json:"availability_reason"`
	Executable string `json:"executable,omitempty"`
	Resource   string `json:"resource,omitempty"`
	Network    string `json:"network"`
	Elevation  string `json:"elevation"`
	Recovery   string `json:"recovery"`
	Reboot     string `json:"reboot"`
}

func stepFacts(cfg *config.Config, s steps.Step, available bool) StepFacts {
	f := StepFacts{Source: "builtin", Reason: "ready", Network: "unknown", Elevation: "unknown", Recovery: "not_guaranteed", Resource: steps.Resource(s), Reboot: "unknown"}
	if !steps.Builtin(s.ID) {
		f.Source = "custom"
	}
	if s.Requires != "" {
		if p, err := exec.LookPath(s.Requires); err == nil {
			f.Executable = p
			if resolved, err := filepath.EvalSymlinks(p); err == nil {
				f.Executable = resolved
			}
		}
	}
	switch {
	case !cfg.AllowsStep(s.ID) || cfg.CommandDenied(s.Command):
		f.Reason = "policy_denied"
	case policy.TrashStep(s.ID):
		f.Reason = "manual_only"
	case cfg.Skipped(s.ID):
		f.Reason = "disabled"
	case !available && s.Requires != "" && f.Executable == "":
		f.Reason = "missing_executable"
	case !available:
		f.Reason = "incompatible"
	}
	if s.Category == steps.Check {
		f.Recovery = "not_applicable"
		f.Reboot = "no"
	}
	if sudoWord.MatchString(s.Command) {
		f.Elevation = "required"
	}
	if s.Category == steps.Update || strings.HasSuffix(s.ID, "-outdated") {
		f.Network = "possible"
	}
	switch s.ID {
	case "windows-update", "firmware", "bootc", "rpm-ostree", "transactional-update":
		f.Reboot = "possible"
	case "trash", "recycle-bin", "journal-vacuum", "snap-old", "temp-files", "thumbnail-cache":
		f.Recovery = "irreversible"
		f.Reboot = "no"
	}
	return f
}
