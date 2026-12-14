package runner

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func newJournal(t *testing.T) *Journal {
	t.Helper()
	j, err := OpenJournal(filepath.Join(t.TempDir(), "actions"))
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func sleepCommand() string {
	if runtime.GOOS == "windows" {
		return "Start-Sleep -Seconds 30"
	}
	return "sleep 30"
}

// The key names the step and the command: the same step with another
// command is another action, and the key is safe as a file name.
func TestActionKey(t *testing.T) {
	a, b := ActionKey("brew", "brew upgrade"), ActionKey("brew", "brew upgrade --greedy")
	if a == b || a != ActionKey("brew", "brew upgrade") {
		t.Errorf("keys %q and %q", a, b)
	}
	if k := ActionKey("../Etc/Passwd x", "c"); strings.ContainsAny(k, `/\ `) || filepath.Base(k) != k {
		t.Errorf("unsafe key %q", k)
	}
}

// A real command interrupted by a cancel: the intention and the process
// are on disk before it ends, and the result says interrupted, unknown.
// The next reconciliation does not take it as done.
func TestJournalInterruptedCommand(t *testing.T) {
	j := newJournal(t)
	cmd := sleepCommand()
	a, err := j.Begin("long", cmd)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := j.Get(a.Key); got.Phase != PhaseIntent || got.Owner != os.Getpid() {
		t.Fatalf("intent not on disk before the command: %+v", got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan int, 1)
	ctx = WithStartHook(ctx, func(pid int) {
		_ = j.Running(&a, pid)
		started <- pid
	})
	done := make(chan Result, 1)
	go func() { done <- Run(ctx, cmd, time.Minute, nil) }()
	var pid int
	select {
	case pid = <-started:
	case <-time.After(30 * time.Second):
		t.Fatal("the command never started")
	}
	if got, _ := j.Get(a.Key); got.Phase != PhaseRunning || got.Child != pid {
		t.Fatalf("running record %+v, want child %d", got, pid)
	}
	cancel()
	res := <-done
	if res.ExitCode == 0 {
		t.Fatalf("a cancelled sleep exited 0: %+v", res)
	}
	if err := j.Finish(&a, true, res.ExitCode, StatusFailed, true, "", ""); err != nil {
		t.Fatal(err)
	}
	got, _ := j.Get(a.Key)
	if got.Phase != PhaseInterrupted || got.Status != StatusUnknown || got.Verified || !got.Unfinished() {
		t.Fatalf("interrupted record %+v", got)
	}
	// The child is gone (its group was killed): without a probe nothing
	// can say what it left.
	deadline := time.Now().Add(15 * time.Second)
	for pidAlive(pid, time.Time{}) && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
	}
	if v, why := Reconcile(context.Background(), got, nil); v != Unverified {
		t.Fatalf("reconcile = %v (%s), want unverified", v, why)
	}
	clear := func(context.Context) (Verdict, string, bool) { return Clear, "consistent", true }
	if v, _ := Reconcile(context.Background(), got, clear); v != Clear {
		t.Fatalf("with a clear probe: %v", v)
	}
}

// A run that died between the intention and the result (a power cut, a
// kill -9) leaves the intention. While its process lives it is busy, and
// the probe is not even asked; after a restart no PID of the old boot
// counts.
func TestJournalCrashedRun(t *testing.T) {
	j := newJournal(t)
	a, _ := j.Begin("apt", "sudo apt-get upgrade")
	_ = j.Running(&a, 4242)

	oldAlive, oldBoot := pidAlive, bootTime
	t.Cleanup(func() { pidAlive, bootTime = oldAlive, oldBoot })
	alive := map[int]bool{4242: true}
	pidAlive = func(pid int, _ time.Time) bool { return alive[pid] }
	bootTime = func() uint64 { return 100 }

	reopened, err := OpenJournal(j.Dir) // the next run
	if err != nil {
		t.Fatal(err)
	}
	got, ok := reopened.Get(a.Key)
	if !ok || !got.Unfinished() {
		t.Fatalf("crashed record %+v", got)
	}
	got.Boot = 100
	asked := false
	probe := func(context.Context) (Verdict, string, bool) { asked = true; return Clear, "", true }
	if v, _ := Reconcile(context.Background(), got, probe); v != Busy || asked {
		t.Fatalf("live child: %v, probe asked %v", v, asked)
	}

	// Another omega still owns it.
	alive = map[int]bool{777: true}
	got.Owner = 777
	if v, _ := Reconcile(context.Background(), got, probe); v != Busy {
		t.Fatalf("live owner: %v", v)
	}

	// After a restart the same PIDs belong to other programs.
	bootTime = func() uint64 { return 200 }
	alive = map[int]bool{777: true, 4242: true}
	if v, _ := Reconcile(context.Background(), got, probe); v != Clear || !asked {
		t.Fatalf("after a restart: %v, probe asked %v", v, asked)
	}
	broken := func(context.Context) (Verdict, string, bool) { return Broken, "half configured", true }
	if v, why := Reconcile(context.Background(), got, broken); v != Broken || why != "half configured" {
		t.Fatalf("broken: %v %q", v, why)
	}

	// A finished action needs no reconciliation.
	_ = reopened.Finish(&got, false, 0, StatusApplied, true, "", "")
	fin, _ := reopened.Get(a.Key)
	if fin.Unfinished() || fin.Attempts != 1 {
		t.Fatalf("finished %+v", fin)
	}
	again, _ := reopened.Begin("apt", "sudo apt-get upgrade")
	if again.Attempts != 2 {
		t.Errorf("attempts %d, want 2", again.Attempts)
	}
}

// A real process that has exited is not alive; this one is.
func TestPidAlive(t *testing.T) {
	if !pidAlive(os.Getpid(), time.Time{}) {
		t.Fatal("this process is not alive")
	}
	if pidAlive(os.Getpid(), time.Now().Add(-time.Hour)) {
		t.Error("a process started after the intent was taken for its owner")
	}
	exe, _ := os.Executable()
	c := exec.Command(exe, "-test.run=^$")
	if err := c.Run(); err != nil {
		t.Skip(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for pidAlive(c.Process.Pid, time.Time{}) && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if pidAlive(c.Process.Pid, time.Time{}) {
		t.Errorf("exited process %d still alive", c.Process.Pid)
	}
}

// A torn or foreign file is no record, never a result; the temporary
// files of a write are not listed.
func TestJournalTornRecord(t *testing.T) {
	j := newJournal(t)
	a, _ := j.Begin("x", "true")
	if err := os.WriteFile(j.path(a.Key), []byte(`{"key":`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := j.Get(a.Key); ok {
		t.Error("a torn record was read")
	}
	os.WriteFile(filepath.Join(j.Dir, ".x.123.tmp"), []byte("{}"), 0o600)
	b, _ := j.Begin("y", "true")
	if l := j.List(); len(l) != 1 || l[0].Key != b.Key {
		t.Errorf("list %+v", l)
	}
	if fi, err := os.Stat(j.Dir); err == nil && runtime.GOOS != "windows" && fi.Mode().Perm() != 0o700 {
		t.Errorf("journal dir mode %v", fi.Mode().Perm())
	}
}
