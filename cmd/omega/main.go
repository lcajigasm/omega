// Command omega is an AI-driven maintenance tool for macOS that combines what
// topgrade (update everything) and Mole (clean and optimize) do.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/lcajigasm/omega/internal/cli"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/sudo"
	"github.com/lcajigasm/omega/internal/telemetry"
	"github.com/lcajigasm/omega/internal/ui"
)

// Set by the release build via -ldflags.
var version = "dev"

func main() {
	defer func() {
		rec := recover()
		if rec == nil {
			return
		}
		recordCrash(version)
		panic(rec)
	}()
	// sudo runs this binary as its askpass helper; see internal/sudo.
	if sudo.IsHelper(os.Args) {
		os.Exit(sudo.RunHelper(os.Args))
	}
	// Exit status: 0 the run worked, 1 something failed, 2 warnings or
	// outdated packages (--fail-on-warning, --fail-on-outdated), 64 a command
	// line omega cannot use (EX_USAGE). An error that carries its status and
	// no text was already shown.
	if err := cli.Execute(version); err != nil {
		var code interface{ ExitCode() int }
		if errors.As(err, &code) {
			if msg := err.Error(); msg != "" {
				showError(msg)
			}
			os.Exit(code.ExitCode())
		}
		showError(err.Error())
		os.Exit(1)
	}
}

// recordCrash appends the allowlisted name "crash" when telemetry is on.
// The panic text stays out of the file: it can hold a path.
func recordCrash(version string) {
	defer func() { _ = recover() }()
	cfg, err := config.Load()
	if err != nil || cfg == nil || !telemetry.Enabled(cfg.Telemetry) {
		return
	}
	_ = telemetry.Record(cfg.Telemetry, "crash", version)
}

func showError(msg string) {
	r := ui.NewReport(os.Stderr)
	if !r.Terminal() {
		fmt.Fprintln(os.Stderr, "omega:", msg)
		return
	}
	fmt.Fprintln(os.Stderr, r.Glyph(ui.MarkErr), r.Bold("omega:"))
	r.Line(msg)
}
