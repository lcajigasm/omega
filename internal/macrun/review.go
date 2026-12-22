// Package macrun executes built-in macOS reviews in the current binary.
// The snapshot lives only for one maintenance run. It is never a change plan.
package macrun

import (
	"context"
	"encoding/json"
	"runtime"
	"sync"
	"time"

	"github.com/lcajigasm/omega/internal/appupdate"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/macos"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/steps"
)

type Execution = func(context.Context, string, time.Duration, func(string)) runner.Result

func New() Execution {
	if runtime.GOOS != "darwin" {
		return runner.Run
	}
	return wrap(guardManagers(runner.Run, appupdate.Scan), macos.ReviewAssets)
}

// Refresh ownership immediately before each built-in manager upgrade. Bulk
// managers can touch all their apps, so defer that batch on ambiguity.
func guardManagers(next Execution, scan func(context.Context, appupdate.Options) appupdate.Report) Execution {
	return func(ctx context.Context, cmd string, timeout time.Duration, line func(string)) runner.Result {
		manager, fallback := steps.MacUpgradeManager(cmd)
		if manager == "" {
			return next(ctx, cmd, timeout, line)
		}
		start := time.Now()
		if timeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, timeout)
			defer cancel()
		}
		ctx, sources := macos.WithSources(ctx)
		r := scan(ctx, appupdate.Options{OwnershipOnly: true, DryRun: true})
		if ctx.Err() != nil {
			return runner.Result{ExitCode: -1, Output: ctx.Err().Error(), TimedOut: ctx.Err() == context.DeadlineExceeded, Duration: time.Since(start)}
		}
		conflict := r.Limitation != "" || sources.Partial
		for _, o := range r.Apps {
			if o.Owner != "choose manually" {
				continue
			}
			for _, claim := range o.Evidence {
				if claim == manager {
					conflict = true
					break
				}
			}
		}
		if !conflict {
			return next(ctx, cmd, timeout, line)
		}
		message := i18n.T("review.conflict", manager)
		if line != nil {
			line(message)
		}
		result := runner.Result{}
		if fallback != "" {
			result = next(ctx, fallback, timeout, line)
		}
		result.Output = message + "\n" + result.Output
		result.Duration = time.Since(start)
		if result.ExitCode == 0 {
			result.ExitCode = 2
		}
		return result
	}
}

func wrap(next Execution, scan func(context.Context) []macos.Asset) Execution {
	var mu sync.Mutex
	var snapshot []macos.Asset
	var coverage *macos.ReviewSources
	ids := map[string]string{}
	for _, id := range []string{"macos", "simulators", "xcode-derived", "ios-device-support"} {
		ids[steps.MacReviewCommand(id)] = id
	}
	return func(ctx context.Context, command string, timeout time.Duration, line func(string)) runner.Result {
		id, ok := ids[command]
		if !ok {
			// Even a custom command may have changed Xcode or the installed apps.
			mu.Lock()
			snapshot, coverage = nil, nil
			mu.Unlock()
			return next(ctx, command, timeout, line)
		}
		start := time.Now()
		if timeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, timeout)
			defer cancel()
		}
		ctx, sources := macos.WithSources(ctx)
		var data any
		if id == "macos" {
			data = macos.ReviewUpdates(ctx)
		} else {
			mu.Lock()
			if snapshot == nil && ctx.Err() == nil {
				assets := scan(ctx)
				if ctx.Err() == nil {
					snapshot, coverage = assets, sources
				}
			}
			data = macos.FilterAssets(snapshot, id)
			if coverage != nil {
				sources = coverage
			}
			mu.Unlock()
		}
		if ctx.Err() != nil {
			return runner.Result{ExitCode: -1, Output: ctx.Err().Error(), TimedOut: ctx.Err() == context.DeadlineExceeded, Duration: time.Since(start)}
		}
		// Only the explicit local mac review command prints private paths.
		b, err := json.Marshal(macos.SharedReview(map[string]any{"data": data, "partial": sources.Partial}))
		if err != nil {
			return runner.Result{ExitCode: 1, Output: err.Error()}
		}
		result := runner.Result{Output: string(b), Duration: time.Since(start)}
		if sources.Partial {
			result.ExitCode = 2
		}
		if line != nil {
			line(result.Output)
		}
		return result
	}
}
