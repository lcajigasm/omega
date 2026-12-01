package cli

import (
	"os"
	"testing"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/macos"
)

// The tests never download the model catalogue or ask GitHub for the latest
// release: what they check must not depend on what is on sale or published today.
func TestMain(m *testing.M) {
	catalogDisabled = true
	latestRelease = func() string { return "" }
	macAccessChecks = func() []macos.AccessCheck { return nil } // the doctor never reads this Mac
	cobra.EnablePrefixMatching = true                           // as Execute sets it
	os.Exit(m.Run())
}
