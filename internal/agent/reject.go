package agent

import (
	"fmt"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/pending"
)

// rejectSnoozeHowLong hides a rejected plan action (and close cousins) so
// the next ultra stages / runs do not offer the same family again.
const rejectSnoozeHowLong = 7 * 24 * time.Hour

// snoozeRejectedAction records that the user refused this planned action
// during apply. Later plan_actions with the same id (or a known cousin) are
// refused until the snooze expires.
func snoozeRejectedAction(act PlannedAction) {
	items, err := pending.Load()
	if err != nil {
		return
	}
	id := pending.CleanID(act.ID)
	text := act.Title
	if text == "" {
		text = "User rejected this omega ultra action"
	}
	text = "Rejected by user (do not re-offer for a week): " + text
	items, _, err = pending.Note(items, id, text, firstNonEmpty(act.Category, "rejected"), time.Now())
	if err != nil {
		return
	}
	until := time.Now().Add(rejectSnoozeHowLong)
	items, err = pending.Set(items, id, pending.Snoozed, until)
	if err != nil {
		return
	}
	_ = pending.Save(items)
	for _, cousin := range rejectCousins(id) {
		if cousin == id {
			continue
		}
		items, _ = pending.Load()
		items, _, _ = pending.Note(items, cousin, text, "rejected", time.Now())
		items, _ = pending.Set(items, cousin, pending.Snoozed, until)
		_ = pending.Save(items)
	}
}

// rejectedFamilyBlock returns a refusal reason when this action id (or a
// cousin) is still snoozed after a user rejection.
func rejectedFamilyBlock(id string) string {
	id = pending.CleanID(id)
	items, err := pending.Load()
	if err != nil {
		return ""
	}
	now := time.Now()
	for _, it := range items {
		if it.Status != pending.Snoozed || it.Active(now) {
			continue
		}
		if it.ID == id || isRejectCousin(it.ID, id) {
			until := it.Until.Format("2006-01-02")
			return fmt.Sprintf("user rejected %s earlier; snoozed until %s — do not plan an equivalent", it.ID, until)
		}
	}
	return ""
}

// rejectCousins maps an action id to related ids that should share a snooze
// (mas sudo, docker disk, git gc, mole purge, ssh controlmaster…).
func rejectCousins(id string) []string {
	groups := [][]string{
		{"mas-upgrade-sudo", "mas-upgrade", "mas-blocked", "mas"},
		{"mole-purge-thunder", "mole-purge", "mole-purge-run"},
		{"git-clean-thunder-merged", "git-clean", "git-gc-repos", "git-gc"},
		{"docker-disk-limit", "docker-disk-cap-32gb", "docker-disk"},
		{"ssh-controlmaster-dropin", "ssh-controlmaster"},
		{"perm-reset-appbundles", "mac-tcc-stale"},
	}
	for _, g := range groups {
		for _, x := range g {
			if x == id || strings.HasPrefix(id, x) || strings.HasPrefix(x, id) {
				return g
			}
		}
	}
	return []string{id}
}

func isRejectCousin(a, b string) bool {
	for _, c := range rejectCousins(a) {
		if c == b {
			return true
		}
	}
	return false
}

// isUserRejection reports whether a failed plan step was the user saying no.
func isUserRejection(result string) bool {
	r := strings.ToLower(result)
	return strings.Contains(r, "user denied") ||
		strings.Contains(r, "usuario rechazó") ||
		strings.Contains(r, "utilisateur a refusé") ||
		strings.Contains(r, "benutzer hat abgelehnt") ||
		strings.Contains(r, "utilizador recusou")
}
