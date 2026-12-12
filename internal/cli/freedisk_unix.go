//go:build !windows

package cli

import (
	"os"
	"syscall"
)

// systemFree is the free space of the disk that holds the system's data, in
// bytes; ok is false when it cannot be read.
func systemFree() (free uint64, ok bool) {
	free, _, ok = systemDisk()
	return free, ok
}

// systemDisk is free and total capacity of the system data volume, in bytes.
func systemDisk() (free, total uint64, ok bool) {
	path := "/"
	if _, err := os.Stat("/System/Volumes/Data"); err == nil {
		path = "/System/Volumes/Data"
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, 0, false
	}
	bsize := uint64(st.Bsize)
	return uint64(st.Bavail) * bsize, uint64(st.Blocks) * bsize, true
}
