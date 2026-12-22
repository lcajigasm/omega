package macos

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
)

// Kinds of startup and background items.
const (
	KindLogin  = "login"  // opens at login (System Settings → Login Items → Open at Login)
	KindHelper = "helper" // login item helper inside an app bundle (SMAppService)
	KindAgent  = "agent"  // launchd agent: runs as the user
	KindDaemon = "daemon" // launchd daemon: runs as root
	KindTask   = "task"   // background task registered by an app
)

// Item is something that opens at login or is allowed to run in the background.
type Item struct {
	Name      string
	Developer string
	Bundle    string // app bundle id, or the parent app's
	Label     string // launchd label, when it is a launchd job
	Plist     string // launchd plist path
	Path      string // app or executable
	Kind      string
	System    bool // a daemon, or a job of the system domain: needs sudo to change
	Enabled   bool
	RunAtLoad bool
	KeepAlive bool
	Running   bool
	Missing   bool // the program it runs no longer exists
	Verdict   string
	Category  string
	Why       string
}

// ID is the stable id used on cards and by the agent.
func (it Item) ID() string {
	if it.Label != "" {
		return it.Label
	}
	if it.Bundle != "" {
		return it.Bundle
	}
	return it.Name
}

// AtLogin reports whether the item starts when the user logs in.
func (it Item) AtLogin() bool { return it.Kind == KindLogin || it.RunAtLoad }

// ManualOnly reports whether only the user can switch the item off: an
// app's "Allow in the Background" entry has no launchd job to disable and
// no public interface to turn it off.
func (it Item) ManualOnly() bool {
	return it.Kind == KindTask || (it.Kind != KindLogin && it.Label == "")
}

// Background reports whether the item is a job that runs in the background.
func (it Item) Background() bool { return it.Kind != KindLogin }

// btmRecord is one item of `sfltool dumpbtm`.
type btmRecord map[string]string

var btmUID = regexp.MustCompile(`Records for UID (-?\d+)`)

// parseBTM reads `sfltool dumpbtm` output, keeping the records of the
// current user and the system-wide launchd jobs.
func parseBTM(out, user string) []btmRecord {
	var recs []btmRecord
	var cur btmRecord
	section := ""
	flush := func() {
		if cur != nil {
			cur["uid"] = section
			recs = append(recs, cur)
			cur = nil
		}
	}
	for _, line := range strings.Split(out, "\n") {
		t := strings.TrimSpace(line)
		if m := btmUID.FindStringSubmatch(t); m != nil {
			flush()
			section = m[1]
			continue
		}
		if strings.HasPrefix(t, "#") && strings.HasSuffix(t, ":") && !strings.Contains(line, "    #") {
			flush()
			cur = btmRecord{}
			continue
		}
		if cur == nil {
			continue
		}
		k, v, ok := strings.Cut(t, ": ")
		if !ok {
			continue
		}
		if _, dup := cur[k]; !dup {
			cur[k] = strings.TrimSpace(v)
		}
	}
	flush()
	var keep []btmRecord
	for _, r := range recs {
		typ := r["Type"]
		if r["uid"] == user || ((r["uid"] == "-2" || r["uid"] == "0") && (strings.Contains(typ, "daemon") || strings.Contains(typ, "legacy agent"))) {
			keep = append(keep, r)
		}
	}
	return keep
}

func btmKind(typ string) string {
	switch {
	case strings.HasPrefix(typ, "app "):
		return KindLogin
	case strings.HasPrefix(typ, "login item"):
		return KindHelper
	case strings.Contains(typ, "daemon"):
		return KindDaemon
	case strings.Contains(typ, "agent"):
		return KindAgent
	case strings.HasPrefix(typ, "background tasks"):
		return KindTask
	}
	return "" // developer records, dock tiles, Quick Look and Spotlight plug-ins
}

// btmLabel turns a BTM identifier such as "16.net.mullvad.daemon" into the
// launchd label or bundle id it refers to.
func btmLabel(id string) string {
	if i := strings.IndexByte(id, '.'); i > 0 {
		if _, err := fmt.Sscanf(id[:i], "%d", new(int)); err == nil {
			return id[i+1:]
		}
	}
	return id
}

func fileURLPath(u string) string {
	if !strings.HasPrefix(u, "file://") && !strings.HasPrefix(u, "/") {
		return u
	}
	if p, err := url.Parse(u); err == nil && p.Path != "" {
		return strings.TrimSuffix(p.Path, "/")
	}
	return strings.TrimPrefix(u, "file://")
}

// launchdJob is the part of a launchd plist omega cares about.
type launchdJob struct {
	Label, Program, Plist string
	RunAtLoad, KeepAlive  bool
	System                bool
}

func readJob(p string) (launchdJob, bool) {
	m := readPlist(p)
	if m == nil {
		return launchdJob{}, false
	}
	j := launchdJob{Label: asString(m["Label"]), Plist: p, RunAtLoad: asBool(m["RunAtLoad"]), System: strings.HasPrefix(p, "/Library/LaunchDaemons")}
	switch v := m["KeepAlive"].(type) {
	case bool:
		j.KeepAlive = v
	case map[string]any:
		j.KeepAlive = len(v) > 0
	}
	j.Program = asString(m["Program"])
	if args, ok := m["ProgramArguments"].([]any); ok && len(args) > 0 && j.Program == "" {
		j.Program = asString(args[0])
	}
	if bp := asString(m["BundleProgram"]); bp != "" && j.Program == "" {
		j.Program = bp
	}
	return j, j.Label != ""
}

func launchdJobs(ctx context.Context) []launchdJob {
	var jobs []launchdJob
	for _, dir := range []string{filepath.Join(Home, "Library/LaunchAgents"), "/Library/LaunchAgents", "/Library/LaunchDaemons"} {
		files, _ := filepath.Glob(filepath.Join(dir, "*.plist"))
		for _, f := range files {
			if ctx.Err() != nil {
				return jobs
			}
			if j, ok := readJob(f); ok {
				jobs = append(jobs, j)
			}
		}
	}
	return jobs
}

var disabledLine = regexp.MustCompile(`"([^"]+)"\s*=>\s*(disabled|true|enabled|false)`)

// launchdDisabled reads the labels disabled with `launchctl disable`.
type itemOutput func(string, ...string) ([]byte, error)

func launchdDisabled(output itemOutput, domain string) map[string]bool {
	out, err := output("launchctl", "print-disabled", domain)
	if err != nil {
		return nil
	}
	m := map[string]bool{}
	for _, l := range disabledLine.FindAllStringSubmatch(string(out), -1) {
		m[l[1]] = l[2] == "disabled" || l[2] == "true"
	}
	return m
}

// launchdRunning returns the labels of the user's jobs that have a PID.
func launchdRunning(output itemOutput) map[string]bool {
	out, err := output("launchctl", "list")
	if err != nil {
		return nil
	}
	m := map[string]bool{}
	for _, l := range strings.Split(string(out), "\n")[1:] {
		f := strings.Fields(l)
		if len(f) == 3 && f[0] != "-" {
			m[f[2]] = true
		}
	}
	return m
}

// BTMTimeout bounds `sfltool dumpbtm`. On some Macs it never answers: runs
// spent 90 seconds on it every time and still had no login items, so the
// wait is short and a failure is remembered for a while (btmFailed).
var BTMTimeout = 20 * time.Second

// btmFailed marks a recent `sfltool dumpbtm` that did not answer: it is not
// tried again until BTMRetryAfter has passed.
func btmFailed() string { return filepath.Join(config.StateDir(), "btm-failed") }

// BTMRetryAfter is how long a failed dump is not tried again.
var BTMRetryAfter = 6 * time.Hour

// btmCache keeps the last `sfltool dumpbtm` output: it changes rarely and
// is slow to read.
func btmCache() string { return filepath.Join(config.StateDir(), "btm-cache.txt") }

// BTMCacheAge is how long a cached dump is used before reading it again.
var BTMCacheAge = time.Hour

// ForgetBTM drops the cached dump, after omega changes a login or background item.
func ForgetBTM() { os.Remove(btmCache()) }

// CachedBTM returns a recent dump when there is one, else reads it again.
func CachedBTM() (string, bool) {
	if fi, err := os.Stat(btmCache()); err == nil && time.Since(fi.ModTime()) < BTMCacheAge {
		if b, err := os.ReadFile(btmCache()); err == nil && len(b) > 0 {
			return string(b), true
		}
	}
	if fi, err := os.Stat(btmFailed()); err == nil && time.Since(fi.ModTime()) < BTMRetryAfter {
		return "", false
	}
	out, ok := DumpBTM()
	if os.MkdirAll(config.StateDir(), 0o755) == nil {
		if ok && out != "" {
			os.WriteFile(btmCache(), []byte(out), 0o600)
			os.Remove(btmFailed())
		} else {
			os.WriteFile(btmFailed(), nil, 0o600)
		}
	}
	return out, ok
}

// SystemEventsLoginItems lists the login items System Events knows: the
// ones added by the user or by an app the old way. It answers in a second
// where sfltool may not answer at all, so it is the fallback.
var SystemEventsLoginItems = func() []Item {
	out, err := Output("osascript", "-e", `tell application "System Events" to get the {name, path} of every login item`)
	if err != nil {
		return nil
	}
	return parseLoginItems(string(out))
}

// parseLoginItems reads AppleScript's "name1, name2, path1, path2".
func parseLoginItems(out string) []Item {
	parts := strings.Split(strings.TrimSpace(out), ", ")
	if len(parts) < 2 || len(parts)%2 != 0 {
		return nil
	}
	n := len(parts) / 2
	var items []Item
	for i := 0; i < n; i++ {
		name, path := strings.TrimSpace(parts[i]), strings.TrimSpace(parts[n+i])
		if name == "" {
			continue
		}
		it := Item{Name: name, Path: path, Kind: KindLogin, Enabled: true}
		if path != "" {
			if _, err := os.Stat(path); err != nil {
				it.Missing = true
			}
		}
		items = append(items, it)
	}
	return items
}

// DumpBTM runs `sfltool dumpbtm`; ok is false when it fails or times out.
func DumpBTM() (string, bool) {
	type result struct {
		out []byte
		err error
	}
	ch := make(chan result, 1)
	go func() {
		out, err := Output("sfltool", "dumpbtm")
		ch <- result{out, err}
	}()
	select {
	case r := <-ch:
		return string(r.out), r.err == nil
	case <-time.After(BTMTimeout):
		return "", false
	}
}

// Items lists what opens at login and what is allowed in the background,
// with the policy's verdict on each. btm is the output of DumpBTM ("" when
// it was not available: then only launchd jobs are listed).
func Items(p *UserPolicy, btm string) []Item {
	return itemsContext(context.Background(), p, btm, Output, true)
}

func itemsContext(ctx context.Context, p *UserPolicy, btm string, output itemOutput, interactive bool) []Item {
	var items []Item
	seen := map[string]bool{}
	jobKey := func(label string, system bool) string {
		if system {
			return "system/" + label
		}
		return "gui/" + label
	}
	jobs := map[string]launchdJob{}
	for _, j := range launchdJobs(ctx) {
		jobs[jobKey(j.Label, j.System)] = j
	}
	userOff := launchdDisabled(output, "gui/"+uid())
	systemOff := launchdDisabled(output, "system")
	running := launchdRunning(output)

	if btm != "" {
		for _, r := range parseBTM(btm, uid()) {
			if ctx.Err() != nil {
				return nil
			}
			kind := btmKind(r["Type"])
			if kind == "" {
				continue
			}
			it := Item{Name: r["Name"], Developer: r["Developer Name"], Kind: kind,
				Enabled: strings.Contains(r["Disposition"], "[enabled"), Path: fileURLPath(r["URL"])}
			if it.Developer == "(null)" {
				it.Developer = ""
			}
			if b := r["Bundle Identifier"]; b != "" && b != "(null)" {
				it.Bundle = b
			} else if a := strings.Trim(r["Assoc. Bundle IDs"], "[] "); a != "" {
				it.Bundle = strings.Fields(a)[0]
			}
			if kind != KindLogin {
				it.Label = btmLabel(r["Identifier"])
				if j, ok := jobs[jobKey(it.Label, kind == KindDaemon)]; ok {
					it.Plist, it.RunAtLoad, it.KeepAlive = j.Plist, j.RunAtLoad, j.KeepAlive
				} else if strings.HasSuffix(it.Path, ".plist") {
					if j, ok := readJob(it.Path); ok {
						it.Label, it.Plist, it.RunAtLoad, it.KeepAlive = j.Label, j.Plist, j.RunAtLoad, j.KeepAlive
					}
				}
				if e := r["Executable Path"]; e != "" && e != "(null)" {
					it.Path = e
				}
			}
			it.System = kind == KindDaemon
			if it.Label != "" && ((!it.System && userOff[it.Label]) || (it.System && systemOff[it.Label])) {
				it.Enabled = false
			}
			key := kind + "|" + it.ID()
			if seen[key] || it.Name == "" {
				continue
			}
			seen[key] = true
			if it.Label != "" {
				seen["job|"+jobKey(it.Label, it.System)] = true
			}
			items = append(items, it)
		}
	}
	if btm == "" && interactive {
		// Without Background Task Management, the login items System
		// Events knows still get listed, broken ones included.
		for _, it := range SystemEventsLoginItems() {
			key := KindLogin + "|" + it.ID()
			if !seen[key] {
				seen[key] = true
				items = append(items, it)
			}
		}
	}
	// launchd jobs that Background Task Management does not know about.
	for _, j := range jobs {
		if seen["job|"+jobKey(j.Label, j.System)] {
			continue
		}
		it := Item{Name: j.Label, Label: j.Label, Plist: j.Plist, Path: j.Program, RunAtLoad: j.RunAtLoad, KeepAlive: j.KeepAlive,
			Kind: KindAgent, System: j.System, Enabled: (j.System || !userOff[j.Label]) && !(j.System && systemOff[j.Label])}
		if j.System {
			it.Kind = KindDaemon
		}
		items = append(items, it)
	}
	for i := range items {
		if ctx.Err() != nil {
			return nil
		}
		it := &items[i]
		if it.Label != "" {
			it.Running = !it.System && running[it.Label]
		}
		if it.Path != "" && strings.HasPrefix(it.Path, "/") {
			if _, err := os.Stat(it.Path); os.IsNotExist(err) && !strings.HasPrefix(it.Path, "/Volumes/") {
				it.Missing = true
			}
		}
		it.Verdict, it.Category, it.Why = p.StartupVerdict(it.Name, it.Bundle, it.Label)
		if it.Missing && it.Verdict != Keep {
			it.Verdict, it.Why = Disable, "the program it runs is no longer installed"
		}
		if !it.Enabled && it.Verdict == Disable {
			it.Verdict = Keep // already off: nothing to do
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Kind != items[j].Kind {
			return kindOrder(items[i].Kind) < kindOrder(items[j].Kind)
		}
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})
	return items
}

func kindOrder(k string) int {
	return map[string]int{KindLogin: 0, KindHelper: 1, KindAgent: 2, KindTask: 3, KindDaemon: 4}[k]
}

// launchctlDomain is the launchd domain a job belongs to.
func (it Item) launchctlDomain() string {
	if it.System {
		return "system"
	}
	return "gui/" + uid()
}

// DisableChange stops an item from opening at login or running in the background.
func (it Item) DisableChange() Change {
	c := Change{ID: "disable:" + it.ID(), Title: i18n.T("mac.act.disable", it.Name)}
	switch {
	case it.Kind == KindLogin:
		c.Section = "login"
		c.Title = i18n.T("mac.act.login_remove", it.Name)
		// System Events only knows the items the user or an older app added to
		// the list. An app that registers itself (SMAppService) is not there:
		// then the pane opens and the output says what is left to do, instead
		// of an AppleScript error.
		// Each branch says which one ran, and the first checks that the
		// item is really gone: a run once reported an item removed when
		// only the pane had opened.
		c.Command = osascript(`tell application "System Events" to delete login item `+appleScriptString(it.Name)) +
			" >/dev/null 2>&1 && ! " + osascript(`tell application "System Events" to get the name of every login item`) +
			" 2>/dev/null | tr ',' '\\n' | sed 's/^ *//' | grep -qxF " + shellQuote(it.Name) +
			" && echo " + shellQuote("removed: "+it.Name+" is no longer in the login items") +
			" || { " + openSettings(PaneLoginItems) + "; echo " + shellQuote("not removed by omega: "+i18n.T("mac.login_self", it.Name)) + "; }"
		if it.Path != "" {
			c.Undo = osascript(`tell application "System Events" to make login item at end with properties {path:` +
				appleScriptString(it.Path) + `, hidden:false}`)
		}
		c.Manual = i18n.T("mac.manual.login", it.Name)
	case it.Label != "" && it.Kind != KindTask:
		c.Section = "background"
		d := it.launchctlDomain()
		c.JobDomain, c.JobLabel = d, it.Label
		sudo := ""
		if it.System {
			sudo = "sudo "
		}
		target := shellQuote(d + "/" + it.Label)
		c.Command = fmt.Sprintf("%slaunchctl bootout %s 2>/dev/null; %slaunchctl disable %s", sudo, target, sudo, target)
		c.Undo = fmt.Sprintf("%slaunchctl enable %s", sudo, target)
		if it.Plist != "" {
			// bootstrap fails for a job that is loaded already, so its
			// status says nothing. launchd is asked whether the job is
			// there, and that is the status of the undo.
			c.Undo += fmt.Sprintf(" && { %slaunchctl bootstrap %s %s 2>/dev/null; launchctl print %s >/dev/null; }",
				sudo, shellQuote(d), shellQuote(it.Plist), target)
		}
		if it.Kind == KindHelper {
			c.Manual = i18n.T("mac.manual.background", it.Name)
		}
	default:
		c.Section = "background"
		c.Command = openSettings(PaneLoginItems)
		c.Manual = i18n.T("mac.manual.background", it.Name)
	}
	return c
}

// EnableChange turns a disabled launchd job back on.
func (it Item) EnableChange() (Change, bool) {
	if it.Label == "" || it.Enabled || it.Kind == KindLogin || it.Kind == KindTask {
		return Change{}, false
	}
	d := it.DisableChange()
	return Change{JobDomain: d.JobDomain, JobLabel: d.JobLabel, ID: "enable:" + it.ID(), Section: d.Section, Title: i18n.T("mac.act.enable", it.Name), Command: d.Undo, Undo: d.Command}, true
}
