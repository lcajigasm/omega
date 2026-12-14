//go:build !windows

package winadmin

// Elevated is always false off Windows; omega uses sudo elsewhere.
func Elevated() bool { return false }
