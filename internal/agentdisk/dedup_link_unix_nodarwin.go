//go:build unix && !darwin

package agentdisk

import "os"

func linkClone(src, dst string) error {
	return os.Link(src, dst)
}
