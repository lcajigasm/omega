package cli

import (
	"testing"

	"github.com/lcajigasm/omega/internal/agent"
)

func TestStageUltraTurns(t *testing.T) {
	if got := stageUltraTurns(agent.TaskUltraDeep); got != ultraTurnsDeep {
		t.Fatalf("deep: %d", got)
	}
	if got := stageUltraTurns(agent.TaskUltraCare); got != ultraTurnsDeep {
		t.Fatalf("care: %d", got)
	}
	if got := stageUltraTurns(agent.TaskUpdate); got != ultraTurnsLite {
		t.Fatalf("update: %d", got)
	}
	if ultraTurnsLite >= ultraTurns {
		t.Fatal("lite budget must be below the default ultra budget")
	}
}
