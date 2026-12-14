package cli

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/lcajigasm/omega/internal/diagnostic"
	"github.com/lcajigasm/omega/internal/optimize"
)

func TestDiagnosticOfflineJSON(t *testing.T) {
	cmd := diagnosticCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	var rows []diagnostic.Reading
	if err := json.Unmarshal(out.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, r := range rows {
		if r.Source == "" || r.At.IsZero() || r.Evidence == "" || seen[r.Topic] {
			t.Fatal(r)
		}
		if err := r.Validate(); err != nil {
			t.Fatal(err)
		}
		seen[r.Topic] = true
	}
	if len(seen) != 10 {
		t.Fatal(seen)
	}
}

func TestOptimizeJSONMeasurement(t *testing.T) {
	cmd := optimizeCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	var r optimize.Report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Ready)+len(r.Skipped) != 1 || (len(r.Ready) > 0 && r.Metric == nil) {
		t.Fatal(r)
	}
}
