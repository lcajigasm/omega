//go:build !windows

package winadmin

import "testing"

func TestNotElevatedOffWindows(t *testing.T) {
	if Elevated() {
		t.Fatal("Elevated should be false off Windows")
	}
}
