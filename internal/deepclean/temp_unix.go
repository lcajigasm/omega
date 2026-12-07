//go:build unix

package deepclean

import (
	"os"
	"syscall"
)

// ownedByCurrentUser reports whether fi belongs to the current Unix user.
func ownedByCurrentUser(fi os.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return false
	}
	return int(st.Uid) == os.Getuid()
}
