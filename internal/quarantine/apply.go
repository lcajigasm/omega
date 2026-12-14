package quarantine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/lcajigasm/omega/internal/plan"
)

// CheckPlan reads the durable journal without opening it for migration or recovery.
func CheckPlan(ctx context.Context, path string, p *plan.Plan) error {
	if p == nil {
		return errors.New("plan is required")
	}
	if err := p.PreconditionContext(ctx); err != nil {
		return err
	}
	var entries map[string]Entry
	for _, m := range p.Mutations {
		if m.Action != "restore" && m.Action != "purge" {
			continue
		}
		if entries == nil {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			var rows []Entry
			if err := json.Unmarshal(data, &rows); err != nil {
				return err
			}
			entries = make(map[string]Entry, len(rows))
			for _, e := range rows {
				if _, ok := entries[e.ID]; ok {
					return fmt.Errorf("duplicate journal ID %q", e.ID)
				}
				entries[e.ID] = e
			}
		}
		e, ok := entries[m.ID]
		if m.Action == "restore" && ok && e.ExpiredAt(time.Now()) {
			return fmt.Errorf("journal entry %q expired", m.ID)
		}
		if !ok || e.Original != m.Original || e.Moved != m.Moved || e.Intent != "" {
			return fmt.Errorf("journal entry %q no longer matches %q at %q", m.ID, m.Original, m.Moved)
		}
	}
	return ctx.Err()
}

// MutationResult retains the reviewed snapshot so failures can be retried
// without reselecting successful items or accepting changed files.
type MutationResult struct {
	Mutation plan.Mutation
	Err      error
}

func ApplyPlan(j *Journal, p *plan.Plan) (int, error) {
	results, err := ApplyPlanContext(context.Background(), j, p)
	n := 0
	for _, r := range results {
		if r.Err == nil {
			n++
		}
	}
	return n, err
}

// ApplyPlanContext validates the entire batch before performing any action.
func ApplyPlanContext(ctx context.Context, j *Journal, p *plan.Plan) ([]MutationResult, error) {
	if j == nil {
		return nil, errors.New("journal is required")
	}
	if err := CheckPlan(ctx, j.Path(), p); err != nil {
		return nil, err
	}
	j.auditAppend("plan_apply", p.Digest, "plan", fmt.Sprintf("%d mutations", len(p.Mutations)))
	var results []MutationResult
	var failures []error
	for _, m := range p.Mutations {
		if m.Action == "" || m.Action == "keep" {
			continue
		}
		err := ctx.Err()
		if err == nil {
			err = CheckPlan(ctx, j.Path(), p.Pending(map[string]bool{m.ID: true}))
		}
		if err == nil {
			err = p.Valid()
		}
		if err == nil {
			switch m.Action {
			case "quarantine", "delete":
				cat := m.Category
				if cat == "" {
					cat = "plan"
				}
				_, err = moveForRun(j, m.Original, cat, DefaultTTL, p.Digest)
			case "restore":
				err = RestoreID(j, m.ID)
			case "purge":
				err = DeleteID(j, m.ID)
			}
		}
		if err != nil {
			err = fmt.Errorf("%s %q (%s): %w", m.Action, m.Original, m.ID, err)
			failures = append(failures, err)
		}
		results = append(results, MutationResult{m, err})
	}
	return results, errors.Join(failures...)
}
