package agent

import (
	"context"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/safety"
)

// Preapproved covers a plan tick for every step of the ticked actions,
// including AlwaysConfirm (volume prune, worktree remove…). The plan review
// is the live answer; the pilot that carries the plan out cannot ask again.
func TestPreapprovedCoversAlwaysConfirm(t *testing.T) {
	a := New(&scriptedProvider{}, Options{Preapproved: true, Config: config.Default()})
	t.Cleanup(a.closeLog)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case e := <-a.Events():
				if e.Kind == EvConfirm && e.Reply != nil {
					t.Errorf("Preapproved must not emit EvConfirm (got %q always=%v)", e.Command, e.Always)
					e.Reply <- Deny
					return
				}
			}
		}
	}()

	ok, why := a.authorize(ctx, "run_step", "docker volume prune -a -f", "plan", safety.Dangerous, true)
	if !ok {
		t.Fatalf("Preapproved should cover AlwaysConfirm (%s)", why)
	}

	a2 := New(&scriptedProvider{}, Options{Preapproved: true, Config: config.Default()})
	t.Cleanup(a2.closeLog)
	ok, _ = a2.authorize(context.Background(), "run_step", "brew upgrade", "plan", safety.Dangerous, false)
	if !ok {
		t.Fatal("Preapproved should approve non-always Dangerous from the plan")
	}

	// Without Preapproved, AlwaysConfirm still needs a live answer.
	a3 := New(&scriptedProvider{}, Options{Config: config.Default()})
	t.Cleanup(a3.closeLog)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case e := <-a3.Events():
				if e.Kind == EvConfirm && e.Reply != nil {
					e.Reply <- Deny
					return
				}
			}
		}
	}()
	ok, _ = a3.authorize(ctx, "run_step", "docker volume prune -a -f", "plan", safety.Dangerous, true)
	if ok {
		t.Fatal("without Preapproved, AlwaysConfirm must still ask")
	}
}
