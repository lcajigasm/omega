//go:build !windows && !darwin && !linux

package runner

import "os"

func tryResourceLock(*os.File) error { return os.ErrInvalid }
