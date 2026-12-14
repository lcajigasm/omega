package trash

import (
	"errors"
	"golang.org/x/sys/unix"
	"io/fs"
)

func volume(path string, _ fs.FileInfo) (uint64, error) {
	var s unix.Statx_t
	if err := unix.Statx(unix.AT_FDCWD, path, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_MNT_ID, &s); err != nil {
		return 0, err
	}
	if s.Mask&unix.STATX_MNT_ID == 0 {
		return 0, errors.New("cannot verify mount ID")
	}
	return s.Mnt_id, nil
}
