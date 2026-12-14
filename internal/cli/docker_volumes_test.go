//go:build !windows

package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/deepclean"
)

func TestDockerRechecksOnlySelectedVolumes(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("STATE", dir)
	script := `#!/bin/sh
case "$*" in
 "volume ls -q --filter dangling=true")
 if [ -f "$STATE/offline" ]; then echo offline >&2; exit 1; fi
 if [ -f "$STATE/changed" ]; then printf 'new\nfree\n'; else printf 'busy\nfree\n'; fi ;;
 *) echo "$*" >> "$STATE/actions" ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	volumes, err := deepclean.UnusedVolumes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "changed"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if n := removeSelectedVolumes(ctx, &out, volumes); n != 1 || !strings.Contains(out.String(), "busy is in use") {
		t.Fatalf("%d: %s", n, out.String())
	}
	if err := os.WriteFile(filepath.Join(dir, "offline"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if n := removeSelectedVolumes(ctx, &out, volumes); n != 2 || !strings.Contains(out.String(), "cannot verify volume busy") || !strings.Contains(out.String(), "cannot verify volume free") {
		t.Fatalf("offline: %d: %s", n, out.String())
	}
	if got, err := os.ReadFile(filepath.Join(dir, "actions")); err != nil || string(got) != "volume rm free\n" {
		t.Fatalf("actions: %q %v", got, err)
	}
}
