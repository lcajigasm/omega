//go:build !darwin

package macpath

import "os"

func Local(string, os.FileInfo) error           { return nil }
func Mutable(string) error                      { return nil }
func CheckTree(string) error                    { return nil }
func SameVolume(os.FileInfo, os.FileInfo) error { return nil }

func Revision(os.FileInfo) string { return "" }

func OpenLocal(path string) (*os.File, error) { return os.Open(path) }
