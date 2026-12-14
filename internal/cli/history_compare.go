package cli

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/lcajigasm/omega/internal/cleaner"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/scheduler"
)

type localSample struct {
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

func recordLocalHistory(task string, started time.Time, runErr error) {
	var delay scheduleDelay
	if !scheduler.ValidTask(task) || errors.As(runErr, &delay) {
		return
	}
	host, err := os.Hostname()
	if err != nil || host == "" {
		return
	}
	cfg, err := config.Load()
	if err != nil {
		return
	}
	s := localSample{Machine: fmt.Sprintf("%x", sha256.Sum256([]byte(host)))[:16], Profile: cfg.Profile, Task: task, Started: started, Failed: runErr != nil, Caches: map[string]int64{}}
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
		if !scheduler.ValidTask(s.Task) || !config.ValidProfile(s.Profile) || s.Started.Before(since) || (task != "" && s.Task != task) {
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
