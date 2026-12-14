// Package steps is omega's catalogue of maintenance steps: the native
// equivalents of topgrade's updaters and Mole's cleaners, plus both tools as
// optional backends. Steps that only make sense on one operating system say
// so, and the catalogue a machine sees (All) holds only the ones for it.
package steps

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/safety"
	"github.com/lcajigasm/omega/internal/trash"
)

// Categories.
const (
	Update  = "update"
	Clean   = "clean"
	Check   = "check"
	Backend = "backend"
)

// Step is a single maintenance action.
type Step struct {
	ID          string
	Name        string
	Category    string
	Description string
	Command     string
	Risk        safety.Risk
	Requires    string // binary that must be on PATH
	// AlwaysConfirm makes the user approve this step every time, even with --yes.
	AlwaysConfirm bool
	// Install is how to get the tool when it is missing, offered to the user.
	Install string
	Detect  func() bool // optional extra detection
	// unix, when set, writes the step's command for a POSIX system; Command
	// is then the Windows one.
	unix func(goos string) string
	// OS is "darwin", "linux" or "windows" for a step that exists only there; empty for
	// a step that works wherever its tool is installed. Two steps may share
	// an id when each belongs to a different system (disk, trash).
	OS string
}

func manualTrashOnly() bool { return false }

// Available reports whether the step can run on this machine.
func (s Step) Available() bool {
	if s.Requires != "" && !hasBin(s.Requires) {
		return false
	}
	return s.Detect == nil || s.Detect()
}

const (
	mac     = "darwin"
	linux   = "linux"
	windows = "windows"
)

// unixOnly are the steps without an operating system of their own whose
// command is written for a POSIX shell or whose tool does not exist on
// Windows. They are left out of the Windows catalogue.
var unixOnly = map[string]bool{
	"brew-outdated": true, "brew-doctor": true, "brew": true, "brew-cleanup": true, "brew-autoremove": true,
	"dev-artifacts": true, "shell-startup": true, "tmux-plugins": true, "omz": true, "asdf": true,
	"gradle-cache": true, "nix": true, "home-manager": true, "macports": true, "tlmgr": true,
}

// Commands of the Windows steps, in PowerShell. They run in Windows
// PowerShell 5.1 as well as PowerShell 7, so no && and no ternaries.
const (
	winDisk = "Get-Volume | Where-Object { $_.DriveLetter } | Sort-Object DriveLetter | " +
		"Format-Table DriveLetter, FileSystemLabel, @{n='SizeGB';e={[math]::Round($_.Size/1GB,1)}}, @{n='FreeGB';e={[math]::Round($_.SizeRemaining/1GB,1)}} -AutoSize | Out-String -Width 120; " +
		"foreach ($d in @($env:TEMP, \"$env:LOCALAPPDATA\\Temp\", \"$env:SystemRoot\\Temp\", \"$env:SystemRoot\\SoftwareDistribution\\Download\") | Select-Object -Unique) { " +
		"if (Test-Path $d) { $s = (Get-ChildItem $d -Recurse -Force -ErrorAction SilentlyContinue | Measure-Object Length -Sum).Sum; '{0,8:N2} GB  {1}' -f ($s/1GB), $d } }"
	winLogs = "'== Errors in the last 7 days (count, source)'; " +
		"Get-WinEvent -FilterHashtable @{LogName='System','Application'; Level=1,2; StartTime=(Get-Date).AddDays(-7)} -MaxEvents 2000 -ErrorAction SilentlyContinue | " +
		"Group-Object ProviderName | Sort-Object Count -Descending | Select-Object -First 15 Count, Name | Format-Table -AutoSize | Out-String -Width 120; " +
		"'== Services set to start automatically that are not running'; " +
		"Get-CimInstance Win32_Service -Filter \"StartMode='Auto' AND State<>'Running'\" | Select-Object -First 15 Name, State, ExitCode | Format-Table -AutoSize | Out-String -Width 120; " +
		"'== Application crashes in the last 7 days'; " +
		"Get-WinEvent -FilterHashtable @{LogName='Application'; ProviderName='Application Error'; StartTime=(Get-Date).AddDays(-7)} -MaxEvents 200 -ErrorAction SilentlyContinue | " +
		"ForEach-Object { $_.Properties[0].Value } | Group-Object | Sort-Object Count -Descending | Select-Object -First 10 Count, Name | Format-Table -AutoSize | Out-String -Width 120"
	winHealth = "'== Last start'; (Get-CimInstance Win32_OperatingSystem).LastBootUpTime; " +
		"'== Restart pending'; " +
		"(Test-Path 'HKLM:\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Component Based Servicing\\RebootPending') -or " +
		"(Test-Path 'HKLM:\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\WindowsUpdate\\Auto Update\\RebootRequired'); " +
		"'== Disks'; Get-PhysicalDisk | Select-Object FriendlyName, MediaType, HealthStatus, OperationalStatus | Format-Table -AutoSize | Out-String -Width 120; " +
		"'== Memory (GB)'; Get-CimInstance Win32_OperatingSystem | " +
		"Select-Object @{n='Total';e={[math]::Round($_.TotalVisibleMemorySize/1MB,1)}}, @{n='Free';e={[math]::Round($_.FreePhysicalMemory/1MB,1)}} | Format-Table -AutoSize | Out-String -Width 120; " +
		"'== Battery'; Get-CimInstance Win32_Battery -ErrorAction SilentlyContinue | Select-Object EstimatedChargeRemaining, BatteryStatus | Format-Table -AutoSize | Out-String -Width 120"
	winSecurity = "'== Microsoft Defender'; Get-MpComputerStatus -ErrorAction SilentlyContinue | " +
		"Select-Object AntivirusEnabled, RealTimeProtectionEnabled, AntivirusSignatureLastUpdated | Format-List | Out-String -Width 120; " +
		"'== Firewall profiles'; Get-NetFirewallProfile -ErrorAction SilentlyContinue | Select-Object Name, Enabled | Format-Table -AutoSize | Out-String -Width 120; " +
		"'== Drive encryption (needs an elevated terminal)'; Get-BitLockerVolume -ErrorAction SilentlyContinue | " +
		"Select-Object MountPoint, VolumeStatus, ProtectionStatus | Format-Table -AutoSize | Out-String -Width 120; " +
		"'== User Account Control'; (Get-ItemProperty 'HKLM:\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Policies\\System' -ErrorAction SilentlyContinue).EnableLUA"
	// Only when TEMP names a folder: with the variable unset Get-ChildItem
	// would list the folder the command runs in, and that would be emptied.
	// Links to other folders are removed as links, not followed.
	winTemp = trash.WindowsTemp
)

// Seams the tests replace.
var (
	hasBin    = runner.Has
	osRelease = func() string {
		data, _ := os.ReadFile("/etc/os-release")
		return string(data)
	}
)

// aptGet is apt-get for a run nobody watches: with stdin closed, a question
// about a changed configuration file would stop dpkg half-way and leave
// packages unconfigured. The options keep the file the machine has (or the
// package's default when it was never edited) instead of asking.
const aptGet = "sudo DEBIAN_FRONTEND=noninteractive apt-get -y -o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold"

// backupTools is a read-only status line for restic and borg. It does not
// open a repository (that would need a password or a repo URL).
const backupTools = `echo '== Backups (restic, borg)'; command -v restic >/dev/null && restic version 2>/dev/null | head -1 || echo 'restic: not installed'; command -v borg >/dev/null && borg --version 2>/dev/null | head -1 || echo 'borg: not installed'`

// rollingSUSE reports openSUSE Tumbleweed and its relatives, which are
// upgraded with `zypper dup`; the other SUSE systems use `zypper update`.
func rollingSUSE() bool {
	rel := strings.ToLower(osRelease())
	return strings.Contains(rel, "tumbleweed") || strings.Contains(rel, "slowroll")
}

func notRollingSUSE() bool { return !rollingSUSE() }

func dirExists(rel string) func() bool {
	return func() bool {
		home, _ := os.UserHomeDir()
		fi, err := os.Stat(filepath.Join(home, rel))
		return err == nil && fi.IsDir()
	}
}

// selfManaged reports whether a tool was installed by its own installer and
// not by Homebrew or the system's package manager: only then does its
// self-update command work.
func selfManaged(bin string) func() bool {
	return func() bool {
		p, err := exec.LookPath(bin)
		if err != nil {
			return false
		}
		if r, err := filepath.EvalSymlinks(p); err == nil {
			p = r
		}
		for _, managed := range []string{"/Cellar/", "/Caskroom/", "/homebrew/", "/.linuxbrew/", "/snap/"} {
			if strings.Contains(p, managed) {
				return false
			}
		}
		return !strings.HasPrefix(p, "/usr/bin/") && !strings.HasPrefix(p, "/bin/")
	}
}

// All is the step catalogue of this machine's operating system, in the order
// omega runs them.
var All = For(runtime.GOOS)

// For returns the catalogue of an operating system: the steps that work
// anywhere plus the ones of that system.
func For(goos string) []Step {
	var out []Step
	for _, s := range catalog {
		if s.OS != "" && s.OS != goos {
			continue
		}
		if goos == windows && s.OS == "" && unixOnly[s.ID] {
			continue
		}
		if goos == linux {
			s = linuxPolicy(s)
			if cmd, ok := linuxInstall[s.ID]; ok {
				s.Install = cmd
			}
		}
		if s.unix != nil && goos != windows {
			s.Command = s.unix(goos)
		}
		out = append(out, s)
	}
	return out
}

// Categories is the order the categories are listed in.
var Categories = []string{Check, Update, Clean, Backend}

// Grouped returns the steps with each category together, in Categories
// order, keeping the catalogue's order inside a category. The catalogue
// itself is in running order, where a check can sit next to the cleanup it
// belongs to (docker-df before the Docker prunes).
func Grouped(list []Step) []Step {
	out := make([]Step, 0, len(list))
	for _, cat := range Categories {
		for _, s := range list {
			if s.Category == cat {
				out = append(out, s)
			}
		}
	}
	return out
}

// Known reports whether an id names a step on any operating system, so a
// configuration shared between machines can skip steps this one lacks.
func Known(id string) bool {
	for _, s := range catalog {
		if s.ID == id {
			return true
		}
	}
	return false
}

// linuxInstall replaces the Homebrew install commands of optional tools.
// Docker has none: its packages differ per distribution.
var linuxInstall = map[string]string{
	"go-bins":            "go install github.com/nao1215/gup@latest",
	"topgrade-preview":   "cargo install topgrade",
	"topgrade":           "cargo install topgrade",
	"docker-df":          "",
	"docker-start":       "",
	"docker-containers":  "",
	"docker-images":      "",
	"docker-images-all":  "",
	"docker-build-cache": "",
	"docker-volumes":     "",
	"docker":             "",
}

// catalog is every step omega knows, for every operating system.
var catalog = []Step{
	// Checks (read-only).
	{OS: mac, ID: "disk", Name: "Disk space", Category: Check, Command: "df -h / && du -sh ~/Library/Caches ~/Library/Logs ~/.Trash 2>/dev/null; true", Risk: safety.Safe,
		Description: "Free space and size of caches, logs and Trash"},
	{ID: "brew-outdated", Name: "Outdated Homebrew packages", Category: Check, Command: "brew outdated --verbose", Risk: safety.Safe, Requires: "brew"},
	{ID: "brew-doctor", Name: "brew doctor", Category: Check, Risk: safety.Safe, Requires: "brew",
		Description: "Warnings only (a deprecated formula, an unlinked keg) are advice, not a failure",
		// brew doctor exits with 1 for any warning; that is not a failed step.
		Command: `brew doctor; rc=$?; if [ $rc -eq 1 ]; then echo "(brew doctor found warnings: they are advice, not a failure)"; rc=0; fi; (exit $rc)`},
	{OS: mac, ID: "macos-check", Name: "macOS updates", Category: Check, Command: "softwareupdate --list", Risk: safety.Safe},

	{OS: linux, ID: "linux-health", Name: "Linux session, filesystems and services", Category: Check, Risk: safety.Dangerous, Command: linuxHealth},
	{OS: linux, ID: "apt-plan", Name: "APT readiness, holds and simulation", Category: Check, Risk: safety.Dangerous, Requires: "apt-get", Command: aptPlan},
	{OS: linux, ID: "dnf-plan", Name: "DNF repositories, security and kernels", Category: Check, Risk: safety.Dangerous, Requires: "dnf", Command: dnfPlan},
	{OS: linux, ID: "arch-review", Name: "Arch news and pending configuration", Category: Check, Risk: safety.Dangerous, Requires: "pacman", Command: archReview},
	{OS: linux, ID: "suse-review", Name: "SUSE repositories and snapshots", Category: Check, Risk: safety.Dangerous, Requires: "zypper", Command: suseReview},
	{OS: linux, ID: "deployment", Name: "Current and staged deployment", Category: Check, Risk: safety.Dangerous, Detect: hasDeployment, Command: deploymentStatus},
	{OS: linux, ID: "transactional-update", Name: "Stage MicroOS update", Category: Update, Risk: safety.Dangerous, Requires: "transactional-update", Command: "sudo transactional-update --non-interactive dup",
		Description: "Needs sudo. Builds a new snapshot; it becomes active at the next reboot. Return with transactional-update rollback"},
	{OS: linux, ID: "apk-outdated", Name: "Alpine upgrade simulation", Category: Check, Risk: safety.Dangerous, Requires: "apk", Command: "apk --simulate upgrade"},
	{OS: linux, ID: "nix-review", Name: "Nix profiles and generations", Category: Check, Risk: safety.Dangerous, Requires: "nix-env", Command: nixReview},
	{OS: linux, ID: "flatpak-system-outdated", Name: "System Flatpak apps and runtimes", Category: Check, Risk: safety.Dangerous, Requires: "flatpak", Command: flatpakSystem},
	{OS: linux, ID: "flatpak-system", Name: "System Flatpak apps", Category: Update, Risk: safety.Dangerous, Requires: "flatpak", Command: "flatpak --system update --noninteractive"},
	{OS: linux, ID: "disk", Name: "Disk space", Category: Check, Risk: safety.Safe,
		Command:     "df -h / && du -sh ~/.cache ~/.local/share/Trash /var/cache /var/log 2>/dev/null; true",
		Description: "Free space and size of caches, logs and Trash"},
	{OS: linux, ID: "apt-outdated", Name: "Outdated apt packages", Category: Check, Command: "apt list --upgradable 2>/dev/null", Risk: safety.Safe, Requires: "apt-get",
		Description: "From the package lists as last refreshed; the apt step refreshes them"},
	{OS: linux, ID: "dnf-outdated", Name: "Outdated dnf packages", Category: Check, Command: dnfQuery, Risk: safety.Dangerous, Requires: "dnf"},
	{OS: linux, ID: "pacman-outdated", Name: "Outdated pacman packages", Category: Check, Command: pacmanQuery, Risk: safety.Dangerous, Requires: "pacman",
		Description: "From the package database as last synchronised; the pacman step synchronises it"},
	{OS: linux, ID: "zypper-outdated", Name: "Outdated zypper packages", Category: Check, Command: "zypper --non-interactive list-updates", Risk: safety.Safe, Requires: "zypper"},
	{OS: linux, ID: "flatpak-outdated", Name: "Outdated Flatpak apps", Category: Check, Command: flatpakUser, Risk: safety.Dangerous, Requires: "flatpak"},
	{OS: linux, ID: "snap-space", Name: "Recoverable Snap space", Category: Check, Command: snapPreview, Risk: safety.Dangerous, Requires: "snap"},
	{OS: linux, ID: "snap-outdated", Name: "Outdated snaps", Category: Check, Command: "snap refresh --list", Risk: safety.Safe, Requires: "snap"},
	{OS: linux, ID: "emerge-outdated", Name: "Outdated Portage packages", Category: Check, Command: "emerge -puDN @world", Risk: safety.Safe, Requires: "emerge",
		Description: "Pretend merge of @world; sync the Portage tree before trusting the list"},
	{OS: linux, ID: "xbps-outdated", Name: "Outdated XBPS packages", Category: Check, Command: "xbps-install -un", Risk: safety.Safe, Requires: "xbps-install"},
	{OS: linux, ID: "pamac-outdated", Name: "Outdated pamac packages", Category: Check, Command: "pamac checkupdates -a", Risk: safety.Safe, Requires: "pamac",
		Description: "Official repos and AUR when pamac is configured for them"},
	{OS: linux, ID: "journal-size", Name: "Journal size", Category: Check, Command: "journalctl --disk-usage", Risk: safety.Safe, Requires: "journalctl",
		Description: "Space the systemd journal takes"},
	{OS: linux, ID: "system-logs", Name: "System logs review", Category: Check, Risk: safety.Safe, Requires: "journalctl",
		Description: "Units that failed, what logs errors since boot, core dumps and log sizes",
		Command: `echo '== Failed system units'; systemctl --failed --no-pager --no-legend | head -15; ` +
			`echo '== Failed user units'; systemctl --user --failed --no-pager --no-legend 2>/dev/null | head -15; ` +
			`echo '== Errors since boot (count, source)'; journalctl -b -p err -q --no-pager -o short 2>/dev/null | awk '{print $5}' | sed 's/\[.*//; s/:$//' | sort | uniq -c | sort -rn | head -10; ` +
			`echo '== Core dumps, last 7 days'; coredumpctl list --since -7d --no-pager 2>/dev/null | tail -10; ` +
			`echo '== Journal and log sizes'; journalctl --disk-usage 2>/dev/null; du -sh /var/log 2>/dev/null; true`},

	{OS: mac, ID: "system-logs", Name: "System logs review", Category: Check, Risk: safety.Safe, Requires: "launchctl",
		Description: "Crash reports, launch agents that keep failing, sleep blockers, processes logging faults and log sizes",
		Command: `echo '== Crash reports, last 7 days (count, process)'; ` +
			`find ~/Library/Logs/DiagnosticReports /Library/Logs/DiagnosticReports -type f -mtime -7 2>/dev/null | sed -E 's#.*/##; s/[-_][0-9]{4}-.*//' | sort | uniq -c | sort -rn | head -10; ` +
			`echo '== Launch agents that are not running and last exited with an error'; launchctl list | awk 'NR>1 && $1 == "-" && $2 != "0"' | head -15; ` +
			`echo '== Sleep blockers'; pmset -g assertions | grep -E 'Prevent(User)?Idle(System|Display)Sleep|PreventSystemSleep' | grep -v ' 0$' | head -10; ` +
			`echo '== Processes logging faults, last 30 min'; /usr/bin/log show --last 30m --style compact --predicate 'messageType == fault' 2>/dev/null | awk 'NR>1 {print $4}' | sed 's/\[.*//' | sort | uniq -c | sort -rn | head -10; ` +
			`echo '== Log folder sizes'; du -sh ~/Library/Logs /Library/Logs /private/var/log 2>/dev/null; true`},

	{OS: linux, ID: "health", Name: "Hardware health", Category: Check, Risk: safety.Safe,
		Description: "Uptime and load, whether a restart is pending, memory and swap, inodes, disks, the battery, and whether restic or borg is installed",
		Command: `echo '== Uptime and load'; uptime; ` +
			`echo '== Restart pending (Debian and Ubuntu say so here)'; cat /var/run/reboot-required /var/run/reboot-required.pkgs 2>/dev/null; ` +
			`echo '== Kernels installed, then the one running (not in the list: restart)'; ls /usr/lib/modules 2>/dev/null; uname -r; ` +
			`echo '== Memory and swap'; free -h; ` +
			`echo '== Inodes'; df -i / /home 2>/dev/null; ` +
			`echo '== Disks'; lsblk -d -o NAME,MODEL,SIZE,ROTA,TRAN 2>/dev/null; ` +
			`echo '== Battery'; cat /sys/class/power_supply/BAT*/capacity /sys/class/power_supply/BAT*/status 2>/dev/null; ` +
			backupTools + `; true`},
	{OS: linux, ID: "security", Name: "Security settings", Category: Check, Risk: safety.Safe,
		Description: "The firewall, automatic security updates, SSH logins and disk encryption",
		Command: `echo '== Firewall (ufw, firewalld, nftables)'; systemctl is-active ufw firewalld nftables 2>/dev/null; ` +
			`echo '== Automatic updates (unattended-upgrades, apt-daily-upgrade, dnf-automatic)'; ` +
			`systemctl is-enabled unattended-upgrades.service apt-daily-upgrade.timer dnf-automatic.timer 2>/dev/null; ` +
			`echo '== SSH server (ssh, sshd)'; systemctl is-active ssh sshd 2>/dev/null; ` +
			`grep -hE '^[[:space:]]*(PermitRootLogin|PasswordAuthentication)' /etc/ssh/sshd_config /etc/ssh/sshd_config.d/*.conf 2>/dev/null; ` +
			`echo '== Encrypted volumes'; lsblk -o NAME,TYPE,FSTYPE 2>/dev/null | grep -i crypt; true`},
	{OS: linux, ID: "firmware-check", Name: "Firmware updates", Category: Check, Risk: safety.Safe, Requires: "fwupdmgr",
		Description: "What fwupd would update on this hardware, from the metadata as last refreshed",
		Command:     "fwupdmgr get-devices && fwupdmgr get-updates"},
	{OS: mac, ID: "health", Name: "Hardware health", Category: Check, Risk: safety.Safe,
		Description: "Uptime and load, SMART, battery cycles/condition, memory pressure, swap, thermals (ioreg when available), Time Machine, restic and borg",
		Command: `echo '== Uptime and load'; uptime; ` +
			`echo '== Disk (SMART)'; diskutil info / | grep -E 'SMART Status|Solid State' | sed 's/^ *//'; ` +
			`echo '== Battery'; system_profiler SPPowerDataType 2>/dev/null | grep -E 'Cycle Count|Condition|Maximum Capacity|State of Charge|Fully Charged|Charging' | sed 's/^ *//'; ` +
			`ioreg -rn AppleSmartBattery 2>/dev/null | grep -E '"CycleCount"|"DesignCapacity"|"MaxCapacity"|"Temperature"' | sed 's/^ *//' | head -20; ` +
			`echo '== Thermals (best-effort; fans only if a sensor exists)'; ` +
			`ioreg -rn AppleSMCIO 2>/dev/null | grep -iE 'temp|fan' | head -10 || echo '(no reliable fan telemetry exposed; omega will not invent RPM)'; ` +
			`echo '== Memory'; memory_pressure -Q 2>/dev/null | tail -1; sysctl -n vm.swapusage; ` +
			`echo '== Time Machine'; tmutil destinationinfo 2>&1 | grep -E 'Name|Kind|No destinations' | sed 's/^ *//'; ` +
			`echo "local snapshots: $(tmutil listlocalsnapshots / 2>/dev/null | grep -c com.apple)"; ` +
			backupTools},
	{OS: mac, ID: "security", Name: "Security settings", Category: Check, Risk: safety.Safe,
		Description: "FileVault, the firewall, Gatekeeper, System Integrity Protection and automatic updates",
		Command: `echo '== FileVault'; diskutil apfs list 2>/dev/null | grep -m1 FileVault | sed 's/^ *//'; ` +
			`echo '== Firewall'; /usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate; ` +
			`echo '== Gatekeeper'; spctl --status; ` +
			`echo '== System Integrity Protection'; csrutil status; ` +
			`echo '== Automatic updates'; softwareupdate --schedule; ` +
			`for k in AutomaticDownload AutomaticallyInstallMacOSUpdates CriticalUpdateInstall; do ` +
			`echo "$k: $(defaults read /Library/Preferences/com.apple.SoftwareUpdate $k 2>/dev/null || echo unset)"; done`},
	{ID: "dev-artifacts", Name: "Stale project build folders", Category: Check, Risk: safety.Safe,
		Description: "node_modules, target, .venv, Pods and similar folders in projects where no file changed for 60 days, largest first (size in KB)",
		Command:     devArtifacts},
	{ID: "shell-startup", Name: "Shell startup time", Category: Check, Risk: safety.Safe, Requires: "zsh",
		Description: "How long an interactive zsh takes to start, three times",
		Command:     `for i in 1 2 3; do /usr/bin/time -p zsh -i -c exit 2>&1 | grep real; done`},

	// Updates (topgrade equivalents).
	{ID: "brew", Name: "Homebrew", Category: Update, Command: brewUpgrade, Risk: safety.Normal, Requires: "brew",
		Description: "Upgrades formulae and casks, when there are at least 10 GB free; casks whose app is gone are left out and named with their fix"},
	{OS: mac, ID: "brew-greedy", Name: "Self-updating casks", Category: Update, Command: brewGreedy, Risk: safety.Dangerous, Requires: "brew",
		Description: "Also casks that update themselves (may quit running apps); needs 10 GB free and leaves out casks whose app is gone"},
	{OS: mac, ID: "mas", Name: "Mac App Store", Category: Update, Command: masUpgrade, Risk: safety.Normal, Requires: "mas", Install: "brew install mas"},
	{ID: "npm", Name: "npm global", Category: Update, Command: "npm update -g", Risk: safety.Normal, Requires: "npm"},
	{ID: "pnpm", Name: "pnpm global", Category: Update, Command: "pnpm update -g", Risk: safety.Normal, Requires: "pnpm", Detect: once(pnpmHasGlobals),
		Description: "Only when pnpm has global packages"},
	{ID: "bun", Name: "Bun", Category: Update, Command: "bun upgrade", Risk: safety.Normal, Requires: "bun"},
	{ID: "pipx", Name: "pipx", Category: Update, Command: "pipx upgrade-all", Risk: safety.Normal, Requires: "pipx"},
	{ID: "uv", Name: "uv tools", Category: Update, Command: "uv tool upgrade --all", Risk: safety.Normal, Requires: "uv", Detect: once(uvHasTools),
		Description: "Only when uv has tools installed"},
	{ID: "rustup", Name: "Rust toolchains", Category: Update, Command: "rustup update", Risk: safety.Normal, Requires: "rustup"},
	{ID: "cargo", Name: "cargo binaries", Category: Update, Command: "cargo install-update -a", Risk: safety.Normal, Requires: "cargo-install-update", Install: "cargo install cargo-update"},
	{ID: "gh-ext", Name: "gh extensions", Category: Update, Command: "gh extension upgrade --all", Risk: safety.Normal, Requires: "gh"},
	{ID: "mise", Name: "mise tools", Category: Update, Command: "mise upgrade", Risk: safety.Normal, Requires: "mise",
		Description: "Upgrades the language versions and tools mise manages, within what each project pins"},
	{ID: "asdf", Name: "asdf plugins", Category: Update, Command: "asdf plugin update --all", Risk: safety.Normal, Requires: "asdf"},
	{ID: "gem", Name: "RubyGems", Category: Update, Command: "gem update", Risk: safety.Normal, Requires: "gem",
		Description: "Only for a Ruby you installed: the one macOS ships needs sudo and is left alone",
		Detect: func() bool {
			p, err := exec.LookPath("gem")
			return err == nil && !strings.HasPrefix(p, "/usr/bin/")
		}},
	{ID: "composer", Name: "Composer global packages", Category: Update, Command: "composer global update", Risk: safety.Normal, Requires: "composer",
		Detect: dirExists(".composer")},
	{ID: "deno", Name: "Deno", Category: Update, Command: "deno upgrade", Risk: safety.Normal, Requires: "deno", Detect: selfManaged("deno")},
	{ID: "poetry", Name: "Poetry", Category: Update, Command: "poetry self update", Risk: safety.Normal, Requires: "poetry", Detect: selfManaged("poetry")},
	{ID: "conda", Name: "conda", Category: Update, Command: "conda update -n base -y conda", Risk: safety.Normal, Requires: "conda"},
	{ID: "go-bins", Name: "Go binaries", Category: Update, Command: "gup update", Risk: safety.Normal, Requires: "gup", Install: "brew install gup",
		Description: "Binaries installed with go install"},
	{ID: "dotnet-tools", Name: ".NET global tools", Category: Update, Command: "dotnet tool update --global --all", Risk: safety.Normal, Requires: "dotnet"},
	{ID: "flutter", Name: "Flutter", Category: Update, Command: "flutter upgrade", Risk: safety.Normal, Requires: "flutter", Detect: selfManaged("flutter")},
	{ID: "vscode-ext", Name: "VS Code extensions", Category: Update, Command: "code --update-extensions", Risk: safety.Normal, Requires: "code"},
	{ID: "claude-code", Name: "Claude Code", Category: Update, Command: "claude update", Risk: safety.Normal, Requires: "claude", Detect: selfManaged("claude")},
	{ID: "tldr", Name: "tldr pages", Category: Update, Command: "tldr --update", Risk: safety.Normal, Requires: "tldr"},
	{ID: "helm-repos", Name: "Helm repositories", Category: Update, Command: "helm repo update", Risk: safety.Normal, Requires: "helm", Detect: once(helmHasRepos),
		Description: "Only when Helm has repositories configured"},
	{ID: "gcloud", Name: "Google Cloud CLI components", Category: Update, Command: "gcloud components update --quiet", Risk: safety.Normal, Requires: "gcloud",
		Detect: selfManaged("gcloud")},
	{ID: "tmux-plugins", Name: "tmux plugins", Category: Update, Command: "~/.tmux/plugins/tpm/bin/update_plugins all", Risk: safety.Normal,
		Detect: dirExists(".tmux/plugins/tpm")},
	{ID: "nvim-plugins", Name: "Neovim plugins (lazy.nvim)", Category: Update, Command: `nvim --headless "+Lazy! sync" +qa`, Risk: safety.Normal, Requires: "nvim",
		Detect: dirExists(".local/share/nvim/lazy")},
	{ID: "omz", Name: "Oh My Zsh", Category: Update, Command: "sh ~/.oh-my-zsh/tools/upgrade.sh", Risk: safety.Dangerous, Detect: dirExists(".oh-my-zsh")},
	{OS: linux, ID: "apt", Name: "apt packages", Category: Update, Risk: safety.Dangerous, Requires: "apt-get",
		Command:     aptPreflight + " && sudo apt-get -o APT::Update::Error-Mode=any update && apt-get -s upgrade && " + aptGet + " --no-remove upgrade",
		Description: "Needs sudo. Refreshes the package lists and upgrades what is installed; never removes a package and keeps your edited configuration files"},
	{OS: linux, ID: "dnf", Name: "dnf packages", Category: Update, Command: "sudo dnf upgrade --refresh -y", Risk: safety.Dangerous, Requires: "dnf",
		Description: "Needs sudo; a new kernel takes effect after a restart"},
	{OS: linux, ID: "pacman", Name: "pacman packages", Category: Update, Command: "sudo pacman -Syu", Risk: safety.Dangerous, Requires: "pacman",
		Description: "Needs sudo. Full system upgrade; read the Arch news first when it has been a while"},
	{OS: linux, ID: "zypper", Name: "zypper packages", Category: Update, Risk: safety.Dangerous, Requires: "zypper", Detect: notRollingSUSE,
		Command:     suseUpdate,
		Description: "Needs sudo"},
	{OS: linux, ID: "zypper-dup", Name: "zypper distribution upgrade", Category: Update, Risk: safety.Dangerous, Requires: "zypper", Detect: rollingSUSE,
		Command:     suseDup,
		Description: "Needs sudo. How openSUSE Tumbleweed is kept up to date"},
	{OS: linux, ID: "flatpak", Name: "Flatpak apps", Category: Update, Command: "flatpak --user update --noninteractive", Risk: safety.Dangerous, Requires: "flatpak"},
	{OS: linux, ID: "snap", Name: "snaps", Category: Update, Command: "snap refresh --time && snap list && snap refresh --list", Risk: safety.Dangerous, Requires: "snap",
		Description: "Review refresh holds and tracking channels. snapd manages refreshes"},
	{OS: linux, ID: "firmware", Name: "Firmware (fwupd)", Category: Update, Risk: safety.Dangerous, Requires: "fwupdmgr",
		Command:     firmwareReview,
		Description: "Review only. Select the device and verify power in the native updater"},
	{ID: "nix", Name: "Nix profile packages", Category: Update, Risk: safety.Dangerous, Requires: "nix-env",
		Command:     "nix-channel --update && nix-env -u",
		Description: "Updates channels and every package in an imperative nix-env profile; flake profiles are left for native review. Partial support"},
	{ID: "home-manager", Name: "home-manager switch", Category: Update, Risk: safety.Dangerous, Requires: "home-manager",
		Command:     "home-manager switch",
		Description: "Rebuilds the home-manager generation from the current flake/configuration. Partial support"},
	{OS: linux, ID: "apk", Name: "apk packages (Alpine)", Category: Update, Risk: safety.Dangerous, Requires: "apk",
		Command:     "sudo apk update && sudo apk upgrade",
		Description: "Needs sudo. Alpine / postmarketOS package upgrade. Partial support until the Linux matrix passes"},
	{OS: linux, ID: "yay", Name: "yay (AUR helper)", Category: Update, Risk: safety.Dangerous, Requires: "yay",
		Command:     yayReview,
		Description: "Preview only. Lists AUR updates, new dependencies, provider changes and PKGBUILDs to read; stops on the running kernel or a changed transaction"},
	{OS: linux, ID: "paru", Name: "paru (AUR helper)", Category: Update, Risk: safety.Dangerous, Requires: "paru",
		Command:     paruReview,
		Description: "Preview only. Lists AUR updates, new dependencies, provider changes and PKGBUILDs to read; stops on the running kernel or a changed transaction"},
	{OS: linux, ID: "pamac", Name: "pamac (Manjaro)", Category: Update, Risk: safety.Dangerous, Requires: "pamac",
		Command:     pamacReview,
		Description: "Preview only. Lists repository and AUR updates, new dependencies, provider changes and build files to read; stops on the running kernel or a changed transaction"},
	{OS: linux, ID: "emerge", Name: "Portage (Gentoo)", Category: Update, Risk: safety.Dangerous, Requires: "emerge",
		Command:     "sudo emerge --update --deep --newuse @world",
		Description: "Needs sudo. Full @world update; read news items when Portage prints them. Partial support until the Linux matrix passes"},
	{OS: linux, ID: "xbps", Name: "XBPS (Void)", Category: Update, Risk: safety.Dangerous, Requires: "xbps-install",
		Command:     "sudo xbps-install -Su",
		Description: "Needs sudo. Syncs the Void repository index and upgrades installed packages. Partial support until the Linux matrix passes"},
	{OS: linux, ID: "bootc", Name: "bootc upgrade (image-based)", Category: Update, Risk: safety.Dangerous, Requires: "bootc",
		Command:     "sudo bootc upgrade",
		Description: "Needs sudo. Stages the next image for Fedora Atomic / bootc systems; reboot to apply. Return with bootc rollback"},
	{OS: linux, ID: "rpm-ostree", Name: "rpm-ostree upgrade", Category: Update, Risk: safety.Dangerous, Requires: "rpm-ostree",
		Command:     "sudo rpm-ostree upgrade",
		Description: "Needs sudo. Stages the next deployment on Fedora Atomic; reboot to apply. Return with rpm-ostree rollback"},
	{ID: "macports", Name: "MacPorts packages", Category: Update, Risk: safety.Dangerous, Requires: "port",
		Command:     "sudo port selfupdate && sudo port upgrade outdated",
		Description: "Needs sudo. MacPorts selfupdate and upgrade of outdated ports"},
	{ID: "tlmgr", Name: "TeX Live packages (tlmgr)", Category: Update, Risk: safety.Normal, Requires: "tlmgr",
		Command:     "tlmgr update --self --all",
		Description: "Updates tlmgr itself and every installed TeX Live package"},
	{OS: mac, ID: "macos", Name: "macOS (softwareupdate)", Category: Check, Command: MacReviewCommand("macos"), Risk: safety.Safe,
		Description: "Review available updates without installing or restarting"},

	// Cleaning (Mole equivalents).
	{ID: "brew-cleanup", Name: "Homebrew cleanup", Category: Clean, Command: "brew cleanup --prune=all", Risk: safety.Dangerous, Requires: "brew",
		Description: "Removes old versions and the download cache"},
	{ID: "brew-autoremove", Name: "Orphaned Homebrew dependencies", Category: Check, Command: brewAutoremove, Risk: safety.Dangerous, Requires: "brew",
		Description: "Preview only. Lists the formulae autoremove would uninstall and their tap; stops on an unknown format or a changed transaction"},
	{ID: "npm-cache", Name: "npm cache", Category: Clean, Command: "npm cache clean --force", Risk: safety.Dangerous, Requires: "npm"},
	{ID: "pnpm-store", Name: "pnpm store", Category: Clean, Command: "pnpm store prune", Risk: safety.Dangerous, Requires: "pnpm"},
	{ID: "pip-cache", Name: "pip cache", Category: Clean, Command: "pip3 cache purge", Risk: safety.Dangerous, Requires: "pip3"},
	{ID: "uv-cache", Name: "uv cache", Category: Clean, Command: "uv cache prune", Risk: safety.Dangerous, Requires: "uv"},
	{ID: "go-cache", Name: "Go build cache", Category: Clean, Command: "go clean -cache", Risk: safety.Dangerous, Requires: "go"},
	{ID: "go-modcache", Name: "Go module cache", Category: Clean, Command: "go clean -modcache", Risk: safety.Dangerous, Requires: "go",
		Description: "Every downloaded module; they are downloaded again on the next build"},
	{ID: "yarn-cache", Name: "Yarn cache", Category: Clean, Command: "yarn cache clean", Risk: safety.Dangerous, Requires: "yarn"},
	{ID: "bun-cache", Name: "Bun cache", Category: Clean, Command: "bun pm cache rm", Risk: safety.Dangerous, Requires: "bun"},
	{ID: "deno-cache", Name: "Deno cache", Category: Clean, Command: "deno clean", Risk: safety.Dangerous, Requires: "deno"},
	{ID: "cargo-cache", Name: "Cargo registry cache", Category: Clean, Command: "cargo cache --autoclean", Risk: safety.Dangerous, Requires: "cargo-cache",
		Install: "cargo install cargo-cache", Description: "Extracted crate sources and old git checkouts; the compressed crates stay"},
	{ID: "gem-cleanup", Name: "Old gem versions", Category: Clean, Command: "gem cleanup", Risk: safety.Dangerous, Requires: "gem",
		Detect: func() bool {
			p, err := exec.LookPath("gem")
			return err == nil && !strings.HasPrefix(p, "/usr/bin/")
		}},
	{ID: "composer-cache", Name: "Composer cache", Category: Clean, Command: "composer clear-cache", Risk: safety.Dangerous, Requires: "composer"},
	{OS: mac, ID: "cocoapods-cache", Name: "CocoaPods cache", Category: Clean, Command: "pod cache clean --all", Risk: safety.Dangerous, Requires: "pod"},
	{ID: "gradle-cache", Name: "Gradle caches", Category: Clean, Command: "rm -rf ~/.gradle/caches/* ~/.gradle/daemon/*", Risk: safety.Dangerous,
		Detect: dirExists(".gradle/caches"), Description: "Downloaded dependencies and build caches; the next build downloads them again"},
	{ID: "conda-clean", Name: "conda caches", Category: Clean, Command: "conda clean --all -y", Risk: safety.Dangerous, Requires: "conda"},
	{ID: "mise-prune", Name: "Unused mise versions", Category: Clean, Command: "mise prune -y", Risk: safety.Dangerous, Requires: "mise",
		Description: "Versions no mise config file refers to any more"},
	{ID: "nuget-cache", Name: "NuGet caches", Category: Clean, Command: "dotnet nuget locals all --clear", Risk: safety.Dangerous, Requires: "dotnet"},
	{ID: "flutter-cache", Name: "Dart pub cache", Category: Clean, Command: "flutter pub cache clean -f", Risk: safety.Dangerous, Requires: "flutter"},
	{ID: "pre-commit-gc", Name: "pre-commit environments", Category: Clean, Command: "pre-commit gc", Risk: safety.Dangerous, Requires: "pre-commit",
		Description: "Hook environments no repository uses any more"},
	{OS: mac, ID: "playwright-cache", Name: "Playwright browsers", Category: Clean, Command: "rm -rf ~/Library/Caches/ms-playwright/*", Risk: safety.Dangerous,
		Detect: dirExists("Library/Caches/ms-playwright"), Description: "Downloaded browsers; `npx playwright install` brings them back"},
	{OS: mac, ID: "ios-device-support", Name: "Xcode device support files", Category: Check, Command: MacReviewCommand("ios-device-support"), Risk: safety.Safe,
		Detect: dirExists("Library/Developer/Xcode/iOS DeviceSupport"), Description: "Review device support files without deleting symbols"},
	{OS: mac, ID: "xcode-derived", Name: "Xcode DerivedData", Category: Check, Command: MacReviewCommand("xcode-derived"), Risk: safety.Safe,
		Detect: dirExists("Library/Developer/Xcode/DerivedData")},
	{OS: mac, ID: "simulators", Name: "Unavailable simulators", Category: Check, Command: MacReviewCommand("simulators"), Risk: safety.Safe, Requires: "xcrun",
		Detect: dirExists("Library/Developer/CoreSimulator")},
	{OS: mac, ID: "docker-df", Name: "Docker disk usage", Category: Check, Risk: safety.Safe, Requires: "docker", Install: "brew install --cask docker",
		Command: "docker system df 2>/dev/null || echo 'Docker is not running; measured the disk image without starting it'; " +
			"du -h ~/Library/Containers/com.docker.docker/Data/vms/0/data/Docker.raw ~/Library/Group\\ Containers/HUAQ24HBR6.dev.orbstack/data/data.img 2>/dev/null; true",
		Description: "Space used by images, containers, volumes and build cache, plus the Docker Desktop or OrbStack disk image (measured without starting Docker)"},
	{OS: mac, ID: "docker-start", Name: "Start Docker runtime", Category: Check, Risk: safety.Dangerous, Requires: "docker", Install: "brew install --cask docker",
		Command: "docker info >/dev/null 2>&1 || { " +
			"if [ \"$(docker context show 2>/dev/null)\" = 'orbstack' ] || { [ -d /Applications/OrbStack.app ] && [ ! -d /Applications/Docker.app ]; }; then open -ga OrbStack; else open -ga Docker; fi && " +
			"for i in $(seq 45); do docker info >/dev/null 2>&1 && exit 0; sleep 2; done; exit 1; }",
		Description: "Starts OrbStack or Docker Desktop (whichever is configured) before Docker operations when the daemon is not running"},
	{OS: mac, ID: "orbstack-switch", Name: "Migrate Docker Desktop → OrbStack (install, copy data, switch, stop Desktop)", Category: Check, Risk: safety.Dangerous, Requires: "brew", AlwaysConfirm: true,
		Command:     "omega docker migrate -y",
		Description: "End-to-end OrbStack migration: assesses implications for other projects, installs/starts OrbStack, runs orb docker migrate, switches docker context, fixes credsStore, stops Docker Desktop. Use omega docker migrate --assess first; add --uninstall-docker after you verify"},
	{OS: mac, ID: "orbstack-assess", Name: "Assess Docker Desktop → OrbStack migration", Category: Check, Risk: safety.Safe, Requires: "docker",
		Command:     "omega docker migrate --assess",
		Description: "Read-only report: Docker Desktop vs OrbStack, inventory, disk, DOCKER_HOST/credsStore, and implications for compose/IDE/Kubernetes before migrating"},
	{ID: "docker-containers", Name: "Docker: stopped containers", Category: Clean, Risk: safety.Dangerous, Requires: "docker", Install: "brew install --cask docker", AlwaysConfirm: true,
		Command: "docker container prune -f"},
	{ID: "docker-images", Name: "Docker: dangling images", Category: Clean, Risk: safety.Dangerous, Requires: "docker", Install: "brew install --cask docker",
		Command: "docker image prune -f", Description: "Untagged layers left behind by rebuilds"},
	{ID: "docker-images-all", Name: "Docker: all unused images", Category: Clean, Risk: safety.Dangerous, Requires: "docker", Install: "brew install --cask docker", AlwaysConfirm: true,
		Command: "docker image prune -a -f", Description: "Every image no container uses; they will be pulled again when needed"},
	{ID: "docker-build-cache", Name: "Docker: build cache", Category: Clean, Risk: safety.Dangerous, Requires: "docker", Install: "brew install --cask docker", AlwaysConfirm: true,
		Command: "docker builder prune -a -f", Description: "Cached build layers; the next builds will be slower"},
	{ID: "docker-volumes", Name: "Docker: unused volumes", Category: Clean, Risk: safety.Dangerous, Requires: "docker", Install: "brew install --cask docker", AlwaysConfirm: true,
		Command: "docker volume prune -a -f", Description: "DELETES DATA: databases and files stored in volumes no container uses"},
	{ID: "docker", Name: "Docker: everything unused except volumes", Category: Clean, Risk: safety.Dangerous, Requires: "docker", Install: "brew install --cask docker", AlwaysConfirm: true,
		Command: "docker system prune -a -f", Description: "Stopped containers, unused networks, unused images and build cache"},
	{OS: linux, ID: "playwright-cache", Name: "Playwright browsers", Category: Clean, Command: "find ~/.cache/ms-playwright -mindepth 1 -delete", Risk: safety.Dangerous,
		Detect: dirExists(".cache/ms-playwright"), Description: "Downloaded browsers; `npx playwright install` brings them back"},
	{OS: linux, ID: "docker-df", Name: "Docker disk usage", Category: Check, Risk: safety.Safe, Requires: "docker",
		Command:     "docker system df 2>/dev/null || echo 'Docker is not running (or this user cannot reach it); nothing to measure without starting it'",
		Description: "Space used by images, containers, volumes and build cache"},
	{OS: linux, ID: "docker-start", Name: "Start Docker", Category: Check, Risk: safety.Dangerous, Requires: "docker",
		Command:     "docker info >/dev/null 2>&1 || sudo systemctl start docker",
		Description: "Needed before any Docker cleanup when the daemon is not running; needs sudo"},
	{OS: linux, ID: "apt-clean", Name: "apt package cache", Category: Clean, Command: "sudo apt-get clean", Risk: safety.Dangerous, Requires: "apt-get",
		Description: "Needs sudo. Downloaded .deb files; apt downloads them again when needed"},
	{OS: linux, ID: "apt-autoremove", Name: "Orphaned apt packages", Category: Clean, Command: aptAutoremoveReview, Risk: safety.Dangerous, Requires: "apt-get",
		Description: "Preview only. Lists removals and their maintainer scripts; stops on the running kernel, an unknown format or a changed transaction"},
	{OS: linux, ID: "dnf-clean", Name: "dnf cache", Category: Clean, Command: "sudo dnf clean all", Risk: safety.Dangerous, Requires: "dnf",
		Description: "Needs sudo. Downloaded packages and repository metadata"},
	{OS: linux, ID: "dnf-autoremove", Name: "Orphaned dnf packages", Category: Clean, Command: dnfAutoremoveReview, Risk: safety.Dangerous, Requires: "dnf",
		Description: "Preview only. Lists removals and their scriptlets; stops on the running kernel, an unknown format or a changed transaction"},
	{OS: linux, ID: "pacman-cache", Name: "pacman package cache", Category: Clean, Risk: safety.Dangerous, Requires: "pacman",
		Command: "if command -v paccache >/dev/null; then sudo paccache -rk2; else sudo pacman -Sc --noconfirm; fi",
		Description: "Needs sudo. With paccache (pacman-contrib) keeps the two newest versions of each package; without it, " +
			"removes the cached packages that are no longer installed"},
	{OS: linux, ID: "pacman-orphans", Name: "Orphaned pacman packages", Category: Clean, Risk: safety.Dangerous, Requires: "pacman",
		Command:     "uname -r && pacman -Qdt",
		Description: "List orphan candidates for manual dependency review"},
	{OS: linux, ID: "zypper-clean", Name: "zypper cache", Category: Clean, Command: "sudo zypper --non-interactive clean --all", Risk: safety.Dangerous, Requires: "zypper",
		Description: "Needs sudo. Downloaded packages and repository metadata"},
	{OS: linux, ID: "flatpak-unused", Name: "Unused Flatpak runtimes", Category: Clean, Command: "flatpak --user uninstall --unused --noninteractive", Risk: safety.Dangerous, Requires: "flatpak",
		Description: "Runtimes no installed app uses any more"},
	{OS: linux, ID: "snap-old", Name: "Old snap revisions", Category: Clean, Risk: safety.Dangerous, Requires: "snap",
		Command:     snapPrune,
		Description: "Needs sudo. The earlier revisions snapd keeps of every snap after an update"},
	{OS: linux, ID: "journal-vacuum", Name: "Old journal entries", Category: Clean, Command: journalVacuum, Risk: safety.Dangerous, Requires: "journalctl",
		Description: "Needs sudo. Saves the last month's errors to omega's state folder, then deletes journal entries older than two weeks"},
	{OS: linux, ID: "thumbnail-cache", Name: "Thumbnail cache", Category: Clean, Command: "find ~/.cache/thumbnails -mindepth 1 -delete", Risk: safety.Dangerous,
		Detect: dirExists(".cache/thumbnails"), Description: "Previews the file manager made; it makes them again when a folder is opened"},
	{OS: linux, ID: "trash", Name: "Trash", Category: Clean, Command: "omega trash", Risk: safety.Dangerous, AlwaysConfirm: true,
		Description: "Use omega trash to review individual items. Bulk emptying is disabled.", Detect: manualTrashOnly},
	{OS: mac, ID: "trash", Name: "Trash", Category: Clean, Command: "omega trash", Risk: safety.Dangerous, AlwaysConfirm: true,
		Description: "Use omega trash to review individual items. Bulk emptying is disabled.", Detect: manualTrashOnly},
	{OS: mac, ID: "mac-permissions", Name: "Stale privacy permissions", Category: Clean, Command: "omega mac op perm-prune", Risk: safety.Dangerous, Requires: "sqlite3",
		Description: "Removes privacy entries left behind by removed binary versions (such as updated Homebrew/nvm/Claude node copies) and flags SIP-protected ones for `omega mac permissions`"},

	// Backends: the original tools, when installed.
	{ID: "topgrade-preview", Name: "topgrade (dry run)", Category: Backend, Command: "topgrade --dry-run " + topgradeFlagsModern, Risk: safety.Safe, Requires: "topgrade", Install: "brew install topgrade",
		unix: func(goos string) string { return topgradeCommand(goos, true) },
		Description: "Leaves out the containers step while Docker is not running, and warns when the configuration needs sudo this run lacks. " +
			"Uses topgrade 18 flags (--no-ask-retry --notify-end never); on older topgrade the POSIX step probes --help and falls back"},
	{ID: "topgrade", Name: "topgrade", Category: Backend, Command: "topgrade --yes " + topgradeFlagsModern, Risk: safety.Dangerous, Requires: "topgrade", Install: "brew install topgrade",
		unix: func(goos string) string { return topgradeCommand(goos, false) },
		Description: "Runs every topgrade step as configured in ~/.config/topgrade.toml, when there are at least 10 GB free. " +
			"On a Mac its system step (softwareupdate, which may restart the Mac) is left out: macos-check covers it. " +
			"Without sudo it skips topgrade's sudo check and the steps that need it. " +
			"Uses topgrade 18 flags; on older topgrade the POSIX step probes --help and falls back"},
	// Mole runs with nothing to read on stdin: it then takes its
	// non-interactive path, skips what needs sudo it does not have, and never
	// waits for a key (see moleQuiet).
	{OS: mac, ID: "mole-clean-preview", Name: "Mole clean (dry run)", Category: Backend, Command: moleQuiet("clean --dry-run"), Risk: safety.Safe, Requires: "mo", Install: "brew install mole"},
	{OS: mac, ID: "mole-clean", Name: "Mole clean", Category: Backend, Command: moleQuiet("clean"), Risk: safety.Dangerous, Requires: "mo", Install: "brew install mole"},
	{OS: mac, ID: "mole-optimize-preview", Name: "Mole optimize (dry run)", Category: Backend, Command: moleQuiet("optimize --dry-run"), Risk: safety.Safe, Requires: "mo", Install: "brew install mole"},
	{OS: mac, ID: "mole-optimize", Name: "Mole optimize", Category: Backend, Command: moleQuiet("optimize"), Risk: safety.Dangerous, Requires: "mo", Install: "brew install mole"},
	{OS: mac, ID: "mole-purge-preview", Name: "Mole purge (dry run)", Category: Backend, Command: moleQuiet("purge --dry-run"), Risk: safety.Safe, Requires: "mo", Install: "brew install mole",
		Description: "Project build artifacts Mole would remove, in its scan folders (mo purge --paths)"},
	// AlwaysConfirm: --yes answers Mole's own question, and what it removes
	// is the user's projects' folders; a scheduled clean must not do it with
	// nobody there.
	{OS: mac, ID: "mole-purge", Name: "Mole purge", Category: Clean, Command: moleQuiet("purge --yes"), Risk: safety.Dangerous, Requires: "mo", Install: "brew install mole", AlwaysConfirm: true,
		Description: "Removes the build artifacts (node_modules, target, .venv...) of projects with no change in the last 7 days, in Mole's scan folders; " +
			"they come back with the next install or build. Without --yes Mole selects nothing (\"No items selected\" does not mean there was nothing to clean)"},
	{OS: mac, ID: "mole-update", Name: "Update Mole", Category: Backend, Command: "mo update", Risk: safety.Normal, Requires: "mo", Install: "brew install mole"},
	// ---- Windows ----
	{OS: windows, ID: "disk", Name: "Disk space", Category: Check, Command: winDisk, Risk: safety.Safe,
		Description: "Free space per drive and the size of the temporary folders"},
	{OS: windows, ID: "winget-outdated", Name: "Outdated winget packages", Category: Check, Risk: safety.Safe, Requires: "winget",
		Command: winWingetCheck},
	{OS: windows, ID: "scoop-outdated", Name: "Outdated Scoop apps", Category: Check, Command: "scoop status", Risk: safety.Safe, Requires: "scoop"},
	{OS: windows, ID: "choco-outdated", Name: "Outdated Chocolatey packages", Category: Check, Command: "choco outdated", Risk: safety.Safe, Requires: "choco"},
	{OS: windows, ID: "windows-update-check", Name: "Windows updates", Category: Check, Command: winUpdates, Risk: safety.Safe,
		Description: "Asks Windows Update what is pending; can take a minute"},
	{OS: windows, ID: "windows-update", Name: "Install Windows updates", Category: Update, Command: winUpdatesInstall, Risk: safety.Dangerous, AlwaysConfirm: true,
		Description: "Downloads and installs pending Windows Update packages. Never forces a reboot; reports RebootRequired so you can restart when ready. Needs elevation for some updates"},
	{OS: windows, ID: "defender-status", Name: "Microsoft Defender status", Category: Check, Risk: safety.Safe,
		Command:     "Get-MpComputerStatus | Select-Object AMServiceEnabled, AntispywareEnabled, RealTimeProtectionEnabled, IoavProtectionEnabled, AntivirusSignatureLastUpdated | Format-List | Out-String -Width 120",
		Description: "Whether Defender services and signatures are on — omega does not claim to be an AV"},
	{OS: mac, ID: "xprotect-status", Name: "XProtect / MRT status", Category: Check, Risk: safety.Safe,
		Command:     `echo '== XProtect'; /usr/libexec/XProtect.app/Contents/MacOS/XProtect 2>/dev/null; ls -la /Library/Apple/System/Library/CoreServices/XProtect.bundle/Contents/Resources/XProtect.meta.plist 2>/dev/null; defaults read /Library/Apple/System/Library/CoreServices/XProtect.bundle/Contents/Resources/XProtect.meta.plist Version 2>/dev/null; echo '== MRT'; ls -la /Library/Apple/System/Library/CoreServices/MRT.app 2>/dev/null; echo '(omega reports Apple protection status; it is not itself an antivirus)'`,
		Description: "Apple XProtect/MRT presence and version — omega is not an antivirus"},
	{OS: linux, ID: "clamav-status", Name: "ClamAV status (if installed)", Category: Check, Risk: safety.Safe, Requires: "clamscan",
		Command:     `command -v clamscan; clamscan --version; echo '(optional ClamAV; omega is not itself an antivirus)'`,
		Description: "Reports ClamAV if present; omega never claims full AV coverage"},
	{OS: windows, ID: "system-logs", Name: "System logs review", Category: Check, Command: winLogs, Risk: safety.Safe,
		Description: "Errors by source, services that should be running and are not, and application crashes"},
	{OS: windows, ID: "health", Name: "Hardware health", Category: Check, Command: winHealth, Risk: safety.Safe,
		Description: "When Windows last started, whether a restart is pending, disk health, memory and battery"},
	{OS: windows, ID: "security", Name: "Security settings", Category: Check, Command: winSecurity, Risk: safety.Safe,
		Description: "Microsoft Defender, the firewall profiles, drive encryption and User Account Control"},
	{OS: windows, ID: "docker-df", Name: "Docker disk usage", Category: Check, Command: "docker system df", Risk: safety.Safe, Requires: "docker"},
	{OS: windows, ID: "winget", Name: "winget packages", Category: Update, Risk: safety.Dangerous, Requires: "winget",
		Command:     winWingetUpgrade,
		Description: "Installers may ask for administrator rights in their own window"},
	{OS: windows, ID: "scoop", Name: "Scoop apps", Category: Update, Command: winScoopUpdate, Risk: safety.Normal, Requires: "scoop"},
	{OS: windows, ID: "choco", Name: "Chocolatey packages", Category: Update, Command: "choco upgrade all -y", Risk: safety.Dangerous, Requires: "choco",
		Description: "Needs a terminal opened as administrator"},
	{OS: windows, ID: "wsl", Name: "Windows Subsystem for Linux", Category: Update, Command: "wsl --update", Risk: safety.Dangerous, Requires: "wsl",
		Description: "Updates the WSL kernel and tools, not the distributions inside it"},
	{OS: windows, ID: "defender-signatures", Name: "Microsoft Defender definitions", Category: Update, Command: "Update-MpSignature", Risk: safety.Normal,
		Description: "Downloads the newest antivirus definitions"},
	{OS: windows, ID: "scoop-cleanup", Name: "Old Scoop versions and cache", Category: Clean, Command: winScoopCleanup, Risk: safety.Dangerous, Requires: "scoop"},
	{OS: windows, ID: "temp-files", Name: "Temporary files", Category: Clean, Command: winTemp, Risk: safety.Dangerous,
		Description: "Empties your temporary folder; files in use are skipped"},
	{OS: windows, ID: "gradle-cache", Name: "Gradle caches", Category: Clean, Risk: safety.Dangerous, Detect: dirExists(".gradle/caches"),
		Command: "Remove-Item -Recurse -Force \"$HOME\\.gradle\\caches\\*\", \"$HOME\\.gradle\\daemon\\*\" -ErrorAction SilentlyContinue"},
	{OS: windows, ID: "component-store", Name: "Windows component store", Category: Clean, Risk: safety.Dangerous, Requires: "dism",
		Command:     "Dism.exe /Online /Cleanup-Image /StartComponentCleanup",
		Description: "Removes superseded Windows components. Needs a terminal opened as administrator"},
	{OS: windows, ID: "recycle-bin", Name: "Recycle Bin", Category: Clean, Command: "omega trash", Risk: safety.Dangerous, AlwaysConfirm: true,
		Description: "Use omega trash to review individual items. Bulk emptying is disabled.", Detect: manualTrashOnly},
}

// builtin are the IDs of omega's own steps, on every system.
var builtin = func() map[string]bool {
	ids := map[string]bool{}
	for _, s := range catalog {
		ids[s.ID] = true
	}
	return ids
}()

// Builtin reports whether an ID belongs to one of omega's own steps.
func Builtin(id string) bool { return builtin[id] }

// Register adds a step to the catalogue.
func Register(s Step) {
	for i, existing := range catalog {
		if existing.ID == s.ID && (existing.OS == s.OS || existing.OS == "") {
			catalog[i] = s
			All = For(runtime.GOOS)
			return
		}
	}
	catalog = append(catalog, s)
	All = For(runtime.GOOS)
}

// Find returns a step of this machine's catalogue by ID.
func Find(id string) (Step, bool) {
	for _, s := range All {
		if s.ID == id {
			return s, true
		}
	}
	return Step{}, false
}
