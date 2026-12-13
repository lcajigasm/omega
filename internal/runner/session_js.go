//go:build js

package runner

import (
	"os/exec"
	"time"
)

// killGrace is unused in the browser. The website compiles the catalogue
// into WebAssembly and never starts a process.
var killGrace = 5 * time.Second

func detach(_ *exec.Cmd) {}
