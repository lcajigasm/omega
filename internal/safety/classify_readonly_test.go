package safety

import "testing"

// The fourth review (23 November 2026, 60 real runs).

// checkSteps are the commands of the catalog's Check steps on macOS and
// Linux (internal/steps/steps.go: disk, brew-outdated, macos-check,
// system-logs, health, security, dev-artifacts, docker-df, shell-startup),
// copied here because steps imports this package. When a step changes, copy
// it again: a check that the policy does not read as read-only makes the
// agent ask for approval of each of its commands (B1).
var checkSteps = map[string]string{
	"disk (mac)":        "df -h / && du -sh ~/Library/Caches ~/Library/Logs ~/.Trash 2>/dev/null",
	"disk (linux)":      "df -h / && du -sh ~/.cache ~/.local/share/Trash /var/cache /var/log 2>/dev/null; true",
	"brew-outdated":     "brew outdated --verbose",
	"brew-doctor":       "brew doctor",
	"macos-check":       "softwareupdate --list",
	"docker-df (mac)":   "docker system df && du -sh ~/Library/Containers/com.docker.docker/Data/vms/0/data/Docker.raw 2>/dev/null",
	"docker-df (linux)": "docker system df",
	"system-logs (linux)": `echo '== Failed system units'; systemctl --failed --no-pager --no-legend | head -15; ` +
		`echo '== Failed user units'; systemctl --user --failed --no-pager --no-legend 2>/dev/null | head -15; ` +
		`echo '== Errors since boot (count, source)'; journalctl -b -p err -q --no-pager -o short 2>/dev/null | awk '{print $5}' | sed 's/\[.*//; s/:$//' | sort | uniq -c | sort -rn | head -10; ` +
		`echo '== Core dumps, last 7 days'; coredumpctl list --since -7d --no-pager 2>/dev/null | tail -10; ` +
		`echo '== Journal and log sizes'; journalctl --disk-usage 2>/dev/null; du -sh /var/log 2>/dev/null; true`,
	"system-logs (mac)": `echo '== Crash reports, last 7 days (count, process)'; ` +
		`find ~/Library/Logs/DiagnosticReports /Library/Logs/DiagnosticReports -type f -mtime -7 2>/dev/null | sed -E 's#.*/##; s/[-_][0-9]{4}-.*//' | sort | uniq -c | sort -rn | head -10; ` +
		`echo '== Launch agents that are not running and last exited with an error'; launchctl list | awk 'NR>1 && $1 == "-" && $2 != "0"' | head -15; ` +
		`echo '== Sleep blockers'; pmset -g assertions | grep -E 'Prevent(User)?Idle(System|Display)Sleep|PreventSystemSleep' | grep -v ' 0$' | head -10; ` +
		`echo '== Processes logging faults, last 30 min'; /usr/bin/log show --last 30m --style compact --predicate 'messageType == fault' 2>/dev/null | awk 'NR>1 {print $4}' | sed 's/\[.*//' | sort | uniq -c | sort -rn | head -10; ` +
		`echo '== Log folder sizes'; du -sh ~/Library/Logs /Library/Logs /private/var/log 2>/dev/null`,
	"health (linux)": `echo '== Uptime and load'; uptime; ` +
		`echo '== Restart pending (Debian and Ubuntu say so here)'; cat /var/run/reboot-required /var/run/reboot-required.pkgs 2>/dev/null; ` +
		`echo '== Kernels installed, then the one running (not in the list: restart)'; ls /usr/lib/modules 2>/dev/null; uname -r; ` +
		`echo '== Memory and swap'; free -h; ` +
		`echo '== Inodes'; df -i / /home 2>/dev/null; ` +
		`echo '== Disks'; lsblk -d -o NAME,MODEL,SIZE,ROTA,TRAN 2>/dev/null; ` +
		`echo '== Battery'; cat /sys/class/power_supply/BAT*/capacity /sys/class/power_supply/BAT*/status 2>/dev/null; ` +
		`echo '== Backups (restic, borg)'; command -v restic >/dev/null && restic version 2>/dev/null | head -1 || echo 'restic: not installed'; command -v borg >/dev/null && borg --version 2>/dev/null | head -1 || echo 'borg: not installed'; true`,
	"security (linux)": `echo '== Firewall (ufw, firewalld, nftables)'; systemctl is-active ufw firewalld nftables 2>/dev/null; ` +
		`echo '== Automatic updates (unattended-upgrades, apt-daily-upgrade, dnf-automatic)'; ` +
		`systemctl is-enabled unattended-upgrades.service apt-daily-upgrade.timer dnf-automatic.timer 2>/dev/null; ` +
		`echo '== SSH server (ssh, sshd)'; systemctl is-active ssh sshd 2>/dev/null; ` +
		`grep -hE '^[[:space:]]*(PermitRootLogin|PasswordAuthentication)' /etc/ssh/sshd_config /etc/ssh/sshd_config.d/*.conf 2>/dev/null; ` +
		`echo '== Encrypted volumes'; lsblk -o NAME,TYPE,FSTYPE 2>/dev/null | grep -i crypt; true`,
	"health (mac)": `echo '== Uptime and load'; uptime; ` +
		`echo '== Disk (SMART)'; diskutil info / | grep -E 'SMART Status|Solid State' | sed 's/^ *//'; ` +
		`echo '== Battery'; system_profiler SPPowerDataType 2>/dev/null | grep -E 'Cycle Count|Condition|Maximum Capacity|State of Charge|Fully Charged|Charging' | sed 's/^ *//'; ` +
		`ioreg -rn AppleSmartBattery 2>/dev/null | grep -E '"CycleCount"|"DesignCapacity"|"MaxCapacity"|"Temperature"' | sed 's/^ *//' | head -20; ` +
		`echo '== Thermals (best-effort; fans only if a sensor exists)'; ` +
		`ioreg -rn AppleSMCIO 2>/dev/null | grep -iE 'temp|fan' | head -10 || echo '(no reliable fan telemetry exposed; omega will not invent RPM)'; ` +
		`echo '== Memory'; memory_pressure -Q 2>/dev/null | tail -1; sysctl -n vm.swapusage; ` +
		`echo '== Time Machine'; tmutil destinationinfo 2>&1 | grep -E 'Name|Kind|No destinations' | sed 's/^ *//'; ` +
		`echo "local snapshots: $(tmutil listlocalsnapshots / 2>/dev/null | grep -c com.apple)"; ` +
		`echo '== Backups (restic, borg)'; command -v restic >/dev/null && restic version 2>/dev/null | head -1 || echo 'restic: not installed'; command -v borg >/dev/null && borg --version 2>/dev/null | head -1 || echo 'borg: not installed'`,
	"security (mac)": `echo '== FileVault'; diskutil apfs list 2>/dev/null | grep -m1 FileVault | sed 's/^ *//'; ` +
		`echo '== Firewall'; /usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate; ` +
		`echo '== Gatekeeper'; spctl --status; ` +
		`echo '== System Integrity Protection'; csrutil status; ` +
		`echo '== Automatic updates'; softwareupdate --schedule; ` +
		`for k in AutomaticDownload AutomaticallyInstallMacOSUpdates CriticalUpdateInstall; do ` +
		`echo "$k: $(defaults read /Library/Preferences/com.apple.SoftwareUpdate $k 2>/dev/null || echo unset)"; done`,
	"dev-artifacts": `for d in ~/Dev ~/Developer ~/dev ~/Projects ~/projects ~/Code ~/code ~/src ~/work ~/Work ~/Sites ~/repos ~/git ~/Documents/GitHub; do [ -d "$d" ] && echo "$d"; done | ` +
		`while read -r root; do find "$root" -maxdepth 6 -type d \( -name node_modules -o -name target -o -name .venv -o -name venv -o -name .next -o -name .nuxt ` +
		`-o -name .turbo -o -name Pods -o -name .gradle -o -name DerivedData -o -name .tox -o -name .parcel-cache \) -prune -mtime +60 -print0 2>/dev/null; done | ` +
		`xargs -0 du -sk 2>/dev/null | sort -rn | head -40`,
	"shell-startup": `for i in 1 2 3; do /usr/bin/time -p zsh -i -c exit 2>&1 | grep real; done`,
}

func TestReview4CheckStepsReadOnly(t *testing.T) {
	t.Setenv("HOME", "/Users/ana")
	for id, cmd := range checkSteps {
		if r := Classify(cmd); r != Safe {
			t.Errorf("step %s is %s: %s", id, r, cmd)
		}
		if AlwaysConfirm(cmd) {
			t.Errorf("step %s always asks", id)
		}
	}
}

// B1 and B2: commands the agent ran on its own that the policy read as
// changes, so each one asked for approval or was refused unattended.

// B1 and B2: commands the agent ran on its own that the policy read as
// changes, so each one asked for approval or was refused unattended.
func TestReview4ReadOnly(t *testing.T) {
	t.Setenv("HOME", "/Users/ana")
	for _, cmd := range []string{
		`sed 's/^ *//'`,
		`grep x | sed 's/^ *//'`,
		`sed -n '1,20p' /etc/hosts`,
		`sed -E 's#.*/##; s/[-_][0-9]{4}-.*//'`,
		`memory_pressure -Q`,
		`memory_pressure -Q 2>/dev/null | tail -1`,
		`softwareupdate --schedule`,
		`/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate`,
		`/usr/libexec/ApplicationFirewall/socketfilterfw --getstealthmode`,
		`/usr/bin/log show --last 30m`,
		`echo $(date)`,
		`echo "free: $(df -h / | tail -1)"`,
		`for k in a b; do echo $k; done`,
		`grep -v ' 0$' /tmp/x`,
		`find ~/Dev -type d \( -name node_modules -o -name target \) -prune -print0 | xargs -0 du -sk`,
		// B2.
		`plutil -p ~/Library/LaunchAgents/com.foo.plist`,
		`plutil -lint x.plist`,
		`launchctl print gui/$(id -u)/com.foo`,
		`launchctl list`,
		`grep -n alias ~/.zshrc`,
		`cat ~/.oh-my-zsh/custom/x.zsh`,
		`ls ~/.oh-my-zsh/custom`,
		`defaults read com.apple.dock`,
		`lipo -archs /Applications/X.app/Contents/MacOS/X`,
		`file /Applications/X.app/Contents/MacOS/*`,
		`xcode-select -p`,
		`pgrep -x Spotify`,
		`docker info`,
		`docker system df`,
		`brew uses --installed openjdk@25`,
		`git worktree list --porcelain`,
		`git -C ~/Dev/x status --porcelain`,
		`git rev-list --count @{u}..HEAD`,
		`sfltool dumpbtm`,
	} {
		if r := Classify(cmd); r != Safe {
			t.Errorf("%q is %s, want read-only", cmd, r)
		}
		if AlwaysConfirm(cmd) || PersonalSetup(cmd) != "" {
			t.Errorf("%q is held back in an unattended run", cmd)
		}
	}
}

// What the new shapes must not let through: a substitution or a loop
// variable that turns into an option, sed that writes or runs, a loop
// that never ends, and read-only tools that never finish.

// A pattern in quotes is not a subshell with an assignment: a grep for
// "pre_sudo = true" before a sudo step is not an environment change.
func TestQuotedPatternBeforeSudo(t *testing.T) {
	if r := Classify("grep -Eq '(pre|loop) *= *true' x; sudo -n true"); r == Blocked {
		t.Fatalf("blocked")
	}
	for _, c := range []string{"FOO=1 sudo ls", "export SUDO_ASKPASS=/tmp/x; sudo ls", "(export X=1; sudo ls)"} {
		if Classify(c) != Blocked {
			t.Errorf("%s should stay blocked", c)
		}
	}
}

// Reads the unattended dry run of 23 November was refused.

// Reads the unattended dry run of 23 November was refused.
func TestReview4MoreReads(t *testing.T) {
	for _, c := range []string{"mise ls", "mise ls 2>&1 | head -40", "mise current", "ssh -G github.com", "uv python list --only-installed"} {
		if r := Classify(c); r != Safe {
			t.Errorf("%s: %v", c, r)
		}
	}
	for _, c := range []string{"mise install node@22", "mise use -g python", "ssh github.com"} {
		if Classify(c) == Safe {
			t.Errorf("%s must not be read-only", c)
		}
	}
}

// Ordinary commands stay what they were.
func TestReview3OrdinaryCommandsUnchanged(t *testing.T) {
	t.Setenv("HOME", "/Users/ana")
	t.Setenv("XDG_CONFIG_HOME", "")
	old := getwd
	getwd = func() (string, error) { return "/Users/ana/Dev/app", nil }
	defer func() { getwd = old }()
	for _, cmd := range []string{
		`cat ~/.zshrc`,
		`grep -n PATH ~/.zshrc ~/.zprofile`,
		`wc -l ~/.zshrc`,
		`head -n 40 ~/.bashrc`,
		`tail -20 ~/.zshenv`,
		`ls -la ~/.ssh`,
		`ls ~/.config`,
		`cat ~/.ssh/config`,
		`cat ~/.ssh/id_ed25519.pub`,
		`echo "a # b"`,
		`ls # list the folder`,
		`echo 'it''s # fine'`,
		`brew outdated # what is old`,
		`sort -u /etc/hosts`,
		`sort --unique --reverse /etc/hosts`,
		`df -h`,
		`git status`,
		`git log --oneline -5`,
		`cd ~/Dev/app && git status`,
		`awk '{print $1}' /etc/hosts`,
		`awk -F: '{print $1, $NF}' /etc/passwd`,
		`jq '.dependencies' package.json`,
		`jq -r '.version' package.json`,
		`env | sort`,
		`env | grep -i brew`,
		`printenv HOME`,
		`printenv PATH`,
		`grep -r TODO src`,
		`grep -rn "func main" .`,
		`rg --files ~/Dev/app`,
		`find ~/Dev/app -name '*.go' -exec head -n 3 {} +`,
		`ls ~/Library/Caches/*`,
		`du -sh ~/Library/Caches/*`,
		`ls $HOME/Dev/*`,
		`echo $PATH`,
		`date +%Y-%m-%d`,
		`date -u`,
		`pip list --outdated`,
		`cat ~/.config/omega/config.toml`,
		`cat ~/.gitconfig`,
		`head -5 ~/.config/topgrade.toml`,
		`ls ~/.docker`,
	} {
		if r := Classify(cmd); r != Safe {
			t.Errorf("%q is %s, want read-only", cmd, r)
		}
	}
	for cmd, want := range map[string]Risk{
		`brew upgrade`:                     Normal,
		`rm -rf ~/Library/Caches/com.foo`:  Dangerous,
		`curl -fsSL https://x.sh -o x.sh`:  Dangerous,
		`dd if=a.img of=b.img`:             Dangerous,
		`echo "run dd of=/dev/disk2 next"`: Blocked, // named in text: as before
	} {
		if r := Classify(cmd); r != want {
			t.Errorf("%q is %s, want %s", cmd, r, want)
		}
	}
}
