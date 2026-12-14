package quarantine

import (
	"os"

	"golang.org/x/sys/windows"
)

func renameExclusive(src, dst string) error {
	a, err := windows.UTF16PtrFromString(src)
	if err != nil {
		return err
	}
	b, err := windows.UTF16PtrFromString(dst)
	if err != nil {
		return err
	}
	return windows.MoveFile(a, b)
}

func lockFile(f *os.File) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, &windows.Overlapped{})
}

// Windows does not support flushing a directory handle with File.Sync.
func syncDir(string) error { return nil }

// Windows uses the system recycle bin and creates no move intents.
func moveIdentity(os.FileInfo) string { return "" }
