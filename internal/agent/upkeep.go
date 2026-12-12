package agent

import (
	"errors"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/llm"
)

// What an unattended run does not do. It is upkeep: it checks the machine,
// updates what is installed and clears caches. Everything else changes how
// the user set the machine up, and people found it done behind their back:
// apps gone from what starts at login, icons gone from the menu bar. Those
// are a person's decisions, so the run has no tool for them and refuses
// the steps and commands that would make them.

// notUpkeepTools maps tools an unattended run does not get to i18n keys.
var notUpkeepTools = map[string]string{
	"write_file":     "agent.upkeep.what.write_file",
	"mac_change":     "agent.upkeep.what.mac_change",
	"mac_policy":     "agent.upkeep.what.mac_policy",
	"mac_undo":       "agent.upkeep.what.mac_undo",
	"dev_install":    "agent.upkeep.what.dev_install",
	"dev_activate":   "agent.upkeep.what.dev_activate",
	"omega_settings": "agent.upkeep.what.omega_settings",
}

// notUpkeepSteps maps catalogue steps an unattended run does not run to i18n keys.
var notUpkeepSteps = map[string]string{
	"trash":         "agent.upkeep.step.trash",
	"mole-optimize": "agent.upkeep.step.mole-optimize",
	"brew-greedy":   "agent.upkeep.step.brew-greedy",
	"topgrade":      "agent.upkeep.step.topgrade",
}

// upkeepTools leaves out of specs the tools an unattended run does not get.
func upkeepTools(specs []llm.ToolSpec) []llm.ToolSpec {
	var out []llm.ToolSpec
	for _, s := range specs {
		if _, off := notUpkeepTools[s.Name]; !off {
			out = append(out, s)
		}
	}
	return out
}

// notUpkeep refuses, in an unattended run, a tool or a step that is not
// upkeep; nil when it may go ahead. what is already translated.
func (a *Agent) notUpkeep(tool, command, what string) error {
	why := i18n.T("agent.deny.unattended_tool", what)
	a.emit(Event{Kind: EvDenied, Tool: tool, Command: command, Reason: why})
	return explained(errors.New(why))
}
