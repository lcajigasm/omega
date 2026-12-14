# Windows

[omega](../../README.md) › [Manual](README.md) › Windows

## Windows

Windows 11 x64 and ARM64 are build targets. Native testing is still needed
on each architecture with Windows PowerShell 5.1 and PowerShell 7, in both
Windows Terminal and the classic console. Windows 10 Home, Pro, Enterprise
and Education 22H2 reached end of support on 14 October 2025. Consumer ESU
ended on 13 October 2026. Commercial ESU coverage depends on enrollment.
Enterprise LTSC 2021 support ends on 12 January 2027 and IoT Enterprise LTSC
2021 extended support ends on 13 January 2032. Check the
[Microsoft lifecycle](https://learn.microsoft.com/lifecycle/) for the specific edition.

**Works**

| Area | On Windows |
|---|---|
| The agent (`omega`, `full`, `update`, `clean`, `analyze`, `tune`, `fix`, `docker`, `dev`, `-p`) | Its instructions are written for Windows, and `system_info` reports the Windows version, whether omega runs elevated and whether a restart is pending |
| Commands | Run in PowerShell: PowerShell 7 when it is installed, otherwise the Windows PowerShell that ships with Windows. Output is read as UTF-8 and a program's exit code is kept |
| API keys | Environment variables first. `omega setup` and `omega auth set` save to the **Windows Credential Manager**, as a generic credential named `omega-cli:<provider>`, protected by your login |
| Package managers | Check and update steps for **winget**, **Scoop** and **Chocolatey**, each shown only when it is installed |
| Windows itself | `windows-update-check` lists the pending Windows updates; `system-logs` reviews the event log (errors by source, services that should be running and are not, application crashes); `wsl` updates the Windows Subsystem for Linux |
| Disk and cleanup | `disk` (free space per drive, the temporary folders), `temp-files`, `recycle-bin`, `scoop-cleanup`, `component-store` |
| Developer tools | The developer-tool steps that are single commands (npm, pnpm, uv, rustup, cargo, Go, .NET, Docker…), `omega dev status`, and `omega dev install` with Scoop or winget |
| Interface | The TUI, plain output, the menu, the five languages, logs, notes, `omega doctor`, models and local models |

**Does not work**

- **`omega mac`** and `/mac`, `/permissions`, `/apps`, `/undo`: they are macOS
  features and say so.
- **Installing every Windows update.** `windows-update` installs automatic
  security updates only, after explicit confirmation. Drivers, optional
  updates, previews, managed devices and any restart stay with Windows Update.
- **Elevation.** On an interactive local desktop, `--sudo` allows a UAC
  request for an approved `component-store` operation. Only DISM runs elevated.
  The caller waits for the exit code. Cancellation ends the attempt. For
  other administrative operations, open an elevated terminal and select the
  individual step. Avoid running a full suite as administrator.
- **`omega dev activate`.** omega does not edit PowerShell profiles; a tool is
  ready once it is on `PATH`.
- **Tools made for Unix shells** (asdf, nvm, pyenv, rbenv, SDKMAN, tmux,
  direnv, Oh My Zsh, Homebrew) and the steps written for a POSIX shell
  (`dev-artifacts`, `shell-startup`) are not offered.
- **Git Bash and WSL.** omega for Windows always uses PowerShell, also when a
  POSIX shell is installed. Inside WSL, use the Linux build instead.
- **Registry and system tuning.** omega does not "debloat" Windows, remove
  built-in apps or disable services, and never turns off Microsoft Defender,
  the firewall or UAC.

**Signing.** Release builds of `omega.exe` and `omega-gui.exe` are
Authenticode-signed when the repository secret `WINDOWS_CERT_PFX` holds a
base64-encoded `.pfx` and `WINDOWS_CERT_PASSWORD` is its password
(`osslsigncode`, RFC 3161 timestamp). Without those secrets the zip is
unsigned. SmartScreen keeps its own reputation: a newly signed binary can
still warn until enough people have run that exact signature. omega does not
ship a certificate in the tree.

The safety policy reads PowerShell too: read-only cmdlets (`Get-`, `Test-`,
`Measure-`…) run straight away; a delete aimed at a whole drive, your profile
or the Windows directories, a download piped into `iex`, `Format-Volume` and
anything that would reveal a provider key never run; everything else asks.

| id | Category | Command | Risk |
|---|---|---|---|
| `disk` | check | free space per drive and the size of the temporary folders | read-only |
| `winget-outdated` `scoop-outdated` `choco-outdated` | check | `winget upgrade`, `scoop status`, `choco outdated` | read-only |
| `windows-update-check` | check | asks Windows Update what is pending | read-only |
| `health` | check | last start, a pending restart, disk health, memory, battery | read-only |
| `security` | check | Microsoft Defender, the firewall profiles, drive encryption, User Account Control | read-only |
| `defender-signatures` | update | `Update-MpSignature` | normal |
| `system-logs` | check | the event log, failing services and application crashes | read-only |
| `winget` | update | `winget upgrade --all --silent --disable-interactivity` | dangerous |
| `scoop` | update | `scoop update; scoop update *` | normal |
| `choco` | update | `choco upgrade all -y` (elevated terminal) | dangerous |
| `wsl` | update | `wsl --update` | dangerous |
| `scoop-cleanup` | clean | old versions and the download cache | dangerous |
| `temp-files` | clean | empties your temporary folder; files in use are skipped | dangerous |
| `recycle-bin` | clean | `Clear-RecycleBin` | dangerous |
| `component-store` | clean | `Dism.exe /Online /Cleanup-Image /StartComponentCleanup` (elevated terminal) | dangerous |
| `windows-update` | update | automatic security updates only, explicit confirmation | dangerous |
| `windows-storage` | check | error reports, dumps, Delivery Optimization cache and DISM analysis | read-only |
| `windows-integrity` | check | DISM CheckHealth and SFC verifyonly | read-only |
| `wsl-status` | check | WSL list, state, version and local VHDX file length | read-only |
| `windows-packages` | check | programs registered twice by scope or architecture, programs with two owners, pins, holds, unknown versions and sources | read-only |
| `windows-repair` | update | DISM RestoreHealth, SFC, then a fresh CheckHealth (elevated terminal, explicit confirmation) | dangerous |

## Consent and recovery

WinGet uses configured sources and its default pin and known-version rules.
Review source terms with `winget source list` and package terms with
`winget show --id ID --source SOURCE` in a terminal. Complete any required
consent there before retrying. `windows-packages` lists overlapping
installations across the registry, Store, WinGet, Scoop and Chocolatey by
normalized name, scope and architecture, together with pins, holds, unknown
versions and sources. It does not choose for you: pin the package in the
manager that should not update it, or keep one owner per application. A 3010 exit code means
a restart is pending. Restart at a suitable time and check versions again.

Windows Update uses the configured default search service. Detected managed
settings, active pauses, pending restarts and outstanding licenses can block
installation. Use Settings for managed devices, drivers, optional updates,
previews and license review. Preview detection uses titles and can miss
localized names. omega never schedules a restart. After restarting, rerun
`windows-update-check` and compare the update ID and revision against pending
items and the latest 50 history entries. A failed download can leave other
updates installed. There is no automatic rollback.

Run diagnostics elevated if required. Read DISM and CBS logs under
`%SystemRoot%\Logs` before deciding on repairs. `windows-integrity` only
diagnoses. `windows-repair` is a separate step that refuses without
elevation or while a restart or servicing operation is pending, uses the
repair source and Windows Update restriction set by servicing policy, falls
back to local sources when the Windows Update service is disabled, never
starts or reconfigures a service, verifies with CheckHealth afterwards and
copies the native CBS and DISM logs to
`%LOCALAPPDATA%\omega\reports\windows-repair-<time>`. Consult the administrator
before changing managed services or Defender. Recheck after any manual repair.
Storage sizes are logical bytes. Inaccessible paths can be unavailable.
Do not delete WinSxS or Installer manually. Component cleanup can prevent
uninstallation of superseded components. WSL status does not launch a distro.
Use `wsl --distribution NAME` explicitly for guest maintenance. omega does
not stop distributions or compact virtual disks.

## Native validation still required

On each console and architecture above, use a disposable profile with Unicode,
long paths and redirected folders, including a UNC share. Compare native
output and exit codes. Check that offline files and junction targets remain
unchanged. Test an absent App Installer and a fresh WinGet source without
stdin. Expect no license acceptance. Decline UAC once and verify no retry.
Repeat in remote and scheduled sessions and expect no elevation dialog.
Record WSL state before and after the checks and confirm stopped guests stay
stopped. Use a disposable managed VM for policy and post-restart verification.
