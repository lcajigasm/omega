package agent

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/pending"
)

func TestSnoozeRejectedBlocksCousins(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	// pending.Path uses config.StateDir which reads XDG_STATE_HOME.
	snoozeRejectedAction(PlannedAction{ID: "mas-upgrade-sudo", Title: "sudo mas upgrade", Category: "Updates"})
	if reason := rejectedFamilyBlock("mas-upgrade"); reason == "" {
		t.Fatal("cousin mas-upgrade should be blocked after rejecting mas-upgrade-sudo")
	}
	if reason := rejectedFamilyBlock("docker-disk-limit"); reason != "" {
		t.Fatalf("unrelated id must stay free: %s", reason)
	}
	items, err := pending.Load()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, it := range items {
		if it.ID == "mas-upgrade-sudo" && it.Status == pending.Snoozed && it.Until.After(time.Now()) {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected snoozed mas-upgrade-sudo in %s: %+v", filepath.Join(dir, "omega"), items)
	}
}

func TestIsUserRejection(t *testing.T) {
	if !isUserRejection("El usuario rechazó esta acción. No la reintentes") {
		t.Fatal("spanish denial")
	}
	if !isUserRejection("The user denied this action.") {
		t.Fatal("english denial")
	}
	if isUserRejection("exit code 1: brew failed") {
		t.Fatal("ordinary failure must not count as rejection")
	}
}
