package ui

import "testing"

func terminalProfile(t *testing.T, term, ascii string) {
	t.Helper()
	t.Setenv("TERM", term)
	t.Setenv("OMEGA_ASCII", ascii)
	t.Cleanup(UseTerminalGlyphs())
}
