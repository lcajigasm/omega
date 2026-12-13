package cli

import (
	"testing"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/config"
)

func TestResolveMaxTurns(t *testing.T) {
	n := 160
	zero := 0
	cfg := &config.Config{MaxTurns: &n}
	if got := resolveMaxTurns(runFlags{maxTurns: 12, maxTurnsSet: true}, cfg, agent.TaskUpdate); got != 12 {
		t.Errorf("flag wins: %d", got)
	}
	if got := resolveMaxTurns(runFlags{maxTurns: 0, maxTurnsSet: true}, cfg, agent.TaskUpdate); got != 0 {
		t.Errorf("--max-turns 0 is no limit: %d", got)
	}
	if got := resolveMaxTurns(runFlags{}, cfg, agent.TaskUpdate); got != 160 {
		t.Errorf("config: %d", got)
	}
	if got := resolveMaxTurns(runFlags{}, &config.Config{MaxTurns: &zero}, agent.TaskUpdate); got != 0 {
		t.Errorf("config 0 is no limit: %d", got)
	}
	if got := resolveMaxTurns(runFlags{}, config.Default(), agent.TaskUpdate); got != agent.DefaultMaxTurns {
		t.Errorf("default: %d", got)
	}
	if got := resolveMaxTurns(runFlags{}, config.Default(), agent.TaskFull); got != agent.FullMaxTurns {
		t.Errorf("single-session full: %d", got)
	}
	if got := resolveMaxTurns(runFlags{stage: true}, config.Default(), agent.TaskFull); got != agent.DefaultMaxTurns {
		t.Errorf("guided full stage: %d", got)
	}
}
