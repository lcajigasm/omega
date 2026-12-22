package macos

import (
	"context"
	"os/exec"
	"time"
)

// StartupReview does not request Automation permission or write to the BTM
// cache. A cancelled review must not poison later interactive inventories.
func StartupReview(ctx context.Context, p *UserPolicy) (*Inventory, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c, cancel := context.WithTimeout(ctx, BTMTimeout)
	defer cancel()
	b, status := probeStatus(c, "sfltool", "dumpbtm")
	if status != "ok" {
		b = ""
	} else if !btmUID.MatchString(b) {
		source(ctx, "sfltool.parse", "unexpected_output")
		b = ""
	}
	inv := &Inventory{Now: time.Now(), Policy: p, NoBTM: len(b) == 0}
	output := func(name string, args ...string) ([]byte, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		data, status := probeStatus(ctx, name, args...)
		if status != "ok" {
			return nil, exec.ErrNotFound
		}
		return []byte(data), nil
	}
	if ctx.Err() == nil {
		inv.Items = itemsContext(ctx, p, b, output, false)
	}
	return inv, ctx.Err()
}
