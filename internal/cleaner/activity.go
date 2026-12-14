package cleaner

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"
)

// CheckIdle refuses mutation if open-file inspection is unavailable or partial.
func CheckIdle(ctx context.Context, path string, tree bool) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	args := []string{"-nP", "-t"}
	if tree {
		args = append(args, "+D")
	}
	out, err := exec.CommandContext(ctx, "lsof", append(args, abs)...).CombinedOutput()
	var exit *exec.ExitError
	if len(out) == 0 && errors.As(err, &exit) && exit.ExitCode() == 1 {
		return nil
	}
	if err != nil {
		return fmt.Errorf("cannot verify idle state of %s: %w", path, err)
	}
	return fmt.Errorf("in use: %s", path)
}
