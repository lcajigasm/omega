package sysdata

import (
	"context"
	"strings"
	"testing"
)

func TestAssessHonestyAlwaysPresent(t *testing.T) {
	old := goos
	defer func() { goos = old }()
	goos = "linux"
	runCmd = func(context.Context, string, ...string) (string, error) {
		return "Filesystem 1K-blocks Used Available\n/dev/disk 100 40 60 /\n", nil
	}
	rep := Assess(context.Background())
	if len(rep.Honesty) == 0 {
		t.Fatal("expected honesty lines")
	}
	joined := strings.Join(rep.Honesty, "\n")
	if !strings.Contains(joined, "System Data") && !strings.Contains(joined, "macOS") {
		t.Fatalf("honesty=%q", joined)
	}
}
