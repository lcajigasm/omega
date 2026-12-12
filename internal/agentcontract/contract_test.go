package agentcontract

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/plan"
)

func TestEnvelopeRoundTripPlan(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "item")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := plan.FromPaths([]string{path}, "plan", "test")
	if err != nil {
		t.Fatal(err)
	}
	e, err := Wrap(KindPlan, "omega plan", p)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	var back plan.Plan
	if err := DecodePayload(got, &back); err != nil {
		t.Fatal(err)
	}
	if back.Digest != p.Digest || len(back.Mutations) != len(p.Mutations) {
		t.Fatalf("plan payload changed: %+v vs %+v", back, p)
	}
}

func TestParseRejectsBadVersion(t *testing.T) {
	raw, _ := json.Marshal(Envelope{
		SchemaVersion: 99,
		Kind:          KindScan,
		Payload:       json.RawMessage(`{"ok":true}`),
	})
	if _, err := Parse(raw); err == nil {
		t.Fatal("expected version error")
	}
}

func TestWrapKinds(t *testing.T) {
	for _, kind := range []string{KindScan, KindPlan, KindApply, KindRestore} {
		e, err := Wrap(kind, "test", map[string]string{"x": "y"})
		if err != nil {
			t.Fatal(kind, err)
		}
		if e.GeneratedAt.IsZero() {
			t.Fatal("generated_at")
		}
		if e.GeneratedAt.Location() != time.UTC {
			t.Fatal("generated_at should be UTC")
		}
	}
}
