package quarantine

import (
	"fmt"

	"github.com/lcajigasm/omega/internal/plan"
)

// ApplyPlan executes a content-addressed plan after checking its digest and
// that the world has not changed. quarantine/delete moves paths to Trash;
// restore puts them back; purge deletes quarantine entries for good; keep
// is a no-op.
func ApplyPlan(journal *Journal, p *plan.Plan) (applied int, err error) {
	if journal == nil {
		return 0, fmt.Errorf("journal is required")
	}
	if p == nil {
		return 0, fmt.Errorf("plan is required")
	}
	if err := p.Precondition(); err != nil {
		return 0, err
	}
	journal.auditAppend("plan_apply", p.Digest, "plan", fmt.Sprintf("%d mutations", len(p.Mutations)))
	var first error
	for _, m := range p.Mutations {
		switch m.Action {
		case "keep", "":
			continue
		case "quarantine", "delete":
			cat := m.Category
			if cat == "" {
				cat = "plan"
			}
			if _, err := Move(journal, m.Original, cat); err != nil {
				if first == nil {
					first = fmt.Errorf("%s: %w", m.Original, err)
				}
				continue
			}
			applied++
		case "restore":
			key := m.Original
			if key == "" {
				key = m.Moved
			}
			if err := Restore(journal, key); err != nil {
				if first == nil {
					first = fmt.Errorf("%s: %w", key, err)
				}
				continue
			}
			applied++
		case "purge":
			key := m.Original
			if key == "" {
				key = m.Moved
			}
			if err := Delete(journal, key); err != nil {
				if first == nil {
					first = fmt.Errorf("%s: %w", key, err)
				}
				continue
			}
			applied++
		default:
			if first == nil {
				first = fmt.Errorf("unknown plan action %q", m.Action)
			}
		}
	}
	return applied, first
}
