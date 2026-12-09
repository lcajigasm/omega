// Command omega-gui-bridge speaks the guirpc protocol on stdin/stdout so a
// native macOS (or other) frontend can drive the same guiapp backend as the
// Wails window, without embedding a webview.
package main

import (
	"log"
	"os"
	"slices"

	"github.com/lcajigasm/omega/internal/cli"
	"github.com/lcajigasm/omega/internal/guiapp"
	"github.com/lcajigasm/omega/internal/guirpc"
	"github.com/lcajigasm/omega/internal/sudo"
)

// Set by the release build via -ldflags.
var version = "dev"

func main() {
	if sudo.IsHelper(os.Args) {
		os.Exit(sudo.RunHelper(os.Args))
	}
	cli.Init(version)
	demo := slices.Contains(os.Args[1:], "--demo") || os.Getenv("OMEGA_DEMO") == "1"
	app := guiapp.New(demo)
	if err := (&guirpc.Server{App: app, In: os.Stdin, Out: os.Stdout}).Run(); err != nil {
		log.Fatal(err)
	}
	app.Shutdown()
}
