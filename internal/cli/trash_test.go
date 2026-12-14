//go:build darwin || linux

package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestTrashRequiresTerminal(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", home)
	file := filepath.Join(home, ".Trash", ".keep")
	if runtime.GOOS == "linux" {
		file = filepath.Join(home, "Trash/files/.keep")
		if err := os.MkdirAll(filepath.Join(home, "Trash/info"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(home, "Trash/info/.keep.trashinfo"), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{}, {"--empty", "--dry-run"}, {"--empty"}, {"--empty", "--yes"}} {
		c := trashCmd()
		c.SetArgs(args)
		c.SetIn(strings.NewReader("EMPTY\n"))
		var out bytes.Buffer
		c.SetOut(&out)
		c.SetErr(&out)
		err := c.Execute()
		if (err != nil) != (len(args) > 0 && args[len(args)-1] != "--dry-run") {
			t.Fatal(args, err)
		}
		if err == nil && !strings.Contains(out.String(), ".keep") {
			t.Fatal(out.String())
		}
		if _, err := os.Stat(file); err != nil {
			t.Fatal(err)
		}
	}
}
