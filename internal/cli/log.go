package cli

import (
	"context"
	"io"
	"log/slog"
)

// logger is the process-level logger. It is nil until Init is called, and
// becomes an info-level logger unless --debug is passed.
var logger *slog.Logger

// initLogger installs a slog handler that writes to w at the given level.
// If w is nil the logger is a no-op.
func initLogger(w io.Writer, level slog.Level) {
	if w == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
		return
	}
	logger = slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{
		Level: level,
	}))
	slog.SetDefault(logger)
}

// Debugf logs at DEBUG level when --debug is set.
func Debugf(ctx context.Context, format string, args ...any) {
	if logger == nil {
		return
	}
	logger.Log(ctx, slog.LevelDebug, format, args...)
}

// Debugln logs at DEBUG level when --debug is set.
func Debugln(ctx context.Context, args ...any) {
	if logger == nil {
		return
	}
	logger.Log(ctx, slog.LevelDebug, "", args...)
}
