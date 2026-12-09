package macos

import (
	"errors"
	"io"
	"io/fs"
	"os"
	posix "path"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/lcajigasm/omega/internal/config"
)

// omega checks its own privacy permissions here: which ones it depends on,
// which process macOS holds responsible for each, and whether that process
// has them. Every probe reads; none writes, and none makes macOS show a
// dialog. Granting is left to macOS: omega opens the pane, shows the app in
// Finder, or (for Automation) sends a harmless Apple event on request so
// macOS asks. It never writes a grant into TCC.db.

// Access states.
const (
	AccessGranted = "granted"
	AccessMissing = "missing"
	AccessUnknown = "unknown"
)

// Holder kinds: who macOS holds responsible when omega runs.
const (
	HolderTerminal = "terminal" // the terminal or editor omega was started from
	HolderApp      = "app"      // omega's own desktop app
	HolderJob      = "job"      // the launchd job of the scheduled maintenance
)

// OmegaAppBundle is the bundle id of omega's desktop app.
const OmegaAppBundle = "io.github.lcajigasm.omega"

// scheduleLabel is the label of the launchd job omega schedule installs.
const scheduleLabel = "com.omega.maintenance"

// systemEvents is the app omega drives through Automation: it lists and
// removes the login items macOS keeps there.
const systemEvents = "com.apple.systemevents"

// Holder is a process macOS asks permissions of. A binary run from a
// terminal inherits the terminal's; a launchd job has none but its own.
type Holder struct {
	Kind    string
	Name    string // as System Settings lists it
	Client  string // bundle id, or the binary's path for a job
	IsPath  bool
	Path    string // the .app or the binary to show in Finder ("" when unknown)
	Current bool   // this omega runs under it: its probes are direct
}

// AccessCheck is one permission of one holder.
type AccessCheck struct {
	Service  string // short TCC name: SystemPolicyAllFiles, AppleEvents…
	Target   string // Automation: the app it controls
	Holder   Holder
	State    string // AccessGranted, AccessMissing, AccessUnknown
	Asked    bool   // macOS already asked (Automation): only Settings or a reset brings the dialog back
	Stale    bool   // the list says granted but this process is still blocked: the app must be reopened, or a sandbox stops it
	Required bool   // false: it helps, nothing fails without it
	Why      string // i18n key of what fails without it
}

// Name is the permission as System Settings names it.
func (c AccessCheck) Name() string {
	if c.Service == "AppleEvents" && c.Target != "" {
		return ServiceName(c.Service) + " → System Events"
	}
	return ServiceName(c.Service)
}

// ID identifies the check on cards: Service[:target]@client.
func (c AccessCheck) ID() string {
	id := c.Service
	if c.Target != "" {
		id += ":" + c.Target
	}
	return id + "@" + c.Holder.Client
}

// AsksItself reports whether macOS shows its own dialog for this one.
func (c AccessCheck) AsksItself() bool { return AsksItself(c.Service) }

// Seams the tests replace.
var (
	// canRead opens a file and reads one byte: what a denied access fails at.
	canRead = func(p string) error {
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = f.Read(make([]byte, 1))
		return err
	}
	// canReadDir opens a protected directory to probe Full Disk Access when
	// the user's TCC.db path returns ENOENT (e.g. macOS 26/27).
	canReadDir = func(p string) error {
		_, err := os.ReadDir(p)
		return err
	}
	// executable is the binary of this omega, links resolved.
	executable = func() string {
		exe, err := os.Executable()
		if err != nil {
			return ""
		}
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			return real
		}
		return exe
	}
	// probeAutomation asks macOS's AE framework directly whether the current
	// process is authorized to automate a target app, without showing a dialog.
	probeAutomation = defaultProbeAutomation
	getenv          = os.Getenv
)

// denied reports whether an error is macOS privacy protection saying no.
func denied(err error) bool {
	return errors.Is(err, fs.ErrPermission) || errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES)
}

// appPath finds where an app with the bundle id is installed, preferring
// /Applications and ~/Applications over backups or build directories.
func appPath(bundle string) string {
	if !bundleID.MatchString(bundle) {
		return ""
	}
	if out, err := Output("mdfind", "kMDItemCFBundleIdentifier == '"+bundle+"'"); err == nil {
		fallback := ""
		homeApps := filepath.Join(Home, "Applications") + "/"
		for _, line := range strings.Split(string(out), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasSuffix(line, ".app") {
				continue
			}
			if strings.HasPrefix(line, "/Applications/") || strings.HasPrefix(line, "/System/Applications/") || strings.HasPrefix(line, homeApps) {
				return line
			}
			if fallback == "" && !strings.Contains(line, "/.Trash/") {
				fallback = line
			}
		}
		if fallback != "" {
			return fallback
		}
	}
	if ab, _, ap := hostAncestor(); ab == bundle && ap != "" {
		return ap
	}
	return ""
}

// scheduledBinary is the omega the launchd job runs, from its job file.
// Empty when no scheduled maintenance is installed.
func scheduledBinary() string {
	m := readPlist(filepath.Join(Home, "Library", "LaunchAgents", scheduleLabel+".plist"))
	args, _ := m["ProgramArguments"].([]any)
	if len(args) == 0 {
		return ""
	}
	return asString(args[0])
}

// Holders are the processes whose permissions omega's work depends on: the
// one running this omega first, then omega's desktop app when it is
// installed and is not the one, then the scheduled job when there is one.
func Holders() []Holder {
	var out []Holder
	exe := executable()
	switch {
	case getenv("OMEGA_SCHEDULED") != "" || config.Scheduled():
		out = append(out, Holder{Kind: HolderJob, Name: posix.Base(exe), Client: exe, IsPath: true, Path: exe, Current: true})
	default:
		bundle, name := HostApp()
		kind := HolderTerminal
		if bundle == OmegaAppBundle {
			kind = HolderApp
		}
		if name == "" {
			name = "?"
		}
		out = append(out, Holder{Kind: kind, Name: name, Client: bundle, Path: appPath(bundle), Current: true})
		if kind != HolderApp {
			if p := appPath(OmegaAppBundle); p != "" {
				out = append(out, Holder{Kind: HolderApp, Name: "omega", Client: OmegaAppBundle, Path: p})
			}
		}
		if bin := scheduledBinary(); bin != "" {
			real := bin
			if r, err := filepath.EvalSymlinks(bin); err == nil {
				real = r
			}
			out = append(out, Holder{Kind: HolderJob, Name: posix.Base(real), Client: real, IsPath: true, Path: real})
		}
	}
	return out
}

// tccRows reads both privacy databases. userOK and systemOK say which
// could be opened: the user's needs Full Disk Access.
func tccRows() (rows []Permission, userOK, systemOK bool) {
	for i, db := range tccDBs() {
		r, ok := readTCC(db, i > 0)
		if i == 0 {
			userOK = ok
		} else {
			systemOK = ok
		}
		rows = append(rows, r...)
	}
	return rows, userOK, systemOK
}

// lookup finds the decision for one holder in the rows: found is false when
// macOS has none (never asked, never added). When both databases or both the
// symlink and real binary have rows, an allow wins over a stale deny.
func lookup(rows []Permission, service, target string, h Holder, extraClient string) (allowed, found bool) {
	clients := []string{h.Client}
	if extraClient != "" && extraClient != h.Client {
		clients = append(clients, extraClient)
	}
	for _, r := range rows {
		if ShortService(r.Service) != service || (target != "" && r.Target != target) {
			continue
		}
		for _, c := range clients {
			if c != "" && r.Client == c {
				found = true
				if r.Allowed {
					return true, true
				}
			}
		}
	}
	return false, found
}

// CheckAccess checks every permission omega depends on, for every holder.
// It only reads: the privacy databases where it can, and for the process
// running it, the file only Full Disk Access opens.
func CheckAccess() []AccessCheck {
	return CheckAccessFor(Holders())
}

// CheckAccessFor checks every permission omega depends on for an already-known
// set of holders. Reusing holders avoids re-running Spotlight (mdfind) on
// periodic live polls while staying completely read-only.
func CheckAccessFor(holders []Holder) []AccessCheck {
	rows, userOK, systemOK := tccRows()
	var out []AccessCheck
	for _, h := range holders {
		out = append(out, checkHolder(h, rows, userOK, systemOK)...)
	}
	return out
}

// RecheckAccess checks one permission again, after the user changed it.
func RecheckAccess(c AccessCheck) AccessCheck {
	rows, userOK, systemOK := tccRows()
	for _, n := range checkHolder(c.Holder, rows, userOK, systemOK) {
		if n.ID() == c.ID() {
			return n
		}
	}
	return c
}

func checkHolder(h Holder, rows []Permission, userOK, systemOK bool) []AccessCheck {
	var out []AccessCheck
	known := h.Client != ""
	extraClient := ""
	if h.IsPath {
		// A job file may name the Homebrew link; TCC keeps the real path.
		extraClient = scheduledBinary()
	}

	// Full Disk Access: the privacy database, Mail's and Safari's caches,
	// ~/Library/Containers. For the running process, opening the user's
	// database is the probe; macOS stores the grant in the system-wide one.
	fda := AccessCheck{Service: "SystemPolicyAllFiles", Holder: h, State: AccessUnknown, Required: true, Why: "access.why.fda"}
	if h.Kind == HolderJob {
		fda.Why = "access.why.fda_job"
	}
	allowed, found := lookup(rows, fda.Service, "", h, extraClient)
	if h.Current {
		switch err := canRead(tccDBs()[0]); {
		case err == nil || errors.Is(err, io.EOF):
			fda.State = AccessGranted
		case denied(err):
			fda.State = AccessMissing
			fda.Stale = found && allowed
		case errors.Is(err, fs.ErrNotExist):
			// On newer macOS versions (e.g. macOS 26/27), ~/Library/Application Support/com.apple.TCC/TCC.db
			// may return ENOENT when Full Disk Access is not granted or before any user entry is written.
			// Fall back to probing FDA-protected directories (Safari, Trash, Mail) before assuming a sandbox.
			probed := probeFullDiskAccessDirs()
			switch probed {
			case AccessGranted:
				fda.State = AccessGranted
			case AccessMissing:
				fda.State = AccessMissing
				fda.Stale = found && allowed
			default:
				// Every probe returned ENOENT: the process likely runs in a
				// sandbox that hides these paths altogether.
				fda.Stale = found && allowed
			}
		}
	} else if known && systemOK {
		fda.State = stateOf(allowed, found)
	}
	out = append(out, fda)

	if h.Kind == HolderJob {
		// The scheduled run has nobody to answer a dialog and never
		// changes login items or apps: Full Disk Access is all it needs.
		return out
	}

	// Automation of System Events: listing and removing login items. For the
	// running process, macOS's AEDeterminePermissionToAutomateTarget answers
	// directly without showing a dialog and works even when user TCC.db is
	// unreadable or absent (e.g. macOS 26/27 or before Full Disk Access).
	// For other holders, the decision lives in the user's TCC database.
	ae := AccessCheck{Service: "AppleEvents", Target: systemEvents, Holder: h, State: AccessUnknown, Required: true, Why: "access.why.automation"}
	if h.Current {
		if st, asked, ok := probeAutomation(ae.Target); ok {
			ae.State, ae.Asked = st, asked
		}
	}
	if ae.State == AccessUnknown && known && userOK {
		allowed, found := lookup(rows, ae.Service, ae.Target, h, extraClient)
		ae.State, ae.Asked = stateOf(allowed, found), found
	}
	out = append(out, ae)

	// App Management: moving an app of another developer to the Trash and
	// letting Homebrew update or remove casks. macOS stores it in the user
	// TCC database (and on some versions the system one); only conclude
	// missing when both databases were read and no allow row exists.
	am := AccessCheck{Service: "SystemPolicyAppBundles", Holder: h, State: AccessUnknown, Required: true, Why: "access.why.apps"}
	// Without a user database file at all, a process that can read protected
	// folders knows there are no rows: nothing was ever granted.
	userKnown := userOK || (h.Current && fda.State == AccessGranted)
	if allowed, found := lookup(rows, am.Service, "", h, extraClient); known && (found || (userKnown && systemOK)) {
		am.State = stateOf(allowed, found)
	}
	out = append(out, am)

	// Developer Tools: macOS skips its malware scan of the binaries the
	// app runs, so updates and builds run faster. Nothing fails without it.
	if h.Kind == HolderTerminal {
		dt := AccessCheck{Service: "DeveloperTool", Holder: h, State: AccessUnknown, Why: "access.why.devtools"}
		if allowed, found := lookup(rows, dt.Service, "", h, extraClient); known && (found || systemOK) {
			dt.State = stateOf(allowed, found)
		}
		out = append(out, dt)
	}
	return out
}

func probeFullDiskAccessDirs() string {
	for _, p := range []string{
		filepath.Join(Home, "Library", "Safari"),
		filepath.Join(Home, ".Trash"),
		filepath.Join(Home, "Library", "Mail"),
	} {
		err := canReadDir(p)
		if err == nil {
			return AccessGranted
		}
		if denied(err) {
			return AccessMissing
		}
	}
	return AccessUnknown
}

func stateOf(allowed, found bool) string {
	if found && allowed {
		return AccessGranted
	}
	return AccessMissing
}

// RevealInFinder selects the app or binary in a Finder window, ready to be
// dragged into the list of a permission.
func RevealInFinder(path string) error {
	if path == "" {
		return os.ErrInvalid
	}
	_, err := Output("open", "-R", path)
	return err
}

// AskAutomation sends System Events a harmless Apple event (its own name)
// so macOS shows its Automation dialog for the app running omega. It waits
// until the user answers and reports whether the event went through. When
// the user already said no, macOS does not ask again until reset is true:
// then the earlier answers of this app about Automation are forgotten first.
func AskAutomation(bundle string, reset bool) (bool, error) {
	if reset && bundle != "" {
		if err := ForgetAnswer("AppleEvents", bundle); err != nil {
			return false, err
		}
	}
	out, err := Output("osascript", "-e", `tell application id "com.apple.systemevents" to get name`)
	if err != nil {
		var ee interface{ ExitCode() int }
		if errors.As(err, &ee) {
			return false, nil // osascript says no: the user refused
		}
		return false, err
	}
	return strings.TrimSpace(string(out)) != "", nil
}
