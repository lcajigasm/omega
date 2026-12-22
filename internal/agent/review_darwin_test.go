package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/llm"
	"github.com/lcajigasm/omega/internal/macrun"
)

func TestMacReviewTranscript(t *testing.T) {
	sandbox(t)
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	const marker = "SENTINEL-MAC-PRIVATE"
	if err := os.WriteFile(filepath.Join(dir, "softwareupdate"), []byte("#!/bin/sh\necho '* Label: "+marker+"'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	p := &scriptedProvider{replies: []*llm.Reply{
		{Calls: []llm.ToolCall{call("1", "run_step", map[string]any{"id": "macos", "again": true})}},
		{Text: "done"},
	}}
	a := New(p, Options{Config: config.Default(), Exec: macrun.New(), Timeout: 5 * time.Second, Approval: config.ApproveDangerous})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	go a.Run(ctx, "review")
	for event := range a.Events() {
		if strings.Contains(event.Text, marker) {
			t.Error("private event")
		}
		if event.Kind == EvConfirm {
			event.Reply <- Deny
			t.Error("a read should not prompt")
		}
	}
	if len(p.results) < 2 || len(p.results[1]) == 0 {
		t.Fatal("missing model results")
	}
	result := p.results[1][0].Content
	if strings.Contains(result, marker) || !strings.Contains(result, "ref-") {
		t.Fatal(result)
	}
	data, err := os.ReadFile(a.LogPath())
	if err != nil || strings.Contains(string(data), marker) {
		t.Fatal("private transcript or missing log", err)
	}
}
