//go:build !darwin && !linux

package cleaner

import "io/fs"

func Allocated(fs.FileInfo) (int64, bool) { return 0, false }
func Available(string) (int64, bool)      { return 0, false }

func SingleLink(fs.FileInfo) bool { return false }

func Links(fs.FileInfo) (uint64, bool)       { return 0, false }
func fileSystem(string) (string, bool, bool) { return "", true, false }
