//go:build !unix

package agentdisk

import "os"

func sameInode(a, b string) bool { return false }

func replaceWithLink(src, dst string) error {
	if err := os.Remove(dst); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.Link(src, dst)
}
