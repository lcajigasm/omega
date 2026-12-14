//go:build darwin

package agentdisk

import "golang.org/x/sys/unix"

// linkClone makes an APFS clone: blocks are shared until either copy is
// written, so the two files stay independent.
func linkClone(src, dst string) (shared bool, err error) {
	return false, unix.Clonefile(src, dst, 0)
}
