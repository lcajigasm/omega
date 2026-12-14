package steps

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func linuxShell(t *testing.T) string {
	t.Helper()
	shell, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("requires POSIX sh")
	}
	return shell
}
func TestLinuxExitCodes(t *testing.T) {
	for _, rc := range []int{0, 1, 100, 127} {
		out, got := run(t, linuxShell(t), fmt.Sprintf("dnf() { echo diagnostic >&2; return %d; }; ", rc)+dnfQuery, t.TempDir())
		want := rc
		if rc == 100 {
			want = 0
		}
		if got != want || !strings.Contains(out, "diagnostic") || strings.Contains(out, "100") != (rc == 100) {
			t.Errorf("dnf %d => %d %q", rc, got, out)
		}
	}
	for _, tc := range []struct {
		body string
		want int
	}{{"return 0", 0}, {`[ "$1" = -Q ] && return 0; return 1`, 0}, {`echo unreadable >&2; return 1`, 1}, {`[ "$1" = -Q ] && return 0; echo unreadable >&2; return 1`, 1}} {
		out, got := run(t, linuxShell(t), "pacman() { "+tc.body+"; }; "+pacmanQuery, t.TempDir())
		if got != tc.want || got != 0 && !strings.Contains(out, "unreadable") {
			t.Errorf("pacman %d %q", got, out)
		}
	}
}
func TestLinuxRootPolicy(t *testing.T) {
	old := osRelease
	t.Cleanup(func() { osRelease = old })
	withBins(t, "zypper", "dnf", "pacman", "bootc", "rpm-ostree", "transactional-update")
	for rel, want := range map[string]string{"ID=opensuse-microos": "transactional-update", "NAME=Fedora Atomic": "bootc", "ID=steamos": "native", "ID=ublue": "bootc"} {
		osRelease = func() string { return rel }
		for _, s := range For(linux) {
			switch s.ID {
			case "dnf", "pacman", "zypper", "zypper-dup", "bootc", "rpm-ostree", "transactional-update":
				if s.Available() != (s.ID == want) || s.ID != want && strings.Contains(s.Command, "sudo") {
					t.Errorf("%s %s: %s", rel, s.ID, s.Command)
				}
			}
		}
	}
}
func TestLinuxManualReview(t *testing.T) {
	steps := ids(For(linux))
	for _, id := range []string{"yay", "paru", "pamac", "apt-autoremove", "dnf-autoremove", "pacman-orphans", "firmware", "snap"} {
		s := steps[id]
		if s.Category != Check || strings.Contains(s.Command, "sudo ") || strings.Contains(s.Command, "--noconfirm") || strings.Contains(s.Command, "fwupdmgr update") {
			t.Error(id, s.Command)
		}
	}
	for _, id := range []string{"zypper", "zypper-dup"} {
		if strings.Count(steps[id].Command, "--no-allow-vendor-change") != 2 {
			t.Error(id)
		}
	}
	// Removing the running kernel stops the review (SEG-07).
	out, rc := run(t, linuxShell(t), `uname(){ echo 6.4; }; aptget(){ printf 'Remv linux-image-6.4 [6.4-1]\n0 upgraded, 0 newly installed, 1 to remove and 0 not upgraded.\n'; }; `+strings.ReplaceAll(steps["apt-autoremove"].Command, "apt-get", "aptget"), t.TempDir())
	if rc != 3 || !strings.Contains(out, "KERNEL      linux-image-6.4") || strings.Contains(out, "After reviewing") {
		t.Fatal(rc, out)
	}
}
func TestLinuxSnapFailure(t *testing.T) {
	dir := t.TempDir()
	for bin, body := range map[string]string{"snap": `echo 'Name Version Rev Tracking Publisher Notes
a v 1 stable x disabled
a v 2 stable x disabled
a v 3 stable x disabled
a v 4 stable x disabled
a v 5 stable x -'
exit "${LIST_RC:-0}"`, "du": "echo 8M", "sudo": `echo "$*"; case "$*" in *revision=2) exit 42;; esac`} {
		if err := os.WriteFile(filepath.Join(dir, bin), []byte("#!/bin/sh\n"+body+"\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	out, rc := run(t, linuxShell(t), snapPrune, dir)
	if rc != 42 || !strings.Contains(out, "revision=1") || strings.Contains(out, "revision=3") {
		t.Fatal(rc, out)
	}
	out, rc = run(t, linuxShell(t), snapPrune, dir, "LIST_RC=1")
	if rc == 0 || strings.Contains(out, "remove") {
		t.Fatal(rc, out)
	}
}
func TestLinuxInodes(t *testing.T) {
	body := strings.Split(linuxHealth, "if command -v findmnt")[0]
	out, rc := run(t, linuxShell(t), `df(){ echo header; case "$1" in -Pi) echo 'disk 10 10 0 100% /';; *) echo 'disk 1000 1 999 1% /';; esac; }; `+body, t.TempDir())
	if rc != 0 || !strings.Contains(out, "Inodes exhausted on /") {
		t.Fatal(rc, out)
	}
}

func TestLinuxAptRefusesBusyOrIncomplete(t *testing.T) {
	for _, tc := range []struct {
		audit   string
		busy    int
		proceed bool
	}{{":", 1, true}, {"echo incomplete", 1, false}, {"return 2", 1, false}, {":", 0, false}, {":", 2, false}} {
		cmd := fmt.Sprintf("dpkg(){ %s; }; pgrep(){ return %d; }; ", tc.audit, tc.busy) + aptPreflight + " && echo PROCEED"
		out, _ := run(t, linuxShell(t), cmd, t.TempDir())
		if strings.Contains(out, "PROCEED") != tc.proceed {
			t.Error(tc, out)
		}
	}
}

func TestLinuxSUSECancel(t *testing.T) {
	for _, cmd := range []string{suseUpdate, suseDup} {
		for _, stage := range []string{"refresh", "--dry-run"} {
			out, rc := run(t, linuxShell(t), `sudo(){ echo "$*"; case "$*" in *`+stage+`*) return 130;; esac; }; `+cmd, t.TempDir())
			if rc != 130 || strings.Count(out, "--no-allow-vendor-change") > 1 {
				t.Fatal(rc, out)
			}
		}
	}
}

func TestLinuxManagerCommands(t *testing.T) {
	for id, want := range map[string]string{"apk-outdated": "apk --simulate upgrade", "xbps-outdated": "xbps-install -un", "emerge-outdated": "emerge -puDN @world", "nix": "manifest.json", "home-manager": "home-manager switch", "flatpak": "--user", "flatpak-system": "--system"} {
		if !strings.Contains(ids(For(linux))[id].Command, want) {
			t.Error(id)
		}
	}
	out, rc := run(t, linuxShell(t), hostGuard+"echo HOST", t.TempDir(), "container=isolated")
	if rc == 0 || strings.Contains(out, "HOST") {
		t.Fatal(rc, out)
	}
}

func TestLinuxSnapSpaceTotal(t *testing.T) {
	dir := t.TempDir()
	for bin, body := range map[string]string{"snap": `echo 'Name Version Rev Tracking Publisher Notes
a v 1 stable x disabled
a v 2 stable x disabled
a v 3 stable x -
b v 7 edge x disabled
b v 8 edge x -'`, "du": `echo "4096	$1"`} {
		if err := os.WriteFile(filepath.Join(dir, bin), []byte("#!/bin/sh\n"+body+"\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	out, rc := run(t, linuxShell(t), snapPreview, dir)
	if rc != 0 || !strings.Contains(out, "a revision 1: 4096 KiB") || strings.Contains(out, "revision 2") || strings.Contains(out, "b revision") || !strings.Contains(out, "Recoverable: 4096 KiB") {
		t.Fatal(rc, out)
	}
}

func TestLinuxFlatpakInstallations(t *testing.T) {
	for _, c := range []struct{ command, want, other string }{{flatpakUser, "--user", "--system"}, {flatpakSystem, "--system", "--user"}} {
		if strings.Contains(c.command, c.other) || !strings.Contains(c.command, "list --runtime") || strings.Count(c.command, "flatpak "+c.want) != 4 {
			t.Fatal(c.command)
		}
	}
}
