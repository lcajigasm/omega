package cli

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/lcajigasm/omega/internal/macos"
)

func TestMacReviewUpdatesOffline(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	cmd := macReviewCmd()
	out := new(bytes.Buffer)
	cmd.SetOut(out)
	cmd.SetArgs([]string{"updates"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	var result macos.UpdateReview
	if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Listing != "unknown" || result.VolumeOwner || result.Unmanaged || len(result.Updates) != 0 {
		t.Fatal(result, err)
	}
}
