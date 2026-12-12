//go:build !darwin

package appupdate

import "context"

const limitationOther = "third-party app update detection is only implemented on macOS (Sparkle / Electron / GitHub Releases)"

func scanPlatform(ctx context.Context, opt Options, rep Report) Report {
	rep.Limitation = limitationOther
	return rep
}
