//go:build unix && !darwin

package agentdisk

import (
	"os"

	"golang.org/x/sys/unix"
)

// linkClone prefers a reflink (Btrfs, XFS), which shares blocks but keeps
// the files apart: a write through one path never shows through the other.
// Elsewhere it falls back to a hard link and reports it as shared, so the
// caller seals it read-only.
func linkClone(src, dst string) (shared bool, err error) {
	if reflink(src, dst) == nil {
		return false, nil
	}
	return true, os.Link(src, dst)
}

func reflink(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	fi, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fi.Mode().Perm())
	if err != nil {
		return err
	}
	if err = unix.IoctlFileClone(int(out.Fd()), int(in.Fd())); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	return out.Close()
}
