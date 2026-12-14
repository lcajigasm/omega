package scheduler

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/lcajigasm/omega/internal/config"
)

var ErrBusy = errors.New("state locked")
var ErrDuplicate = errors.New("duplicate_slot")

// LockState serializes writers across processes. Closing the file or exiting
// releases the OS lock, even when a scheduled process is killed.
func LockState(name string) (*os.File, error) {
	dir := config.StateDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, name+".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = tryLock(f); err != nil {
		f.Close()
		return nil, errors.Join(ErrBusy, err)
	}
	return f, nil
}

// Claim consumes a wall-clock slot before any maintenance. A crash must
// never cause automatic replay of a partially applied operation.
func Claim(i Installation, due time.Time) (*os.File, error) {
	f, err := LockState("schedule")
	if err != nil {
		return nil, err
	}
	key := i.InstalledAt.UTC().Format(time.RFC3339Nano) + "/" + due.Format("2006-01-02T15:04")
	const name = "schedule-slot.json"
	b, err := os.ReadFile(filepath.Join(config.StateDir(), name))
	if err == nil && string(b) == `"`+key+`"` {
		err = ErrDuplicate
	}
	if err == nil || errors.Is(err, os.ErrNotExist) {
		err = saveState(name, key)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
