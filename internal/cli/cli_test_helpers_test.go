package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/lcajigasm/omega/internal/i18n"
)

// execRoot runs a command line through the real command tree and returns
// what it wrote to its own output and the error.
func execRoot(t *testing.T, args ...string) (string, error) {
	t.Helper()
	i18n.Init("en")
	root := testRoot()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
