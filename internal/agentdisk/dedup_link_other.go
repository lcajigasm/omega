//go:build !unix

package agentdisk

import "os"

func sameInode(a, b string) bool { return false }

func linkClone(src, dst string) (shared bool, err error) { return true, os.Link(src, dst) }
