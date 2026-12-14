//go:build linux

package cleaner

import "syscall"

// fileSystem names the file system holding path and says whether files on
// it can share extents (reflinks, snapshots), which makes per-file savings
// unknowable.
func fileSystem(path string) (name string, shares bool, ok bool) {
	var s syscall.Statfs_t
	if syscall.Statfs(path, &s) != nil {
		return "", true, false
	}
	switch uint64(s.Type) {
	case 0xEF53:
		return "ext4", false, true
	case 0x01021994:
		return "tmpfs", false, true
	case 0x4d44:
		return "vfat", false, true
	case 0x2011BAB0:
		return "exfat", false, true
	case 0x9123683E:
		return "btrfs", true, true
	case 0x58465342:
		return "xfs", true, true
	case 0x2FC12FC1:
		return "zfs", true, true
	case 0xCA451A4E:
		return "bcachefs", true, true
	}
	return "", true, true
}
