package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/quarantine"
)

func TestHistoryCompareRotationAndAnonymous(t *testing.T) {
	isolateConfig(t)
	j, err := quarantine.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	if err := j.Add(quarantine.Entry{ID: "restore-me", Original: "private", Moved: "moved", MovedAt: time.Now(), TTL: time.Hour}); err != nil {
		t.Fatal(err)
	}
	sample := localSample{Machine: "private-host", Profile: "dev", Task: "clean", Started: time.Now(), Failed: true}
	for _, size := range []int64{12, 5, 25} {
		sample.Caches = map[string]int64{"pip": size, "secret-path": size}
		if err := updateSamples(&sample, 0); err != nil {
			t.Fatal(err)
		}
	}
	out, err := execRoot(t, "history", "--retain", "2", "--anonymous")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "private") || strings.Contains(out, "secret") || strings.Contains(out, "restore-me") {
		t.Fatal(out)
	}
	var rows []comparison
	if err := json.Unmarshal([]byte(out), &rows); err != nil || len(rows) != 1 || !rows[0].Recurring || rows[0].Runs != 2 || rows[0].Growth["pip"] != 20 {
		t.Fatalf("%s %v", out, err)
	}
	h, err := readSamples()
	if err != nil || len(h.Samples) != 2 || h.Keep != 2 {
		t.Fatalf("%+v %v", h, err)
	}
	j, err = quarantine.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := j.FindByID("restore-me"); !ok {
		t.Fatal("restore reference lost")
	}
	sample.Profile = "desk"
	h.Samples = append(h.Samples, sample)
	sample.Machine = "another"
	h.Samples = append(h.Samples, sample)
	if rows := compareSamples(h.Samples, "", time.Time{}, 0, true); len(rows) != 3 || rows[1].Recurring || rows[2].Recurring {
		t.Fatalf("%+v", rows)
	}
	if info, err := os.Stat(samplePath()); err != nil || info.Size() == 0 {
		t.Fatal(err)
	}
}

func TestHistoryCapturesLocalCache(t *testing.T) {
	isolateConfig(t)
	home := t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE", "LocalAppData", "XDG_CACHE_HOME"} {
		t.Setenv(key, home)
	}
	root, err := os.UserCacheDir()
	if err != nil || !strings.HasPrefix(root, home) {
		t.Skip("no isolated cache")
	}
	path := filepath.Join(root, "pip")
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	for _, data := range []string{"a", "abcd"} {
		if err := os.WriteFile(filepath.Join(path, "sample"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		recordLocalHistory("clean", time.Now(), nil)
	}
	h, err := readSamples()
	if err != nil {
		t.Fatal(err)
	}
	rows := compareSamples(h.Samples, "clean", time.Time{}, 5, false)
	if len(rows) != 1 || rows[0].Growth["pip"] != 3 {
		t.Fatalf("%+v", rows)
	}
}
