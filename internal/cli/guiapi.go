package cli

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/appapi"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/llm"
	"github.com/lcajigasm/omega/internal/steps"
	"github.com/lcajigasm/omega/internal/ui"
)

// What the desktop app asks beyond starting a session: the same settings,
// steps, transcripts, checks and notes the commands print, as values a
// frontend can draw.

// Settings is re-exported from appapi for callers that still use cli.
type Settings = appapi.Settings

// SetConfig changes one setting, as `omega config set` does.
func SetConfig(k, v string) error { return appapi.SetConfig(k, v) }

// GetSettings reads the settings.
func GetSettings() (Settings, error) { return appapi.GetSettings() }

// ModelChoice is one model the configured provider can be set to.
type ModelChoice struct {
	ID     string `json:"id"` // "auto" or the model's name
	Label  string `json:"label"`
	Detail string `json:"detail"`
	Badge  string `json:"badge"` // price, when known
}

// ModelChoices lists the models of the configured provider, best first. It
// asks the provider, so it needs the network and a key. The list still holds
// the current model when the provider cannot be reached.
func ModelChoices() ([]ModelChoice, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	info, ok := llm.Lookup(cfg.Provider)
	if !ok {
		return nil, fmt.Errorf("%s", i18n.T("gui.unknown_prov", cfg.Provider))
	}
	var opts []ui.Option
	p, err := newProvider(cfg, info, "")
	if err == nil {
		loadModels(cfg, info, p, false)
		opts, _, _, err = modelOptions(cfg, info, p)
	}
	out := []ModelChoice{}
	seen := map[string]bool{}
	for _, o := range opts {
		seen[o.ID] = true
		out = append(out, ModelChoice{ID: o.ID, Label: o.Label, Detail: o.Detail, Badge: o.Badge})
	}
	if !seen["auto"] {
		out = append([]ModelChoice{{ID: "auto", Label: i18n.T("model.auto")}}, out...)
	}
	if cur := cfg.ModelFor(cfg.Provider); cur != "" && cur != "auto" && !seen[cur] {
		out = append(out, ModelChoice{ID: cur, Label: cur})
	}
	return out, err
}

// SetModel fixes the configured provider's model; "auto" picks per task.
func SetModel(choice string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if choice = strings.TrimSpace(choice); choice == "" {
		choice = "auto"
	}
	return saveModel(cfg, cfg.Provider, choice)
}

// StepInfo is one maintenance step of this machine's catalogue.
type StepInfo struct {
	StepFacts
	ID        string `json:"id"`
	Name      string `json:"name"`
	Category  string `json:"category"` // heading, translated
	Risk      string `json:"risk"`     // translated
	Dangerous bool   `json:"dangerous"`
	Installed bool   `json:"installed"`
	Skipped   bool   `json:"skipped"` // the user turned it off
	// The same in words that do not change with the language, for
	// `omega steps --json` and any program that reads it.
	CategoryID string `json:"category_id"` // check, update, clean, backend
	RiskID     string `json:"risk_id"`     // read-only, normal, dangerous
	Command    string `json:"command"`
	Available  bool   `json:"available"` // what it needs is installed
}

// StepList is what `omega steps` prints.
func StepList() ([]StepInfo, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	out := []StepInfo{}
	for _, s := range steps.Grouped(steps.All) {
		available := s.Available()
		out = append(out, StepInfo{StepFacts: stepFacts(cfg, s, available), ID: s.ID, Name: i18n.TOr("step."+s.ID, s.Name), Category: i18n.T("cat." + s.Category),
			Risk: ui.RiskName(s.Risk), Dangerous: ui.RiskName(s.Risk) == i18n.T("risk.dangerous"),
			Installed: available, Skipped: cfg.Skipped(s.ID),
			CategoryID: s.Category, RiskID: s.Risk.String(), Command: s.Command, Available: available})
	}
	return out, nil
}

// SkipStep turns a step off (skip) or back on, in skip_steps.
func SkipStep(id string, skip bool) error {
	if !steps.Known(id) {
		return fmt.Errorf("%s", i18n.T("steps.unknown", id))
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	kept := cfg.SkipSteps[:0:0]
	for _, s := range cfg.SkipSteps {
		if s != id {
			kept = append(kept, s)
		}
	}
	if skip {
		kept = append(kept, id)
	}
	cfg.SkipSteps = kept
	return cfg.Save()
}

// RunInfo is one saved transcript.
type RunInfo struct {
	Name  string `json:"name"`
	Time  string `json:"time"` // RFC 3339
	Ago   string `json:"ago"`
	Size  int64  `json:"size"`
	Title string `json:"title"` // provider and model, from its first line
}

// RunList lists the saved transcripts, newest first.
func RunList() ([]RunInfo, error) {
	logs, err := agent.ListRunLogs()
	if err != nil {
		return nil, err
	}
	out := []RunInfo{}
	for _, l := range logs {
		out = append(out, RunInfo{Name: l.Name, Time: l.ModTime.Format(time.RFC3339), Ago: ago(l.ModTime), Size: l.Size, Title: runTitle(l.Path)})
	}
	return out, nil
}

// runTitle is what follows the dash in a transcript's first line:
// "omega run <time> — <provider> / <model>".
func runTitle(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	buf := make([]byte, 256)
	n, _ := f.Read(buf)
	line, _, _ := strings.Cut(string(buf[:n]), "\n")
	_, title, _ := strings.Cut(line, " — ")
	return strings.TrimSpace(title)
}

// maxRunText is how much of a transcript the app shows: its end.
const maxRunText = 400 << 10

// RunText returns a transcript by file name; a long one keeps its end.
func RunText(name string) (string, error) {
	_, b, err := agent.ReadRunLog(name)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("%s", i18n.T("logs.missing", name))
		}
		return "", err
	}
	if len(b) > maxRunText {
		b = b[len(b)-maxRunText:]
		if i := strings.IndexByte(string(b), '\n'); i >= 0 {
			b = b[i+1:]
		}
		return "…\n" + string(b), nil
	}
	return string(b), nil
}

// LastRun says how long ago the last session was, or "" when there is none.
func LastRun() string {
	if logs, err := agent.ListRunLogs(); err == nil && len(logs) > 0 {
		return ago(logs[0].ModTime)
	}
	return ""
}

// Monitor is a lightweight status snapshot for menu bar / tray UIs.
type Monitor struct {
	FreeBytes   uint64  `json:"free_bytes,omitempty"`
	TotalBytes  uint64  `json:"total_bytes,omitempty"`
	FreePct     float64 `json:"free_pct,omitempty"`
	LastRun     string  `json:"last_run,omitempty"`
	PlanPending bool    `json:"plan_pending,omitempty"`
	PlanActions int     `json:"plan_actions,omitempty"`
	// Alert is disk pressure: "" ok, "low" below 15% free, "critical" below 5%.
	Alert string `json:"alert,omitempty"`
}

// MonitorStatus reads disk space, last session, and any kept ultra/magic plan.
func MonitorStatus() Monitor {
	m := Monitor{LastRun: LastRun()}
	if free, total, ok := systemDisk(); ok && total > 0 {
		m.FreeBytes, m.TotalBytes = free, total
		m.FreePct = float64(free) / float64(total) * 100
		switch {
		case m.FreePct < 5:
			m.Alert = "critical"
		case m.FreePct < 15:
			m.Alert = "low"
		}
	}
	if plan, err := agent.LoadPlan(); err == nil {
		n, _ := plan.Count()
		if n > 0 {
			m.PlanPending = true
			m.PlanActions = n
		}
	}
	return m
}

// Check is what `omega doctor` found, without the list of steps.
type Check struct {
	OK    bool     `json:"ok"`
	Lines []string `json:"lines"`
}

// RunCheck checks the version, the configuration, the provider and its key.
func RunCheck() Check {
	var b strings.Builder
	err := doctorReport(&b, false)
	c := Check{OK: err == nil, Lines: []string{}}
	for _, l := range strings.Split(strings.TrimSpace(b.String()), "\n") {
		if strings.TrimSpace(l) != "" {
			c.Lines = append(c.Lines, l)
		}
	}
	if err != nil {
		c.Lines = append(c.Lines, err.Error())
	}
	return c
}

// Notes is what omega has written down about this machine between runs.
func Notes() string {
	b, _ := os.ReadFile(config.NotesPath())
	return strings.TrimSpace(string(b))
}

// ClearNotes forgets the notes.
func ClearNotes() error {
	err := os.Remove(config.NotesPath())
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// RoutineStepInfo is one step of a routine as the app draws it.
type RoutineStepInfo struct {
	ID       string `json:"id"`
	Label    string `json:"label"`   // translated name; the id when the step is not on this machine
	Risk     string `json:"risk"`    // translated
	RiskID   string `json:"risk_id"` // read-only, normal, dangerous; "" when not on this machine
	Here     bool   `json:"here"`    // the step exists and what it needs is installed
	Stops    bool   `json:"stops"`   // its failure ends the run
	LastRun  string `json:"last_run,omitempty"`
	LastNS   int64  `json:"last_run_ns,omitempty"`
	Freed    int64  `json:"freed,omitempty"` // bytes the disk gained the last time it ran well
	FreedTxt string `json:"freed_text,omitempty"`
}

// RoutineInfo is one routine of custom.toml.
type RoutineInfo struct {
	Name            string            `json:"name"`
	Default         bool              `json:"default"`
	Steps           []RoutineStepInfo `json:"steps"`
	StopOnFail      []string          `json:"stop_on_fail"`
	OnlyBelowFreeGB float64           `json:"only_below_free_gb"` // 0: always
	Days            []string          `json:"days"`               // mon … sun; empty: every day
	Options         string            `json:"options"`            // the options in words
	Updated         string            `json:"updated,omitempty"`  // RFC 3339
}

// RoutinesInfo is what `omega custom --list` knows, with each step.
type RoutinesInfo struct {
	Default  string        `json:"default"`
	Routines []RoutineInfo `json:"routines"`
	Path     string        `json:"path"`
}

// Routines lists the user's routines, by name, with the steps of each and
// the figures of their last runs. Steps to add come from StepList.
func Routines() (RoutinesInfo, error) {
	rs, _, err := config.LoadRoutines()
	if err != nil {
		return RoutinesInfo{}, err
	}
	hist := loadCustomHistory()
	def := rs.DefaultName()
	out := RoutinesInfo{Routines: []RoutineInfo{}, Path: config.CustomPath()}
	if _, ok := rs.Routines[def]; ok {
		out.Default = def
	}
	for _, name := range rs.Names() {
		rt := rs.Routines[name]
		ri := RoutineInfo{Name: name, Default: name == out.Default, Steps: []RoutineStepInfo{}, StopOnFail: []string{},
			OnlyBelowFreeGB: rt.OnlyBelowFreeGB, Days: append([]string{}, rt.Days...), Options: routineOptions(rt)}
		ri.StopOnFail = append(ri.StopOnFail, rt.StopOnFail...)
		if !rt.Updated.IsZero() {
			ri.Updated = rt.Updated.Format(time.RFC3339)
		}
		for _, id := range rt.Steps {
			si := RoutineStepInfo{ID: id, Label: id, Stops: rt.Stops(id)}
			if s, ok := steps.Find(id); ok {
				si.Label, si.Risk, si.RiskID, si.Here = i18n.TOr("step."+s.ID, s.Name), ui.RiskName(s.Risk), s.Risk.String(), s.Available()
			}
			if last, ok := hist.last(id); ok {
				if last.Took > 0 {
					si.LastRun, si.LastNS = ui.Duration(last.Took), int64(last.Took)
				}
				if last.Freed > 0 {
					si.Freed, si.FreedTxt = last.Freed, ui.Bytes(last.Freed)
				}
			}
			ri.Steps = append(ri.Steps, si)
		}
		out.Routines = append(out.Routines, ri)
	}
	return out, nil
}

// SaveRoutine saves one routine as the app's editor left it: its steps in
// order, the steps whose failure ends the run, the free-space limit (0:
// always) and the weekdays a scheduled run runs it on (mon … sun; none:
// every day). "" names the default routine. Other routines are kept.
func SaveRoutine(name string, ids, stopOnFail []string, onlyBelowFreeGB float64, days []string) error {
	name = strings.TrimSpace(name)
	if name != "" && !config.ValidRoutineName(name) {
		return fmt.Errorf("%q cannot name a routine: use letters, digits, - and _", name)
	}
	if onlyBelowFreeGB < 0 {
		return fmt.Errorf("%s", i18n.T("err.negative", "only_below_free_gb"))
	}
	if len(ids) == 0 {
		return fmt.Errorf("%s", i18n.T("custom.ui_empty"))
	}
	days, err := config.ParseDays(strings.Join(days, ","))
	if err != nil {
		var bad config.BadDayError
		errors.As(err, &bad)
		return fmt.Errorf("%s", i18n.T("custom.bad_days", bad.Word))
	}
	for _, id := range append(slices.Clone(ids), stopOnFail...) {
		if !steps.Known(id) {
			return fmt.Errorf("%s", i18n.T("custom.unknown", id))
		}
	}
	var stops []string
	for _, id := range stopOnFail {
		if slices.Contains(ids, id) {
			stops = append(stops, id)
		}
	}
	return config.SaveNamedRoutine(name, config.Routine{Steps: ids, StopOnFail: stops, OnlyBelowFreeGB: onlyBelowFreeGB, Days: days})
}
