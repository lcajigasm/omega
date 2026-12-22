package cleaner

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"

	"github.com/lcajigasm/omega/internal/macpath"
)

// VolumeUsage counts regular files once per volume.
//
//   - Logical is the sum of file sizes, each inode counted once.
//   - Allocated is what the file system reports as used blocks.
//   - Reclaimable is the allocated size of files whose every hard link was
//     measured, so removing them all would return the blocks. It stays null
//     on file systems that share extents between files (APFS, Btrfs, XFS,
//     ZFS clones and snapshots) or when the file system cannot be told:
//     omega never promises savings it cannot prove.
//   - Freed is the free-space change observed around an operation; it is
//     null until RecordFreed is called.
type VolumeUsage struct {
	FileSystem  string `json:"file_system,omitempty"`
	Logical     int64  `json:"logical"`
	Allocated   *int64 `json:"allocated"`
	Reclaimable *int64 `json:"reclaimable"`
	Freed       *int64 `json:"freed"`
}

// detectFileSystem is replaced in tests.
var detectFileSystem = fileSystem

type meterFile struct {
	volume string
	alloc  int64
	links  uint64
	seen   uint64
}

// Meter measures trees without double-counting hard links across calls.
// It may be shared between goroutines through MeasureAlso.
type Meter struct {
	mu      sync.Mutex
	seen    map[fileID]*meterFile
	sample  map[string]string // volume → a path on it, for statfs
	clones  map[string]bool   // volume may share extents (or is unknown)
	Volumes map[string]*VolumeUsage
	Errors  []string
}

func (m *Meter) init() {
	if m.seen == nil {
		m.seen = map[fileID]*meterFile{}
		m.sample = map[string]string{}
		m.clones = map[string]bool{}
		m.Volumes = map[string]*VolumeUsage{}
	}
}

func (m *Meter) volume(key, path string) *VolumeUsage {
	v := m.Volumes[key]
	if v != nil {
		return v
	}
	v = &VolumeUsage{}
	m.Volumes[key] = v
	m.clones[key] = true
	if key != "unknown" {
		m.sample[key] = path
		if name, shares, ok := detectFileSystem(path); ok {
			v.FileSystem = name
			m.clones[key] = shares
		}
	}
	if !m.clones[key] {
		v.Reclaimable = new(int64)
	}
	return v
}

func (m *Meter) count(path string, info fs.FileInfo) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.init()
	key := "unknown"
	id, known := fileIDFrom(path, info)
	if known {
		if f := m.seen[id]; f != nil {
			f.seen++
			m.release(f)
			return false
		}
		key = strconv.FormatUint(id.dev, 10)
	}
	v := m.volume(key, path)
	v.Logical += info.Size()
	n, hasAlloc := Allocated(info)
	if hasAlloc {
		if v.Allocated == nil {
			v.Allocated = new(int64)
		}
		*v.Allocated += n
	}
	if known {
		links, ok := Links(info)
		if !ok || !hasAlloc {
			links = 0 // never reclaimable: links cannot be accounted for
		}
		f := &meterFile{volume: key, alloc: n, links: links, seen: 1}
		m.seen[id] = f
		m.release(f)
	}
	return true
}

// release credits a file once every one of its links has been measured.
func (m *Meter) release(f *meterFile) {
	if f.links == 0 || f.seen != f.links {
		return
	}
	if v := m.Volumes[f.volume]; v != nil && v.Reclaimable != nil {
		*v.Reclaimable += f.alloc
	}
}

// Measure returns additional logical bytes across successive roots.
// Unreadable folders and missing roots (an unplugged or disconnected
// volume) are recorded in Errors; what could be read is still counted.
func (m *Meter) Measure(ctx context.Context, root string) int64 {
	return m.MeasureAlso(ctx, root, nil)
}

// MeasureAlso walks root once and counts it in m and, when not nil, in
// also: a Meter shared by concurrent walks, so a total across many trees
// counts each inode once.
func (m *Meter) MeasureAlso(ctx context.Context, root string, also *Meter) int64 {
	var total int64
	fail := func(e error) {
		m.fail(e)
		if also != nil {
			also.fail(e)
		}
	}
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if ctx.Err() != nil {
			fail(ctx.Err())
			return filepath.SkipAll
		}
		if e != nil {
			fail(e)
			return nil
		}
		if runtime.GOOS == "darwin" && d.IsDir() {
			fi, err := d.Info()
			if err == nil {
				err = macpath.Local(p, fi)
			}
			if err != nil {
				fail(err)
				return filepath.SkipDir
			}
		}
		if d.Type().IsRegular() {
			i, e := d.Info()
			if e != nil {
				fail(e)
				return nil
			}
			if err := macpath.Local(p, i); err != nil {
				fail(err)
				return nil
			}
			if m.count(p, i) {
				total += i.Size()
			}
			if also != nil {
				also.count(p, i)
			}
		}
		return nil
	})
	// Anchor at the selected root so its parent survives a move of the tree.
	if info, err := os.Lstat(root); err == nil {
		if id, ok := fileIDFrom(root, info); ok {
			key := strconv.FormatUint(id.dev, 10)
			m.mu.Lock()
			if m.Volumes[key] != nil {
				m.sample[key] = root
			}
			m.mu.Unlock()
		}
	}
	return total
}

func (m *Meter) fail(e error) {
	m.mu.Lock()
	m.Errors = append(m.Errors, e.Error())
	m.mu.Unlock()
}

// Combined adds up every volume. Allocated and Reclaimable stay null unless
// every volume knows them.
func (m *Meter) Combined() VolumeUsage {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out VolumeUsage
	alloc, reclaim := int64(0), int64(0)
	knownAlloc, knownReclaim := len(m.Volumes) > 0, len(m.Volumes) > 0
	for _, v := range m.Volumes {
		out.Logical += v.Logical
		if v.FileSystem != "" && (out.FileSystem == "" || out.FileSystem == v.FileSystem) {
			out.FileSystem = v.FileSystem
		}
		if v.Allocated == nil {
			knownAlloc = false
		} else {
			alloc += *v.Allocated
		}
		if v.Reclaimable == nil {
			knownReclaim = false
		} else {
			reclaim += *v.Reclaimable
		}
	}
	if knownAlloc {
		out.Allocated = &alloc
	}
	if knownReclaim {
		out.Reclaimable = &reclaim
	}
	return out
}

// Partial reports whether some of what was asked could not be measured.
func (m *Meter) Partial() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.Errors) > 0
}

// FreeSpace reads available bytes for every measured volume.
func (m *Meter) FreeSpace() map[string]int64 {
	out := map[string]int64{}
	for key, path := range m.sample {
		dir := filepath.Dir(path)
		info, err := os.Stat(dir)
		if err != nil {
			continue
		}
		id, ok := fileIDFrom(dir, info)
		if !ok || strconv.FormatUint(id.dev, 10) != key {
			continue
		}
		if n, ok := Available(dir); ok {
			out[key] = n
		}
	}
	return out
}

// RecordFreed stores the observed change in free space since before (from
// FreeSpace). A volume that cannot be read again keeps Freed null. The
// value is what the volume reports, not what omega removed: other
// programs, snapshots and clones all show up in it.
func (m *Meter) RecordFreed(before map[string]int64) {
	after := m.FreeSpace()
	for key, b := range before {
		a, ok := after[key]
		v := m.Volumes[key]
		if !ok || v == nil {
			continue
		}
		delta := a - b
		v.Freed = &delta
	}
}
