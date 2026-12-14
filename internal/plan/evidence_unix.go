//go:build unix

package plan

import (
	"fmt"
	"os"
	"syscall"
)

func ownership(info os.FileInfo) string {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return "unknown"
	}
	return fmt.Sprintf("uid %d", st.Uid)
}

func identity(_ string, info os.FileInfo) (string, error) {
	st := info.Sys().(*syscall.Stat_t)
	return fmt.Sprintf("%d:%d", st.Dev, st.Ino), nil
}
