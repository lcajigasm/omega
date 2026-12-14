package cli

import (
	"testing"

	"github.com/lcajigasm/omega/internal/ui"
)

func terminalProfile(t *testing.T, term, ascii string) {
	t.Helper()
	t.Setenv("TERM", term)
	t.Setenv("OMEGA_ASCII", ascii)
	t.Cleanup(ui.UseTerminalGlyphs())
}
