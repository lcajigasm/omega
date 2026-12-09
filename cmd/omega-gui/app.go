//go:build gui

package main

import (
	"github.com/lcajigasm/omega/internal/gui"
	"github.com/lcajigasm/omega/internal/guiapp"
)

// App is the Wails service. Methods are promoted from *guiapp.App so the
// frontend keeps calling main.App.<Method>. Host wiring (emit, quit, window
// close) stays here.
type App struct {
	*guiapp.App
}

func newApp(demo bool) *App {
	return &App{App: guiapp.New(demo)}
}

func (a *App) wire(emit func(gui.Message), quit func()) {
	a.SetEmit(emit)
	a.SetQuit(quit)
}

func (a *App) closing() bool { return a.Closing() }

func (a *App) shutdown() { a.Shutdown() }
