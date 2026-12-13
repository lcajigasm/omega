package agentdisk

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestScanDedupFindsIdenticalBlobs(t *testing.T) {
	root := t.TempDir()
	ollama := filepath.Join(root, ".ollama", "models", "blobs")
	if err := os.MkdirAll(ollama, 0o755); err != nil {
		t.Fatal(err)
	}
	data := make([]byte, 2<<20)
	for i := range data {
		data[i] = byte(i % 251)
	}
	a := filepath.Join(ollama, "sha256-a")
	b := filepath.Join(ollama, "sha256-b")
	if err := os.WriteFile(a, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, data, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root) // os.UserHomeDir on Windows
	t.Setenv("OLLAMA_MODELS", filepath.Join(root, ".ollama", "models"))

	rep, err := ScanDedup(context.Background(), 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Wasted != int64(len(data)) {
		t.Fatalf("wasted=%d want %d groups=%d", rep.Wasted, len(data), len(rep.Groups))
	}
	n, err := ApplyDedup(context.Background(), rep, true)
	if err != nil || n != 1 {
		t.Fatalf("dry apply n=%d err=%v", n, err)
	}
	if _, err := os.Stat(b); err != nil {
		t.Fatal("duplicate path should still exist after dry-run")
	}
}
