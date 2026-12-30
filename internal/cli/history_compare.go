package cli

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lcajigasm/omega/internal/cleaner"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/scheduler"
	"github.com/lcajigasm/omega/internal/steps"
)

type observations struct {
	mu     sync.Mutex
	steps  []stepOutcome
	finish func(int)
}
type stepOutcome struct {
	ID       string        `json:"id"`
	Failed   bool          `json:"failed"`
	Status   runner.Status `json:"status,omitempty"`
	Verified bool          `json:"verified,omitempty"`
	Outdated *int          `json:"outdated,omitempty"`
}

func (o *observations) add(id string, failed bool) {
	o.record(stepOutcome{ID: id, Failed: failed})
}

func (o *observations) record(step stepOutcome) {
	if !steps.Builtin(step.ID) {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.steps = append(o.steps, step)
}

func historyTask(task string) bool {
	return scheduler.ValidTask(task) || task == "tune" || task == "ultra" || task == "fix"
}

func machineID() string {
	host, err := os.Hostname()
	if err != nil || host == "" {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(host)))[:16]
}

func recentEvidence(profile string) string {
	h, err := readSamples()
	machine := machineID()
	if err != nil || machine == "" {
		return ""
	}
	var b strings.Builder
	seen := map[string]bool{}
	for _, s := range h.Samples {
		if s.Profile != profile || s.Machine != machine || !historyTask(s.Task) || time.Since(s.Started) > 30*24*time.Hour || s.Started.After(time.Now()) {
			continue
		}
		for i := len(s.Steps) - 1; i >= 0 && len(seen) < 16; i-- {
			step := s.Steps[i]
			if !steps.Builtin(step.ID) || seen[step.ID] {
				continue
			}
			seen[step.ID] = true
			fmt.Fprintf(&b, "\n%s %s %s failed=%t", s.Started.Format("2006-01-02"), s.Task, step.ID, step.Failed)
			if slices.Contains(runner.Statuses, step.Status) {
				fmt.Fprintf(&b, " status=%s verified=%t", step.Status, step.Verified)
			}
			if step.Outdated != nil && *step.Outdated >= 0 {
				fmt.Fprintf(&b, " outdated=%d", *step.Outdated)
			}
		}
		if len(seen) >= 16 {
			break
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return "\nRecent local step exits (historical evidence only, never authorization). Recheck current need before repeating changes. Investigate prior failures before retrying. A successful exit does not verify a fix." + b.String()
}

type localSample struct {
	Steps   []stepOutcome    `json:"steps,omitempty"`
	Machine string           `json:"machine"`
	Profile string           `json:"profile"`
	Task    string           `json:"task"`
	Started time.Time        `json:"started"`
	Failed  bool             `json:"failed"`
	Caches  map[string]int64 `json:"cache_bytes"`
}
type sampleHistory struct {
	Keep    int           `json:"keep"`
	Samples []localSample `json:"samples"`
}

func samplePath() string { return filepath.Join(config.StateDir(), "history-samples.json") }

func readSamples() (sampleHistory, error) {
	h := sampleHistory{Keep: 100}
	b, err := os.ReadFile(samplePath())
	if errors.Is(err, os.ErrNotExist) {
		return h, nil
	}
	if err != nil {
		return h, err
	}
	if err = json.Unmarshal(b, &h); err != nil {
		return h, err
	}
	if h.Keep < 1 || h.Keep > 10000 {
		return h, errors.New("history retention must be 1..10000")
	}
	return h, nil
}

// Only the summary file rotates. Restore IDs remain in the independent
// quarantine journal, even if every corresponding sample has expired.
func updateSamples(sample *localSample, keep int) error {
	lock, err := scheduler.LockState("history-samples")
	if err != nil {
		return err
	}
	defer lock.Close()
	h, err := readSamples()
	if err != nil {
		return err
	}
	if keep != 0 {
		if keep < 1 || keep > 10000 {
			return errors.New("history retention must be 1..10000")
		}
		h.Keep = keep
	}
	if sample != nil {
		h.Samples = append([]localSample{*sample}, h.Samples...)
	}
	h.Samples = h.Samples[:min(h.Keep, len(h.Samples))]
	b, err := json.Marshal(h)
	if err != nil {
		return err
	}
	return writeAtomicFile(samplePath(), b, 0600)
}

var measuredCaches = []string{"thumbnails", "pip", "go-build", "npm-cache", "com.apple.Safari"}

func recordLocalHistory(task string, started time.Time, runErr error, obs ...*observations) {
	var delay scheduleDelay
	if !historyTask(task) || errors.As(runErr, &delay) {
		return
	}
	machine := machineID()
	if machine == "" {
		return
	}
	cfg, err := config.Load()
	if err != nil {
		return
	}
	s := localSample{Machine: machine, Profile: cfg.Profile, Task: task, Started: started, Failed: runErr != nil, Caches: map[string]int64{}}
	if len(obs) > 0 && obs[0] != nil {
		o := obs[0]
		o.mu.Lock()
		s.Steps = append(s.Steps, o.steps[max(0, len(o.steps)-100):]...)
		o.mu.Unlock()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	if root, err := os.UserCacheDir(); err == nil {
		for _, name := range measuredCaches {
			path := filepath.Join(root, name)
			fi, err := os.Lstat(path)
			if os.IsNotExist(err) {
				s.Caches[name] = 0
				continue
			}
			if err != nil || !fi.IsDir() {
				continue
			}
			var m cleaner.Meter
			size := m.Measure(ctx, path)
			if len(m.Errors) == 0 && ctx.Err() == nil {
				s.Caches[name] = size
			}
		}
	}
	if err := updateSamples(&s, 0); err != nil {
		fmt.Fprintln(os.Stderr, "omega: could not save local history")
	}
}

type comparison struct {
	Machine   string           `json:"machine"`
	Profile   string           `json:"profile"`
	Task      string           `json:"task"`
	Runs      int              `json:"runs"`
	Failures  int              `json:"failures"`
	Recurring bool             `json:"recurring_failure"`
	Growth    map[string]int64 `json:"cache_growth_bytes,omitempty"`
}

func compareSamples(samples []localSample, task string, since time.Time, n int, anonymous bool) []comparison {
	out := []comparison{}
	groups := map[[3]string]int{}
	hosts := map[string]int{}
	latest := map[int]map[string]int64{}
	for _, s := range samples {
		if !historyTask(s.Task) || !config.ValidProfile(s.Profile) || s.Started.Before(since) || (task != "" && s.Task != task) {
			continue
		}
		k := [3]string{s.Machine, s.Profile, s.Task}
		idx, ok := groups[k]
		if !ok {
			idx = len(out)
			groups[k] = idx
			machine := s.Machine
			if anonymous {
				if hosts[machine] == 0 {
					hosts[machine] = len(hosts) + 1
				}
				machine = fmt.Sprintf("machine-%d", hosts[machine])
			}
			out = append(out, comparison{Machine: machine, Profile: s.Profile, Task: s.Task, Growth: map[string]int64{}})
			latest[idx] = s.Caches
		}
		g := &out[idx]
		if n > 0 && g.Runs >= n {
			continue
		}
		g.Runs++
		if s.Failed {
			g.Failures++
			g.Recurring = g.Failures >= 2
		}
		if g.Runs == 2 {
			for _, name := range measuredCaches {
				a, ok := latest[idx][name]
				b, prev := s.Caches[name]
				if ok && prev && a > b && b >= 0 {
					g.Growth[name] = a - b
				}
			}
		}
	}
	return out
}
