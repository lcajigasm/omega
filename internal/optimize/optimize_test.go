package optimize

import (
	"context"
	"os"
	"testing"
)

func TestAssessFillsSkipReasons(t *testing.T) {
	oldGOOS, oldLook, oldStat, oldHome := goos, lookPath, stat, userHome
	defer func() { goos, lookPath, stat, userHome = oldGOOS, oldLook, oldStat, oldHome }()
	goos = "darwin"
	userHome = func() (string, error) { return t.TempDir(), nil }
	lookPath = func(string) (string, error) { return "", os.ErrNotExist }
	stat = func(string) (os.FileInfo, error) { return nil, os.ErrNotExist }

	rep := Assess(context.Background())
	if len(rep.Ready)+len(rep.Skipped) == 0 {
		t.Fatal("expected tasks")
	}
	for _, tsk := range rep.Skipped {
		if tsk.Skip == "" {
			t.Fatalf("skipped %s has no reason", tsk.ID)
		}
		if tsk.Ready {
			t.Fatalf("skipped %s marked ready", tsk.ID)
		}
	}
}

func TestAssessReadyWhenToolsExist(t *testing.T) {
	oldGOOS, oldLook := goos, lookPath
	defer func() { goos, lookPath = oldGOOS, oldLook }()
	goos = "darwin"
	lookPath = func(file string) (string, error) { return "/usr/bin/" + file, nil }
	userHome = func() (string, error) { return t.TempDir(), nil }
	stat = func(string) (os.FileInfo, error) { return nil, os.ErrNotExist }
	runCmd = func(context.Context, string, ...string) (string, error) { return "", os.ErrNotExist }

	rep := Assess(context.Background())
	var readyIDs []string
	for _, tsk := range rep.Ready {
		readyIDs = append(readyIDs, tsk.ID)
	}
	for _, want := range []string{"ql-cache", "dns-flush", "font-cache", "local-snapshots"} {
		found := false
		for _, id := range readyIDs {
			if id == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("want ready %s, got %v (skipped=%v)", want, readyIDs, skipIDs(rep))
		}
	}
}

func skipIDs(rep Report) []string {
	var out []string
	for _, t := range rep.Skipped {
		out = append(out, t.ID+":"+t.Skip)
	}
	return out
}
