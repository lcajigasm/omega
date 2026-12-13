//go:build unix

package cleaner

import (
	"io/fs"
	"syscall"
)

func fileIDFrom(path string, info fs.FileInfo) (fileID, bool) {
	_ = path
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fileID{}, false
	}
	return fileID{dev: uint64(st.Dev), ino: uint64(st.Ino)}, true
}
