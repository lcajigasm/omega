package ui

import (
	"os"
	"testing"

	"github.com/lcajigasm/omega/internal/i18n"
)

// scripts/terminal_smoke.py drives the actual Bubble Tea programs through
// a PTY. Fixed choices keep the test independent of accounts and hardware.
func TestTerminalDriver(t *testing.T) {
	mode := os.Getenv("OMEGA_TEST_SCREEN")
	if mode == "" {
		t.Skip("run via scripts/terminal_smoke.py")
	}
	i18n.Init("en")
	if mode == "menu" {
		args, ok, err := RunMenu(MenuInfo{}, []MenuItem{
			{Label: "First", Children: []MenuItem{{Label: "Nested", Args: []string{"nested"}}}},
			{Label: "Second", Args: []string{"second"}},
		})
		if err != nil || !ok || len(args) != 1 || args[0] != "second" {
			t.Fatalf("menu returned %v %v %v", args, ok, err)
		}
		return
	}
	choices := []Option{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
	if mode == "empty" {
		choices = nil
	}
	ids, err := Pick("Choose item", "", choices, false, true, os.Stdin, os.Stdout)
	if mode == "pick" {
		if err != nil || len(ids) != 1 || ids[0] != "b" {
			t.Fatalf("picked %v: %v", ids, err)
		}
	} else if err != ErrCancelled || len(ids) != 0 {
		t.Fatalf("expected cancellation: %v %v", ids, err)
	}
}
