package cli

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/llm"
	"github.com/lcajigasm/omega/internal/macos"
	"github.com/lcajigasm/omega/internal/secrets"
	"github.com/lcajigasm/omega/internal/ui"
)

// omega magic first verifies that omega holds every permission needed to run
// the complete suite without silent gaps (Full Disk Access, Automation of
// System Events, and App Management on macOS, plus provider and administrator
// readiness), guides the user through granting anything missing, and then
// runs the entire two-stage suite (mirroring omega ultra).

// Seams the tests replace.
var (
	magicPreflightUI    = ui.RunPreflight
	magicTTY            = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) }
	macAccessReset      = macos.ForgetAnswer
	macAccessRecheckAll = macos.CheckAccessFor
	magicOpenURL        = openBrowserURL
)

func openBrowserURL(rawURL string) error {
	if !strings.HasPrefix(rawURL, "https://") && !strings.HasPrefix(rawURL, "http://") {
		return os.ErrInvalid
	}
	var cmd *exec.Cmd
	switch goos {
	case "darwin":
		cmd = exec.Command("open", rawURL)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", rawURL)
	default:
		cmd = exec.Command("xdg-open", rawURL)
	}
	return cmd.Run()
}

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
			f.ctx = cmd.Context()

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
			return runMagic(w, here, chosen, f, only, skip)
		},
	}
	bindSuiteFlags(c, &f, &skip, &only, &review)
	c.Flags().BoolVar(&checkOnly, "check", false, i18n.T("flag.magic_check"))
	return c
}

// runMagicCheckOnly prints the permissions preflight report and exits 0 when
// every required check is ready, or 1 when anything is missing or stale.
func runMagicCheckOnly(w io.Writer, f runFlags) error {
	items, _ := buildMagicPreflight(f, nil)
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
func runMagic(w io.Writer, here []fullStage, chosen map[string]bool, f runFlags, only, skip []string) error {
	ok, err := runMagicPreflight(w, f)
	if err != nil {
		return err
	}
	if !ok {
		say(w, ui.MarkSkip, i18n.T("magic.preflight_cancelled"))
		return nil
	}
	if done, err := maybeResumeRecentPlan(w, f, magicSuiteConfig(), only, skip); done || err != nil {
		return err
	}
	return runSuite(w, here, chosen, f, magicSuiteConfig(), only)
}

// runMagicPreflight checks all permissions before the suite starts. If all
// required checks are already granted it prints a crisp confirmation and
// continues; otherwise it opens the interactive preflight screen (or plain
// interactive setup under --no-tui).
func runMagicPreflight(w io.Writer, f runFlags) (bool, error) {
	items, checks := buildMagicPreflight(f, nil)
	if preflightUnready(items) == 0 {
		say(w, ui.MarkOK, i18n.T("magic.preflight_ok", preflightReadyNames(items)))
		return true, nil
	}
	if planScreen(f.noTUI) {
		holders := uniqueHolders(checks)
		askedAuto := map[string]bool{}
		grantedAuto := map[string]bool{}
		refresh := func() []ui.PreflightItem {
			fresh, freshChecks := buildMagicPreflight(f, holders)
			checks = freshChecks
			for i := range fresh {
				if grantedAuto[fresh[i].ID] && fresh[i].State == ui.PreflightUnknown {
					fresh[i].State = ui.PreflightOK
					fresh[i].Fixable = false
					fresh[i].How = i18n.T("preflight.how_ok_open")
				}
			}
			return fresh
		}
		info := ui.PreflightInfo{
			Version: version,
			Flags:   ultraFlags(f),
			Fix: func(it ui.PreflightItem) (string, []ui.PreflightItem, error) {
				note, err := fixMagicPreflightItem(it, checks, askedAuto, grantedAuto)
				fresh := refresh()
				return note, fresh, err
			},
			FixAll: func() (string, []ui.PreflightItem, string, error) {
				return fixAllMagicPreflight(f, func() []macos.AccessCheck { return checks }, askedAuto, grantedAuto, refresh)
			},
			Open: func(it ui.PreflightItem) (string, error) {
				return openMagicPreflightItem(it, checks, f)
			},
			Reset: func(it ui.PreflightItem) (string, []ui.PreflightItem, error) {
				note, err := resetMagicPreflightItem(it, checks, askedAuto, grantedAuto)
				fresh := refresh()
				return note, fresh, err
			},
			SaveSecret: func(it ui.PreflightItem, secret string) (string, []ui.PreflightItem, error) {
				note, err := saveMagicProviderKey(it, secret, f)
				fresh := refresh()
				return note, fresh, err
			},
			Recheck: refresh,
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
		items, _ = buildMagicPreflight(f, nil)
	}
	if preflightUnready(items) == 0 {
		say(w, ui.MarkOK, i18n.T("magic.preflight_ok", preflightReadyNames(items)))
		return true, nil
	}
	return yes(macAccessAnswer(i18n.T("magic.preflight_continue_ask")+" [y/N]"), false), nil
}

func uniqueHolders(checks []macos.AccessCheck) []macos.Holder {
	var out []macos.Holder
	seen := map[string]bool{}
	for _, c := range checks {
		key := c.Holder.Kind + ":" + c.Holder.Client
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, c.Holder)
	}
	return out
}

func magicProviderInfo(f runFlags) (llm.Info, bool) {
	cfg, err := config.Load()
	if err != nil {
		return llm.Info{}, false
	}
	provName := f.provider
	if provName == "" {
		provName = cfg.Provider
	}
	return llm.Lookup(provName)
}

// buildMagicPreflight gathers every permission and prerequisite omega magic
// needs for the complete suite. When cachedHolders is non-empty, it reuses
// them so live polling avoids re-running Spotlight (mdfind).
func buildMagicPreflight(f runFlags, cachedHolders []macos.Holder) ([]ui.PreflightItem, []macos.AccessCheck) {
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
		if len(cachedHolders) > 0 {
			checks = macAccessRecheckAll(cachedHolders)
		} else {
			checks = macAccessChecks()
		}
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

	if info, ok := magicProviderInfo(f); ok {
		state := ui.PreflightOK
		how := i18n.T("preflight.how_ok")
		promptSecret := false
		if !info.Local {
			if key, _, _ := getKey(info.Name); key == "" {
				state = ui.PreflightMissing
				how = i18n.T("preflight.how_provider", info.Label)
				promptSecret = true
			}
		}
		items = append(items, ui.PreflightItem{
			ID:           "sys:provider",
			Group:        sysGroup,
			Name:         i18n.T("magic.check_provider_name", info.Label),
			State:        state,
			Required:     true,
			Fixable:      promptSecret,
			CanOpen:      info.KeyURL != "",
			PromptSecret: promptSecret,
			SecretHint:   i18n.T("preflight.provider_secret_hint", info.Label),
			Why:          i18n.T("magic.check_provider_why"),
			How:          how,
		})
	}
	return items, checks
}

// magicFixable reports whether the preflight TUI can help grant or configure
// this macOS permission. Unlike plain-text setupAccess (which skips unknown
// checks when FDA is missing), the interactive screen lets the user open
// System Settings or trigger Automation for any permission not yet granted.
func magicFixable(c macos.AccessCheck) bool {
	return c.State != macos.AccessGranted || c.Stale
}

func accessToPreflight(c macos.AccessCheck, required bool) ui.PreflightItem {
	state := ui.PreflightUnknown
	how := i18n.T("preflight.how_ok_open")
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
		if c.Service == "AppleEvents" && c.Holder.Current {
			how = i18n.T("preflight.how_auto")
		} else {
			how = i18n.T("preflight.how_pane")
		}
	default:
		state = ui.PreflightUnknown
		if c.Service == "AppleEvents" && c.Holder.Current {
			how = i18n.T("preflight.how_auto")
		} else {
			how = i18n.T("preflight.how_unknown_pane")
		}
	}
	path := ""
	if c.Holder.Path != "" {
		path = tildeWithHome(c.Holder.Path, macos.Home)
	}
	return ui.PreflightItem{
		ID:       c.ID(),
		Group:    holderTitle(c.Holder),
		Name:     c.Name(),
		State:    state,
		Required: required,
		Fixable:  magicFixable(c),
		CanOpen:  true,
		CanReset: canResetAccess(c),
		Holder:   holderTitle(c.Holder),
		Path:     path,
		Why:      i18n.T(c.Why),
		How:      how,
	}
}

func findAccessCheck(id string, checks []macos.AccessCheck) (macos.AccessCheck, bool) {
	for _, c := range checks {
		if c.ID() == id {
			return c, true
		}
	}
	return macos.AccessCheck{}, false
}

// openAccessPaneAndReveal opens the System Settings privacy pane for c and
// reveals the holder's app or binary in Finder when its path is known.
func openAccessPaneAndReveal(c macos.AccessCheck) (string, error) {
	if err := macAccessOpen(c.Service); err != nil {
		return "", err
	}
	note := i18n.T("access.setup_plus", c.Name(), c.Holder.Name)
	if c.Holder.Path != "" {
		_ = macAccessReveal(c.Holder.Path)
		note = i18n.T("access.setup_drag", c.Name(), c.Holder.Name)
	}
	if c.Holder.Current && c.Service == "SystemPolicyAllFiles" && c.State != macos.AccessGranted {
		note += " " + i18n.T("access.reopen", c.Holder.Name)
	}
	return note, nil
}

// fixMagicPreflightItem performs the macOS grant action for one item inside
// the preflight TUI (triggering Automation or opening System Settings + Finder).
func fixMagicPreflightItem(it ui.PreflightItem, checks []macos.AccessCheck, askedAuto, grantedAuto map[string]bool) (string, error) {
	c, ok := findAccessCheck(it.ID, checks)
	if !ok {
		return "", nil
	}
	if c.Service == "AppleEvents" && c.Holder.Current {
		reset := (c.Asked && c.State == macos.AccessMissing) || askedAuto[c.ID()]
		if reset {
			return c.Holder.Name + " → System Events", macAccessOpen(c.Service)
		}
		granted, err := macAccessAsk(c.Holder.Client, false)
		if err != nil {
			return "", err
		}
		if granted {
			delete(askedAuto, c.ID())
			if grantedAuto != nil {
				grantedAuto[c.ID()] = true
			}
			return i18n.T("access.now_granted", c.Name(), c.Holder.Name), nil
		}
		askedAuto[c.ID()] = true
		if grantedAuto != nil {
			delete(grantedAuto, c.ID())
		}
		return i18n.T("access.automation_refused", c.Holder.Name), nil
	}
	return openAccessPaneAndReveal(c)
}

// fixAllMagicPreflight walks unready required items in one keypress: triggers
// Automation first (which macOS can grant via its own dialog), then opens
// System Settings + Finder for the first remaining pane permission (or focuses
// the provider key prompt if that is what remains).
func fixAllMagicPreflight(
	f runFlags,
	getChecks func() []macos.AccessCheck,
	askedAuto, grantedAuto map[string]bool,
	refresh func() []ui.PreflightItem,
) (string, []ui.PreflightItem, string, error) {
	var notes []string
	// Step 1: trigger any automatic macOS dialog (Automation for current holder).
	for _, c := range getChecks() {
		if !c.Required || !c.Holder.Current || c.State == macos.AccessGranted || c.Service != "AppleEvents" {
			continue
		}
		if grantedAuto != nil && grantedAuto[c.ID()] {
			continue
		}
		note, err := fixMagicPreflightItem(ui.PreflightItem{ID: c.ID()}, getChecks(), askedAuto, grantedAuto)
		if err != nil {
			return "", refresh(), c.ID(), err
		}
		if note != "" {
			notes = append(notes, note)
		}
	}
	fresh := refresh()
	currentChecks := getChecks()
	// Step 2: open System Settings + Finder for the first remaining unready required item.
	for _, it := range fresh {
		if !it.Required || it.State == ui.PreflightOK {
			continue
		}
		if it.ID == "sys:provider" {
			if info, ok := magicProviderInfo(f); ok {
				notes = append(notes, i18n.T("preflight.fix_all_provider", info.Label))
			}
			return strings.Join(notes, " "), fresh, it.ID, nil
		}
		if c, ok := findAccessCheck(it.ID, currentChecks); ok && c.Service != "AppleEvents" {
			note, err := openAccessPaneAndReveal(c)
			if err != nil {
				return "", fresh, it.ID, err
			}
			if note != "" {
				notes = append(notes, note)
			}
			return strings.Join(notes, " "), fresh, it.ID, nil
		}
	}
	return strings.Join(notes, " "), fresh, "", nil
}

// openMagicPreflightItem handles 'o': opens System Settings + Finder for any
// macOS permission (even granted or stale), or opens the provider's API key
// page in the browser.
func openMagicPreflightItem(it ui.PreflightItem, checks []macos.AccessCheck, f runFlags) (string, error) {
	if it.ID == "sys:provider" {
		if info, ok := magicProviderInfo(f); ok && info.KeyURL != "" {
			if err := magicOpenURL(info.KeyURL); err != nil {
				return "", err
			}
			return i18n.T("preflight.opened_url", info.KeyURL), nil
		}
		return "", nil
	}
	c, ok := findAccessCheck(it.ID, checks)
	if !ok {
		return "", nil
	}
	return openAccessPaneAndReveal(c)
}

func canResetAccess(c macos.AccessCheck) bool {
	return c.Holder.Client != "" && !c.Holder.IsPath && c.Service != "AppleEvents" && c.Service != "SystemPolicyAllFiles" && c.Target == ""
}

// resetMagicPreflightItem handles 'x': runs tccutil reset <Service> <bundle>
// so macOS forgets a previous decision and can prompt or be re-granted cleanly.
func resetMagicPreflightItem(it ui.PreflightItem, checks []macos.AccessCheck, askedAuto, grantedAuto map[string]bool) (string, error) {
	c, ok := findAccessCheck(it.ID, checks)
	if !ok || !canResetAccess(c) {
		return "", nil
	}
	if err := macAccessReset(c.Service, c.Holder.Client); err != nil {
		return "", err
	}
	delete(askedAuto, c.ID())
	if grantedAuto != nil {
		delete(grantedAuto, c.ID())
	}
	return i18n.T("preflight.reset_done", c.Name(), c.Holder.Name), nil
}

// saveMagicProviderKey stores an API key entered inline inside the preflight TUI.
func saveMagicProviderKey(it ui.PreflightItem, rawKey string, f runFlags) (string, error) {
	if it.ID != "sys:provider" {
		return "", nil
	}
	info, ok := magicProviderInfo(f)
	if !ok {
		return "", nil
	}
	key := cleanKey(rawKey)
	if key == "" {
		return "", fmt.Errorf("%s", i18n.T("setup.no_key_entered"))
	}
	where, err := saveKey(info.Name, key)
	if err != nil {
		return "", err
	}
	return i18n.T("setup.key_saved", secrets.Describe(where)), nil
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
