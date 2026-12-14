package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/safety"
	"github.com/lcajigasm/omega/internal/steps"
)

// CLI-05: every outdated check is read by its own parser. Translated
// headers, long names and warnings keep the count; truncated listings,
// failed sources and unknown formats are not a zero.
func TestParseOutdated(t *testing.T) {
	long := strings.Repeat("very-long-package-name-", 4) + "x"
	for _, c := range []struct {
		name, id, out string
		want          int
		ok            bool
	}{
		// Homebrew
		{"brew rows and a warning", "brew-outdated", "Warning: Some taps failed to update\ngit (2.44.0) < 2.45.0\nfirefox (124.0) != 125.0\nfoo (1.0) < 1.1 [pinned at 1.0]\n", 3, true},
		{"brew auto-update banner", "brew-outdated", "==> Auto-updating Homebrew...\ngit (2.44.0) < 2.45.0\n", 1, true},
		{"brew bare names", "brew-outdated", "git\nuser/tap/" + long + "\n", 2, true},
		{"brew JSON", "brew-outdated", `{"formulae":[{"name":"git"},{"name":"mise"}],"casks":[{"name":"firefox"}]}`, 3, true},
		{"brew JSON without formulae", "brew-outdated", `{"other":[]}`, 0, false},
		{"brew failed tap", "brew-outdated", "==> Auto-updating Homebrew...\nError: Failure while executing; `git fetch` exited with 128.\n", 0, false},
		{"brew nothing", "brew-outdated", "", 0, true},
		// APT
		{"apt", "apt-outdated", "Listing... Done\ngit/stable 1:2.45 amd64 [upgradable from: 1:2.44]\n" + long + "/stable-security 1.0 all [upgradable from: 0.9]\n", 2, true},
		{"apt translated", "apt-outdated", "Listando... Hecho\ngit/stable 1:2.45 amd64 [actualizable desde: 1:2.44]\n", 1, true},
		{"apt notice", "apt-outdated", "Listing... Done\ngit/stable 1:2.45 amd64 [upgradable from: 1:2.44]\nN: There is 1 additional version. Please use the '-a' switch to see it\n", 1, true},
		{"apt lock error", "apt-outdated", "E: Could not open lock file /var/lib/dpkg/lock-frontend\n", 0, false},
		{"apt nothing", "apt-outdated", "Listing... Done\n", 0, true},
		// DNF
		{"dnf", "dnf-outdated", "Last metadata expiration check: 0:10:01 ago on Mon 14 Dec 2026.\n\ngit.x86_64  2.45.0-1.fc40  updates\n", 1, true},
		{"dnf translated header", "dnf-outdated", "Última comprobación de caducidad de metadatos hecha hace 0:10:01, el lun 14 dic 2026.\n\ngit.x86_64  2.45.0-1.fc40  updates\n", 1, true},
		{"dnf long name", "dnf-outdated", "Last metadata expiration check: 0:01:00 ago.\n" + long + ".noarch\n                    1.0-1.fc40   updates\ngit.x86_64  2.45.0-1.fc40  updates\n", 2, true},
		{"dnf obsoletes", "dnf-outdated", "git.x86_64  2.45.0-1.fc40  updates\ngrub2-tools.x86_64  1:2.06-120.fc40  updates\nObsoleting Packages\ngrub2-tools.x86_64  1:2.06-120.fc40  updates\n    grub2-tools-efi.x86_64  1:2.06-100.fc40  @updates\nUpdates available (dnf exit 100)\n", 2, true},
		{"dnf5", "dnf-outdated", "Updating and loading repositories:\n Fedora 40 - x86_64 - Updates  100% |  1.2 MiB/s |  2.3 MiB |  00m02s\nRepositories loaded.\ngit.x86_64  2.45.0-1.fc40  updates\n", 1, true},
		{"dnf truncated long name", "dnf-outdated", "git.x86_64  2.45.0-1.fc40  updates\n" + long + ".noarch\n", 0, false},
		{"dnf repository down", "dnf-outdated", "Error: Failed to download metadata for repo 'updates': Cannot download repomd.xml\n", 0, false},
		// pacman and pamac
		{"pacman", "pacman-outdated", "git 2.44.0-1 -> 2.45.0-1\nlinux 6.9.1.arch1-1 -> 6.9.2.arch1-1 [ignored]\nwarning: database file for 'extra' does not exist\n", 1, true},
		{"pacman unknown", "pacman-outdated", "error: failed to synchronize all databases\n", 0, false},
		{"pamac", "pamac-outdated", "2 available updates:\nfirefox 124.0-1 -> 125.0-1 extra\nfoo-git 1.0-1 -> 1.1-1 AUR\n", 2, true},
		{"pamac truncated", "pamac-outdated", "3 available updates:\nfirefox 124.0-1 -> 125.0-1 extra\n", 0, false},
		{"pamac translated", "pamac-outdated", "1 actualización disponible:\nfirefox 124.0-1 -> 125.0-1 extra\n", 0, false},
		{"pamac up to date", "pamac-outdated", "Your system is up to date.\n", 0, true},
		// zypper and snap
		{"zypper", "zypper-outdated", "Loading repository data...\nReading installed packages...\nS | Repository | Name | Current Version | Available Version | Arch\n--+------------+------+---------+-----------+-----\nv | repo-oss   | git  | 2.44    | 2.45      | x86_64\nv | repo-oss   | " + long + " | 1 | 2 | noarch\n", 2, true},
		{"zypper translated", "zypper-outdated", "Cargando datos del repositorio...\nLeyendo los paquetes instalados...\nE | Repositorio | Nombre | Versión actual | Versión disponible | Arq.\n--+---+---+---+---+---\nv | repo-oss | git | 2.44 | 2.45 | x86_64\n", 1, true},
		{"zypper nothing", "zypper-outdated", "Loading repository data...\nReading installed packages...\nNo updates found.\n", 0, true},
		{"zypper nothing translated", "zypper-outdated", "Cargando datos del repositorio...\nNo se han encontrado actualizaciones.\n", 0, false},
		{"zypper repository down", "zypper-outdated", "Loading repository data...\nRepository 'repo-oss' is invalid.\n", 0, false},
		{"snap", "snap-outdated", "Name  Version  Rev  Size  Publisher  Notes\ncore22  2024  1380  77MB  canonical✓  base\n", 1, true},
		{"snap translated header", "snap-outdated", "Nombre  Versión  Rev  Tamaño  Editor  Notas\ncore22  2024  1380  77MB  canonical✓  base\n", 1, true},
		{"snap nothing", "snap-outdated", "All snaps up to date.\n", 0, true},
		{"snap error", "snap-outdated", "error: cannot communicate with server\n", 0, false},
		// apk, emerge, xbps
		{"apk", "apk-outdated", "(1/3) Upgrading busybox (1.36.1-r5 -> 1.36.1-r6)\n(2/3) Installing libnew (1.0-r0)\n(3/3) Upgrading musl (1.2.4-r1 -> 1.2.4-r2)\nOK: 123 MiB in 45 packages\n", 2, true},
		{"apk truncated", "apk-outdated", "(1/3) Upgrading busybox (1.36.1-r5 -> 1.36.1-r6)\n(2/3) Upgrading musl (1.2.4-r1 -> 1.2.4-r2)\n", 0, false},
		{"apk error", "apk-outdated", "ERROR: unable to select packages:\n", 0, false},
		{"emerge", "emerge-outdated", "These are the packages that would be merged, in order:\n\nCalculating dependencies... done!\n[ebuild     U  ] sys-apps/foo-1.2::gentoo [1.1::gentoo] USE=\"-doc\"\n[ebuild  N     ] dev-libs/bar-1.0::gentoo\n\nTotal: 2 packages (1 upgrade, 1 new), Size of downloads: 120 KiB\n\n * IMPORTANT: 2 news items need reading for repository 'gentoo'.\n", 1, true},
		{"emerge truncated", "emerge-outdated", "[ebuild     U  ] sys-apps/foo-1.2::gentoo [1.1::gentoo]\n", 0, false},
		{"emerge nothing", "emerge-outdated", "Calculating dependencies... done!\nTotal: 0 packages, Size of downloads: 0 KiB\n", 0, true},
		{"xbps", "xbps-outdated", "foo-1.2_1 update x86_64 https://repo-default.voidlinux.org/current 1024 512\nbar-1.0_1 install x86_64 https://repo-default.voidlinux.org/current 1024 512\n", 1, true},
		{"xbps unknown", "xbps-outdated", "ERROR: [reposync] failed to fetch file\n", 0, false},
		// Windows
		{"choco", "choco-outdated", "Chocolatey v2.2.2\nOutdated Packages\n Output is package name | current version | available version | pinned?\n\ngit|2.44.0|2.45.0|false\n\nChocolatey has determined 1 package(s) are outdated.\n", 1, true},
		{"choco truncated", "choco-outdated", "Chocolatey v2.2.2\ngit|2.44.0|2.45.0|false\nChocolatey has determined 2 package(s) are outdated.\n", 0, false},
		{"choco source down", "choco-outdated", "Chocolatey v2.2.2\nUnable to load the service index for source https://community.chocolatey.org/api/v2/.\n", 0, false},
		{"winget", "winget-outdated", "Name  Id       Version  Available  Source\n-----------------------------------------\nGit   Git.Git  2.44.0   2.45.0     winget\n1 upgrades available.\n", 1, true},
		{"winget translated long names", "winget-outdated", "Nombre  Id  Versión  Disponible  Origen\n-------------------------------------\nMicrosoft Visual C++ 2015-2022 Redistrib…  Microsoft.VCRedist.2015+.x64  14.38  14.40  winget\nGit  Git.Git  2.44.0  2.45.0  winget\n2 actualizaciones disponibles.\n", 2, true},
		{"winget two tables", "winget-outdated", "Name  Id  Version  Available  Source\n----------------------------\nGit  Git.Git  2.44.0  2.45.0  winget\n1 upgrades available.\n\nThe following packages have an upgrade available, but require explicit targeting for upgrade:\nName  Id  Version  Available  Source\n----------------------------\nZoom  Zoom.Zoom  5.0  6.0  winget\n", 2, true},
		{"winget truncated", "winget-outdated", "Name  Id  Version  Available  Source\n----------------------------\nGit  Git.Git  2.44.0  2.45.0  winget\n3 upgrades available.\n", 0, false},
		{"winget nothing", "winget-outdated", "No installed package found matching input criteria.\n", 0, true},
		{"winget source down", "winget-outdated", "Failed when searching source: winget\nAn unexpected error occurred while executing the command:\nIntervention required: review sources with winget source list\n", 0, false},
		{"scoop", "scoop-outdated", "Scoop is up to date.\nName  Installed Version  Latest Version  Missing Dependencies  Info\n----  -----------------  --------------  --------------------  ----\ngit   2.44.0             2.45.0\n", 1, true},
		{"scoop nothing", "scoop-outdated", "Scoop is up to date.\nEverything is ok!\n", 0, true},
		// No parser: never a zero.
		{"flatpak", "flatpak-outdated", "flathub\torg.gnome.Platform\n", 0, false},
		{"unknown check", "mystery-outdated", "", 0, false},
	} {
		n, ok := parseOutdated(c.id, c.out)
		if ok != c.ok || (ok && n != c.want) {
			t.Errorf("%s: got %d ok=%v, want %d ok=%v", c.name, n, ok, c.want, c.ok)
		}
	}
}

// A check whose list cannot be read is named in the report, said in the
// output and keeps --fail-on-outdated from passing; a readable one counts.
func TestCountOutdatedUnknown(t *testing.T) {
	d, _, _, out := newDet(runFlags{failOnOutdated: true}, false, true)
	brew := steps.Step{ID: "brew-outdated", Name: "brew", Category: steps.Check, Risk: safety.Safe}
	apt := steps.Step{ID: "apt-outdated", Name: "apt", Category: steps.Check, Risk: safety.Safe}
	if !d.countOutdated(apt, runner.Result{Output: "Listing... Done\n"}) || d.exit() != nil {
		t.Fatalf("an empty, readable list is zero and passes: %+v", d.report)
	}
	if d.countOutdated(brew, runner.Result{Output: "Error: Some taps failed\n"}) {
		t.Fatal("an error line was read as a list")
	}
	if d.countOutdated(apt, runner.Result{ExitCode: 100, Output: "Listing... Done\n"}) {
		t.Fatal("a failed check was read as a list")
	}
	if got := d.report.OutdatedUnknown; len(got) != 2 || got[0] != "brew-outdated" || got[1] != "apt-outdated" || d.report.OutdatedCount != 0 {
		t.Fatalf("unknown %v, count %d", got, d.report.OutdatedCount)
	}
	var code exitCode
	if err := d.exit(); !errors.As(err, &code) || code != 2 {
		t.Fatalf("--fail-on-outdated with an unreadable list: %v", err)
	}
	if strings.Count(out.String(), "the list of updates could not be read, so it is not counted") != 2 {
		t.Fatalf("the output does not say the list was not counted:\n%s", out.String())
	}
	d.countOutdated(brew, runner.Result{Output: "git (2.44.0) < 2.45.0\n"})
	if d.report.OutdatedCount != 1 {
		t.Fatalf("count %d", d.report.OutdatedCount)
	}
}
