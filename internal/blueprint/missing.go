package blueprint

import (
	"context"
	"fmt"
	"strings"
)

// PlanMissing reconciles the requested packages against a fresh inventory.
// A failed probe must not turn a retry into an unconditional reinstall.
func (bp SystemBlueprint) PlanMissing(ctx context.Context) ([]Action, []string, error) {
	for _, group := range []struct {
		tool, query string
		names       *[]string
	}{
		{"brew", "brew list --formula", &bp.Homebrew},
		{"brew", "brew list --cask", &bp.Casks},
		{"npm", "npm list -g --depth=0 --parseable", &bp.NpmGlobal},
		{"pipx", "pipx list --short", &bp.PipxPackages},
	} {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		if len(*group.names) == 0 || !has(group.tool) {
			continue
		}
		res := run(ctx, group.query+noStderr(), listTimeout, nil)
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		if res.ExitCode != 0 || res.TimedOut {
			return nil, nil, fmt.Errorf("cannot verify installed packages (%s, exit %d). Check %s and retry bootstrap", group.query, res.ExitCode, group.tool)
		}
		seen := make(map[string]bool)
		for _, line := range lines(res.Output) {
			name := line
			switch group.tool {
			case "npm":
				name = npmName(line)
			case "pipx":
				name = strings.Fields(line)[0]
			}
			seen[name] = true
		}
		var missing []string
		for _, name := range *group.names {
			if !seen[name] {
				missing = append(missing, name)
				seen[name] = true
			}
		}
		*group.names = missing
	}
	actions, skipped := bp.Plan()
	return actions, skipped, nil
}
