// Package rescue reads a run transcript and names where it broke.
// It does not re-run the update and it does not restore the machine:
// the first failed catalogue step is the break, and later failures are
// listed after it. Restoring stays with omega rollback.
package rescue

import (
	"regexp"
	"strings"
)

// Finding is what a transcript says about a broken run.
type Finding struct {
	// Step is the first catalogue step whose exit code was not zero.
	Step string `json:"step,omitempty"`
	// Later are catalogue steps that failed after Step.
	Later []string `json:"later,omitempty"`
	// Stage is the last guided stage that ended with an error.
	Stage string `json:"stage,omitempty"`
}

func (f Finding) Empty() bool { return f.Step == "" && f.Stage == "" }

var (
	stepFail = regexp.MustCompile(`run_step:([a-z0-9][a-z0-9-]*) (?:exit=|\(exit )(\d+)`)
	stageErr = regexp.MustCompile(`(?m)^## (.+?) \(ended with an error`)
)

// Inspect reads a transcript. The first failed run_step is the break;
// the same step is not listed twice.
func Inspect(transcript string) Finding {
	var failed []string
	seen := map[string]bool{}
	for _, m := range stepFail.FindAllStringSubmatch(transcript, -1) {
		if m[2] == "0" || seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		failed = append(failed, m[1])
	}
	var f Finding
	if len(failed) > 0 {
		f.Step = failed[0]
		if len(failed) > 1 {
			f.Later = failed[1:]
		}
	}
	if all := stageErr.FindAllStringSubmatch(transcript, -1); len(all) > 0 {
		f.Stage = strings.TrimSpace(all[len(all)-1][1])
	}
	return f
}
