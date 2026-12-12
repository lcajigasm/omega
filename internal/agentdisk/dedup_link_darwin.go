//go:build darwin

package agentdisk

import "golang.org/x/sys/unix"

func linkClone(src, dst string) error {
	return unix.Clonefile(src, dst, 0)
}
