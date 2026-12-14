package steps

import (
	"os"
	"strings"
)

// ostreeBooted reports an image-based root; the tests replace it.
var ostreeBooted = func() bool {
	_, err := os.Stat("/run/ostree-booted")
	return err == nil
}

// hostManager names the tool that owns the root filesystem of an image-based
// or delegated system ("" for a conventional package-managed root).
func hostManager(rel string, ostree bool) string {
	rel = strings.ToLower(rel)
	switch {
	case strings.Contains(rel, "steamos"), strings.Contains(rel, "nixos"):
		return "native"
	case strings.Contains(rel, "microos"), strings.Contains(rel, "opensuse-aeon"), strings.Contains(rel, "opensuse-kalpa"):
		return "transactional-update"
	case ostree, strings.Contains(rel, "atomic"), strings.Contains(rel, "silverblue"), strings.Contains(rel, "kinoite"), strings.Contains(rel, "ublue"), strings.Contains(rel, "universal blue"), strings.Contains(rel, "bazzite"), strings.Contains(rel, "bluefin"), strings.Contains(rel, "aurora"), strings.Contains(rel, "bootc"):
		if hasBin("bootc") {
			return "bootc"
		}
		return "rpm-ostree"
	}
	return ""
}
func deploymentManager() string { return hostManager(osRelease(), ostreeBooted()) }
func hasDeployment() bool       { return deploymentManager() != "" }

// conventionalHost are the steps that change or describe a root owned by a
// classic package manager. On an image-based root they would either fail or,
// worse, diverge the system from its deployment, so they are withheld there.
var conventionalHost = map[string]bool{
	"apt": true, "apt-clean": true, "apt-autoremove": true, "apt-plan": true, "apt-outdated": true,
	"dnf": true, "dnf-clean": true, "dnf-autoremove": true, "dnf-plan": true, "dnf-outdated": true,
	"pacman": true, "pacman-cache": true, "pacman-orphans": true, "pacman-outdated": true, "arch-review": true,
	"yay": true, "paru": true, "pamac": true, "pamac-outdated": true,
	"zypper": true, "zypper-dup": true, "zypper-clean": true, "zypper-outdated": true,
	"apk": true, "apk-outdated": true, "emerge": true, "emerge-outdated": true, "xbps": true, "xbps-outdated": true,
}

// hostUpdates install packages into the running root: they get the
// filesystem preflight.
var hostUpdates = map[string]bool{"apt": true, "dnf": true, "pacman": true, "zypper": true, "zypper-dup": true, "apk": true, "emerge": true, "xbps": true}

var deploymentTools = map[string]bool{"bootc": true, "rpm-ostree": true, "transactional-update": true}

func linuxPolicy(s Step) Step {
	if conventionalHost[s.ID] || deploymentTools[s.ID] {
		prior := s.Detect
		id := s.ID
		allowed := func() bool {
			manager := deploymentManager()
			if deploymentTools[id] {
				return manager == id
			}
			return manager == ""
		}
		s.Detect = func() bool { return allowed() && (prior == nil || prior()) }
		// Some callers resolve explicit IDs without checking Available.
		if !allowed() {
			s.Command = "echo 'Host update delegated to the native deployment manager' >&2; exit 1"
		} else if hostUpdates[s.ID] {
			s.Command = hostPreflight + s.Command
		}
	}
	switch s.ID {
	case "deployment":
		s.Command = deploymentCommand(deploymentManager())
	case "linux-health":
		if deploymentManager() != "" {
			// A read-only root is how image-based systems are meant to run.
			s.Command = strings.Replace(s.Command, rootReadOnly, "echo 'Read-only root expected on an image-based system'\n", 1)
		}
	case "nix":
		s.Command = `if [ -f "$HOME/.nix-profile/manifest.json" ]; then echo 'Flake profile requires native review' >&2; exit 1; fi; ` + s.Command
	}
	// Health and deployment only mention sudo in advice; they run unprivileged.
	if s.OS == linux && s.ID != "linux-health" && s.ID != "deployment" && strings.Contains(s.Command, "sudo ") {
		s.Command = hostGuard + strings.ReplaceAll(s.Command, "sudo ", "sudo -n ")
	}
	switch s.ID {
	case "yay", "paru", "pamac", "firmware", "snap", "apt-autoremove", "dnf-autoremove", "pacman-orphans":
		s.Category = Check
	case "snap-old", "transactional-update", "bootc", "rpm-ostree", "zypper", "zypper-dup", "pacman":
		s.AlwaysConfirm = true
	}
	return s
}

func deploymentCommand(manager string) string {
	switch manager {
	case "bootc":
		return "uname -r && bootc status && echo '" + deploymentHelp + " Return with: sudo bootc rollback'"
	case "rpm-ostree":
		if !hasBin("rpm-ostree") {
			return "uname -r && ostree admin status && echo '" + deploymentHelp + " Return by choosing the previous entry at boot'"
		}
		return "uname -r && rpm-ostree status && echo '" + deploymentHelp + " Return with: sudo rpm-ostree rollback'"
	case "transactional-update":
		return "uname -r && { snapper list || echo 'Snapshot list needs root: sudo snapper list'; }; echo 'The newest snapshot becomes active at the next reboot; after it, check uname -r and snapper list. Return with: sudo transactional-update rollback'"
	case "native":
		return nativeDeployment
	}
	return deploymentStatus
}

const deploymentHelp = "The booted entry is active; a staged entry applies at the next reboot. After it, compare uname -r and the status again."

const nativeDeployment = `uname -r; if command -v nixos-rebuild >/dev/null; then nixos-rebuild list-generations 2>/dev/null || ls -1d /nix/var/nix/profiles/system-*-link; echo 'NixOS: rebuild from your configuration or flake. Return with: sudo nixos-rebuild switch --rollback, or the previous generation at boot'; elif grep -qi steamos /etc/os-release 2>/dev/null; then echo 'SteamOS: updates are delegated to the system updater. The previous image stays selectable from the boot menu'; else echo 'Check deployments in the native system updater'; fi`

// hostGuard stops host operations in containers, WSL and chroots. Without
// systemd-detect-virt an unprivileged user cannot read PID 1's root, so the
// check is repeated through non-interactive sudo, which fails fast instead of
// prompting.
const hostGuard = `if [ -e /.dockerenv ] || [ -e /run/.containerenv ] || [ -n "${container:-}" ] || [ -n "${WSL_INTEROP:-}" ] || grep -qi microsoft /proc/sys/kernel/osrelease 2>/dev/null || ! { [ / -ef /proc/1/root/. ] || sudo -n test / -ef /proc/1/root/. 2>/dev/null || { command -v systemd-detect-virt >/dev/null && { systemd-detect-virt --chroot; [ "$?" -eq 1 ]; }; }; }; then echo 'Host operation unavailable in isolated or unverifiable session' >&2; exit 1; fi; `

// hostPreflight refuses a package transaction on a root that cannot take it:
// read-only, out of inodes, or a separate /boot too small for a new kernel.
// File systems that report no inode table (btrfs) pass.
const hostPreflight = `awk '$2=="/" {o=$4} END {exit (o ~ /(^|,)ro(,|$)/)}' /proc/mounts || { echo 'Root filesystem is read-only or unreadable: fix it before updating' >&2; exit 1; }; ` +
	`df -Pi / | awk 'NR>1 && $2+0>0 && $4+0==0 {exit 1}' || { echo 'No free inodes on /: free inodes before updating' >&2; exit 1; }; ` +
	`if [ -d /boot ]; then df -Pk /boot | awk 'NR>1 && $NF=="/boot" && $4+0<65536 {exit 1}' || { echo 'Less than 64 MiB free on /boot: remove old kernels before updating' >&2; exit 1; }; fi; `

const dnfQuery = `dnf check-update || { rc=$?; case "$rc" in 100) echo 'Updates available (dnf exit 100)' >&2 ;; *) exit "$rc" ;; esac; }`
const pacmanQuery = `pacman -Q >/dev/null || exit $?; result=$(pacman -Qu 2>&1) && { printf '%s\n' "$result"; exit 0; }; rc=$?; if [ "$rc" -eq 1 ] && [ -z "$result" ]; then exit 0; fi; printf '%s\n' "$result" >&2; exit "$rc"`
const aptPreflight = `{ dpkg --audit && echo OMEGA_AUDIT_OK; } | awk '/^OMEGA_AUDIT_OK$/ {ok=1; next} NF {print; dirty=1} END {exit (!ok || dirty)}' && { pgrep -f '[/]unattended-upgrade( |$)' >/dev/null && { echo 'unattended-upgrades active' >&2; exit 1; }; test "$?" -eq 1; }`
const aptPlan = aptPreflight + ` && echo 'Held packages' && apt-mark showhold && echo 'Indexes older than 24h' && find /var/lib/apt/lists -type f -name '*Packages*' -mtime +0 -print && apt-get -s upgrade && echo 'Including phased updates (simulation only)' && apt-get -s -o APT::Get::Always-Include-Phased-Updates=true upgrade`
const dnfPlan = `dnf --version || exit $?; dnf repolist --all || exit $?; if command -v subscription-manager >/dev/null; then subscription-manager status; fi; echo 'Exclusions'; grep -EH '^[[:space:]]*(exclude|excludepkgs|includepkgs)' /etc/dnf/dnf.conf /etc/yum.repos.d/*.repo 2>/dev/null; if dnf --version | grep -qi dnf5; then dnf advisory list --security; else dnf updateinfo list --security; fi || exit $?; ` + kernelCheck
const kernelCheck = `running=$(uname -r); echo "Running kernel $running"; latest=$(rpm -q --last kernel-core 2>/dev/null || rpm -q --last kernel) || { echo 'Installed kernel unknown'; exit 0; }; latest=$(printf '%s\n' "$latest" | awk 'NR==1 {print $1}'); echo "Newest installed $latest"; case "$latest" in *"$running") echo 'Running the newest installed kernel' ;; *) echo 'Restart pending: the newest installed kernel is not running' ;; esac`
const archReview = `echo 'Before a full upgrade check https://archlinux.org/news/ and your distribution advisories'; if command -v informant >/dev/null; then informant list; fi; find /etc -type f \( -name '*.pacnew' -o -name '*.pacsave' \) -print`
const suseReview = `zypper --non-interactive repos -d && { if command -v snapper >/dev/null; then snapper list; else echo 'Snapper unavailable'; fi; }`
const suseUpdate = `sudo zypper --non-interactive refresh && sudo zypper --non-interactive update --dry-run --no-allow-vendor-change && sudo zypper --non-interactive update --no-allow-vendor-change`
const suseDup = `sudo zypper --non-interactive refresh && sudo zypper --non-interactive dist-upgrade --dry-run --no-allow-vendor-change && sudo zypper --non-interactive dist-upgrade --no-allow-vendor-change`
const deploymentStatus = "uname -r && echo 'Check deployments in the native system updater'"
const nixReview = `if [ -f /etc/nixos/flake.nix ]; then echo 'NixOS flake: /etc/nixos/flake.nix'; fi; if command -v home-manager >/dev/null; then home-manager generations; fi; if [ -f "$HOME/.nix-profile/manifest.json" ]; then nix profile list; else nix-env --list-generations; fi`
const firmwareReview = `echo 'Pending manual device selection, power check and separate download/install approval'; fwupdmgr get-devices && fwupdmgr get-updates`

// Apps list the runtime each one uses; the runtime list shows what is installed.
const flatpakUser = "flatpak --user remotes && flatpak --user list --app --columns=application,runtime && flatpak --user list --runtime --columns=application,branch,origin && flatpak --user remote-ls --updates"
const flatpakSystem = "flatpak --system remotes && flatpak --system list --app --columns=application,runtime && flatpak --system list --runtime --columns=application,branch,origin && flatpak --system remote-ls --updates"

// journalVacuum keeps a copy of the last month's errors before trimming the
// journal; the last two weeks stay in the journal regardless.
const journalVacuum = `{ mkdir -p "${XDG_STATE_HOME:-$HOME/.local/state}/omega" && journalctl -p err --since=-30d --no-pager > "${XDG_STATE_HOME:-$HOME/.local/state}/omega/journal-errors-$(date +%Y%m%d).log" && echo 'Recent errors kept in the omega state folder'; } || echo 'Could not export recent errors; the last two weeks stay in the journal' >&2; sudo journalctl --vacuum-time=2weeks`

// Retain the newest disabled revision per snap in addition to its active one.
const snapCandidates = `{ env LC_ALL=C snap list --all && echo OMEGA_COMPLETE; } | awk '/^OMEGA_COMPLETE$/ {complete=1; next} NR>1 && $3~/^[0-9]+$/ && $1~/^[a-z0-9_-]+$/ {
 if ($NF ~ /(^|,)disabled(,|$)/) {name[++n]=$1; rev[n]=$3; if ($3+0>keep[$1]) keep[$1]=$3+0}
 else active[$1]=1
} END {if(!complete){print "!failure"; exit} for(i=1;i<=n;i++) if(active[name[i]] && rev[i]+0<keep[name[i]]) print name[i],rev[i]; print "!complete"}' | { while read -r name rev; do
`
const snapSize = ` case "$name" in "!complete") exit 0;; "!failure") exit 1;; esac
 du -h "/var/lib/snapd/snaps/${name}_${rev}.snap" || exit $?
`

// The preview has no privileged command, so it may keep a running total.
const snapSpace = ` case "$name" in "!complete") echo "Recoverable: ${total:-0} KiB (newest previous revision kept per snap)"; exit 0;; "!failure") exit 1;; esac
 size=$(du -k "/var/lib/snapd/snaps/${name}_${rev}.snap") || exit $?; size=${size%%[!0-9]*}; total=$(( ${total:-0} + ${size:-0} )); echo "$name revision $rev: ${size:-0} KiB"
`
const snapEnd = `done; exit 1; }`
const snapPreview = snapCandidates + snapSpace + snapEnd
const snapPrune = snapCandidates + snapSize + ` sudo snap remove "$name" --revision="$rev" || exit $?
` + snapEnd

// rootReadOnly is replaced on image-based roots, where it is the norm.
const rootReadOnly = `awk '$2=="/" {o=$4} END {exit (o ~ /(^|,)ro(,|$)/)}' /proc/mounts 2>/dev/null || note 1 'Root filesystem is read-only: check the disk before updating or cleaning'
`

// linuxHealth measures what blocks maintenance, prints the limits of this
// session, and ends with the order to intervene in. Recent errors are only
// read, never trimmed.
const linuxHealth = `issues=''
note() { issues="$issues
$1 $2"; echo "! $2"; }
echo '== Filesystems'
df -Pk / || exit $?
` + rootReadOnly + `inodes=$(df -Pi / 2>/dev/null) && {
 printf '%s\n' "$inodes"
 printf '%s\n' "$inodes" | awk 'NR>1 && $2+0>0 && $4+0==0 {exit 1}' || note 2 'Inodes exhausted on /: remove small files (caches, spools) first; free bytes do not help'
} || echo 'Inode count unavailable'
if [ -d /boot ]; then df -Pk /boot | awk 'NR>1 && $NF=="/boot" {print; if ($5+0>=90) exit 1}' || note 3 'Boot partition above 90%: remove old kernels before the next kernel update'; fi
if command -v findmnt >/dev/null; then findmnt -rn -o TARGET,OPTIONS | awk '$2 ~ /(^|,)ro(,|$)/ {print "Read-only", $1}'; fi
echo '== Session'
[ -n "${SSH_CONNECTION:-}" ] && echo 'SSH session: privileged steps never prompt; without cached or passwordless rights they stop'
[ -n "${DBUS_SESSION_BUS_ADDRESS:-}" ] || [ -S "${XDG_RUNTIME_DIR:-/nonexistent}/bus" ] || echo 'Limited: no session bus; user timers and notifications unavailable'
{ [ -e /.dockerenv ] || [ -e /run/.containerenv ] || [ -n "${container:-}" ]; } && echo 'Limited: container; host updates are skipped'
[ / -ef /proc/1/root/. ] || echo 'Limited: chroot or unreadable PID 1 root; host updates need verification'
grep -qi microsoft /proc/sys/kernel/osrelease 2>/dev/null && echo 'Limited: WSL; the Windows host is out of scope'
echo '== Services'
if [ -d /run/systemd/system ] && command -v systemctl >/dev/null; then
 echo 'systemd'
 systemctl --user show-environment >/dev/null 2>&1 || echo 'Limited: no systemd user manager; scheduling unavailable in this session'
 failed=$(systemctl --failed --no-legend --plain --no-pager 2>/dev/null)
 [ -z "$failed" ] || { printf '%s\n' "$failed"; note 4 'Failed units: read their logs before restarting or cleaning'; }
 journalctl --disk-usage
 echo 'Recent errors (kept; read them before vacuuming the journal)'
 journalctl -p err -b -n 30 --no-pager
 journalctl -p err -b -1 -n 10 --no-pager 2>/dev/null
elif command -v rc-status >/dev/null; then
 echo 'OpenRC: scheduling needs cron'
 crashed=$(rc-status --crashed 2>/dev/null)
 [ -z "$crashed" ] || { printf '%s\n' "$crashed"; note 4 'Crashed services: read their logs before restarting or cleaning'; }
elif command -v sv >/dev/null; then
 echo 'runit: scheduling needs cron'
 for d in /var/service /etc/service /service; do [ -d "$d" ] && { sv status "$d"/* 2>/dev/null; break; }; done
else
 echo 'Limited: service manager unavailable; service checks and scheduling skipped'
fi
[ -r /var/log/messages ] && [ ! -d /run/systemd/system ] && { echo 'Recent log lines (kept)'; tail -n 20 /var/log/messages; }
echo '== Outdated libraries'
if command -v needrestart >/dev/null; then needrestart -b -r l
elif command -v needs-restarting >/dev/null; then needs-restarting -s
elif command -v dnf >/dev/null && dnf --version 2>/dev/null | grep -qi dnf5; then dnf needs-restarting -s
else echo 'Library check unavailable'; fi
echo '== Suggested order'
if [ -n "$issues" ]; then
 printf '%s\n' "$issues" | sort -n | awk 'NF {sub(/^[0-9]+ /, ""); print ++n ". " $0} END {print n+1 ". Updates, then cleaning"}'
else
 echo '1. Updates, then cleaning: nothing blocks them'
fi
exit 0`
