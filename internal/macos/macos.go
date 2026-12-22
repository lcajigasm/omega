// Package macos reads and changes what runs on a Mac outside the apps the user
// opens: items that open at login, jobs allowed in the background, menu bar
// apps, the Dock and global keyboard shortcuts. Every change is a shell
// command with its inverse, recorded in a journal so it can be undone.
package macos

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"howett.net/plist"

	"github.com/lcajigasm/omega/internal/config"
)

// Output runs a read-only command and returns its standard output, bounded so
// an ignored dialog or wedged daemon cannot hang forever. Tests replace it
// with canned output.
var Output = func(name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).Output()
}

// Home is the user's home directory; tests point it at a fixture tree.
var Home = func() string {
	h, _ := os.UserHomeDir()
	return h
}()

func uid() string { return strconv.Itoa(os.Getuid()) }

// Change is one reversible action on the system.
type Change struct {
	DockPath  string `json:"dock_path,omitempty"`
	DockAfter string `json:"dock_after,omitempty"`

	Subkey    string `json:"preference_subkey,omitempty"`
	JobDomain string `json:"job_domain,omitempty"`
	JobLabel  string `json:"job_label,omitempty"`

	Domain  string `json:"preference_domain,omitempty"`
	Key     string `json:"preference_key,omitempty"`
	ID      string `json:"id"`               // stable id the agent and the cards use, e.g. "disable:com.google.keystone.agent"
	Section string `json:"section"`          // login, background, menubar, dock, shortcuts
	Title   string `json:"title"`            // what it does, in the interface language
	Command string `json:"command"`          // shell command that makes the change
	Undo    string `json:"undo"`             // shell command that reverts it ("" when it cannot be undone)
	Manual  string `json:"manual,omitempty"` // what the user must do by hand if the command is not enough
}

// Sudo reports whether the change needs administrator access.
func (c Change) Sudo() bool { return strings.Contains(c.Command, "sudo ") }

// KeepsUndoOnFailure reports whether the change is recorded even when its
// command failed. Moving leftovers to the Trash is several moves in a row:
// when one fails the ones before it are done, and without an entry in the
// journal nothing would put them back. Its undo is safe to run then.
func (c Change) KeepsUndoOnFailure() bool {
	return c.Undo != "" && strings.HasPrefix(c.ID, "leftover-trash:")
}

// Entry is a change that was applied, as stored in the journal.
type Entry struct {
	Time time.Time `json:"time"`
	Change
	Reviewed bool   `json:"reviewed_manually,omitempty"`
	Pending  string `json:"pending,omitempty"`
	Undone   bool   `json:"undone,omitempty"`
}

// JournalPath is where applied changes are recorded.
func JournalPath() string { return filepath.Join(config.StateDir(), "mac-journal.jsonl") }

// Begin persists the inverse before launching a change. Pending entries are
// visible for recovery, but cannot be replayed as confirmed operations.
func Begin(c Change) (Entry, error) {
	history, err := ReadJournal()
	if err != nil {
		return Entry{}, err
	}
	for _, old := range history {
		if old.ID == c.ID && old.Pending != "" {
			return Entry{}, fmt.Errorf("pending %s for %s; verify %s with omega mac undo --preview", old.Pending, c.ID, old.Time.Format(time.RFC3339Nano))
		}
	}
	e := Entry{Time: time.Now().UTC(), Change: c, Pending: "apply"}
	return e, appendEntry(e)
}

func (e Entry) Complete() error {
	if e.Pending != "" {
		if err := e.checkCurrent(); err != nil {
			return err
		}
	}
	if e.DockPath != "" {
		state, err := dockItemState(e.DockPath)
		if err != nil {
			return err
		}
		if (state != "") != strings.HasPrefix(e.ID, "dock-add:") {
			return fmt.Errorf("Dock did not confirm %s", e.ID)
		}
		e.DockAfter = state
	}
	if e.JobLabel != "" {
		state := launchdDisabled(Output, e.JobDomain)
		if state == nil || state[e.JobLabel] != strings.HasPrefix(e.ID, "disable:") {
			return fmt.Errorf("launchd did not confirm %s", e.ID)
		}
	}
	c, err := protectUndo(e.Change)
	if err != nil {
		return err
	}
	if c.Section == "login" || c.Section == "background" {
		ForgetBTM()
	}
	e.Pending = ""
	e.Change = c
	return appendEntry(e)
}

// Recover confirms a pending transition without executing a shell command.
// Complete and MarkUndone both probe the exact target before writing.
func (e Entry) Recover() error {
	if err := e.checkCurrent(); err != nil {
		return err
	}
	if e.JobLabel == "" && e.DockPath == "" {
		return fmt.Errorf("cannot verify this operation automatically; inspect it manually")
	}
	switch e.Pending {
	case "apply":
		return e.Complete()
	case "undo":
		return MarkUndone(map[time.Time]bool{e.Time: true})
	default:
		return fmt.Errorf("entry is not pending")
	}
}

// Acknowledge retires an interrupted operation after a manual inspection.
// It never runs the captured inverse or claims that the operation succeeded.
func (e Entry) Acknowledge() error {
	if e.Pending == "" {
		return fmt.Errorf("entry is not pending")
	}
	if err := e.checkCurrent(); err != nil {
		return err
	}
	e.Pending = ""
	e.Reviewed = true
	e.Undo = ""
	return appendEntry(e)
}

func (e Entry) checkCurrent() error {
	history, err := ReadJournal()
	if err != nil {
		return err
	}
	current := false
	for _, old := range history {
		if old.Time.Equal(e.Time) {
			current = old == e
			break
		}
	}
	if !current {
		return fmt.Errorf("journal changed for %s", e.Time)
	}
	return nil
}

func (e Entry) BeginUndo() error {
	if err := e.checkCurrent(); err != nil {
		return err
	}

	if e.DockPath != "" {
		state, err := dockItemState(e.DockPath)
		if err != nil {
			return err
		}
		if state != e.DockAfter {
			return fmt.Errorf("Dock changed for %s", e.DockPath)
		}
	}
	if e.Undone || e.Pending != "" || e.Undo == "" {
		return fmt.Errorf("cannot undo %s", e.Time)
	}
	if e.JobLabel != "" {
		state := launchdDisabled(Output, e.JobDomain)
		if state == nil || state[e.JobLabel] != strings.HasPrefix(e.ID, "disable:") {
			return fmt.Errorf("launchd state changed for %s", e.JobLabel)
		}
	}
	e.Pending = "undo"
	return appendEntry(e)
}

func Record(c Change) error { return (Entry{Time: time.Now().UTC(), Change: c}).Complete() }

// Append transitions instead of truncating the complete journal on each undo.
// Single append preserves the preceding intent if a later record fails.
var writeJournalRecord = func(f *os.File, record []byte) error {
	start, err := f.Stat()
	if err != nil {
		return err
	}
	n, err := f.Write(record)
	if err != nil {
		// Remove only this incomplete tail. Do not truncate a concurrent append.
		if n > 0 {
			if now, statErr := f.Stat(); statErr == nil && now.Size() == start.Size()+int64(n) {
				if rollback := f.Truncate(start.Size()); rollback != nil {
					return fmt.Errorf("%w (incomplete journal tail: %v)", err, rollback)
				}
			}
		}
		return err
	}
	return f.Sync()
}

func appendEntry(e Entry) error {
	if err := os.MkdirAll(config.StateDir(), 0700); err != nil {
		return err
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(JournalPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err = lockJournal(f); err != nil {
		return err
	}
	if e.Pending != "" {
		entries, err := ReadJournal()
		if err != nil {
			return err
		}
		for _, old := range entries {
			if old.ID == e.ID && old.Pending != "" {
				return fmt.Errorf("operation already pending for %s", e.ID)
			}
			if e.Pending == "undo" && old.Time.Equal(e.Time) && (old.Reviewed || old.Undone) {
				return fmt.Errorf("entry is no longer reversible")
			}
		}
	}
	if err = f.Chmod(0600); err != nil {
		return err
	}
	return writeJournalRecord(f, append(append([]byte{'\n'}, b...), '\n'))
}

func Journal() []Entry {
	entries, _ := ReadJournal()
	return entries
}

func ReadJournal() ([]Entry, error) {
	f, err := os.Open(JournalPath())
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Entry
	index := map[int64]int{}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 16<<20)
	for sc.Scan() {
		if len(sc.Bytes()) == 0 {
			continue
		}
		var e Entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			return nil, fmt.Errorf("damaged journal: %w", err)
		}
		k := e.Time.UnixNano()
		if i, ok := index[k]; ok {
			out[i] = e
		} else {
			index[k] = len(out)
			out = append(out, e)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

func MarkUndone(times map[time.Time]bool) error {
	entries, err := ReadJournal()
	if err != nil {
		return err
	}
	found := 0
	for _, e := range entries {
		if !times[e.Time] {
			continue
		}
		found++
		if e.Undone {
			continue
		}
		if e.JobLabel != "" {
			state := launchdDisabled(Output, e.JobDomain)
			if state == nil || state[e.JobLabel] == strings.HasPrefix(e.ID, "disable:") {
				return fmt.Errorf("launchd did not confirm undo for %s", e.JobLabel)
			}
		}
		if e.DockPath != "" {
			state, err := dockItemState(e.DockPath)
			if err != nil {
				return err
			}
			if (state != "") == strings.HasPrefix(e.ID, "dock-add:") {
				return fmt.Errorf("Dock did not confirm undo for %s", e.DockPath)
			}
		}
		e.Undone = true
		e.Pending = ""
		if err := appendEntry(e); err != nil {
			return err
		}
	}
	if found != len(times) {
		return fmt.Errorf("missing change in journal")
	}
	return nil
}

// readPlist decodes a plist file (XML or binary) into a generic map.
func readPlist(path string) map[string]any {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return decodePlist(data)
}

func decodePlist(data []byte) map[string]any {
	var m map[string]any
	if _, err := plist.Unmarshal(data, &m); err != nil {
		return nil
	}
	return m
}

// exportDomain reads a preferences domain through cfprefsd, which sees
// changes that are not flushed to disk yet.
func exportDomain(domain string) map[string]any {
	out, err := Output("defaults", "export", domain, "-")
	if err != nil {
		return nil
	}
	return decodePlist(out)
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

func asBool(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		return x == "1" || strings.EqualFold(x, "yes") || strings.EqualFold(x, "true")
	case uint64, int64, float64:
		return asInt(x) != 0
	}
	return false
}

func asInt(v any) int {
	switch x := v.(type) {
	case uint64:
		return int(x)
	case int64:
		return int(x)
	case float64:
		return int(x)
	case string:
		n, _ := strconv.Atoi(x)
		return n
	}
	return 0
}

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// appleScriptString quotes s for use inside an AppleScript string literal.
func appleScriptString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

func osascript(script string) string { return "osascript -e " + shellQuote(script) }

// App is an application bundle.
type App struct {
	Name   string
	Bundle string // CFBundleIdentifier
	Path   string
	Agent  bool // LSUIElement: no Dock icon, usually lives in the menu bar
}

// ReadApp reads an application bundle's Info.plist.
func ReadApp(path string) (App, bool) {
	info := readPlist(filepath.Join(path, "Contents", "Info.plist"))
	if info == nil {
		return App{}, false
	}
	a := App{Path: path, Bundle: asString(info["CFBundleIdentifier"]), Agent: asBool(info["LSUIElement"]) && !asBool(info["LSBackgroundOnly"])}
	for _, k := range []string{"CFBundleDisplayName", "CFBundleName"} {
		if a.Name = asString(info[k]); a.Name != "" {
			break
		}
	}
	if a.Name == "" {
		a.Name = strings.TrimSuffix(filepath.Base(path), ".app")
	}
	return a, true
}

// InstalledApps lists the bundles in /Applications and ~/Applications (one
// level of subfolders included), keyed by bundle id.
func InstalledApps() map[string]App {
	apps := map[string]App{}
	for _, a := range AppCopies() {
		if _, seen := apps[a.Bundle]; !seen {
			apps[a.Bundle] = a
		}
	}
	return apps
}

// AppCopies preserves duplicate bundle identifiers for ownership decisions.
func AppCopies() []App { return AppCopiesContext(context.Background()) }

// openSettings is the command that opens a System Settings pane.
func openSettings(pane string) string { return "open " + shellQuote("x-apple.systempreferences:"+pane) }

// Settings panes the changes point to when something must be done by hand.
const (
	PaneLoginItems = "com.apple.LoginItems-Settings.extension"
	PaneMenuBar    = "com.apple.ControlCenter-Settings.extension"
	PaneKeyboard   = "com.apple.Keyboard-Settings.extension"
)

// OpenSettings returns the command that opens a pane, for the CLI.
func OpenSettings(pane string) string { return openSettings(pane) }

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}
