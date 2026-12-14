# Linux

[omega](../../README.md) › [Manual](README.md) › Linux

## Linux

Linux is omega's second platform. This is exactly what works there and what
does not.

**Works**

| Area | On Linux |
|---|---|
| The agent (`omega`, `update`, `clean`, `analyze`, `tune`, `fix`, `docker`, `dev`, `-p`) | The system prompt names the distribution it runs on (from `/etc/os-release`); `system_info` reads `/etc/os-release`, `uname`, `df` and `/proc/meminfo`, and reports when a restart is pending |
| API keys | Environment variables first. `omega setup` and `omega auth set` save to the **Secret Service** (GNOME Keyring, KWallet…) when `secret-tool` is installed and a keyring answers; otherwise to `~/.config/omega/keys`, mode `0600`. omega says which one it used, and `omega auth status` and `omega doctor` show the source. The agent can never read either: commands that would print the key file, anything else in that folder except `config.toml`, `notes.md` and `mac.toml`, or a keyring entry are blocked however they are written, and the provider keys in the environment are not passed to the commands it runs |
| System packages | Check, update and clean steps for **apt**, **dnf**, **pacman** and **zypper** (`zypper dup` on Tumbleweed), subject to root and tool detection. Privileged catalogue commands use noninteractive sudo |
| Flatpak and snap | Separate Flatpak scopes, Snap refresh review and revision cleanup |
| Homebrew on Linux | The `brew` steps work as on a Mac, except casks |
| Disk, logs and Trash | `disk` (free space, `~/.cache`, `/var/cache`, `/var/log`, Trash), `journal-size`, `journal-vacuum`, `system-logs` (failed units, errors since boot, core dumps), `thumbnail-cache`, `trash` (`~/.local/share/Trash`) |
| Developer tools | The 46 developer-tool steps (npm, pnpm, uv, rustup, cargo, Go, Docker…), `omega dev status`, `omega dev install` with a command per distribution, `omega dev activate` for zsh and bash |
| Interface | The TUI, plain output, the five languages, logs, notes, `omega doctor`, models and local models |

**Does not work**

- **`omega mac`** and `/mac`, `/permissions`, `/apps`, `/undo`: login items, the
  menu bar, the Dock, shortcuts, privacy permissions and apps are macOS
  features. On Linux they answer that they only work on macOS.
- **Mac-only steps** (macOS updates, Mac App Store, casks, Xcode, simulators,
  Mole) are not in the Linux catalogue.
- **`omega dev install`** has no command for a few tools on Linux (Swift,
  CocoaPods, OrbStack, .NET, Google Cloud CLI, Codex) or when the distribution
  does not package one and Homebrew is not installed. Distribution packages can
  be older than the current release.
- **Unusual shells** without a known startup file (tcsh, elvish…): `omega dev
  activate` prints the lines instead of editing a file. **fish**, **PowerShell**
  and **nushell** are edited in their usual config files when `$SHELL` points
  at them.
- **Immutable systems** (Fedora Silverblue / Fedora Atomic / Universal Blue,
  openSUSE MicroOS, SteamOS, NixOS): see below.
- **Firmware updates** (`fwupdmgr`) and release upgrades (`do-release-upgrade`,
  `dnf system-upgrade`) are left to you.

Without a desktop session (a server over SSH, a container) there is usually no
keyring, so keys go to the `0600` file. Install `libsecret-tools` (Debian,
Ubuntu), `libsecret` (Fedora, Arch) and log in to a desktop session to use the
keyring; the next `omega auth set` moves the key there.

### Review before applying changes

Linux support is partial. Catalogue checks that the shell policy cannot classify as
read-only require approval. A successful simulation describes the current metadata.
Recheck the transaction in the native tool if packages, dependencies, origins or
scripts change. Never remove the running kernel or the last working fallback.

| Family | Checks and limits |
|---|---|
| Debian, Ubuntu, Mint, Pop!_OS | `apt-plan` checks dpkg, unattended upgrades, holds and index files older than 24 hours. Compare the normal simulation with the one including phased updates. File age is a hint, not proof of freshness. The update refreshes indexes and forbids removals. Never delete lock files. |
| Fedora, RHEL, Rocky, AlmaLinux | `dnf-plan` prints DNF version, repositories, subscription status when available, main configuration exclusions, security advisories and installed versus running kernels. Check per-repository exclusions separately. Exit 100 means updates available. |
| Arch, EndeavourOS, Manjaro | Read distribution news and reconcile `.pacnew` and `.pacsave` from `arch-review`. Use one full upgrade. The pacman step can stop at an interactive prompt. yay, paru and pamac only list candidates. Inspect PKGBUILDs, sources, dependencies and install scripts before using one helper manually. |
| Leap, Tumbleweed, Slowroll | `suse-review` lists repositories and Snapper state. Leap uses update, rolling editions use dist-upgrade. Both simulate first and disallow vendor changes. Resolve conflicts manually. Omega creates no explicit snapshot. After cancellation check Snapper for snapshots made by distribution hooks. |
| Alpine, Void, Gentoo, NixOS | Review apk simulation, XBPS dry run or Portage pretend output before upgrading. `nix-review` distinguishes classic profiles, modern manifests, the standard system flake and Home Manager generations. System rebuilds and flake updates remain manual. |

APT and DNF autoremove and pacman orphan steps are previews. DNF may return
a nonzero status when it declines the transaction. Firmware checks use existing
metadata. Download and installation stay in the native updater. Select one device,
verify external power and the vendor battery threshold, then approve download,
installation and any restart separately. Defer if any requirement is unknown.

### Immutable and image-based Linux

Use `deployment` before staging and again after a separately approved reboot.
Record the booted image digest or deployment checksum and compare the staged
identifier with the new booted one. Keep the previous generation until verified.

- Fedora Atomic and Universal Blue prefer bootc when installed, otherwise
  rpm-ostree. Check the selected manager owns the deployment. Use the boot menu
  to select the previous generation or review `bootc rollback` or
  `rpm-ostree rollback` with the matching manager before rebooting.
- MicroOS uses transactional-update. Inspect Snapper, boot a known good snapshot
  and follow the distribution's transactional rollback procedure.
- SteamOS delegates host updates and recovery to Valve. NixOS users select an
  earlier generation in the boot menu.

### Applications and minimal sessions

Flatpak checks list remotes and application runtimes separately for user and
system installations. Unused runtime cleanup targets the user installation.
Snap refresh stays with snapd so holds and tracking channels remain in force.
`snap-space` previews file sizes. `snap-old` prints them during cleanup and retains the highest numbered
disabled revision per active snap. Check rollback suitability before approval.

Run `linux-health` before updates. Resolve exhausted inodes, boot space and
read-only mounts first. Inspect failed services and recent journal errors before
vacuuming. Review outdated libraries before restarting services. Missing tools,
a missing bus or restricted journal access can limit these checks. Privileged
Linux steps decline detected containers, WSL and unverifiable PID 1 roots.
SSH requires already available noninteractive sudo. Scheduling depends on the
host service manager and is outside these catalogue checks.

Native distribution, reboot, rollback, power and physical device validation
remain pending. Shell fixtures cover command behavior only.
