package runner

import (
	"context"
	"os/exec"
	"time"
)

// ProbeCommand runs a direct inventory probe with the same process-tree
// cancellation as Run, without passing its arguments through a shell.
func ProbeCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	detach(cmd)
	cmd.WaitDelay = killGrace + time.Second
	return cmd
}
