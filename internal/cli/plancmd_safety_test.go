package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/plan"
	"github.com/lcajigasm/omega/internal/quarantine"
)

func TestPlanCheckJSON(t *testing.T) {
	for _, kind := range []string{"valid", "expired", "tampered", "absent"} {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "target")
			if err := os.WriteFile(file, nil, 0600); err != nil {
				t.Fatal(err)
			}
			ttl := time.Hour
			if kind == "expired" {
				ttl = time.Nanosecond
			}
			p, err := plan.Generate([]plan.Mutation{{Action: "quarantine", Original: file, ID: "target"}}, ttl)
			if err != nil {
				t.Fatal(err)
			}
			if kind == "tampered" {
				p.Mutations[0].Original += "other"
			}
			if kind == "absent" {
				if err := os.Remove(file); err != nil {
					t.Fatal(err)
				}
			}
			path := filepath.Join(dir, "plan")
			if err := p.Save(path); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			cmd := planCmd()
			cmd.SetOut(&out)
			cmd.SetErr(&bytes.Buffer{})
			cmd.SilenceUsage = true
			cmd.SetArgs([]string{"check", "--json", path})
			err = cmd.Execute()
			var got struct {
				Valid bool
				Cause string
			}
			if e := json.Unmarshal(out.Bytes(), &got); e != nil {
				t.Fatal(e, out.String())
			}
			if got.Valid != (kind == "valid") || got.Valid != (err == nil) || got.Valid != (got.Cause == "") {
				t.Fatal(got, err)
			}
			out.Reset()
			if err := runPlanShow(&out, path, true); err != nil {
				t.Fatal(err)
			}
			var loaded plan.Plan
			if err := json.Unmarshal(out.Bytes(), &loaded); err != nil || loaded.Digest != p.Digest {
				t.Fatal(err, out.String())
			}
		})
	}
}

func TestPlanMixedPurgeConsent(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(dir, "data"))
	j, err := quarantine.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	src, moved := filepath.Join(dir, "src"), filepath.Join(dir, "moved")
	for _, file := range []string{src, moved} {
		if err := os.WriteFile(file, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	e, err := quarantine.MoveRecord(j, filepath.Join(dir, "original"), moved, "test", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	p, err := plan.Generate([]plan.Mutation{{ID: "move", Action: "quarantine", Original: src}, {ID: e.ID, Action: "purge", Original: e.Original, Moved: moved}}, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "batch")
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runPlanApply(&out, path, true, false); err == nil || !strings.Contains(err.Error(), "--allow-purge") {
		t.Fatal(err)
	}
	// Windows may print 8.3 short paths; match basenames and action words.
	for _, part := range []string{p.Digest, filepath.Base(src), filepath.Base(moved), filepath.Base(e.Original), "purge", "quarantine"} {
		if !strings.Contains(out.String(), part) {
			t.Fatal(out.String())
		}
	}
	for _, file := range []string{src, moved} {
		if _, err := os.Stat(file); err != nil {
			t.Fatal(err)
		}
	}
	if runtime.GOOS == "windows" {
		// Quarantine moves need a system trash; Windows has none from Go.
		return
	}
	if err := runPlanApply(&out, path, true, true); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{src, moved} {
		if _, err := os.Stat(file); !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
}
