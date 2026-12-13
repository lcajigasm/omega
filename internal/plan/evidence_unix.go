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
