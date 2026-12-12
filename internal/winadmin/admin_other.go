//go:build !windows

package winadmin

// Elevated is always false off Windows; omega uses sudo elsewhere.
func Elevated() bool { return false }

// EnsureElevated is a no-op off Windows (do not fake administrator access).
func EnsureElevated(bool) error { return nil }

// RelaunchElevated is unsupported off Windows.
func RelaunchElevated() error { return nil }
