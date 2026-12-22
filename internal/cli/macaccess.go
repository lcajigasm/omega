package cli

import (
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/macos"
	"github.com/lcajigasm/omega/internal/ui"
)

// Seams the tests replace: the checks read the Mac, the setup changes what
// is on screen.
var (
	macAccessChecks  = macos.CheckAccess
	macAccessRecheck = macos.RecheckAccess
	macAccessOpen    = macos.OpenPrivacyPane
	macAccessReveal  = macos.RevealInFinder
	macAccessAsk     = macos.AskAutomation
	macAccessTTY     = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) }
	macAccessAnswer  = func(prompt string) string { return ask(prompt, "") }
)

// macAccessCmd is omega mac access: does the app running omega (and the
// scheduled job) have every macOS permission omega needs, and if not, get
// as much of it set up as macOS lets a program do.
func macAccessCmd() *cobra.Command {
	var check, asJSON, noTUI bool
	c := &cobra.Command{
		Use: "access", Short: i18n.T("cmd.mac_access"), Long: i18n.TOr("cmd.mac_access_more", ""), Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			w := cmd.OutOrStdout()
			checks := macAccessChecks()
			if asJSON {
				if err := writeJSON(w, accessJSON(checks)); err != nil {
					return err
				}
				return accessExit(checks)
			}
			if check || !macAccessTTY() {
				ui.NewReport(w).Title(macPath(cmd), i18n.T("cmd.mac_access"))
				printAccess(w, checks)
				return accessExit(checks)
			}
			if planScreen(noTUI) && accessNotReady(checks) > 0 {
				if err := runAccessTUI(checks); err != nil {
					return err
				}
				checks = macAccessChecks()
			}
			ui.NewReport(w).Title(macPath(cmd), i18n.T("cmd.mac_access"))
			printAccess(w, checks)
			if !planScreen(noTUI) {
				checks = setupAccess(w, checks)
			}
			if accessNotReady(checks) == 0 {
				r := ui.NewReport(w)
				r.Blank()
				r.Hint(i18n.T("access.all_ok"))
			}
			return nil
		},
	}
	c.Flags().BoolVar(&check, "check", false, i18n.T("flag.access_check"))
	c.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.access_json"))
	c.Flags().BoolVar(&noTUI, "no-tui", false, i18n.T("flag.no_tui"))
	return c
}

// runAccessTUI runs the interactive live-polling permissions setup screen for
// `omega mac access`, reusing the preflight TUI with open/reveal/reset/recheck.
func runAccessTUI(checks []macos.AccessCheck) error {
	holders := uniqueHolders(checks)
	askedAuto := map[string]bool{}
	grantedAuto := map[string]bool{}
	toItems := func(list []macos.AccessCheck) []ui.PreflightItem {
		items := make([]ui.PreflightItem, 0, len(list))
		for _, c := range list {
			it := accessToPreflight(c, c.Required && c.Holder.Current)
			if grantedAuto[it.ID] && it.State == ui.PreflightUnknown {
				it.State = ui.PreflightOK
				it.Fixable = false
				it.How = i18n.T("preflight.how_ok_open")
			}
			items = append(items, it)
		}
		return items
	}
	refresh := func() []ui.PreflightItem {
		checks = macAccessRecheckAll(holders)
		return toItems(checks)
	}
	info := ui.PreflightInfo{
		Version: version,
		Fix: func(it ui.PreflightItem) (string, []ui.PreflightItem, error) {
			note, err := fixMagicPreflightItem(it, checks, askedAuto, grantedAuto)
			return note, refresh(), err
		},
		FixAll: func() (string, []ui.PreflightItem, string, error) {
			return fixAllMagicPreflight(runFlags{}, func() []macos.AccessCheck { return checks }, askedAuto, grantedAuto, refresh)
		},
		Open: func(it ui.PreflightItem) (string, error) {
			return openMagicPreflightItem(it, checks, runFlags{})
		},
		Reset: func(it ui.PreflightItem) (string, []ui.PreflightItem, error) {
			note, err := resetMagicPreflightItem(it, checks, askedAuto, grantedAuto)
			return note, refresh(), err
		},
		Recheck: refresh,
	}
	_, _, err := magicPreflightUI(info, toItems(checks))
	return err
}

// accessExit fails with status 1, and no message, when a permission omega
// needs is missing, stale, or cannot be verified for the running app: the
// report already said which.
func accessExit(checks []macos.AccessCheck) error {
	if accessMissing(checks) > 0 || accessCurrentNotReady(checks) > 0 {
		return exitCode(1)
	}
	return nil
}

// accessCurrentNotReady counts required permissions of the running app that
// are not granted (missing, stale, or unknown).
func accessCurrentNotReady(checks []macos.AccessCheck) int {
	n := 0
	for _, c := range checks {
		if c.Required && c.Holder.Current && (c.State != macos.AccessGranted || c.Stale) {
			n++
		}
	}
	return n
}

// accessMissing counts the required permissions known to be missing.
func accessMissing(checks []macos.AccessCheck) int {
	n := 0
	for _, c := range checks {
		if c.Required && c.State == macos.AccessMissing {
			n++
		}
	}
	return n
}

// accessNotReady counts required permissions that are missing, stale, or
// could not be verified.
func accessNotReady(checks []macos.AccessCheck) int {
	n := 0
	for _, c := range checks {
		if c.Required && (c.State != macos.AccessGranted || c.Stale) {
			n++
		}
	}
	return n
}

// AccessInfo is one line of omega mac access --json.
type AccessInfo struct {
	Permission string `json:"permission"`
	Service    string `json:"service"`
	Target     string `json:"target,omitempty"`
	Holder     string `json:"holder"`
	HolderKind string `json:"holder_kind"`
	Client     string `json:"client"`
	Current    bool   `json:"current"`
	State      string `json:"state"`
	Required   bool   `json:"required"`
	Stale      bool   `json:"needs_reopen,omitempty"`
	Why        string `json:"why"`
	Settings   string `json:"settings"`
}

func accessJSON(checks []macos.AccessCheck) []AccessInfo {
	out := []AccessInfo{}
	for _, c := range checks {
		out = append(out, AccessInfo{Permission: c.Name(), Service: c.Service, Target: c.Target, Holder: c.Holder.Name, HolderKind: c.Holder.Kind,
			Client: c.Holder.Client, Current: c.Holder.Current, State: c.State, Required: c.Required, Stale: c.Stale,
			Why: i18n.T(c.Why), Settings: macos.PrivacyPane(c.Service)})
	}
	return out
}

// accessMark is the mark of a state: an optional permission that is off is
// not a warning.
func accessMark(c macos.AccessCheck) ui.Mark {
	switch c.State {
	case macos.AccessGranted:
		return ui.MarkOK
	case macos.AccessMissing:
		if !c.Required {
			return ui.MarkOff
		}
		return ui.MarkErr
	}
	return ui.MarkWarn
}

// holderTitle names a holder and why it matters.
func holderTitle(h macos.Holder) string {
	who := h.Name
	if h.Client != "" && h.Client != h.Name && !h.IsPath {
		who += " (" + h.Client + ")"
	}
	if h.IsPath {
		who = tildeWithHome(h.Client, macos.Home)
	}
	key := "access.holder." + h.Kind
	if h.Current {
		key += "_current"
	}
	return i18n.T(key, who)
}

// printAccess writes the checks, grouped by the process that holds them.
func printAccess(w io.Writer, checks []macos.AccessCheck) {
	r := ui.NewReport(w)
	nameW := 0
	for _, c := range checks {
		nameW = max(nameW, len([]rune(c.Name())))
	}
	last := ""
	for _, c := range checks {
		if c.Holder.Client+c.Holder.Kind != last {
			last = c.Holder.Client + c.Holder.Kind
			r.Blank()
			r.Line(r.Bold(holderTitle(c.Holder)))
		}
		state := i18n.T("access.state." + c.State)
		if !c.Required && c.State == macos.AccessMissing {
			state = i18n.T("access.state.optional")
		}
		r.Check(accessMark(c), c.Name(), nameW, state+" · "+i18n.T(c.Why))
		switch {
		case c.Stale:
			r.Detail(i18n.T("access.stale", c.Holder.Name))
		case c.State == macos.AccessUnknown && c.Service != "SystemPolicyAllFiles":
			r.Detail(i18n.T("access.unknown_fda"))
		case c.Holder.Kind == macos.HolderJob && c.State != macos.AccessGranted && strings.Contains(c.Holder.Client, "/Cellar/"):
			r.Detail(i18n.T("access.job_cellar"))
		}
	}
}

// fixable reports whether plain-text setupAccess can help with a check: a
// missing one, or an unknown permission on the running app (which omega can
// open System Settings for or ask via Automation). Stale grants are left alone
// because the switch is already on and the app only needs reopening.
func fixable(c macos.AccessCheck) bool {
	if c.State == macos.AccessGranted || c.Stale {
		return false
	}
	if c.Service == "AppleEvents" {
		return c.Holder.Current && c.Holder.Client != ""
	}
	return c.State == macos.AccessMissing || (c.State == macos.AccessUnknown && c.Holder.Current)
}

// setupAccess goes through what is missing, one permission at a time, and
// returns the checks as they are afterwards.
func setupAccess(w io.Writer, checks []macos.AccessCheck) []macos.AccessCheck {
	r := ui.NewReport(w)
	for i, c := range checks {
		if !fixable(c) {
			continue
		}
		r.Blank()
		if c.Service == "AppleEvents" {
			checks[i] = setupAutomation(w, r, c)
			continue
		}
		checks[i] = setupPane(w, r, c)
	}
	return checks
}

// yes reads a yes in any of omega's languages; empty is def.
func yes(answer string, def bool) bool {
	a := strings.TrimSpace(answer)
	if a == "" {
		return def
	}
	return i18n.IsYes(a)
}

// setupAutomation makes macOS show its own dialog, with an Apple event that
// only asks System Events its name.
func setupAutomation(w io.Writer, r *ui.Report, c macos.AccessCheck) macos.AccessCheck {
	reset := c.Asked && c.State == macos.AccessMissing
	prompt := i18n.T("access.setup_automation", c.Holder.Name)
	if reset {
		prompt = i18n.T("access.setup_pane", c.Name(), c.Holder.Name)
	}
	if !yes(macAccessAnswer(prompt+" [Y/n]"), true) {
		macNoticeTo(w, r, ui.MarkSkip, i18n.T("access.skipped", c.Name()))
		return c
	}
	if reset {
		if err := macAccessOpen(c.Service); err != nil {
			macNoticeTo(w, r, ui.MarkErr, err.Error())
			return c
		}
		macNoticeTo(w, r, ui.MarkInfo, c.Holder.Name+" → System Events")
		macAccessAnswer(i18n.T("access.setup_wait"))
		return macAccessRecheck(c)
	}
	ok, err := macAccessAsk(c.Holder.Client, false)
	switch {
	case err != nil:
		macNoticeTo(w, r, ui.MarkErr, err.Error())
	case ok:
		c.State = macos.AccessGranted
		macNoticeTo(w, r, ui.MarkOK, i18n.T("access.now_granted", c.Name(), c.Holder.Name))
	default:
		c.State, c.Asked = macos.AccessMissing, true
		macNoticeTo(w, r, ui.MarkWarn, i18n.T("access.automation_refused", c.Holder.Name))
	}
	return c
}

// setupPane opens System Settings on the permission and shows the app or
// binary in Finder, waits for the user, and checks again.
func setupPane(w io.Writer, r *ui.Report, c macos.AccessCheck) macos.AccessCheck {
	if !yes(macAccessAnswer(i18n.T("access.setup_pane", c.Name(), c.Holder.Name)+" [Y/n]"), true) {
		macNoticeTo(w, r, ui.MarkSkip, i18n.T("access.skipped", c.Name()))
		return c
	}
	if err := macAccessOpen(c.Service); err != nil {
		macNoticeTo(w, r, ui.MarkErr, err.Error())
	}
	how := i18n.T("access.setup_drag", c.Name(), c.Holder.Name)
	if c.Holder.Path == "" || macAccessReveal(c.Holder.Path) != nil {
		how = i18n.T("access.setup_plus", c.Name(), c.Holder.Name)
	}
	if c.Holder.Path != "" {
		how += " (" + tildeWithHome(c.Holder.Path, macos.Home) + ")"
	}
	macNoticeTo(w, r, ui.MarkInfo, how)
	if a := macAccessAnswer(i18n.T("access.setup_wait")); strings.HasPrefix(strings.ToLower(strings.TrimSpace(a)), "s") {
		macNoticeTo(w, r, ui.MarkSkip, i18n.T("access.skipped", c.Name()))
		return c
	}
	n := macAccessRecheck(c)
	switch {
	case n.State == macos.AccessGranted:
		macNoticeTo(w, r, ui.MarkOK, i18n.T("access.now_granted", n.Name(), n.Holder.Name))
	case n.Stale || (n.Holder.Current && n.Service == "SystemPolicyAllFiles"):
		// Full Disk Access reaches a running app only once it is reopened.
		macNoticeTo(w, r, ui.MarkWarn, i18n.T("access.reopen", n.Holder.Name))
	case n.State == macos.AccessUnknown:
		macNoticeTo(w, r, ui.MarkInfo, i18n.T("access.cannot_verify", n.Name()))
	default:
		macNoticeTo(w, r, ui.MarkWarn, i18n.T("access.still_missing", n.Name(), n.Holder.Name))
	}
	return n
}

// doctorMacAccess is the doctor's line about omega's own macOS permissions:
// those of the process running it. It is a warning at most, since omega
// still runs without them; omega mac access has the detail and the fix.
func doctorMacAccess(w io.Writer) {
	if goos != "darwin" {
		return
	}
	var missing, unknown []string
	holder := ""
	for _, c := range macAccessChecks() {
		if !c.Holder.Current || !c.Required {
			continue
		}
		holder = c.Holder.Name
		switch {
		case c.State == macos.AccessMissing || c.Stale:
			missing = append(missing, c.Name())
		case c.State == macos.AccessUnknown:
			unknown = append(unknown, c.Name())
		}
	}
	switch {
	case holder == "":
	case len(missing) > 0:
		doctorLine(w, ui.MarkWarn, i18n.T("doctor.access_missing", holder, strings.Join(missing, ", ")))
	case len(unknown) > 0:
		doctorLine(w, ui.MarkInfo, i18n.T("doctor.access_unknown", holder, strings.Join(unknown, ", ")))
	default:
		doctorLine(w, ui.MarkOK, i18n.T("doctor.access_ok", holder))
	}
}
