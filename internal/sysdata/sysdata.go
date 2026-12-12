// Package sysdata explains macOS "System Data" honestly: what omega measured
// vs what Settings shows (they are not the same folder).
package sysdata

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Report separates measured buckets from the opaque Settings figure.
type Report struct {
	OS             string   `json:"os"`
	VolumeFree     int64    `json:"volume_free_bytes,omitempty"`
	VolumeTotal    int64    `json:"volume_total_bytes,omitempty"`
	Measured       []Bucket `json:"measured"`
	MeasuredTotal  int64    `json:"measured_total_bytes"`
	LocalSnapshots int      `json:"local_snapshots,omitempty"`
	SnapshotNote   string   `json:"snapshot_note,omitempty"`
	Honesty        []string `json:"honesty"`
}

// Bucket is one measured contributor.
type Bucket struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Path  string `json:"path,omitempty"`
	Bytes int64  `json:"bytes"`
	Note  string `json:"note,omitempty"`
}

var (
	goos     = runtime.GOOS
	userHome = os.UserHomeDir
	runCmd   = func(ctx context.Context, name string, args ...string) (string, error) {
		out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
		return string(out), err
	}
)

// Assess builds an honest System Data explanation for this machine.
func Assess(ctx context.Context) Report {
	r := Report{OS: goos}
	r.Honesty = []string{
		"System Settings → General → Storage → System Data is not a single folder omega can empty",
		"That figure mixes caches, VM swap, local Time Machine snapshots, iOS backups, and sealed system data",
		"omega only lists what it can measure under your home and known paths; the Settings total can be larger",
	}
	if goos != "darwin" {
		r.Honesty = append(r.Honesty, "System Data is a macOS Storage category; on this OS omega reports free disk instead")
		r.VolumeFree, r.VolumeTotal = volume(ctx, "/")
		return r
	}
	home, _ := userHome()
	r.VolumeFree, r.VolumeTotal = volume(ctx, "/")
	type cand struct {
		id, title, path, note string
	}
	for _, c := range []cand{
		{"caches", "User Library Caches", filepath.Join(home, "Library/Caches"), "Safe to clear selectively; apps rebuild"},
		{"logs", "User Library Logs", filepath.Join(home, "Library/Logs"), "Old crash reports and app logs"},
		{"ios-backups", "Local iOS backups", filepath.Join(home, "Library/Application Support/MobileSync/Backup"), "Device backups kept on this Mac"},
		{"mail-downloads", "Mail Downloads", filepath.Join(home, "Library/Containers/com.apple.mail/Data/Library/Mail Downloads"), ""},
		{"composer-caches", "CoreSimulator caches", filepath.Join(home, "Library/Developer/CoreSimulator/Caches"), "Xcode simulator caches"},
		{"docker-raw", "Docker Desktop disk image", filepath.Join(home, "Library/Containers/com.docker.docker/Data/vms/0/data/Docker.raw"), "Sparse image; Settings may attribute it to System Data"},
		{"orb-img", "OrbStack disk image", filepath.Join(home, "Library/Group Containers/HUAQ24HBR6.dev.orbstack/data/data.img"), ""},
	} {
		n := du(ctx, c.path)
		if n <= 0 {
			continue
		}
		r.Measured = append(r.Measured, Bucket{ID: c.id, Title: c.title, Path: c.path, Bytes: n, Note: c.note})
		r.MeasuredTotal += n
	}
	r.LocalSnapshots, r.SnapshotNote = snapshots(ctx)
	if r.LocalSnapshots > 0 {
		r.Honesty = append(r.Honesty, fmt.Sprintf("%d local Time Machine snapshots are present; they inflate System Data until macOS purges them (tmutil deletelocalsnapshots)", r.LocalSnapshots))
	}
	return r
}

func volume(ctx context.Context, path string) (free, total int64) {
	out, err := runCmd(ctx, "df", "-k", path)
	if err != nil {
		return 0, 0
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) < 2 {
		return 0, 0
	}
	f := strings.Fields(lines[len(lines)-1])
	if len(f) < 4 {
		return 0, 0
	}
	tot, _ := strconv.ParseInt(f[1], 10, 64)
	av, _ := strconv.ParseInt(f[3], 10, 64)
	return av * 1024, tot * 1024
}

func du(ctx context.Context, path string) int64 {
	if _, err := os.Stat(path); err != nil {
		return 0
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := runCmd(ctx, "du", "-sk", path)
	if err != nil {
		return 0
	}
	f := strings.Fields(out)
	if len(f) == 0 {
		return 0
	}
	kb, _ := strconv.ParseInt(f[0], 10, 64)
	return kb * 1024
}

func snapshots(ctx context.Context) (int, string) {
	out, err := runCmd(ctx, "tmutil", "listlocalsnapshots", "/")
	if err != nil {
		return 0, "tmutil unavailable"
	}
	n := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "com.apple.TimeMachine") {
			n++
		}
	}
	return n, "Local snapshots are managed by macOS; deleting them frees System Data but shortens local backup history"
}
