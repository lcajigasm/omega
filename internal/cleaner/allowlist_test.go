package cleaner

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAllowedTrashRoot(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Skip("no home")
	}
	if AllowedTrashRoot(home) {
		t.Fatal("home must be denied")
	}
	for _, p := range []string{"/", "/System", "/usr", "/etc/passwd", "/tmp/x", filepath.Join(home, "..")} {
		if AllowedTrashRoot(p) {
			t.Fatalf("%s must be denied", p)
		}
	}
	ssh := filepath.Join(home, ".ssh", "id_ed25519")
	if AllowedTrashRoot(ssh) || AllowedTrashRoot(filepath.Join(home, ".ssh")) {
		t.Fatal("ssh must be denied")
	}
	ok := filepath.Join(home, "Downloads", "old-cache")
	if !AllowedTrashRoot(ok) {
		t.Fatalf("%s should be allowed", ok)
	}
	if runtime.GOOS == "darwin" && AllowedTrashRoot("/Applications") {
		t.Fatal("/Applications denied")
	}
}
