package hardware

import (
	"testing"
	"time"
)

func TestBatteryEvidence(t *testing.T) {
	b := &BatteryHealth{Supported: true, Present: true}
	if batteryReading(b).Status != "unavailable" {
		t.Fatal("missing sensor")
	}
	b.CapacityKnown = true
	b.MaxCapacityPct = 95
	if batteryReading(b).Status != "observed" {
		t.Fatal("normal battery")
	}
	b.MaxCapacityPct = 72
	r := batteryReading(b)
	if r.Status != "alert" || r.Impact == "" || r.Action == "" || r.Verify == "" || r.At.IsZero() || r.Source == "" {
		t.Fatal(r)
	}
}
func TestBackupAge(t *testing.T) {
	now := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	for raw, want := range map[string]string{"": "unavailable", "2026-01-09-120000": "observed", "2026-01-01-120000": "alert"} {
		if r := backupReading(raw, now); r.Status != want {
			t.Fatal(r)
		}
	}
}
