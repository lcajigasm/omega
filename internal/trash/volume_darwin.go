package trash

import (
	"io/fs"
	"syscall"
)

func volume(_ string, fi fs.FileInfo) (uint64, error) {
	return uint64(fi.Sys().(*syscall.Stat_t).Dev), nil
}
