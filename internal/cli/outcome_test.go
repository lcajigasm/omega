package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/safety"
	"github.com/lcajigasm/omega/internal/steps"
)

// journalDet is a run with an action journal in dir, probes and
// measurements under the test's control, and exec answering from fn.
func journalDet(t *testing.T, dir string, tty bool, fn func(ctx context.Context, command string) runner.Result) (*detRun, *[]string) {
	t.Helper()
	j, err := runner.OpenJournal(dir)
	if err != nil {
		t.Fatal(err)
	}
	var ran []string
	d := &detRun{
		f:       runFlags{yes: true},
		cfg:     config.Default(),
		report:  &DeterministicReport{StepsRun: []StepRunRecord{}},
		su:      &sudoSession{},
		sudo:    func(string) error { return nil },
		out:     &bytes.Buffer{},
		tty:     tty,
		confirm: func(string) bool { return true },
		exec: func(ctx context.Context, command string, _ time.Duration, _ func(string)) runner.Result {
			ran = append(ran, command)
			return fn(ctx, command)
		},
		acts: &actions{journal: j, probe: func(steps.Step) runner.Probe { return nil }, now: time.Now},
	}
	return d, &ran
}

var (
	upgradeA = steps.Step{ID: "mgr-a", Name: "A", Category: steps.Update, Command: "mgr-a upgrade", Risk: safety.Normal}
	upgradeB = steps.Step{ID: "mgr-b", Name: "B", Category: steps.Update, Command: "mgr-b upgrade", Risk: safety.Normal}
)

func ok(context.Context, string) runner.Result { return runner.Result{} }

// Ctrl+C in the middle of a step: the step is unknown, nothing after it
// starts, and the journal keeps the intention without a result. The next
// run, with nobody at the terminal and nothing able to check what the step
// left, does not run it again; once the native state is confirmed
// consistent it does.
func TestInterruptedRunIsReconciledBeforeRetry(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	d, ran := journalDet(t, dir, false, func(_ context.Context, command string) runner.Result {
		if strings.HasPrefix(command, "mgr-a") {
			cancel() // the signal arrives while the command runs
			return runner.Result{ExitCode: -1}
		}
		return runner.Result{}
	})
	d.change(ctx, upgradeA, time.Minute)
	d.change(ctx, upgradeB, time.Minute)
	if len(*ran) != 1 {
		t.Fatalf("ran %v after the interrupt", *ran)
	}
	if !d.halted || !d.report.Interrupted {
		t.Error("the run is not marked interrupted")
	}
	if got := d.report.StepsRun[0]; got.Status != runner.StatusUnknown || got.Verified {
		t.Errorf("interrupted step %+v", got)
	}
	if len(d.report.Skipped) != 1 || d.report.Skipped[0].ID != "mgr-b" || d.report.Skipped[0].Status != runner.StatusSkipped {
		t.Errorf("skipped %+v", d.report.Skipped)
	}
	a, _ := d.acts.journal.Get(runner.ActionKey(upgradeA.ID, upgradeA.Command))
	if a.Phase != runner.PhaseInterrupted {
		t.Fatalf("journal %+v", a)
	}

	// The next run: unattended, no probe for this manager.
	d2, ran2 := journalDet(t, dir, false, ok)
	d2.change(context.Background(), upgradeA, time.Minute)
	if len(*ran2) != 0 {
		t.Fatalf("an unverified interrupted step ran again: %v", *ran2)
	}
	if len(d2.report.Skipped) != 1 || d2.report.Skipped[0].Status != runner.StatusUnknown {
		t.Errorf("skipped %+v", d2.report.Skipped)
	}
	if a, _ := d2.acts.journal.Get(a.Key); !a.Unfinished() {
		t.Error("the refusal settled the record")
	}

	// At a terminal, a person decides.
	d3, ran3 := journalDet(t, dir, true, ok)
	asked := 0
	d3.confirm = func(q string) bool { asked++; return strings.Contains(q, "A") }
	d3.change(context.Background(), upgradeA, time.Minute)
	if asked != 1 || len(*ran3) == 0 {
		t.Fatalf("asked %d, ran %v", asked, *ran3)
	}

	// Unattended again, interrupted again, but the manager says clear.
	d4, _ := journalDet(t, dir, false, func(context.Context, string) runner.Result { return runner.Result{TimedOut: true, ExitCode: -1} })
	d4.change(context.Background(), upgradeA, time.Minute)
	if !d4.halted || d4.report.StepsRun[0].Status != runner.StatusUnknown {
		t.Fatalf("a timeout does not halt: %+v", d4.report.StepsRun)
	}
	d5, ran5 := journalDet(t, dir, false, ok)
	d5.acts.probe = func(steps.Step) runner.Probe {
		return func(context.Context) (runner.Verdict, string, bool) { return runner.Clear, "consistent", true }
	}
	d5.change(context.Background(), upgradeA, time.Minute)
	if len(*ran5) != 1 || d5.report.StepsRun[0].Status != runner.StatusApplied ||
		!strings.Contains(d5.report.StepsRun[0].StatusReason, "reconciled") {
		t.Fatalf("ran %v, report %+v", *ran5, d5.report.StepsRun)
	}
}

// An apt upgrade cut off while dpkg was configuring: dpkg's journal has an
// entry and a package is half configured. The next run does not start apt
// on top of it; it says what has to finish first and fails. Once dpkg is
// consistent the step runs again.
func TestInterruptedDpkgTransaction(t *testing.T) {
	admin := t.TempDir()
	oldAdmin, oldProcs := dpkgAdminDir, runningProcs
	t.Cleanup(func() { dpkgAdminDir, runningProcs = oldAdmin, oldProcs })
	dpkgAdminDir = admin
	runningProcs = func() []procInfo { return nil }

	apt := steps.Step{ID: "apt", Name: "apt", Category: steps.Update, Command: "sudo apt-get -y upgrade", Risk: safety.Dangerous}
	dir := t.TempDir()
	j, _ := runner.OpenJournal(dir)
	a, _ := j.Begin(apt.ID, apt.Command) // the run that lost power
	_ = j.Running(&a, 0)

	os.MkdirAll(filepath.Join(admin, "updates"), 0o755)
	os.WriteFile(filepath.Join(admin, "updates", "0003"), []byte("Package: libc6\n"), 0o644)
	os.WriteFile(filepath.Join(admin, "status"), []byte("Package: libc6\nStatus: install ok half-configured\n\nPackage: git\nStatus: install ok installed\n"), 0o644)

	d, ran := journalDet(t, dir, true, ok)
	d.acts.probe = probeFor
	d.change(context.Background(), apt, time.Minute)
	if len(*ran) != 0 || d.failed != 1 {
		t.Fatalf("ran %v on a broken dpkg, failed %d", *ran, d.failed)
	}
	if s := d.report.Skipped; len(s) != 1 || s[0].Status != runner.StatusUnknown || !strings.Contains(s[0].Reason, "dpkg --configure -a") {
		t.Fatalf("skipped %+v", s)
	}

	// The journal entry was replayed, a package is still half configured.
	os.Remove(filepath.Join(admin, "updates", "0003"))
	if v, why, _ := dpkgProbe(context.Background()); v != runner.Broken || !strings.Contains(why, "libc6") {
		t.Fatalf("half-configured: %v %q", v, why)
	}
	// apt still running from the session that was closed.
	os.WriteFile(filepath.Join(admin, "status"), []byte("Package: libc6\nStatus: install ok installed\n"), 0o644)
	runningProcs = func() []procInfo { return []procInfo{{name: "apt-get"}} }
	if v, _, _ := dpkgProbe(context.Background()); v != runner.Busy {
		t.Fatalf("apt-get running: %v", v)
	}
	runningProcs = func() []procInfo { return nil }

	d2, ran2 := journalDet(t, dir, false, ok)
	d2.acts.probe = probeFor
	d2.change(context.Background(), apt, time.Minute)
	// Reconcile may also run apt-outdated to verify; the update itself must apply.
	if len(*ran2) < 1 || (*ran2)[0] != apt.Command || len(d2.report.StepsRun) != 1 || d2.report.StepsRun[0].Status != runner.StatusApplied {
		t.Fatalf("ran %v, report %+v", *ran2, d2.report.StepsRun)
	}
}

// A PowerShell step whose shell was killed while the installer it started
// (msiexec) kept running: the step is busy until the installer ends, and
// the Windows Installer's own in-progress mark counts the same.
func TestInterruptedPowerShellInstaller(t *testing.T) {
	// Keep the installed winget version from adding a variable companion query.
	oldCatalog := companionCatalog
	t.Cleanup(func() { companionCatalog = oldCatalog })
	companionCatalog = func(string) []steps.Step {
		return []steps.Step{{ID: "winget-outdated", Category: steps.Check, Risk: safety.Safe, Command: "winget upgrade"}}
	}
	oldGOOS, oldProcs, oldMSI := goos, runningProcs, msiInProgress
	t.Cleanup(func() { goos, runningProcs, msiInProgress = oldGOOS, oldProcs, oldMSI })
	goos = "windows"
	runningProcs = func() []procInfo {
		return []procInfo{{name: "msiexec.exe", cmdline: `msiexec.exe /i c:\temp\tool.msi /qn`}}
	}
	msiInProgress = func() bool { return false }

	winget := steps.Step{ID: "winget", Name: "winget", Category: steps.Update, Command: "winget upgrade --all --silent", Risk: safety.Dangerous}
	dir := t.TempDir()
	j, _ := runner.OpenJournal(dir)
	a, _ := j.Begin(winget.ID, winget.Command)
	_ = j.Finish(&a, true, -1, runner.StatusUnknown, false, "", "")

	d, ran := journalDet(t, dir, false, ok)
	d.acts.probe = probeFor
	d.change(context.Background(), winget, time.Minute)
	if len(*ran) != 0 || len(d.report.Skipped) != 1 || !strings.Contains(d.report.Skipped[0].Reason, "msiexec") {
		t.Fatalf("ran %v, skipped %+v", *ran, d.report.Skipped)
	}
	if d.failed != 0 || d.report.WarningCount != 1 {
		t.Errorf("busy is a warning, not a failure: failed %d, warnings %d", d.failed, d.report.WarningCount)
	}

	runningProcs = func() []procInfo { return nil }
	msiInProgress = func() bool { return true }
	if v, _, _ := windowsInstallerProbe(context.Background()); v != runner.Busy {
		t.Fatalf("InProgress key: %v", v)
	}
	msiInProgress = func() bool { return false }
	d2, ran2 := journalDet(t, dir, false, ok)
	d2.acts.probe = probeFor
	d2.change(context.Background(), winget, time.Minute)
	if len(*ran2) != 2 || (*ran2)[0] != winget.Command || (*ran2)[1] != "winget upgrade" {
		t.Fatalf("installer gone, ran %v", *ran2)
	}
}

// The update is verified with the manager's own list. A second run soon
// after does not run it again while the list stays empty; it does once
// the list cannot be read. What is still listed after a run is partial.
func TestVerifiedUpdateIsNotRepeated(t *testing.T) {
	brew := steps.Step{ID: "brew", Name: "Homebrew", Category: steps.Update, Command: "brew upgrade", Risk: safety.Normal}
	check := steps.Step{ID: "brew-outdated", Name: "outdated", Category: steps.Check, Command: "brew outdated --verbose", Risk: safety.Safe}
	old := companionCatalog
	t.Cleanup(func() { companionCatalog = old })
	companionCatalog = func(string) []steps.Step { return []steps.Step{check} }

	listed := ""
	answer := func(_ context.Context, command string) runner.Result {
		if command == check.Command {
			return runner.Result{Output: listed}
		}
		return runner.Result{}
	}
	dir := t.TempDir()
	d, ran := journalDet(t, dir, false, answer)
	d.change(context.Background(), brew, time.Minute)
	if r := d.report.StepsRun[0]; r.Status != runner.StatusApplied || !r.Verified {
		t.Fatalf("first run %+v (ran %v)", r, *ran)
	}

	d2, ran2 := journalDet(t, dir, false, answer)
	d2.change(context.Background(), brew, time.Minute)
	if len(*ran2) != 1 || (*ran2)[0] != check.Command {
		t.Fatalf("second run ran %v", *ran2)
	}
	if s := d2.report.Settled; len(s) != 1 || s[0].Status != runner.StatusUnchanged || len(d2.report.StepsRun) != 0 {
		t.Fatalf("settled %+v, steps %+v", s, d2.report.StepsRun)
	}
	d2.tally()
	if d2.report.Outcomes[runner.StatusUnchanged] != 1 {
		t.Errorf("outcomes %v", d2.report.Outcomes)
	}

	// An output the parser does not know is not "nothing listed": the
	// update runs, and its result is not verified.
	listed = "Warning\nsomething in a format nobody parses\n"
	d3, ran3 := journalDet(t, dir, false, answer)
	d3.change(context.Background(), brew, time.Minute)
	if len(*ran3) != 3 { // check, upgrade, check
		t.Fatalf("unknown output: ran %v", *ran3)
	}
	if r := d3.report.StepsRun[0]; r.Status != runner.StatusApplied || r.Verified {
		t.Errorf("unverifiable %+v", r)
	}

	// A manager can print an error without setting an exit code.
	listed = "Error: failed to load tap"
	if _, known := d.listed(t.Context(), check); known {
		t.Fatal("error treated as verified empty inventory")
	}

	// Still listed after the upgrade: partial.
	listed = "git (2.44.0) < 2.45.0\n"
	d4, _ := journalDet(t, dir, false, answer)
	d4.change(context.Background(), brew, time.Minute)
	if r := d4.report.StepsRun[0]; r.Status != runner.StatusPartial || !r.Verified || !strings.Contains(r.StatusReason, "1 still listed") {
		t.Errorf("still listed %+v", r)
	}
	if d4.failed != 0 {
		t.Errorf("partial counted as failed")
	}

	// An old verification is not trusted: the index may be stale.
	listed = ""
	d5, _ := journalDet(t, dir, false, answer)
	d5.change(context.Background(), brew, time.Minute)
	d6, ran6 := journalDet(t, dir, false, answer)
	d6.acts.now = func() time.Time { return time.Now().Add(verifiedFresh + time.Hour) }
	d6.change(context.Background(), brew, time.Minute)
	if len(*ran6) != 2 || (*ran6)[0] != brew.Command {
		t.Errorf("stale verification: ran %v", *ran6)
	}
}

// A change that waits for a restart is reboot_pending, and the same boot
// does not run it again.
func TestRebootPendingIsNotRepeated(t *testing.T) {
	if bootMarker() == "" {
		t.Skip("boot time unknown here")
	}
	dir := t.TempDir()
	pending := false
	d, _ := journalDet(t, dir, false, func(context.Context, string) runner.Result {
		pending = true
		return runner.Result{}
	})
	d.acts.reboot = func() bool { return pending }
	d.change(context.Background(), upgradeB, time.Minute)
	if r := d.report.StepsRun[0]; r.Status != runner.StatusRebootPending {
		t.Fatalf("%+v", r)
	}
	d2, ran2 := journalDet(t, dir, false, ok)
	d2.change(context.Background(), upgradeB, time.Minute)
	if len(*ran2) != 0 || len(d2.report.Settled) != 1 || d2.report.Settled[0].Status != runner.StatusRebootPending {
		t.Fatalf("ran %v, settled %+v", *ran2, d2.report.Settled)
	}

	// The manager says so in its output.
	d3, _ := journalDet(t, t.TempDir(), false, func(context.Context, string) runner.Result {
		return runner.Result{Output: "Installed 3 updates.\nA restart is required to finish.\n"}
	})
	d3.change(context.Background(), upgradeA, time.Minute)
	if r := d3.report.StepsRun[0]; r.Status != runner.StatusRebootPending {
		t.Fatalf("output: %+v", r)
	}
}

// Every status is one of the seven words, failures and cleanups included,
// and the report carries them with its schema version.
func TestReportStatuses(t *testing.T) {
	dir := t.TempDir()
	free := uint64(1 << 30)
	d, _ := journalDet(t, dir, false, func(_ context.Context, command string) runner.Result {
		if strings.Contains(command, "fails") {
			return runner.Result{ExitCode: 2}
		}
		free += 50 << 20
		return runner.Result{}
	})
	d.acts.free = func() (uint64, bool) { return free, true }
	d.change(context.Background(), steps.Step{ID: "c", Name: "c", Category: steps.Clean, Command: "clean", Risk: safety.Normal}, time.Minute)
	d.change(context.Background(), steps.Step{ID: "f", Name: "f", Category: steps.Clean, Command: "fails", Risk: safety.Normal}, time.Minute)
	d.acts.free = func() (uint64, bool) { return 7, true }
	d.change(context.Background(), steps.Step{ID: "n", Name: "n", Category: steps.Clean, Command: "noop", Risk: safety.Normal}, time.Minute)
	d.check(context.Background(), steps.Step{ID: "k", Name: "k", Category: steps.Check, Command: "look", Risk: safety.Safe}, time.Second)
	want := []runner.Status{runner.StatusApplied, runner.StatusFailed, runner.StatusUnchanged, runner.StatusUnchanged}
	for i, r := range d.report.StepsRun {
		if r.Status != want[i] {
			t.Errorf("%s: %s, want %s (%s)", r.ID, r.Status, want[i], r.StatusReason)
		}
	}
	if !d.report.StepsRun[0].Verified || !strings.Contains(d.report.StepsRun[0].StatusReason, "50 MB") {
		t.Errorf("cleanup not verified: %+v", d.report.StepsRun[0])
	}
	d.tally()
	var buf bytes.Buffer
	if err := writeVersionedJSON(&buf, schemaReport, d.report); err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["schema_version"] == nil || doc["outcomes"] == nil {
		t.Errorf("report %s", buf.String())
	}
	for _, s := range doc["steps_run"].([]any) {
		st := runner.Status(s.(map[string]any)["status"].(string))
		known := false
		for _, k := range runner.Statuses {
			known = known || k == st
		}
		if !known {
			t.Errorf("status %q is not one of the seven", st)
		}
	}
}

// Output that is only noise lists nothing; anything else may list something.
func TestNothingListed(t *testing.T) {
	for out, want := range map[string]bool{
		"":                             true,
		"Listing... Done\n":            true,
		"==> Auto-updating\n----\n":    true,
		"git (2.44) < 2.45\n":          false,
		"Something new in this format": false,
	} {
		if got := nothingListed(out); got != want {
			t.Errorf("%q: %v, want %v", out, got, want)
		}
	}
}
