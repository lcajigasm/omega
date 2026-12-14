package quarantine

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/plan"
)

type fakeInstaller struct {
	action plan.NativeAction
	writes int
	done   bool
}

func (m *fakeInstaller) Inspect(context.Context, string, string) (plan.NativeAction, error) {
	return m.action, nil
}
func (m *fakeInstaller) Apply(context.Context, plan.NativeAction) error {
	m.writes++
	return context.DeadlineExceeded
}
func (m *fakeInstaller) Completed(context.Context, plan.NativeAction) (bool, error) {
	return m.done, nil
}

func TestInterruptedNativePlan(t *testing.T) {
	name := "fixture"
	ctx := context.Background()
	d := t.TempDir()
	m := &fakeInstaller{action: plan.NativeAction{Kind: "package", Target: name, Current: "1", Version: "2", Origin: "repo", Policy: "allowed", Recovery: "mitigate"}}
	p, err := plan.NewNative(ctx, m, "package", name)
	if err != nil {
		t.Fatal(err)
	}
	if err = testJournal(t, d).ApplyNative(ctx, p, m); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	retry, err := plan.NewNative(ctx, m, "package", name)
	if err != nil {
		t.Fatal(err)
	}
	if testJournal(t, d).ApplyNative(ctx, retry, m) == nil {
		t.Fatal("ignored unresolved operation")
	}
	m.done = true
	if err = testJournal(t, d).ApplyNative(ctx, p, m); err != nil {
		t.Fatal(err)
	}
	if m.writes != 1 {
		t.Fatal(m.writes)
	}
}

func TestRestorePreservesUnavailableEvidence(t *testing.T) {
	for _, failure := range []error{syscall.ENOSPC, os.ErrPermission, os.ErrNotExist} {
		t.Run(failure.Error(), func(t *testing.T) {
			d := t.TempDir()
			j := testJournal(t, d)
			e := record(t, j, filepath.Join(d, "target"), filepath.Join(d, "trash"))
			if failure == os.ErrNotExist {
				if err := os.Rename(e.Moved, e.Moved+".disconnected"); err != nil {
					t.Fatal(err)
				}
			} else {
				j.write = func(string, []byte) error { return failure }
			}
			if err := RestoreID(j, e.ID); !errors.Is(err, failure) {
				t.Fatal(err)
			}
			if _, ok := testJournal(t, d).FindByID(e.ID); !ok {
				t.Fatal("lost evidence")
			}
		})
	}
}

func TestNativePlanDrift(t *testing.T) {
	ctx := t.Context()
	j := testJournal(t, t.TempDir())
	initial := plan.NativeAction{Kind: "package", Target: "a", Version: "2", Current: "1", Origin: "repo", Policy: "allowed", Recovery: "mitigate"}
	m := &fakeInstaller{action: initial}
	p, err := plan.NewNative(ctx, m, "package", "a")
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*plan.NativeAction){
		func(a *plan.NativeAction) { a.Target = "b" },
		func(a *plan.NativeAction) { a.Origin = "other" },
		func(a *plan.NativeAction) { a.Version = "3" },
		func(a *plan.NativeAction) { a.Policy = "confirm" },
	} {
		m.action = initial
		change(&m.action)
		if j.ApplyNative(ctx, p, m) == nil || m.writes != 0 {
			t.Fatal(m.action)
		}
	}
}

func TestRestoreDisconnectedParent(t *testing.T) {
	d := t.TempDir()
	parent := filepath.Join(d, "volume")
	if err := os.Mkdir(parent, 0700); err != nil {
		t.Fatal(err)
	}
	if parentID(filepath.Join(parent, "file")) == "" {
		t.Skip("no native directory identity")
	}
	j := testJournal(t, d)
	e := record(t, j, filepath.Join(parent, "file"), filepath.Join(d, "trash"))
	if err := os.Rename(parent, parent+".offline"); err != nil {
		t.Fatal(err)
	}
	if RestoreID(j, e.ID) == nil {
		t.Fatal("created substitute mountpoint")
	}
	expectFile(t, e.Moved, "saved")
	if _, ok := testJournal(t, d).FindByID(e.ID); !ok {
		t.Fatal("lost evidence")
	}
}

// Exercise the real read-only dpkg status parser against an isolated database.
type dpkgFixture struct {
	fakeInstaller
	dir string
}

func (m *dpkgFixture) Completed(ctx context.Context, a plan.NativeAction) (bool, error) {
	b, err := exec.CommandContext(ctx, "dpkg-query", "--admindir="+m.dir, "-W", "-f=${Status} ${Version}", a.Target).Output()
	return string(b) == "install ok installed "+a.Version, err
}
func TestNativePlanInterruptedDpkg(t *testing.T) {
	if _, err := exec.LookPath("dpkg-query"); err != nil {
		t.Skip(err)
	}
	d := t.TempDir()
	m := &dpkgFixture{dir: d}
	m.action = plan.NativeAction{Kind: "package", Target: "fixture", Current: "1", Version: "2", Origin: "fixture", Policy: "allowed", Recovery: "mitigate"}
	p, err := plan.NewNative(t.Context(), m, "package", "fixture")
	if err != nil {
		t.Fatal(err)
	}
	status := func(state string) {
		put(t, filepath.Join(d, "status"), "Package: fixture\nStatus: install ok "+state+"\nArchitecture: all\nVersion: 2\nMaintainer: Test <test@example.org>\nDescription: fixture\n\n")
	}
	status("half-configured")
	for range 2 {
		if testJournal(t, d).ApplyNative(t.Context(), p, m) == nil {
			t.Fatal("accepted half-configured state")
		}
	}
	status("installed")
	if err = testJournal(t, d).ApplyNative(t.Context(), p, m); err != nil || m.writes != 1 {
		t.Fatal(err, m.writes)
	}
}

type childFixture struct {
	fakeInstaller
	child  *exec.Cmd
	marker string
}

func (m *childFixture) Apply(context.Context, plan.NativeAction) error {
	m.writes++
	if err := m.child.Start(); err != nil {
		return err
	}
	return context.DeadlineExceeded
}
func (m *childFixture) Completed(context.Context, plan.NativeAction) (bool, error) {
	_, err := os.Stat(m.marker)
	if os.IsNotExist(err) {
		return false, nil
	}
	return err == nil, err
}
func TestNativePlanPowerShellChild(t *testing.T) {
	shell, err := exec.LookPath("pwsh")
	if err != nil {
		shell, err = exec.LookPath("powershell.exe")
	}
	if err != nil {
		t.Skip(err)
	}
	d := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	m := &childFixture{marker: filepath.Join(d, "completed")}
	m.action = plan.NativeAction{Kind: "package", Target: "fixture", Current: "1", Version: "2", Origin: "fixture", Policy: "allowed", Recovery: "mitigate"}
	m.child = exec.CommandContext(ctx, shell, "-NoProfile", "-NonInteractive", "-Command", `while (!(Test-Path release)) {Start-Sleep -Milliseconds 50}; Set-Content completed ok`)
	m.child.Dir = d
	p, err := plan.NewNative(ctx, m, "package", "fixture")
	if err != nil {
		t.Fatal(err)
	}
	if err = testJournal(t, d).ApplyNative(ctx, p, m); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if testJournal(t, d).ApplyNative(ctx, p, m) == nil {
		t.Fatal("replayed pending operation")
	}
	put(t, filepath.Join(d, "release"), "ok")
	if err = m.child.Wait(); err != nil {
		t.Fatal(err)
	}
	if err = testJournal(t, d).ApplyNative(ctx, p, m); err != nil || m.writes != 1 {
		t.Fatal(err, m.writes)
	}
}
