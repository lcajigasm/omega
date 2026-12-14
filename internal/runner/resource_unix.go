//go:build darwin || linux

package runner

import (
	"golang.org/x/sys/unix"
	"os"
)

func tryResourceLock(f *os.File) error { return unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB) }
