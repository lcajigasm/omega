package agent

import (
	"context"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/safety"
)

// Preapproved covers a plan tick for routine Dangerous work, but must not
// silence AlwaysConfirm (volume prune, mole-purge, login edits…).
func TestPreapprovedStillAsksAlwaysConfirm(t *testing.T) {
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
					if !e.Always {
						t.Errorf("expected Always=true on EvConfirm")
					}
					e.Reply <- Deny
					return
				}
			}
		}
	}()

	ok, why := a.authorize(ctx, "run_step", "docker volume prune -a -f", "plan", safety.Dangerous, true)
	if ok {
		t.Fatalf("AlwaysConfirm under Preapproved must not auto-approve (%s)", why)
	}

	a2 := New(&scriptedProvider{}, Options{Preapproved: true, Config: config.Default()})
	t.Cleanup(a2.closeLog)
	ok, _ = a2.authorize(context.Background(), "run_step", "brew upgrade", "plan", safety.Dangerous, false)
	if !ok {
		t.Fatal("Preapproved should approve non-always Dangerous from the plan")
	}
}
