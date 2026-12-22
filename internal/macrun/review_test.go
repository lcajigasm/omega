package macrun

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/macos"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/steps"
)

func TestMacReviewIsolation(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	scans := 0
	exec := wrap(func(_ context.Context, command string, _ time.Duration, _ func(string)) runner.Result {
		if command != "change" {
			t.Fatalf("unexpected external invocation: %s", command)
		}
		return runner.Result{}
	}, func(context.Context) []macos.Asset {
		scans++
		return []macos.Asset{
			{Path: "/Users/sentinel/Build", Kind: "Developer/Xcode/DerivedData", Owners: []string{"sentinel.workspace"}},
			{Path: "/Users/sentinel/Support", Kind: "Developer/Xcode/iOS DeviceSupport"},
			{Path: "/Users/sentinel/Data", Kind: "sentinel (Booted)", Category: "simulator", Owners: []string{"runtime", "sentinel-udid"}},
			{Kind: "Group Containers", Owners: []string{"sentinel-a", "sentinel-b"}},
		}
	})
	for _, id := range []string{"xcode-derived", "simulators", "ios-device-support"} {
		var log string
		res := exec(context.Background(), steps.MacReviewCommand(id), time.Second, func(s string) { log += s })
		var report struct{ Data []macos.Asset }
		if res.ExitCode != 0 || res.Output != log || strings.Contains(log, "sentinel") || json.Unmarshal([]byte(log), &report) != nil || len(report.Data) != 1 || scans != 1 {
			t.Fatalf("%s: %+v scans=%d", id, res, scans)
		}
	}
	exec(context.Background(), "change", time.Second, nil)
	exec(context.Background(), steps.MacReviewCommand("simulators"), time.Second, nil)
	if scans != 2 {
		t.Fatal("stale snapshot")
	}
}
