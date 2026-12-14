package steps

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// reviewShells are the shells a review must behave the same in, with the
// options the runner sets (pipefail).
func reviewShells(t *testing.T) []string {
	out := shells(t)
	if p, err := exec.LookPath("dash"); err == nil {
		out = append(out, p)
	}
	return out
}

func reviewRun(t *testing.T, sh, cmd string, bins map[string]string) (string, int) {
	t.Helper()
	prelude := "(set -o pipefail) 2>/dev/null && set -o pipefail; "
	if filepath.Base(sh) == "zsh" {
		prelude = "setopt no_nomatch; setopt pipefail 2>/dev/null; "
	}
	return run(t, sh, prelude+cmd, fakeBin(t, bins))
}

// twoPasses makes a fake print first on its first call and second after.
func twoPasses(first, second string) string {
	return `n=0; [ -f "$0.n" ] && n=1; : >"$0.n"; if [ "$n" -eq 0 ]; then ` + first + `; else ` + second + `; fi`
}

// afterCalls makes a fake behave as first for its first n calls.
func afterCalls(n int, first, second string) string {
	return `echo x >>"$0.n"; if [ "$(awk 'END {print NR}' "$0.n")" -le ` + strconv.Itoa(n) + ` ]; then ` + first + `; else ` + second + `; fi`
}

type reviewCase struct {
	name string
	bins map[string]string
	rc   int
	has  []string
	not  []string
}

func checkReview(t *testing.T, cmd string, cases []reviewCase) {
	t.Helper()
	for _, sh := range reviewShells(t) {
		for _, c := range cases {
			t.Run(filepath.Base(sh)+"/"+c.name, func(t *testing.T) {
				t.Parallel()
				out, rc := reviewRun(t, sh, cmd, c.bins)
				if rc != c.rc {
					t.Fatalf("exit %d, want %d\n%s", rc, c.rc, out)
				}
				for _, s := range c.has {
					if !strings.Contains(out, s) {
						t.Errorf("missing %q\n%s", s, out)
					}
				}
				for _, s := range c.not {
					if strings.Contains(out, s) {
						t.Errorf("must not show %q\n%s", s, out)
					}
				}
				if rc != 0 && strings.Contains(out, "After reviewing") {
					t.Errorf("a stopped review suggested a command\n%s", out)
				}
			})
		}
	}
}

func merge(base map[string]string, extra map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
}

func printLines(lines ...string) string {
	return "printf '%s\\n' '" + strings.Join(lines, "' '") + "'"
}

func TestReviewAptAutoremove(t *testing.T) {
	summary := func(n string) string { return "0 upgraded, 0 newly installed, " + n + " to remove and 4 not upgraded." }
	aptOld := printLines("Reading package lists...", "Remv linux-image-6.8.0-40-generic [6.8.0-40.40]", "Remv libfoo [1.0]", summary("2"))
	base := map[string]string{
		"uname":      "echo 6.8.0-45-generic",
		"dpkg-query": `case "$2" in libfoo) echo /var/lib/dpkg/info/libfoo.list; echo /var/lib/dpkg/info/libfoo.postrm;; esac`,
		"apt-get":    `[ "$1 $2" = "-s autoremove" ] || exit 9; ` + aptOld,
	}
	checkReview(t, aptAutoremoveReview, []reviewCase{
		{name: "old kernel", bins: base, rc: 0,
			has: []string{"Remove      linux-image-6.8.0-40-generic 6.8.0-40.40 (dpkg)", "Review      postrm of libfoo", "Transaction fingerprint:",
				"apt-get remove libfoo linux-image-6.8.0-40-generic"},
			not: []string{"KERNEL", "autoremove (an"}},
		{name: "running kernel", bins: merge(base, map[string]string{"apt-get": printLines("Remv linux-image-6.8.0-45-generic [6.8.0-45.45]", "Remv linux-modules-6.8.0-45-generic [6.8.0-45.45]", summary("2"))}),
			rc: 3, has: []string{"KERNEL      linux-image-6.8.0-45-generic", "KERNEL      linux-modules-6.8.0-45-generic", "running kernel"}},
		{name: "install inside autoremove", bins: merge(base, map[string]string{"apt-get": printLines("Inst libbar [2.0] (2.0 Debian:stable [amd64])", "Remv libfoo [1.0]", "Conf libbar (2.0 Debian:stable [amd64])", "0 upgraded, 1 newly installed, 1 to remove and 0 not upgraded.")}),
			rc: 3, has: []string{"UNEXPECTED  install libbar"}},
		{name: "truncated", bins: merge(base, map[string]string{"apt-get": printLines("Remv libfoo [1.0]", summary("3"))}), rc: 2},
		{name: "no summary", bins: merge(base, map[string]string{"apt-get": printLines("Remv libfoo [1.0]")}), rc: 2},
		{name: "translated", bins: merge(base, map[string]string{"apt-get": printLines("Remv libfoo [1.0]", "0 actualizados, 0 nuevos se instalarán, 1 para eliminar y 0 no actualizados.")}), rc: 2},
		{name: "source down", bins: merge(base, map[string]string{"apt-get": "echo 'E: Could not get lock' >&2; exit 100"}), rc: 2, has: []string{"Preview unavailable"}},
		{name: "changed", bins: merge(base, map[string]string{"apt-get": twoPasses(aptOld, printLines("Remv libfoo [1.0]", summary("1")))}), rc: 4, has: []string{"changed between two previews"}},
		{name: "nothing", bins: merge(base, map[string]string{"apt-get": printLines("0 upgraded, 0 newly installed, 0 to remove and 0 not upgraded.")}), rc: 0, has: []string{"Nothing to review"}},
	})
}

func TestReviewDnfAutoremove(t *testing.T) {
	plan := func(summary, tail string, extra ...string) string {
		lines := append([]string{"Dependencies resolved.", "Removing:", " kernel-core  x86_64  6.5.6-300.fc39  @updates  60 M", " libfoo  x86_64  2:1.0-1.fc39  @fedora  1 M"}, extra...)
		return printLines(append(lines, "", "Transaction Summary", summary, "", tail)...) + "; exit 1"
	}
	dnf := func(list, autoremove string) string {
		return `case "$*" in *repoquery*) ` + list + `;; *autoremove*) ` + autoremove + `;; *) exit 9;; esac`
	}
	list := printLines("kernel-core 6.5.6-300.fc39 x86_64 @updates", "libfoo 2:1.0-1.fc39 x86_64 @fedora")
	base := map[string]string{
		"uname": "echo 6.5.9-300.fc39.x86_64",
		"rpm":   `case "$3" in libfoo) echo 'preuninstall scriptlet (using /bin/sh):'; echo true;; esac`,
		"dnf":   dnf(list, plan("Remove  2 Packages", "Operation aborted.")),
	}
	checkReview(t, dnfAutoremoveReview, []reviewCase{
		{name: "old kernel", bins: base, rc: 0,
			has: []string{"Remove      kernel-core 6.5.6-300.fc39.x86_64 (@updates)", "Remove      libfoo 1.0-1.fc39.x86_64 (@fedora)", "Review      uninstall-scriptlet of libfoo", "dnf remove kernel-core libfoo"}},
		{name: "dnf5 wording", bins: merge(base, map[string]string{"dnf": dnf(list, plan("Removing:          2 packages", "Operation aborted by the user."))}), rc: 0},
		{name: "running kernel", bins: merge(base, map[string]string{"uname": "echo 6.5.6-300.fc39.x86_64"}), rc: 3, has: []string{"KERNEL      kernel-core"}},
		{name: "replacing", bins: merge(base, map[string]string{"dnf": dnf(list, plan("Remove  2 Packages", "Operation aborted.", "Installing:", " libbar  x86_64  1.0  copr  1 M"))}), rc: 3, has: []string{"UNEXPECTED  Installing"}},
		{name: "count differs", bins: merge(base, map[string]string{"dnf": dnf(list, plan("Remove  3 Packages", "Operation aborted."))}), rc: 2},
		{name: "unknown row", bins: merge(base, map[string]string{"dnf": dnf(printLines("Last metadata expiration check: 0:01:00 ago"), plan("Remove  2 Packages", "Operation aborted."))}), rc: 2},
		{name: "metadata down", bins: merge(base, map[string]string{"dnf": dnf(list, "echo 'Error: Failed to download metadata for repo'; exit 1")}), rc: 2},
		{name: "repoquery down", bins: merge(base, map[string]string{"dnf": dnf("exit 1", plan("Remove  2 Packages", "Operation aborted."))}), rc: 2},
		{name: "changed", bins: merge(base, map[string]string{"dnf": afterCalls(2, dnf(list, plan("Remove  2 Packages", "Operation aborted.")), dnf(printLines("libfoo 2:1.0-1.fc39 x86_64 @fedora"), plan("Remove  1 Package", "Operation aborted.")))}),
			rc: 4, has: []string{"changed between two previews"}},
		{name: "nothing", bins: merge(base, map[string]string{"dnf": dnf(":", printLines("Dependencies resolved.", "Nothing to do.", "Complete!"))}), rc: 0, has: []string{"Nothing to review"}},
	})
}

func TestReviewBrewAutoremove(t *testing.T) {
	plan := printLines("==> Would autoremove 2 unneeded formulae:", "libfoo", "user/tap/bar")
	brew := func(body string) string { return `[ "$*" = "autoremove --dry-run" ] || exit 9; ` + body }
	checkReview(t, brewAutoremove, []reviewCase{
		{name: "list", bins: map[string]string{"brew": brew(plan)}, rc: 0,
			has: []string{"Remove      libfoo - (homebrew/core)", "Remove      user/tap/bar - (user/tap)", "brew uninstall --formula libfoo user/tap/bar"}},
		{name: "one", bins: map[string]string{"brew": brew(printLines("==> Would autoremove 1 unneeded formula:", "libfoo"))}, rc: 0},
		{name: "truncated", bins: map[string]string{"brew": brew(printLines("==> Would autoremove 3 unneeded formulae:", "libfoo", "bar"))}, rc: 2},
		{name: "unknown header", bins: map[string]string{"brew": brew(printLines("==> Autoremoving 1 unneeded formula:", "libfoo"))}, rc: 2},
		{name: "warning in list", bins: map[string]string{"brew": brew(printLines("==> Would autoremove 1 unneeded formula:", "Warning: libfoo is pinned"))}, rc: 2},
		{name: "brew fails", bins: map[string]string{"brew": "exit 1"}, rc: 2},
		{name: "changed", bins: map[string]string{"brew": brew(twoPasses(plan, printLines("==> Would autoremove 1 unneeded formula:", "libfoo")))}, rc: 4},
		{name: "nothing", bins: map[string]string{"brew": brew(":")}, rc: 0, has: []string{"Nothing to review"}},
	})
}

func archBins(helper, ups, foreign string) map[string]string {
	info := `for n; do printf 'Repository      : aur\nName            : %s\nDepends On      : glibc  newdep>=2\nMake Deps       : cmake\nCheck Deps      : None\n\n' "$n"; done`
	return map[string]string{
		"uname":  "echo 6.9.1-arch1-1",
		"pacman": `case "$1" in -Sl) ` + printLines("core linux 6.9.1.arch1-1 [installed]", "extra firefox 125.0-1 [installed]", "extra moved 1.0-1") + `;; -Qm) ` + foreign + `;; -T) case "$2" in newdep*) echo "$2"; exit 127;; esac;; *) exit 9;; esac`,
		helper:   `case "$1" in -Qua) ` + ups + `;; -Si) shift; ` + info + `;; *) exit 9;; esac`,
	}
}

func TestReviewAURHelpers(t *testing.T) {
	foreign := printLines("foo-git 1.0-1")
	ups := printLines("foo-git 1.0-1 -> 1.1-1")
	for helper, cmd := range map[string]string{"yay": yayReview, "paru": paruReview} {
		base := archBins(helper, ups, foreign)
		checkReview(t, cmd, []reviewCase{
			{name: helper + " update", bins: base, rc: 0,
				has: []string{"Upgrade     foo-git 1.0-1 -> 1.1-1 (aur)", "Review      PKGBUILD of foo-git", "New dep     newdep>=2 for foo-git", helper + " -S foo-git"},
				not: []string{"New dep     cmake", "New dep     glibc", "None"}},
			{name: helper + " ignored", bins: merge(base, map[string]string{helper: archBins(helper, printLines("foo-git 1.0-1 -> 1.1-1 [Ignored]"), foreign)[helper]}), rc: 0, has: []string{"Nothing to review"}},
			{name: helper + " foreign now in a repository", bins: merge(base, map[string]string{"pacman": archBins(helper, ups, printLines("foo-git 1.0-1", "moved 0.9-1"))["pacman"]}),
				rc: 3, has: []string{"PROVIDER    moved: foreign -> extra"}},
			{name: helper + " AUR shadows a repository package", bins: merge(base, map[string]string{helper: archBins(helper, printLines("firefox 124.0-1 -> 126.0-1"), foreign)[helper]}),
				rc: 3, has: []string{"PROVIDER    firefox: aur -> extra"}},
			{name: helper + " running kernel by version", bins: merge(base, map[string]string{"uname": "echo 6.9.1-zen1-1-zen", helper: archBins(helper, printLines("linux-zen-git 6.9.1.zen1-1 -> 6.9.2.zen1-1"), foreign)[helper]}),
				rc: 3, has: []string{"KERNEL      linux-zen-git"}},
			{name: helper + " running kernel by pkgbase", bins: merge(base, map[string]string{"cat": `case "$1" in */pkgbase) echo custom-kernel;; *) exit 1;; esac`, helper: archBins(helper, printLines("custom-kernel 1-1 -> 2-1"), foreign)[helper]}),
				rc: 3, has: []string{"KERNEL      custom-kernel"}},
			{name: helper + " no package info", bins: merge(base, map[string]string{helper: `case "$1" in -Qua) ` + ups + `;; -Si) :;; esac`}), rc: 2},
			{name: helper + " unknown line", bins: merge(base, map[string]string{helper: archBins(helper, printLines(":: Searching AUR for updates...", "foo-git 1.0-1 -> 1.1-1"), foreign)[helper]}), rc: 2},
			{name: helper + " AUR down", bins: merge(base, map[string]string{helper: `echo 'error: failed to reach the AUR' >&2; exit 2`}), rc: 2},
			{name: helper + " pacman down", bins: merge(base, map[string]string{"pacman": "exit 1"}), rc: 2},
			{name: helper + " changed", bins: merge(base, map[string]string{helper: archBins(helper, twoPasses(ups, printLines("foo-git 1.0-1 -> 1.2-1")), foreign)[helper]}), rc: 4},
			{name: helper + " nothing", bins: merge(base, map[string]string{helper: `case "$1" in -Qua) exit 1;; esac`}), rc: 0, has: []string{"Nothing to review"}},
		})
	}
}

func TestReviewPamac(t *testing.T) {
	pamac := func(check string) string {
		return `case "$1" in checkupdates) ` + check + `;; info) shift; shift; for n; do printf 'Name                  : %s\nDepends On            : glibc\n\n' "$n"; done;; *) exit 9;; esac`
	}
	two := printLines("2 available updates:", "firefox 124.0-1 -> 125.0-1 extra", "foo-git 1.0-1 -> 1.1-1 AUR") + "; exit 100"
	base := archBins("pamac", "", printLines("foo-git 1.0-1"))
	base["pamac"] = pamac(two)
	checkReview(t, pamacReview, []reviewCase{
		{name: "updates", bins: base, rc: 0,
			has: []string{"Upgrade     firefox 124.0-1 -> 125.0-1 (extra)", "Upgrade     foo-git 1.0-1 -> 1.1-1 (aur)", "Review      PKGBUILD of foo-git", "pamac upgrade -a"},
			not: []string{"Review      PKGBUILD of firefox"}},
		{name: "foreign package now from a repository", bins: merge(base, map[string]string{"pacman": archBins("pamac", "", printLines("foo-git 1.0-1", "firefox 124.0-1"))["pacman"]}),
			rc: 3, has: []string{"PROVIDER    firefox: foreign -> extra"}},
		{name: "running kernel", bins: merge(base, map[string]string{"cat": `echo linux66`, "pamac": pamac(printLines("1 available update:", "linux66 6.6.30-1 -> 6.6.31-1 core") + "; exit 100")}),
			rc: 3, has: []string{"KERNEL      linux66"}},
		{name: "truncated", bins: merge(base, map[string]string{"pamac": pamac(printLines("3 available updates:", "firefox 124.0-1 -> 125.0-1 extra") + "; exit 100")}), rc: 2},
		{name: "translated", bins: merge(base, map[string]string{"pamac": pamac(printLines("1 actualización disponible:", "firefox 124.0-1 -> 125.0-1 extra") + "; exit 100")}), rc: 2},
		{name: "failed", bins: merge(base, map[string]string{"pamac": pamac("echo 'Failed to synchronize databases' >&2; exit 1")}), rc: 2},
		{name: "up to date", bins: merge(base, map[string]string{"pamac": pamac(printLines("Your system is up to date."))}), rc: 0, has: []string{"Nothing to review"}},
	})
}

// The six reviews are checks: no elevation, no confirmation bypass and no
// command that applies the transaction.
func TestReviewsNeverApply(t *testing.T) {
	linuxSteps, macSteps := ids(For(linux)), ids(For(mac))
	apply := regexp.MustCompile(`(^|[;&|(]\s*)(sudo |apt-get (-y )?autoremove|dnf (-y )?autoremove|brew autoremove($|[^ ]| [^-])|(yay|paru) -S[yu]|pamac (upgrade|update|build|remove))`)
	for _, s := range []Step{linuxSteps["apt-autoremove"], linuxSteps["dnf-autoremove"], linuxSteps["yay"], linuxSteps["paru"], linuxSteps["pamac"], macSteps["brew-autoremove"], linuxSteps["brew-autoremove"]} {
		if s.Category != Check {
			t.Errorf("%s: category %s, want check", s.ID, s.Category)
		}
		for _, bad := range []string{"--noconfirm", "--no-confirm", " -y", "--yes", "--assumeyes"} {
			if strings.Contains(s.Command, bad) {
				t.Errorf("%s holds %q", s.ID, bad)
			}
		}
		for _, line := range strings.Split(s.Command, "\n") {
			if apply.MatchString(line) && !strings.Contains(line, "After reviewing") && !strings.Contains(line, "omega_review '") {
				t.Errorf("%s applies the transaction: %s", s.ID, line)
			}
		}
		if !strings.Contains(s.Command, "omega_review '") {
			t.Errorf("%s does not use the review driver", s.ID)
		}
	}
}
