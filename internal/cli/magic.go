package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/llm"
	"github.com/lcajigasm/omega/internal/macos"
	"github.com/lcajigasm/omega/internal/ui"
)

// omega magic first verifies that omega holds every permission needed to run
// the complete suite without silent gaps (Full Disk Access, Automation of
// System Events, and App Management on macOS, plus provider and administrator
// readiness), guides the user through granting anything missing, and then
// runs the entire two-stage suite (mirroring omega ultra).

// Seams the tests replace.
var (
	magicPreflightUI = ui.RunPreflight
	magicTTY         = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) }
)

func magicSuiteConfig() suiteConfig {
	return suiteConfig{
		magic:      true,
		introKey:   "magic.intro",
		auditTitle: "magic.audit_title",
		auditNote:  "magic.audit_note",
		runTitle:   "magic.run_title",
		runNote:    "magic.run_note",
		needTTYKey: "magic.need_tty",
	}
}

func magicCmd() *cobra.Command {
	var f runFlags
	var skip, only []string
	var review, checkOnly bool
	c := &cobra.Command{
		Use:     "magic",
		Short:   i18n.T("cmd.magic"),
		Long:    i18n.T("cmd.magic_long"),
		Example: "  omega magic\n  omega magic --check\n  omega magic --review\n  omega magic --only deep,care\n  omega magic --dry-run",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateSuiteFlags(cmd, f, review, only, skip); err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if checkOnly {
				return runMagicCheckOnly(w, f)
			}
			if !magicTTY() {
				return fmt.Errorf("%s", i18n.T("magic.need_tty"))
			}
			if review {
				return reviewSuite(w, f, magicSuiteConfig())
			}
			here := ultraStagesHere()
			chosen, err := pickUltraStages(here, only, skip)
			if err != nil {
				return err
			}
			return runMagic(w, here, chosen, f)
		},
	}
	bindSuiteFlags(c, &f, &skip, &only, &review)
	c.Flags().BoolVar(&checkOnly, "check", false, i18n.T("flag.magic_check"))
	return c
}

// runMagicCheckOnly prints the permissions preflight report and exits 0 when
// every required check is ready, or 1 when anything is missing or stale.
func runMagicCheckOnly(w io.Writer, f runFlags) error {
	items, _ := buildMagicPreflight(f)
	printMagicPreflight(w, items)
	if unready := preflightUnready(items); unready > 0 {
		r := ui.NewReport(w)
		r.Blank()
		r.Hint(i18n.T("magic.preflight_missing", unready))
		return exitCode(1)
	}
	r := ui.NewReport(w)
	r.Blank()
	r.Hint(i18n.T("magic.preflight_ok", preflightReadyNames(items)))
	return nil
}

// runMagic runs Step 0 (permissions preflight & guided setup) followed by the
// complete two-stage suite (copying omega ultra).
func runMagic(w io.Writer, here []fullStage, chosen map[string]bool, f runFlags) error {
	ok, err := runMagicPreflight(w, f)
	if err != nil {
		return err
	}
	if !ok {
		say(w, ui.MarkSkip, i18n.T("magic.preflight_cancelled"))
		return nil
	}
	return runSuite(w, here, chosen, f, magicSuiteConfig())
}

// runMagicPreflight checks all permissions before the suite starts. If all
// required checks are already granted it prints a crisp confirmation and
// continues; otherwise it opens the interactive preflight screen (or plain
// interactive setup under --no-tui).
func runMagicPreflight(w io.Writer, f runFlags) (bool, error) {
	items, checks := buildMagicPreflight(f)
	if preflightUnready(items) == 0 {
		say(w, ui.MarkOK, i18n.T("magic.preflight_ok", preflightReadyNames(items)))
		return true, nil
	}
	if planScreen(f.noTUI) {
		info := ui.PreflightInfo{
			Version: version,
			Flags:   ultraFlags(f),
			Fix: func(it ui.PreflightItem) (string, []ui.PreflightItem, error) {
				note, err := fixMagicPreflightItem(it, checks)
				fresh, freshChecks := buildMagicPreflight(f)
				checks = freshChecks
				return note, fresh, err
			},
			Recheck: func() []ui.PreflightItem {
				fresh, freshChecks := buildMagicPreflight(f)
				checks = freshChecks
				return fresh
			},
		}
		proceed, _, err := magicPreflightUI(info, items)
		return proceed, err
	}

	// Plain-text fallback (--no-tui): print report, walk missing macOS
	// permissions interactively, recheck, and confirm before continuing if
	// required permissions remain missing.
	printMagicPreflight(w, items)
	if goos == "darwin" && len(checks) > 0 && !f.demo {
		checks = setupAccess(w, checks)
		items, _ = buildMagicPreflight(f)
	}
	if preflightUnready(items) == 0 {
		say(w, ui.MarkOK, i18n.T("magic.preflight_ok", preflightReadyNames(items)))
		return true, nil
	}
	return yes(macAccessAnswer(i18n.T("magic.preflight_continue_ask")+" [y/N]"), false), nil
}

// buildMagicPreflight gathers every permission and prerequisite omega magic
// needs for the complete suite.
func buildMagicPreflight(f runFlags) ([]ui.PreflightItem, []macos.AccessCheck) {
	var items []ui.PreflightItem
	var checks []macos.AccessCheck

	if f.demo {
		// Scripted demo: show all macOS permissions ready without reading TCC.
		group := i18n.T("access.holder.terminal_current", "Terminal")
		for _, p := range []struct{ id, name, why string }{
			{"fda", macos.ServiceName("SystemPolicyAllFiles"), "access.why.fda"},
			{"ae", macos.ServiceName("AppleEvents") + " → System Events", "access.why.automation"},
			{"apps", macos.ServiceName("SystemPolicyAppBundles"), "access.why.apps"},
		} {
			items = append(items, ui.PreflightItem{
				ID: p.id, Group: group, Name: p.name, State: ui.PreflightOK,
				Required: true, Holder: "Terminal", Why: i18n.T(p.why), How: i18n.T("preflight.how_ok"),
			})
		}
		items = append(items, ui.PreflightItem{
			ID: "sudo", Group: i18n.T("magic.holder_system"), Name: i18n.T("magic.check_sudo_name"),
			State: ui.PreflightOK, StateStr: i18n.T("magic.check_sudo_ready"), Required: false,
			Why: i18n.T("magic.check_sudo_why"), How: i18n.T("preflight.how_ok"),
		})
		return items, nil
	}

	if goos == "darwin" {
		checks = macAccessChecks()
		for _, c := range checks {
			// Permissions of the currently running app gate this run; other
			// holders (desktop app, scheduled job) are shown as informational
			// so they never block running from the terminal.
			required := c.Required && c.Holder.Current
			items = append(items, accessToPreflight(c, required))
		}
	}

	sysGroup := i18n.T("magic.holder_system")
	if goos != "windows" {
		sudoStateStr := i18n.T("magic.check_sudo_prompt")
		if sudoPasswordless() {
			sudoStateStr = i18n.T("magic.check_sudo_ready")
		}
		items = append(items, ui.PreflightItem{
			ID: "sys:sudo", Group: sysGroup, Name: i18n.T("magic.check_sudo_name"),
			State: ui.PreflightOK, StateStr: sudoStateStr, Required: false,
			Why: i18n.T("magic.check_sudo_why"), How: i18n.T("preflight.how_ok"),
		})
	}

	if cfg, err := config.Load(); err == nil {
		provName := f.provider
		if provName == "" {
			provName = cfg.Provider
		}
		if info, ok := llm.Lookup(provName); ok {
			state := ui.PreflightOK
			how := i18n.T("preflight.how_ok")
			if !info.Local {
				if key, _, _ := getKey(info.Name); key == "" {
					state = ui.PreflightMissing
					how = i18n.T("magic.check_provider_hint", info.Name)
				}
			}
			items = append(items, ui.PreflightItem{
				ID: "sys:provider", Group: sysGroup, Name: i18n.T("magic.check_provider_name", info.Label),
				State: state, Required: true,
				Why: i18n.T("magic.check_provider_why"), How: how,
			})
		}
	}
	return items, checks
}

func accessToPreflight(c macos.AccessCheck, required bool) ui.PreflightItem {
	state := ui.PreflightUnknown
	how := i18n.T("preflight.how_ok")
	switch {
	case c.Stale:
		state = ui.PreflightStale
		how = i18n.T("preflight.how_reopen")
	case c.State == macos.AccessGranted:
		state = ui.PreflightOK
	case c.State == macos.AccessMissing && !required:
		state = ui.PreflightOptional
		how = i18n.T("preflight.how_pane")
	case c.State == macos.AccessMissing:
		state = ui.PreflightMissing
		if c.Service == "AppleEvents" {
			how = i18n.T("preflight.how_auto")
		} else {
			how = i18n.T("preflight.how_pane")
		}
	default:
		state = ui.PreflightUnknown
		if c.Service == "AppleEvents" && c.Holder.Current {
			how = i18n.T("preflight.how_auto")
		} else {
			how = i18n.T("access.unknown_fda")
		}
	}
	return ui.PreflightItem{
		ID:       c.ID(),
		Group:    holderTitle(c.Holder),
		Name:     c.Name(),
		State:    state,
		Required: required,
		Fixable:  fixable(c),
		Holder:   holderTitle(c.Holder),
		Why:      i18n.T(c.Why),
		How:      how,
	}
}

// fixMagicPreflightItem performs the macOS grant action for one item inside
// the preflight TUI (triggering Automation or opening System Settings + Finder).
func fixMagicPreflightItem(it ui.PreflightItem, checks []macos.AccessCheck) (string, error) {
	for _, c := range checks {
		if c.ID() != it.ID {
			continue
		}
		if c.Service == "AppleEvents" {
			reset := c.Asked && c.State == macos.AccessMissing
			ok, err := macAccessAsk(c.Holder.Client, reset)
			if err != nil {
				return "", err
			}
			if ok {
				return i18n.T("access.now_granted", c.Name(), c.Holder.Name), nil
			}
			return i18n.T("access.automation_refused", c.Holder.Name), nil
		}
		if err := macAccessOpen(c.Service); err != nil {
			return "", err
		}
		if c.Holder.Path != "" {
			_ = macAccessReveal(c.Holder.Path)
			return i18n.T("access.setup_drag", c.Name(), c.Holder.Name), nil
		}
		return i18n.T("access.setup_plus", c.Name(), c.Holder.Name), nil
	}
	return "", nil
}

func preflightUnready(items []ui.PreflightItem) int {
	n := 0
	for _, it := range items {
		if it.Required && it.State != ui.PreflightOK {
			n++
		}
	}
	return n
}

func preflightReadyNames(items []ui.PreflightItem) string {
	var names []string
	for _, it := range items {
		if it.Required && it.State == ui.PreflightOK {
			names = append(names, it.Name)
		}
	}
	return strings.Join(names, ", ")
}

func printMagicPreflight(w io.Writer, items []ui.PreflightItem) {
	r := ui.NewReport(w)
	r.Title("omega magic", i18n.T("magic.preflight_title"))
	nameW := 0
	for _, it := range items {
		nameW = max(nameW, len([]rune(it.Name)))
	}
	lastGroup := ""
	for _, it := range items {
		if it.Group != lastGroup {
			lastGroup = it.Group
			r.Blank()
			r.Line(r.Bold(it.Group))
		}
		mark := ui.MarkWarn
		state := it.StateStr
		switch it.State {
		case ui.PreflightOK:
			mark = ui.MarkOK
			if state == "" {
				state = i18n.T("access.state.granted")
			}
		case ui.PreflightMissing:
			mark = ui.MarkErr
			if state == "" {
				state = i18n.T("access.state.missing")
			}
		case ui.PreflightOptional:
			mark = ui.MarkOff
			if state == "" {
				state = i18n.T("access.state.optional")
			}
		case ui.PreflightStale:
			mark = ui.MarkWarn
			if state == "" {
				state = i18n.T("preflight.stale_tag", 1)
			}
		default:
			mark = ui.MarkWarn
			if state == "" {
				state = i18n.T("access.state.unknown")
			}
		}
		r.Check(mark, it.Name, nameW, state+" · "+it.Why)
		if it.State != ui.PreflightOK && it.How != "" {
			r.Detail(it.How)
		}
	}
}
