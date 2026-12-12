//go:build !windows

package winadmin

import "testing"

func TestEnsureElevatedNoOpOffWindows(t *testing.T) {
	if Elevated() {
		t.Fatal("Elevated should be false off Windows")
	}
	if err := EnsureElevated(true); err != nil {
		t.Fatal(err)
	}
}
