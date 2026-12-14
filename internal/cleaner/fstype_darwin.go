//go:build darwin

package cleaner

import (
	"strings"
	"syscall"
)

// fileSystem names the file system holding path and says whether files on
// it can share extents (clones), which makes per-file savings unknowable.
func fileSystem(path string) (name string, shares bool, ok bool) {
	var s syscall.Statfs_t
	if syscall.Statfs(path, &s) != nil {
		return "", true, false
	}
	var b strings.Builder
	for _, c := range s.Fstypename {
		if c == 0 {
			break
		}
		b.WriteByte(byte(c))
	}
	name = b.String()
	switch name {
	case "hfs", "msdos", "exfat", "tmpfs":
		return name, false, true
	}
	// apfs clones; network and unknown file systems cannot be judged.
	return name, true, true
}
