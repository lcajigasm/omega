package cli

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/lcajigasm/omega/internal/macos"
)

func TestMacReviewUpdatesOffline(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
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

func TestMacReviewPartialReport(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	c := macReviewCmd()
	c.SilenceUsage = true
	c.SilenceErrors = true
	out := new(bytes.Buffer)
	c.SetOut(out)
	c.SetArgs([]string{"updates", "--report"})
	if err := c.Execute(); err != exitCode(2) {
		t.Fatal(err)
	}
	var result struct {
		Schema  int `json:"schema_version"`
		Partial bool
		Sources []macos.SourceStatus
		Data    macos.UpdateReview
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Schema != 1 || !result.Partial || len(result.Sources) == 0 || result.Sources[0].Status != "missing_tool" || result.Data.Updates == nil {
		t.Fatal(err, result)
	}
}
