package steps

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// hostUpdateIDs are every step that installs into the root of the host.
var hostUpdateIDs = []string{"apt", "dnf", "pacman", "zypper", "zypper-dup", "apk", "emerge", "xbps", "bootc", "rpm-ostree", "transactional-update"}

func withRelease(t *testing.T, name string, ostree bool) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "linux", "os-release", name))
	if err != nil {
		t.Fatal(err)
	}
	oldRel, oldTree := osRelease, ostreeBooted
	osRelease = func() string { return string(data) }
	ostreeBooted = func() bool { return ostree }
	t.Cleanup(func() { osRelease, ostreeBooted = oldRel, oldTree })
}

// Each family row of LIN-01..LIN-06 gets exactly one host update flow, and an
// image-based root never gets a conventional one.
func TestLinuxFamilyMatrix(t *testing.T) {
	for _, tc := range []struct {
		release    string
		ostree     bool
		bins       []string
		update     string
		checks     []string
		deployment bool
	}{
		{"debian", false, []string{"apt-get", "dpkg"}, "apt", []string{"apt-plan", "apt-outdated"}, false},
		{"ubuntu", false, []string{"apt-get", "dpkg", "snap"}, "apt", []string{"apt-plan", "snap-space"}, false},
		{"linuxmint", false, []string{"apt-get", "dpkg", "flatpak"}, "apt", []string{"apt-plan", "flatpak-system-outdated"}, false},
		{"pop", false, []string{"apt-get", "dpkg", "flatpak"}, "apt", []string{"apt-plan"}, false},
		{"fedora", false, []string{"dnf", "rpm", "flatpak"}, "dnf", []string{"dnf-plan", "dnf-outdated"}, false},
		{"rhel", false, []string{"dnf", "rpm"}, "dnf", []string{"dnf-plan"}, false},
		{"rocky", false, []string{"dnf", "rpm"}, "dnf", []string{"dnf-plan"}, false},
		{"almalinux", false, []string{"dnf", "rpm"}, "dnf", []string{"dnf-plan"}, false},
		{"arch", false, []string{"pacman", "paru"}, "pacman", []string{"arch-review", "pacman-outdated"}, false},
		{"endeavouros", false, []string{"pacman", "yay"}, "pacman", []string{"arch-review"}, false},
		{"manjaro", false, []string{"pacman", "pamac"}, "pacman", []string{"arch-review", "pamac-outdated"}, false},
		{"opensuse-leap", false, []string{"zypper"}, "zypper", []string{"suse-review"}, false},
		{"opensuse-tumbleweed", false, []string{"zypper"}, "zypper-dup", []string{"suse-review"}, false},
		{"opensuse-slowroll", false, []string{"zypper"}, "zypper-dup", []string{"suse-review"}, false},
		{"opensuse-microos", false, []string{"zypper", "transactional-update", "flatpak"}, "transactional-update", []string{"suse-review"}, true},
		{"fedora-silverblue", true, []string{"rpm-ostree", "dnf", "flatpak"}, "rpm-ostree", nil, true},
		{"bazzite", true, []string{"rpm-ostree", "bootc", "flatpak"}, "bootc", nil, true},
		{"steamos", false, []string{"pacman", "flatpak"}, "", nil, true},
		{"alpine", false, []string{"apk"}, "apk", []string{"apk-outdated"}, false},
		{"void", false, []string{"xbps-install"}, "xbps", []string{"xbps-outdated"}, false},
		{"gentoo", false, []string{"emerge"}, "emerge", []string{"emerge-outdated"}, false},
		{"nixos", false, []string{"nix-env", "home-manager"}, "", []string{"nix-review"}, true},
	} {
		t.Run(tc.release, func(t *testing.T) {
			withRelease(t, tc.release, tc.ostree)
			withBins(t, tc.bins...)
			steps := ids(For(linux))
			for _, id := range hostUpdateIDs {
				s, ok := steps[id]
				if !ok {
					t.Fatalf("%s missing from the catalog", id)
				}
				if got := s.Available(); got != (id == tc.update) {
					t.Errorf("%s available=%v, want only %q", id, got, tc.update)
				}
				if tc.deployment && id != tc.update && strings.Contains(s.Command, "sudo") {
					t.Errorf("%s keeps a privileged command off its family: %s", id, s.Command)
				}
			}
			if tc.update != "" {
				s := steps[tc.update]
				if s.Category != Update || !strings.HasPrefix(s.Command, hostGuard) || strings.Count(s.Command, "sudo ") != strings.Count(s.Command, "sudo -n ") {
					t.Errorf("%s: %s", tc.update, s.Command)
				}
				if hostUpdates[tc.update] && !strings.Contains(s.Command, hostPreflight) {
					t.Errorf("%s lacks the filesystem preflight", tc.update)
				}
			}
			for _, id := range tc.checks {
				if s := steps[id]; !s.Available() || s.Category != Check {
					t.Errorf("check %s unavailable", id)
				}
			}
			if steps["deployment"].Available() != tc.deployment {
				t.Errorf("deployment available=%v", !tc.deployment)
			}
			if tc.deployment {
				for id := range conventionalHost {
					if steps[id].Available() {
						t.Errorf("conventional %s offered on an image-based root", id)
					}
				}
				if cmd := steps["deployment"].Command; !strings.Contains(cmd, "rollback") && !strings.Contains(cmd, "boot menu") {
					t.Errorf("deployment does not document the way back: %s", cmd)
				}
				if strings.Contains(steps["linux-health"].Command, rootReadOnly) {
					t.Error("read-only root reported as a fault on an image-based system")
				}
			}
		})
	}
}

func TestLinuxDeploymentStates(t *testing.T) {
	withBins(t, "rpm-ostree", "bootc")
	for manager, want := range map[string]string{"bootc": "bootc status", "rpm-ostree": "rpm-ostree status", "transactional-update": "snapper list", "native": "nixos-rebuild switch --rollback"} {
		cmd := deploymentCommand(manager)
		if !strings.Contains(cmd, want) || !strings.Contains(cmd, "uname -r") {
			t.Errorf("%s: %s", manager, cmd)
		}
		if manager != "native" && !strings.Contains(cmd, "next reboot") {
			t.Errorf("%s does not separate active and staged: %s", manager, cmd)
		}
	}
	withBins(t)
	if cmd := deploymentCommand("rpm-ostree"); !strings.Contains(cmd, "ostree admin status") {
		t.Error(cmd)
	}
}

// fakeBins writes stub programs into a fresh directory placed first on PATH.
func fakeBins(t *testing.T, bins map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range bins {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join("testdata", "linux", "health", name))
	if err != nil {
		t.Fatal(err)
	}
	return filepath.ToSlash(p)
}

// dfStub answers df -Pi / and df -Pk from fixtures; /boot gets BOOT_AVAIL KiB
// free at BOOT_USE percent.
const dfStub = `case "$1" in
-Pi) cat "$INODES" ;;
-Pk) for m in "$@"; do [ "$m" = -Pk ] && continue; if [ "$m" = / ]; then cat "$BYTES"; else printf 'Filesystem 1024-blocks Used Available Capacity Mounted on\nboot 500000 1 %s %s%% %s\n' "${BOOT_AVAIL:-400000}" "${BOOT_USE:-20}" "$m"; fi; done ;;
esac`

func preflightFor(t *testing.T, cmd, mounts string) (string, string) {
	t.Helper()
	boot := filepath.ToSlash(t.TempDir())
	cmd = strings.ReplaceAll(cmd, "/proc/mounts", fixture(t, mounts))
	return strings.ReplaceAll(cmd, "/boot", boot), boot
}

// LIN-09: a disk with free bytes but no inodes, a read-only root or a full
// /boot stops a package transaction before it starts; btrfs, which has no
// inode table, does not.
func TestLinuxHostPreflight(t *testing.T) {
	bin := fakeBins(t, map[string]string{"df": dfStub})
	for _, tc := range []struct {
		mounts, inodes, bootAvail string
		proceed                   bool
		reason                    string
	}{
		{"mounts-rw", "df-inodes-ok", "400000", true, ""},
		{"mounts-rw", "df-inodes-btrfs", "400000", true, ""},
		{"mounts-rw", "df-inodes-exhausted", "400000", false, "No free inodes"},
		{"mounts-ro", "df-inodes-ok", "400000", false, "read-only"},
		{"mounts-rw", "df-inodes-ok", "1024", false, "64 MiB free"},
	} {
		cmd, _ := preflightFor(t, hostPreflight+"echo PROCEED", tc.mounts)
		out, rc := run(t, linuxShell(t), cmd, bin, "INODES="+fixture(t, tc.inodes), "BYTES="+fixture(t, "df-bytes-free"), "BOOT_AVAIL="+tc.bootAvail)
		if strings.Contains(out, "PROCEED") != tc.proceed || !tc.proceed && (rc == 0 || !strings.Contains(out, tc.reason)) {
			t.Errorf("%+v: rc=%d %q", tc, rc, out)
		}
	}
}

// LIN-09: health measures before it suggests, and orders the intervention:
// read-only root, then inodes, then /boot, then updates and cleaning.
func TestLinuxHealthOrder(t *testing.T) {
	// Stub service managers so a host with failed units (CI runners) cannot
	// insert extra "Failed units" / "Crashed services" notes into the order.
	bin := fakeBins(t, map[string]string{
		"df": dfStub,
		"systemctl": `case " $* " in
 *" --failed "*) exit 0 ;;
 *" show-environment "*) exit 1 ;;
 *) exit 0 ;;
esac`,
		"rc-status":  "exit 1",
		"sv":         "exit 1",
		"journalctl": "exit 0",
	})
	for _, tc := range []struct {
		mounts, inodes, bootUse string
		want                    []string
	}{
		{"mounts-rw", "df-inodes-exhausted", "20", []string{"1. Inodes exhausted", "2. Updates, then cleaning"}},
		{"mounts-ro", "df-inodes-exhausted", "95", []string{"1. Root filesystem is read-only", "2. Inodes exhausted", "3. Boot partition above 90%", "4. Updates, then cleaning"}},
		{"mounts-rw", "df-inodes-btrfs", "20", []string{"1. Updates, then cleaning: nothing blocks them"}},
	} {
		cmd, _ := preflightFor(t, linuxHealth, tc.mounts)
		out, rc := run(t, linuxShell(t), cmd, bin, "INODES="+fixture(t, tc.inodes), "BYTES="+fixture(t, "df-bytes-free"), "BOOT_USE="+tc.bootUse)
		order := out[strings.Index(out, "== Suggested order"):]
		last := -1
		for _, w := range tc.want {
			i := strings.Index(order, w)
			if i <= last {
				t.Errorf("%+v: %q out of order in %q", tc, w, order)
			}
			last = i
		}
		if rc != 0 || strings.Count(order, "\n") != len(tc.want)+1 {
			t.Errorf("%+v: rc=%d %q", tc, rc, order)
		}
	}
}

// LIN-08: in a container, WSL or an unverifiable chroot the host is left
// alone; elsewhere sudo is only ever asked non-interactively, so an SSH
// session without cached rights ends instead of waiting for a password.
func TestLinuxMinimalSession(t *testing.T) {
	withRelease(t, "alpine", false)
	withBins(t, "apk")
	cmd, _ := preflightFor(t, ids(For(linux))["apk"].Command, "mounts-rw")
	sudo := `[ "$1" = -n ] || { echo PROMPTED; exit 99; }; echo "sudo: a password is required" >&2; exit 1`
	stubs := map[string]string{"df": dfStub, "sudo": sudo, "apk": "echo APK-RAN"}
	env := []string{"INODES=" + fixture(t, "df-inodes-ok"), "BYTES=" + fixture(t, "df-bytes-free"), "SSH_CONNECTION=10.0.0.1 22 10.0.0.2 22"}

	// Not verifiable: no systemd-detect-virt and PID 1's root unreadable.
	out, rc := run(t, linuxShell(t), cmd, fakeBins(t, stubs), env...)
	if rc == 0 || strings.Contains(out, "PROMPTED") || strings.Contains(out, "APK-RAN") {
		t.Fatalf("unverifiable session: rc=%d %q", rc, out)
	}
	for _, isolated := range []string{"container=podman", "WSL_INTEROP=/run/WSL/1_interop"} {
		out, rc = run(t, linuxShell(t), cmd, fakeBins(t, stubs), append(env, isolated)...)
		if rc == 0 || !strings.Contains(out, "isolated or unverifiable") || strings.Contains(out, "APK-RAN") {
			t.Fatalf("%s: rc=%d %q", isolated, rc, out)
		}
	}
	// Verified host, no cached sudo: fails fast, never prompts.
	stubs["systemd-detect-virt"] = "exit 1"
	out, rc = run(t, linuxShell(t), cmd, fakeBins(t, stubs), env...)
	if rc == 0 || strings.Contains(out, "PROMPTED") || !strings.Contains(out, "password is required") {
		t.Fatalf("ssh without sudo: rc=%d %q", rc, out)
	}
	// Health only reads: it never calls sudo, even to probe it.
	if strings.Contains(linuxHealth, "sudo -n true") || strings.HasPrefix(ids(For(linux))["linux-health"].Command, hostGuard) {
		t.Error("linux-health must stay unprivileged")
	}
}

// LIN-02: the installed and running kernels are compared, not just listed.
func TestLinuxDNFKernel(t *testing.T) {
	for running, want := range map[string]string{"6.11.4-301.fc41.x86_64": "Running the newest", "6.10.1-200.fc41.x86_64": "Restart pending"} {
		bin := fakeBins(t, map[string]string{
			"uname": "echo " + running,
			"rpm":   `[ "$3" = kernel-core ] && echo 'kernel-core-6.11.4-301.fc41.x86_64  Tue 12 Nov 2024'`,
		})
		out, rc := run(t, linuxShell(t), kernelCheck, bin)
		if rc != 0 || !strings.Contains(out, want) {
			t.Errorf("%s: rc=%d %q", running, rc, out)
		}
	}
}

// LIN-07: user and system Flatpak installations stay separate, and the
// journal keeps recent errors before it is trimmed.
func TestLinuxScopes(t *testing.T) {
	steps := ids(For(linux))
	for id, scope := range map[string]string{"flatpak": "--user", "flatpak-outdated": "--user", "flatpak-unused": "--user", "flatpak-system": "--system", "flatpak-system-outdated": "--system"} {
		other := map[string]string{"--user": "--system", "--system": "--user"}[scope]
		if cmd := steps[id].Command; !strings.Contains(cmd, scope) || strings.Contains(cmd, other) {
			t.Errorf("%s: %s", id, cmd)
		}
	}
	for _, want := range []string{"flatpak --system remotes", "--columns=application,runtime"} {
		if !strings.Contains(steps["flatpak-system-outdated"].Command, want) {
			t.Error(want)
		}
	}
	cmd := steps["journal-vacuum"].Command
	if i, j := strings.Index(cmd, "journalctl -p err"), strings.Index(cmd, "--vacuum-time"); i < 0 || j < i {
		t.Error(cmd)
	}
}
