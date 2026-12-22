// Package sysdata explains macOS "System Data" honestly: what omega measured
// vs what Settings shows (they are not the same folder).
package sysdata

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"howett.net/plist"
)

// Report separates measured buckets from the opaque Settings figure.
type Report struct {
	Shared          []SharedVolume `json:"shared_volumes,omitempty"`
	ContainerFree   *int64         `json:"container_free_bytes,omitempty"`
	Purgeable       *int64         `json:"purgeable_bytes,omitempty"`
	Restricted      []string       `json:"restricted_paths,omitempty"`
	OS              string         `json:"os"`
	VolumeFree      int64          `json:"volume_free_bytes,omitempty"`
	VolumeTotal     int64          `json:"volume_total_bytes,omitempty"`
	Measured        []Bucket       `json:"measured"`
	MeasuredTotal   int64          `json:"measured_total_bytes"`
	SystemSnapshots *int           `json:"system_apfs_snapshots,omitempty"`
	DataSnapshots   *int           `json:"data_apfs_snapshots,omitempty"`
	LocalSnapshots  int            `json:"local_snapshots,omitempty"`
	SnapshotNote    string         `json:"snapshot_note,omitempty"`
	Honesty         []string       `json:"honesty"`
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
	r.inspectAPFS(ctx)
	r.SystemSnapshots = apfsCount(ctx, "/")
	r.DataSnapshots = apfsCount(ctx, "/System/Volumes/Data")
	if home == "" {
		r.Honesty = append(r.Honesty, "Home unavailable")
		return r
	}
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
		n, err := du(ctx, c.path)
		if err != nil {
			if errors.Is(err, os.ErrPermission) {
				r.Restricted = append(r.Restricted, c.path)
				r.Honesty = append(r.Honesty, c.path+": permission denied (possibly TCC)")
			} else if !errors.Is(err, os.ErrNotExist) {
				r.Honesty = append(r.Honesty, c.path+": measurement unavailable")
			}
			continue
		}
		if n <= 0 {
			continue
		}
		r.Measured = append(r.Measured, Bucket{ID: c.id, Title: c.title, Path: c.path, Bytes: n, Note: c.note})
		r.MeasuredTotal += n
	}
	r.Honesty = append(r.Honesty, fmt.Sprintf("Measured %d bytes vs %d available bytes. APFS clones can share blocks. Measured sizes are not reclaimable estimates. Cloud storage roots are excluded.", r.MeasuredTotal, r.VolumeFree))
	r.LocalSnapshots, r.SnapshotNote = snapshots(ctx)
	if r.LocalSnapshots > 0 {
		r.Honesty = append(r.Honesty, fmt.Sprintf("%d local Time Machine snapshots are present; their reclaimable space is unknown", r.LocalSnapshots))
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

func du(ctx context.Context, path string) (int64, error) {
	// Never follow a redirected ancestor into iCloud Drive. du -P uses
	// metadata only, does not traverse symlinks and stays on one volume.
	var ancestors []string
	for p := path; filepath.Dir(p) != p; p = filepath.Dir(p) {
		ancestors = append(ancestors, p)
	}
	for i := len(ancestors) - 1; i >= 0; i-- {
		fi, err := os.Lstat(ancestors[i])
		if err != nil {
			return 0, err
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return 0, os.ErrInvalid
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := runCmd(ctx, "du", "-skxP", path)
	if err != nil {
		if strings.Contains(out, "Operation not permitted") || strings.Contains(out, "Permission denied") {
			return 0, os.ErrPermission
		}
		return 0, err
	}
	fields := strings.Fields(out)
	if len(fields) == 0 {
		return 0, os.ErrInvalid
	}
	kb, err := strconv.ParseInt(fields[0], 10, 64)
	return kb * 1024, err
}

type SharedVolume struct {
	Name          string `json:"name"`
	CapacityInUse int64  `json:"bytes"`
}

func (r *Report) inspectAPFS(ctx context.Context) {
	var info struct {
		APFSContainerReference string
		PurgeableSpace         *int64
	}
	raw, err := runCmd(ctx, "diskutil", "info", "-plist", "/System/Volumes/Data")
	if err == nil {
		_, err = plist.Unmarshal([]byte(raw), &info)
	}
	if err != nil || info.APFSContainerReference == "" {
		r.Honesty = append(r.Honesty, "APFS container unavailable")
		return
	}
	r.Purgeable = info.PurgeableSpace
	if r.Purgeable == nil {
		r.Honesty = append(r.Honesty, "Purgeable bytes unavailable, excluded from free space")
	}
	var list struct {
		Containers []struct {
			ContainerReference string
			CapacityFree       *int64
			Volumes            []SharedVolume
		}
	}
	raw, err = runCmd(ctx, "diskutil", "apfs", "list", "-plist")
	if err == nil {
		_, err = plist.Unmarshal([]byte(raw), &list)
	}
	if err == nil {
		for _, c := range list.Containers {
			if c.ContainerReference == info.APFSContainerReference {
				r.ContainerFree = c.CapacityFree
				r.Shared = c.Volumes
				return
			}
		}
	}
	r.Honesty = append(r.Honesty, "Shared volume inventory unavailable")
}

// Count per volume. Time Machine snapshots may already be included.
func apfsCount(ctx context.Context, volume string) *int {
	raw, err := runCmd(ctx, "diskutil", "apfs", "listSnapshots", volume, "-plist")
	if err != nil {
		return nil
	}
	var doc map[string]any
	if _, err = plist.Unmarshal([]byte(raw), &doc); err != nil {
		return nil
	}
	snapshots, ok := doc["Snapshots"].([]any)
	if !ok {
		return nil
	}
	n := len(snapshots)
	return &n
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
	return n, "Local snapshots are managed by macOS; deletion shortens local backup history"
}

// DataContainerFree samples only the Data container, without walking user files.
func DataContainerFree(ctx context.Context) *int64 {
	var report Report
	if goos == "darwin" {
		report.inspectAPFS(ctx)
	}
	return report.ContainerFree
}
