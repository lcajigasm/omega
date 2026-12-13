//go:build js && wasm

// Command wasm is omega's risk classifier for the website, plus the
// catalogue match that names which step a typed command is. Classify is
// the same safety.Classify the agent calls before every command.
package main

import (
	"syscall/js"

	"github.com/lcajigasm/omega/internal/safety"
	"github.com/lcajigasm/omega/internal/site/stepmatch"
)

func main() {
	js.Global().Set("omegaClassify", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		cmd := args[0].String()
		return map[string]any{
			"risk":   safety.Classify(cmd).String(),
			"always": safety.AlwaysConfirm(cmd),
		}
	}))
	// omegaMatchStep names the catalogue step a typed command belongs to.
	// The second argument is the visitor's OS (darwin, linux or windows).
	js.Global().Set("omegaMatchStep", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 0 {
			return map[string]any{"id": "", "name": ""}
		}
		goos := ""
		if len(args) > 1 {
			goos = args[1].String()
		}
		id, name := stepmatch.Match(goos, args[0].String())
		return map[string]any{"id": id, "name": name}
	}))
	select {}
}
