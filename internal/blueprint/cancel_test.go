package blueprint

import (
	"context"
	"errors"
	"github.com/lcajigasm/omega/internal/runner"
	"os"
	"path/filepath"
	"testing"
)

func TestCancelledInventoryAndInstallationStop(t *testing.T) {
	for _, inventory := range []bool{true, false} {
		ctx, cancel := context.WithCancel(t.Context())
		ran := fake(t, "brew npm", func(string) runner.Result { cancel(); return runner.Result{ExitCode: 1} })
		if inventory {
			path := filepath.Join(t.TempDir(), "bp.json")
			if _, err := Export(ctx, path); !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("wrote partial blueprint")
			}
		} else {
			Apply(ctx, []Action{{Command: "first"}, {Command: "second"}}, nil)
		}
		cancel()
		if len(*ran) != 1 {
			t.Fatal(*ran)
		}
	}
}
