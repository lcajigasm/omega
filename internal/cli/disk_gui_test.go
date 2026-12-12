package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiskTreeTrashDenyAndDry(t *testing.T) {
	Init("test")
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Skip("no home")
	}
	okDir := filepath.Join(home, "Downloads", "omega-disk-tree-test")
	deny := "/etc/passwd"
	res, err := DiskTreeTrash([]string{deny, okDir}, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 || !res[0].OK || !res[1].OK {
		t.Fatalf("dry run: %+v", res)
	}
	res, err = DiskTreeTrash([]string{deny}, false)
	if err == nil {
		t.Fatal("expected deny on /etc/passwd")
	}
	if len(res) != 1 || res[0].OK {
		t.Fatalf("denied: %+v", res)
	}
}
