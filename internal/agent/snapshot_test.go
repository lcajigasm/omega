package agent

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestBuildMachineSnapshotReturnsText(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	s := BuildMachineSnapshot(ctx)
	if !strings.Contains(s.Text, "MACHINE SNAPSHOT") {
		t.Fatalf("missing header: %q", s.Text)
	}
	for _, want := range []string{"topgrade:", "mole:", "brew outdated:", "docker:"} {
		if !strings.Contains(s.Text, want) {
			t.Errorf("missing %q in:\n%s", want, s.Text)
		}
	}
	if SnapshotSuffix(s) == "" {
		t.Fatal("SnapshotSuffix empty")
	}
}

func TestFirstSnapLine(t *testing.T) {
	if got := firstSnapLine("\n  hello world  \n", "x"); got != "hello world" {
		t.Fatalf("got %q", got)
	}
	if got := firstSnapLine("", "fallback"); got != "fallback" {
		t.Fatalf("got %q", got)
	}
}
