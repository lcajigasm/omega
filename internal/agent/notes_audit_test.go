package agent

import (
	"testing"

	"github.com/lcajigasm/omega/internal/config"
)

func TestAuditAllowsPendingAndRemember(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := New(&scriptedProvider{}, Options{ReadOnly: true, Audit: NewPlan(), Config: config.Default()})
	t.Cleanup(a.closeLog)
	if why, denied := a.readOnlyDenial("pending", "pending add x", "the pending item"); denied {
		t.Fatalf("audit must allow pending: %s", why)
	}
	if why, denied := a.readOnlyDenial("remember", "note", "the note"); denied {
		t.Fatalf("audit must allow remember: %s", why)
	}
}

func TestDryRunStillBlocksPending(t *testing.T) {
	a := New(&scriptedProvider{}, Options{ReadOnly: true, Config: config.Default()})
	t.Cleanup(a.closeLog)
	if _, denied := a.readOnlyDenial("pending", "pending add x", "the pending item"); !denied {
		t.Fatal("plain read-only without Audit must still block pending")
	}
}
