package sysdata

import (
	"context"
	"errors"
	"howett.net/plist"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAssessHonestyAlwaysPresent(t *testing.T) {
	oldCmd := runCmd
	defer func() { runCmd = oldCmd }()
	old := goos
	defer func() { goos = old }()
	goos = "linux"
	runCmd = func(context.Context, string, ...string) (string, error) {
		return "Filesystem 1K-blocks Used Available\n/dev/disk 100 40 60 /\n", nil
	}
	rep := Assess(context.Background())
	if len(rep.Honesty) == 0 {
		t.Fatal("expected honesty lines")
	}
	joined := strings.Join(rep.Honesty, "\n")
	if !strings.Contains(joined, "System Data") && !strings.Contains(joined, "macOS") {
		t.Fatalf("honesty=%q", joined)
	}
}

func TestAPFSAndRestrictedBuckets(t *testing.T) {
	old, home, cmd := goos, userHome, runCmd
	defer func() { goos, userHome, runCmd = old, home, cmd }()
	goos = "darwin"
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	userHome = func() (string, error) { return root, nil }
	for _, dir := range []string{"Caches", "Logs", "Mobile Documents"} {
		if err := os.MkdirAll(filepath.Join(root, "Library", dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "Library/Mobile Documents"), filepath.Join(root, "Library/Application Support")); err != nil {
		t.Skip(err)
	}
	encode := func(v any) string {
		b, e := plist.Marshal(v, plist.XMLFormat)
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	runCmd = func(_ context.Context, name string, args ...string) (string, error) {
		switch name {
		case "df":
			return "fs total used available\ndisk 100 40 60 /", nil
		case "diskutil":
			if args[1] == "listSnapshots" {
				if args[2] == "/" {
					return encode(map[string]any{"Snapshots": []any{map[string]any{"Name": "update"}}}), nil
				}
				return encode(map[string]any{"Snapshots": []any{}}), nil
			}
			if args[0] == "info" {
				return encode(map[string]any{"APFSContainerReference": "disk3", "PurgeableSpace": 200}), nil
			}
			return encode(map[string]any{"Containers": []any{map[string]any{"ContainerReference": "disk3", "CapacityFree": 300, "Volumes": []any{map[string]any{"Name": "Data", "CapacityInUse": 55}}}}}), nil
		case "du":
			if strings.HasSuffix(args[1], "Caches") {
				return "10 cache", nil
			}
			if strings.HasSuffix(args[1], "Logs") {
				return "Operation not permitted", errors.New("denied")
			}
			t.Fatal(args)
		case "tmutil":
			return "com.apple.TimeMachine.2026", nil
		}
		return "", errors.New("unexpected")
	}
	r := Assess(context.Background())
	if r.SystemSnapshots == nil || *r.SystemSnapshots != 1 || r.DataSnapshots == nil || *r.DataSnapshots != 0 {
		t.Fatal("wrong snapshot count")
	}
	if r.MeasuredTotal != 10240 || r.VolumeFree != 60*1024 || r.LocalSnapshots != 1 || len(r.Restricted) != 1 || len(r.Shared) != 1 || r.Shared[0].CapacityInUse != 55 || r.ContainerFree == nil || *r.ContainerFree != 300 || r.Purgeable == nil || *r.Purgeable != 200 {
		t.Fatalf("%+v", r)
	}
	if _, err := du(context.Background(), filepath.Join(root, "Library/Application Support")); !errors.Is(err, os.ErrInvalid) {
		t.Fatal(err)
	}
}
