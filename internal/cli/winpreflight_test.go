package cli

import (
	"github.com/lcajigasm/omega/internal/steps"
	"github.com/lcajigasm/omega/internal/winadmin"
	"testing"
)

func TestWindowsCleanupScope(t *testing.T) {
	list := []steps.Step{{OS: "windows", ID: "component-store", Command: winadmin.ComponentCleanup}, {OS: "windows", ID: "component-store", Command: "custom"}, {OS: "windows", ID: "other", Command: winadmin.ComponentCleanup}}
	configureCleanup(list, true)
	if list[0].Command != winadmin.ElevatedCleanup || !list[0].AlwaysConfirm || list[1].Command != "custom" || list[2].Command != winadmin.ComponentCleanup {
		t.Fatal(list)
	}
	configureCleanup(list, false)
	if list[0].Command != winadmin.ComponentCleanup {
		t.Fatal("elevation survived preflight")
	}
}
