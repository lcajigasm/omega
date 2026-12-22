//go:build !darwin

package macos

import "os"

// The macOS journal is only used by fixtures on other platforms.
func lockJournal(*os.File) error { return nil }
