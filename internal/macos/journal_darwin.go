package macos

import (
	"os"

	"golang.org/x/sys/unix"
)

// Closing the file releases the lock, including on interrupted writes.
func lockJournal(f *os.File) error { return unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB) }
