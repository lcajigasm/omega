package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/plan"
)

// publishedSchema reads docs/schemas/<kind>.v<N>.json, the contract scripts
// are told to rely on.
func publishedSchema(t *testing.T, kind string) (required []string, version int) {
	t.Helper()
	version = schemaVersions[kind]
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "schemas", kind+".v"+string(rune('0'+version))+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Required   []string `json:"required"`
		Properties map[string]struct {
			Const any `json:"const"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	if s.Properties["schema"].Const != "omega."+kind || s.Properties["schema_version"].Const != float64(version) {
		t.Fatalf("%s schema constants: %+v", kind, s.Properties)
	}
	return s.Required, version
}

func checkVersioned(t *testing.T, kind, out string) map[string]any {
	t.Helper()
	required, version := publishedSchema(t, kind)
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("%s: not one JSON object (progress on stdout?): %v\n%s", kind, err, out)
	}
	if doc["schema"] != "omega."+kind || doc["schema_version"] != float64(version) {
		t.Fatalf("%s: schema %v version %v", kind, doc["schema"], doc["schema_version"])
	}
	for _, key := range required {
		if _, ok := doc[key]; !ok {
			t.Errorf("%s: missing required %q", kind, key)
		}
	}
	return doc
}

func TestVersionedReportSchema(t *testing.T) {
	var b bytes.Buffer
	r := &DeterministicReport{Task: "health", Timestamp: time.Now(), StepsRun: []StepRunRecord{}, Summary: "ok"}
	if err := writeVersionedJSON(&b, schemaReport, r); err != nil {
		t.Fatal(err)
	}
	doc := checkVersioned(t, schemaReport, b.String())
	if steps, ok := doc["steps_run"].([]any); !ok || len(steps) != 0 {
		t.Fatalf("steps_run must stay a list: %v", doc["steps_run"])
	}
}

func TestVersionedPlanSchemaKeepsDigest(t *testing.T) {
	isolateConfig(t)
	p, err := plan.Generate(nil, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := writeVersionedJSON(&b, schemaPlan, p); err != nil {
		t.Fatal(err)
	}
	checkVersioned(t, schemaPlan, b.String())
	// A plan saved from --json still loads and keeps its digest: the
	// envelope fields are not part of the plan body.
	path := filepath.Join(t.TempDir(), "plan.json")
	if err := os.WriteFile(path, b.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	back, err := plan.Load(path)
	if err != nil || back.Digest != p.Digest {
		t.Fatalf("reload: %v %v", err, back)
	}
	if err := back.Valid(); err != nil {
		t.Fatalf("digest after --json round trip: %v", err)
	}
}

func TestVersionedHistoryAndRestoreShapes(t *testing.T) {
	isolateConfig(t)
	out, err := execRoot(t, "history", "--json")
	if err != nil {
		t.Fatal(err)
	}
	checkVersioned(t, schemaHistory, out)
	// Lists keep their old shape: restore --json is still a bare array.
	out, err = execRoot(t, "restore", "--json")
	if err != nil || strings.TrimSpace(out) != "[]" {
		t.Fatalf("restore --json: %q %v", out, err)
	}
	if _, err := execRoot(t, "restore", "--json", "--all"); usageCode(err) != 64 {
		t.Fatalf("restore --json --all: %v", err)
	}
}

func TestVersionedJSONRefusesNonObjectsAndClashes(t *testing.T) {
	var b bytes.Buffer
	if writeVersionedJSON(&b, schemaHistory, []int{}) == nil || writeVersionedJSON(&b, "events", map[string]int{}) == nil ||
		writeVersionedJSON(&b, schemaReport, map[string]int{"schema_version": 9}) == nil || b.Len() != 0 {
		t.Fatalf("accepted an invalid document: %s", b.String())
	}
}
