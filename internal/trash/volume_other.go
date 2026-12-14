//go:build !linux && !darwin

package trash

import "io/fs"

func volume(string, fs.FileInfo) (uint64, error) { return 0, fs.ErrInvalid }
