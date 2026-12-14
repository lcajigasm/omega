package rescue

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/lcajigasm/omega/internal/cleaner"
	"github.com/lcajigasm/omega/internal/config"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

type CacheEntry struct {
	Path      string `json:"path"`
	Cost      int    `json:"rebuild_cost"`
	Logical   int64  `json:"logical"`
	Allocated int64  `json:"allocated"`
	Removed   bool   `json:"removed"`
	info      os.FileInfo
}

// Modes of a SpaceReport: what the run was allowed to do.
const (
	ModeReport     = "report"     // asked only to list
	ModeDiagnostic = "diagnostic" // asked to apply, but could not do so safely
	ModeApplied    = "applied"    // journaled removals were attempted
)

type SpaceReport struct {
	Mode      string       `json:"mode"`
	Entries   []CacheEntry `json:"entries"`
	Warnings  []string     `json:"warnings,omitempty"`
	Journal   string       `json:"journal,omitempty"`
	FreeDelta *int64       `json:"observed_free_delta"`
}

var goBlob = regexp.MustCompile("^[0-9a-f]{2}/[0-9a-f]{64}-d$")
var pipBlob = regexp.MustCompile(`^([0-9a-f]/){5}[0-9a-f]{56}\.body$`)

// Space uses only the local cache. No package manager, network or model.
func Space(ctx context.Context, apply bool) (SpaceReport, error) {
	root, e := os.UserCacheDir()
	if e != nil {
		return SpaceReport{}, e
	}
	return recoverSpace(ctx, root, config.StateDir(), apply, time.Now())
}
func recoverSpace(ctx context.Context, root, state string, apply bool, now time.Time) (SpaceReport, error) {
	r := SpaceReport{Mode: ModeReport}
	if apply {
		// Until the journal is written, a request to apply is only a diagnosis.
		r.Mode = ModeDiagnostic
	}
	if !filepath.IsAbs(root) {
		return r, fmt.Errorf("cache root must be absolute")
	}
	root, e := filepath.EvalSymlinks(root)
	if e != nil {
		return r, e
	}
	for _, spec := range []struct {
		dir     string
		pattern *regexp.Regexp
		cost    int
	}{{"go-build", goBlob, 1}, {"pip/http-v2", pipBlob, 3}} {
		dir := filepath.Join(root, spec.dir)
		real, e := filepath.EvalSymlinks(dir)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil || real != dir {
			r.Warnings = append(r.Warnings, "unavailable: "+dir)
			continue
		}
		e = filepath.WalkDir(dir, func(path string, d os.DirEntry, e error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if e != nil {
				return e
			}
			rel, _ := filepath.Rel(dir, path)
			if !d.Type().IsRegular() || !spec.pattern.MatchString(filepath.ToSlash(rel)) {
				return nil
			}
			i, e := d.Info()
			if e != nil {
				return e
			}
			if !i.ModTime().Before(now.Add(-30 * 24 * time.Hour)) {
				return nil
			}
			n, ok := cleaner.Allocated(i)
			if !ok || n <= 0 || !cleaner.SingleLink(i) {
				return nil
			}
			r.Entries = append(r.Entries, CacheEntry{Path: path, Cost: spec.cost, Logical: i.Size(), Allocated: n, info: i})
			return nil
		})
		if e != nil {
			r.Warnings = append(r.Warnings, e.Error())
		}
	}
	sort.Slice(r.Entries, func(i, j int) bool {
		a, b := r.Entries[i], r.Entries[j]
		return a.Allocated*int64(b.Cost) > b.Allocated*int64(a.Cost)
	})
	if !apply || len(r.Entries) == 0 || len(r.Warnings) > 0 {
		return r, ctx.Err()
	}
	// Without a durable journal nothing is removed: report only.
	if e = os.MkdirAll(state, 0700); e != nil {
		r.Warnings = append(r.Warnings, e.Error())
		return r, nil
	}
	f, e := os.CreateTemp(state, "rescue-*.jsonl")
	if e != nil {
		r.Warnings = append(r.Warnings, e.Error())
		return r, nil
	}
	defer f.Close()
	r.Journal = f.Name()
	r.Mode = ModeApplied
	before, ok := cleaner.Available(root)
	enc := json.NewEncoder(f)
	journalFailed := false
	for idx := range r.Entries {
		a := &r.Entries[idx]
		if ctx.Err() != nil {
			return r, ctx.Err()
		}
		if e = cleaner.CheckIdle(ctx, a.Path, false); e != nil {
			r.Warnings = append(r.Warnings, e.Error())
			continue
		}
		if e = enc.Encode(a); e == nil {
			e = f.Sync()
		}
		if e != nil {
			r.Warnings = append(r.Warnings, e.Error())
			journalFailed = true
			break
		}
		real, e := filepath.EvalSymlinks(a.Path)
		i, statErr := os.Lstat(a.Path)
		if e != nil || real != a.Path || statErr != nil || !os.SameFile(i, a.info) || !cleaner.SingleLink(i) || !i.ModTime().Equal(a.info.ModTime()) || i.Size() != a.Logical {
			r.Warnings = append(r.Warnings, "changed: "+a.Path)
			continue
		}
		if e = os.Remove(a.Path); e != nil {
			r.Warnings = append(r.Warnings, e.Error())
			continue
		}
		a.Removed = true
		if e = enc.Encode(a); e == nil {
			e = f.Sync()
		}
		if e != nil {
			r.Warnings = append(r.Warnings, e.Error())
			break
		}
	}
	if after, read := cleaner.Available(root); ok && read {
		delta := after - before
		r.FreeDelta = &delta
	}
	if journalFailed && !r.removed() {
		// The journal could not hold even the first intent: nothing was
		// touched, so this run was a diagnosis.
		r.Mode = ModeDiagnostic
		if i, e := f.Stat(); e == nil && i.Size() == 0 {
			f.Close()
			if os.Remove(r.Journal) == nil {
				r.Journal = ""
			}
		}
	}
	return r, nil
}

func (r SpaceReport) removed() bool {
	for _, a := range r.Entries {
		if a.Removed {
			return true
		}
	}
	return false
}
