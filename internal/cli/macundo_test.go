package cli

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/macos"
)

func TestMacUndoPreviewPages(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	for i := 0; i < 45; i++ {
		if err := macos.Record(macos.Change{ID: fmt.Sprint(i), Title: "same", Undo: fmt.Sprintf("echo %d", i)}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Millisecond)
	}
	oldest := macos.Journal()[44]
	if err := macos.MarkUndone(map[time.Time]bool{oldest.Time: true}); err != nil {
		t.Fatal(err)
	}
	id := oldest.Time.Format(time.RFC3339Nano)
	for _, args := range [][]string{{"--preview", "--page", "2", "--filter", "same"}, {"--preview", "--id", id}} {
		var b bytes.Buffer
		c := macUndoCmd()
		c.SetArgs(args)
		c.SetOut(&b)
		if err := c.Execute(); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(b.String(), id) || !strings.Contains(b.String(), "undone=true") || strings.Contains(b.String(), "echo 44") {
			t.Fatal(b.String())
		}
	}
}

func TestMacDryRunRejectsOtherOperations(t *testing.T) {
	for _, args := range [][]string{{"dock-remove", "x", "--dry-run"}, {"perm-reset", "Camera", "x", "--dry-run"}} {
		c := macOpCmd()
		c.SetArgs(args)
		if err := c.Execute(); err == nil {
			t.Fatal(args)
		}
	}
}
