package runner

// The action journal keeps, for every command that changes the machine,
// what omega meant to do before it started and what came of it after. A
// run cut short by Ctrl+C, a timeout, a closed session or a power cut
// leaves the first without the second, and the next run sees it: it does
// not start the command again on faith, it first asks whether the
// native operation is still going or left something half done
// (Reconcile), and only then decides.
//
// One small JSON file per action, written to a temporary name and renamed
// over the old one, so a crash mid-write leaves the previous record and
// two omega processes never write the same file at once for long. Rename
// replaces the target on Windows too (MoveFileEx with REPLACE_EXISTING).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/process"
)

// Status is what became of an action, as a report states it.
type Status string

// The statuses of an action. Every report uses these words and no others.
const (
	StatusUnchanged     Status = "unchanged"      // verified: nothing needed doing, or nothing changed
	StatusApplied       Status = "applied"        // it ran and did what it should
	StatusRebootPending Status = "reboot_pending" // applied, takes effect after a restart
	StatusSkipped       Status = "skipped"        // not run: declined, nobody to confirm, halted
	StatusPartial       Status = "partial"        // some of it took effect
	StatusFailed        Status = "failed"         // it ran and did not work
	StatusUnknown       Status = "unknown"        // interrupted or unverifiable
)

// Statuses lists every status, in the order a summary shows them.
var Statuses = []Status{StatusApplied, StatusRebootPending, StatusPartial, StatusUnchanged, StatusSkipped, StatusFailed, StatusUnknown}

// Phase is where an action stood when its record was last written.
type Phase string

const (
	PhaseIntent      Phase = "intent"      // about to start; nothing confirmed yet
	PhaseRunning     Phase = "running"     // the command started, with Child as its process
	PhaseDone        Phase = "done"        // it ended and Status says how
	PhaseInterrupted Phase = "interrupted" // cancelled or timed out: native state unknown
)

// Action is one journal record.
type Action struct {
	Key     string `json:"key"`
	StepID  string `json:"step_id"`
	Command string `json:"command_sha256"` // the command itself is not kept: it may hold paths
	Phase   Phase  `json:"phase"`
	Status  Status `json:"status,omitempty"`
	Reason  string `json:"reason,omitempty"`
	// Verified is set when a measurement after the command backs Status.
	Verified bool `json:"verified,omitempty"`
	ExitCode int  `json:"exit_code"`
	// Owner is the omega process that wrote the intent, Child the shell it
	// started. Boot is the machine's boot time then: after a restart
	// neither process exists, whatever the PID table says.
	Owner    int       `json:"owner_pid"`
	Child    int       `json:"child_pid,omitempty"`
	Boot     uint64    `json:"boot_time,omitempty"`
	Started  time.Time `json:"started"`
	Ended    time.Time `json:"ended,omitzero"`
	Attempts int       `json:"attempts"`
	// Marker is what a later run compares to decide that a verified change
	// need not be made again (a boot time for reboot_pending, a count of
	// outdated packages). Empty when there is nothing to compare.
	Marker string `json:"marker,omitempty"`
}

// Unfinished reports a record without a result: the run that wrote it
// stopped before it knew how the command ended.
func (a Action) Unfinished() bool {
	return a.Phase == PhaseIntent || a.Phase == PhaseRunning || a.Phase == PhaseInterrupted
}

// Journal is a directory of action records.
type Journal struct {
	Dir string
	mu  sync.Mutex
}

// OpenJournal uses dir (StateDir/actions), creating it for this user only.
func OpenJournal(dir string) (*Journal, error) {
	if dir == "" {
		return nil, errors.New("journal: no directory")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Journal{Dir: dir}, nil
}

var keyUnsafe = regexp.MustCompile(`[^a-z0-9._-]+`)

// ActionKey names an action by its step and command: the same step with
// another command (a new version of omega, a changed steps.d file) is
// another action.
func ActionKey(stepID, command string) string {
	id := keyUnsafe.ReplaceAllString(strings.ToLower(stepID), "-")
	if id == "" {
		id = "cmd"
	}
	if len(id) > 48 {
		id = id[:48]
	}
	return id + "-" + commandHash(command)[:12]
}

func commandHash(command string) string {
	h := sha256.Sum256([]byte(command))
	return hex.EncodeToString(h[:])
}

func (j *Journal) path(key string) string { return filepath.Join(j.Dir, key+".json") }

// Get reads an action's record; ok is false when there is none or it cannot
// be read (a torn or foreign file is treated as no record, not as a result).
func (j *Journal) Get(key string) (Action, bool) {
	b, err := os.ReadFile(j.path(key))
	if err != nil {
		return Action{}, false
	}
	var a Action
	if json.Unmarshal(b, &a) != nil || a.Key != key {
		return Action{}, false
	}
	return a, true
}

// put writes a record atomically.
func (j *Journal) put(a Action) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	b, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(j.Dir, "."+a.Key+".*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err = tmp.Write(b); err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(name, j.path(a.Key))
	}
	if err != nil {
		os.Remove(name)
	}
	return err
}

// Begin writes the intent to run command for stepID, before anything runs.
// A previous record of the same action is carried on (its attempts).
func (j *Journal) Begin(stepID, command string) (Action, error) {
	key := ActionKey(stepID, command)
	a := Action{Key: key, StepID: stepID, Command: commandHash(command), Phase: PhaseIntent,
		Owner: os.Getpid(), Boot: bootTime(), Started: time.Now().UTC(), Attempts: 1}
	if old, ok := j.Get(key); ok {
		a.Attempts = old.Attempts + 1
	}
	return a, j.put(a)
}

// Running records the process the command started as.
func (j *Journal) Running(a *Action, child int) error {
	a.Phase, a.Child = PhaseRunning, child
	return j.put(*a)
}

// Finish records how the action ended. An interrupted command (the context
// cancelled, the step timed out) is recorded as interrupted with status
// unknown, whatever its exit code: what it left behind is not known.
func (j *Journal) Finish(a *Action, interrupted bool, exit int, status Status, verified bool, reason, marker string) error {
	a.Phase, a.ExitCode, a.Status, a.Verified, a.Reason, a.Marker = PhaseDone, exit, status, verified, reason, marker
	if interrupted {
		a.Phase, a.Status, a.Verified = PhaseInterrupted, StatusUnknown, false
	}
	a.Ended = time.Now().UTC()
	return j.put(*a)
}

// Settle marks an unfinished action as reconciled without running it
// again, with what the check found.
func (j *Journal) Settle(a *Action, status Status, reason string) error {
	a.Phase, a.Status, a.Reason, a.Ended = PhaseDone, status, reason, time.Now().UTC()
	return j.put(*a)
}

// List returns every record, oldest first.
func (j *Journal) List() []Action {
	entries, err := os.ReadDir(j.Dir)
	if err != nil {
		return nil
	}
	var out []Action
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".json") || strings.HasPrefix(name, ".") {
			continue
		}
		if a, ok := j.Get(strings.TrimSuffix(name, ".json")); ok {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, k int) bool { return out[i].Started.Before(out[k].Started) })
	return out
}

// Verdict is what reconciliation found about an unfinished action.
type Verdict int

const (
	// Clear: nothing is still running and the native manager reports a
	// consistent state. The action may run again.
	Clear Verdict = iota
	// Busy: the command, or the native operation it started, is still
	// going. Nothing may start until it ends.
	Busy
	// Broken: the native manager reports a half-done transaction. Running
	// the step again would build on it; it needs its own repair first.
	Broken
	// Unverified: nothing is running, but nothing can say what the
	// interrupted command left. A person decides.
	Unverified
)

func (v Verdict) String() string {
	switch v {
	case Clear:
		return "clear"
	case Busy:
		return "busy"
	case Broken:
		return "broken"
	}
	return "unverified"
}

// Probe asks the native manager about the state an interrupted action
// left: Clear, Busy or Broken with a short reason, or ok false when it has
// no way to tell. It must only read.
type Probe func(ctx context.Context) (v Verdict, reason string, ok bool)

// Reconcile decides about an unfinished action. A process of it that is
// still alive in this boot (the omega that started it, or its shell) makes
// it Busy. Otherwise the probe, when there is one, says whether the native
// state is consistent; without one the result is Unverified.
func Reconcile(ctx context.Context, a Action, probe Probe) (Verdict, string) {
	if !a.Unfinished() {
		return Clear, ""
	}
	sameBoot := a.Boot == 0 || bootTime() == 0 || a.Boot == bootTime()
	if sameBoot {
		// The owner was running before it wrote the intent; a process
		// with its PID that started later is another program.
		if a.Owner != os.Getpid() && pidAlive(a.Owner, a.Started) {
			return Busy, fmt.Sprintf("omega process %d is still running it", a.Owner)
		}
		if a.Child > 0 && pidAlive(a.Child, time.Time{}) {
			return Busy, fmt.Sprintf("process %d it started is still running", a.Child)
		}
	}
	if probe != nil {
		if v, why, ok := probe(ctx); ok {
			return v, why
		}
	}
	return Unverified, "interrupted at " + string(a.Phase) + "; its result could not be checked"
}

// Seams the tests replace.
var (
	pidAlive = func(pid int, startedBy time.Time) bool {
		if pid <= 0 {
			return false
		}
		if ok, err := process.PidExists(int32(pid)); err != nil || !ok {
			return false
		}
		if startedBy.IsZero() {
			return true
		}
		p, err := process.NewProcess(int32(pid))
		if err != nil {
			return true
		}
		ms, err := p.CreateTime()
		if err != nil {
			return true // cannot tell: assume it is ours
		}
		return !time.UnixMilli(ms).After(startedBy.Add(2 * time.Second))
	}
	bootTime = func() uint64 {
		bootOnce.Do(func() { bootVal, _ = host.BootTime() })
		return bootVal
	}
	bootOnce sync.Once
	bootVal  uint64
)

// BootTime is the machine's boot time in Unix seconds, 0 when unknown.
func BootTime() uint64 { return bootTime() }

type startHookKey struct{}

// WithStartHook returns a context whose commands report their process to
// fn as soon as it has started, so the journal can name it.
func WithStartHook(ctx context.Context, fn func(pid int)) context.Context {
	return context.WithValue(ctx, startHookKey{}, fn)
}

func startHook(ctx context.Context, pid int) {
	if fn, ok := ctx.Value(startHookKey{}).(func(int)); ok && fn != nil {
		fn(pid)
	}
}
