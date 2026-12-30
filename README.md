<div align="center">

<img src="cmd/omega-gui/icon.png" width="112" alt="omega">

# omega

**AI-driven maintenance for macOS, Linux and Windows.**

Updates like [topgrade](https://github.com/topgrade-rs/topgrade), cleans like
[Mole](https://github.com/tw93/Mole), and when a step fails it reads the error,
finds the cause and fixes it.

[![Release](https://img.shields.io/github/v/release/lcajigasm/omega?color=9D8CFF&label=release)](https://github.com/lcajigasm/omega/releases/latest)
[![CI](https://github.com/lcajigasm/omega/actions/workflows/ci.yml/badge.svg)](https://github.com/lcajigasm/omega/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/github/license/lcajigasm/omega?color=9D8CFF)](LICENSE)
[![Go](https://img.shields.io/github/go-mod/go-version/lcajigasm/omega?color=9D8CFF)](go.mod)
![macOS, Linux and Windows](https://img.shields.io/badge/macOS%20·%20Linux%20·%20Windows-181818)

[**Website**](https://lcajigasm.github.io/omega/) ·
[**Manual**](docs/manual/README.md) ·
[**Releases**](https://github.com/lcajigasm/omega/releases) ·
[**Homebrew tap**](https://github.com/lcajigasm/homebrew-tap)

<br>

![omega running a full maintenance session](docs/assets/demo.gif)

<sub>Recorded from the <code>omega</code> binary (<code>omega --demo</code>) by <code>scripts/capture.sh</code>.</sub>

</div>

## Quick start

```bash
brew install lcajigasm/tap/omega   # macOS, and Linux with Homebrew
omega setup                        # pick a provider and store its key
omega analyze                      # a first report that changes nothing
omega quick                        # fast, safe maintenance: trash, caches, updates & health
omega                              # the maintenance: update, clean, summarise
omega ultra                        # everything, deeper: audit first (nothing changes), then tick what to do in one plan
```

Prefer a window? `brew install --cask lcajigasm/tap/omega-app` installs the
[desktop app](#desktop-app) on a Mac; Windows and Linux builds are on the
release page.

> [!TIP]
> `omega analyze` is read only. You see what omega would do before you let it
> do anything, and nothing changes until you tick it on a card.
> You can also run without an AI model using `omega --no-ai`.

<details>
<summary><b>Windows 10 and 11</b></summary>

<br>

For releases with an attested checksum list, use Python 3 and an authenticated
GitHub CLI from a trusted checkout. The installer checks the release workflow,
SHA-256 and executable architecture before replacing the CLI.

```powershell
$version = gh release view --repo lcajigasm/omega --json tagName --jq .tagName
python scripts/omega_install.py install $version.TrimStart("v") --path "$env:LOCALAPPDATA\Programs\omega\omega.exe"
if ($LASTEXITCODE) { throw "Installation failed" }
$dir = "$env:LOCALAPPDATA\Programs\omega"
[Environment]::SetEnvironmentVariable("Path", [Environment]::GetEnvironmentVariable("Path", "User") + ";$dir", "User")
```

Open a new terminal and run `omega setup`. Windows Terminal is recommended.

</details>

<details>
<summary><b>Linux without Homebrew</b></summary>

<br>

```bash
# From a trusted checkout with Python 3 and an authenticated GitHub CLI.
# Verify the signed checksum list and archive, then check the ELF architecture.
tag=$(gh release view --repo lcajigasm/omega --json tagName --jq .tagName) &&
python3 scripts/omega_install.py install "${tag#v}" --path "$HOME/.local/bin/omega"
```

Add `~/.local/bin` to PATH. Older releases without an attested checksum list
will fail verification. Use the qualified Homebrew tap for those installations.
See [distribution and recovery](packaging/README.md) for native packages,
Windows recipes, migration, rollback and running without AI.

</details>

<details>
<summary><b>Container image</b></summary>

<br>

```bash
docker run --rm -it ghcr.io/lcajigasm/omega --demo                         # a scripted session, nothing real
docker run --rm -it -e ANTHROPIC_API_KEY ghcr.io/lcajigasm/omega analyze   # inside the container
```

For trying omega or for a pipeline: in a container it looks after the
container, not the machine running Docker. More in
[Install and set up](docs/manual/install.md#container-image).

</details>

<details>
<summary><b>From source</b></summary>

<br>

```bash
go install github.com/lcajigasm/omega/cmd/omega@latest
```

</details>

> [!NOTE]
> homebrew-core already has a formula called `omega` (a Xapian search engine),
> so always install with the full name, `lcajigasm/tap/omega`. More in
> [Install and set up](docs/manual/install.md).

<details>
<summary><b>winget, Scoop, AUR, nixpkgs</b></summary>

<br>

This repo ships **manifest stubs** (not published automatically): see
[`packaging/`](packaging/) for winget and Scoop templates, the Homebrew name collision note,
and pointers for AUR / nixpkgs maintainers.

</details>

## Why

topgrade and Mole are excellent until something breaks. Then the work is yours.

| | Running topgrade and Mole by hand | Running omega |
|---|---|---|
| **A step fails** | The run moves on with a red line you scroll back to | It reads the failure the moment it happens and works out the cause |
| **The fix** | You search the error, edit `topgrade.toml` and launch everything again | It applies the smallest fix, retries once and moves on if it still fails |
| **A password prompt** | The run hangs halfway, waiting on a prompt | Commands run without a prompt; sudo asks on a card inside the interface |
| **Next month** | The same `pipx` failure comes back | It wrote down what it learned and starts there |

## What it does

| | Command | What you get |
|---|---|---|
| **Everything** | `omega` | Checks the state, updates, cleans up and tells you what changed |
| **A guided run** | `omega full` | Every stage that applies to this machine, on one screen, with a plan you can edit |
| **Everything, deeper** | `omega ultra` | Every stage of `omega full` plus a deep clean (the worktrees and files AI agents leave, Docker object by object, build folders, git) and every review omega has, on stronger models. An audit that changes nothing and needs nobody, then one plan of self-explaining actions: you tick, omega does exactly that |
| **Permissions + full suite** | `omega magic` | Checks every required permission first (Full Disk Access, Automation, App Management on macOS, plus provider and sudo readiness), walks you through granting anything missing on an interactive screen, and then runs the complete two-stage ultra suite |
| **Hands-off** | `omega unattended` | Upkeep with no questions (checks, updates, caches): the sudo password once, then every approval answered yes, on a screen that says what it is doing. It never touches your apps, what starts at login, the menu bar or your settings, and leaves out the updates that would close an open app |
| **Quick clean** | `omega quick` | One-click safe cleanup (trash, caches), pending updates, free disk space and battery |
| **Update** | `omega update` | Homebrew, the App Store, apt, dnf, pacman, winget, Scoop, npm, pnpm, pipx, uv, rustup, cargo and more |
| **Clean** | `omega clean` | Measures first, then frees what is worth it: package caches, Xcode, Docker, the Trash |
| **Report** | `omega analyze` | Disk, outdated software and config problems, then a card with recommendations |
| **Health** | `omega health` | Disk and battery health, memory, backups, firewall, encryption and the system logs |
| **Repair** | `omega fix` | Runs topgrade and Mole dry runs, diagnoses errors and fixes config or external build logs (`--log`) |
| **Tune** | `omega tune` | Reviews your tools' configuration against their current documentation |
| **Developer setup** | `omega dev` | More than 70 languages, version managers and tools: what is installed, what overlaps, what is broken |
| **Git hygiene** | `omega git` | Scans dev folders for uncommitted/unpushed work, deletes merged branches and optimizes `.git` |
| **AI agent skills** | `omega skills` | Lists the skills of Claude Code, Codex, Gemini CLI, opencode, Cursor and Copilot, says which agent sees each one, and installs, shares, updates and removes them |
| **AI agent leftovers** | `omega agents` | Finds the dev servers, watchers, emulators and browsers that closed sessions of Claude Code, Codex, Gemini CLI, Cursor, Copilot, opencode and other AI agents left running, with their ports and memory, and ends them; lists the open sessions and ends the idle ones |
| **Disk limits** | `omega disk limits` | What Claude Desktop, Claude Code, ChatGPT/Codex, Docker, Cursor, Homebrew and Xcode take on disk, and a limit for each: written in the tool's own configuration where it has one (Docker's build cache, logs and disk image, Claude Code's conversations, Codex's history, Homebrew's downloads), kept by omega where it has none (Claude Desktop's VM image, caches, DerivedData), and the old versions updaters keep, freed |
| **Configuration assistants** | `omega assist` | Checks Claude Code, Claude Desktop, ChatGPT/Codex, Grok, Docker, Cursor, VS Code, Gemini CLI, Homebrew, Xcode and Ollama and sets what is worth setting in their own files, after keeping a copy: limits, deny rules that keep agents out of `.env` files and keys, omega's MCP server |
| **For AI agents** | `omega mcp` | An MCP server, so Claude, Codex, Cursor and Gemini CLI use omega's commands and read its manual instead of improvising |
| **Ask the manual** | `omega docs ask "…"` | Answers in your language from the manual with your model, with the commands to type; `omega docs search` works offline |
| **Disk & artifacts** | `omega disk` | Finds duplicate files by SHA-256, locates large files, and prunes stale build folders (`node_modules`, `target`, `.venv`) |
| **Network & DNS** | `omega net` | Universal DNS flush, package registry latency test, port conflict hunter and hosts/proxy auditor |
| **Security audit** | `omega audit` | Audits SSH keys and permissions (`~/.ssh`), and scans shell history for leaked secrets |
| **Privacy** | `omega privacy` | Reviews OS telemetry and safely cleans browser caches without losing sessions |
| **Uninstall apps** | `omega uninstall` | Finds an app by its exact name with its Application Support, Preferences and Cache files, and moves them to the Trash |
| **Automate** | `omega schedule` | Native background scheduling (`launchd`, `systemd --user`, Windows Task Scheduler) |
| **Snapshot safety** | `omega rollback` | Creates filesystem safety snapshots (APFS, Btrfs, Windows Restore Points) and restores them on demand |
| **Quarantine restore** | `omega restore` | List copies with `--json` or recover them with `--id` or `--all`. Preview permanent removal separately with `omega purge --dry-run` |
| **Plan digest** | `omega plan` | Writes a SHA-256 plan for paths to quarantine; `plan apply` refuses if the digest or files changed |
| **Blueprint & setup** | `omega export` | Exports the installed packages and omega's settings to `omega-blueprint.json`; `omega bootstrap` shows what a blueprint would install and installs it after you say yes |
| **Docker** | `omega docker` | Shows what Docker uses and removes only what you select. It always asks |
| **Your Mac** | `omega mac` | Login and background items, the menu bar, the Dock, shortcut conflicts, stale privacy permissions |
| **Interactive shell** | `omega shell` | Interactive REPL maintenance console |
| **Anything else** | `omega -p "…"` | Say it in words; the agent has the same tools |

`omega menu` lists all of it on one screen. Each row is explained in
[Tasks and the guided run](docs/manual/tasks.md).

## See it

<table>
<tr>
<td width="50%">
<img src="docs/assets/confirm.png" alt="omega diagnoses a failed pipx upgrade, switches to a stronger model and asks before the fix">
<br><sub><b>Failures get fixed.</b> The failure is diagnosed on a stronger model, and the fix waits for your approval.</sub>
</td>
<td width="50%">
<img src="docs/assets/card.png" alt="A selection card with cleanup actions ticked and the space each one frees">
<br><sub><b>You pick, it does.</b> Recommendations arrive on a card. omega carries out exactly what you tick.</sub>
</td>
</tr>
<tr>
<td>
<img src="docs/assets/menu.png" alt="The home screen with every omega command grouped by area">
<br><sub><b>One home screen.</b> Every command, grouped by area. Type to search, Enter to run.</sub>
</td>
<td>
<img src="docs/assets/summary.png" alt="The summary at the end of a session">
<br><sub><b>A summary you can trust.</b> What was updated, what was freed, what failed and what it cost.</sub>
</td>
</tr>
</table>

The interface, its shortcuts and its slash commands are in
[The interface](docs/manual/interface.md).

## Three systems, each with its own steps

The agent is the same everywhere. What it runs is what the system has.

| | macOS | Linux | Windows |
|---|---|---|---|
| **Packages** | Homebrew formulae and casks, Mac App Store | apt, dnf, pacman, zypper, Flatpak, snap, Homebrew | winget, Scoop, Chocolatey |
| **System** | `softwareupdate`, system logs, Xcode, simulators | journal, firmware, pending restarts | Windows Update, event log, component store, Defender signatures |
| **Cleanup** | Caches, DerivedData, the Trash, optionally Mole | Package caches, old snap revisions, unused Flatpak runtimes | Temporary files, the Recycle Bin |
| **API keys** | Keychain | Secret Service, or a file only you can read | Credential Manager |
| **Only here** | `omega mac`: what runs outside the apps you open | Names the distribution it runs on | Commands run in PowerShell |
| **Details** | [Your Mac](docs/manual/mac.md) | [Linux](docs/manual/linux.md) | [Windows](docs/manual/windows.md) |

npm, pnpm, bun, pipx, uv, rustup, cargo, `gh` extensions and Docker are covered
on all three. `omega steps` prints the catalogue for the machine you are on.

## Nothing risky runs without you

Every command is classified before it runs, including each part of a compound
command. The highest risk found decides.

| Risk | Examples | What happens |
|---|---|---|
| 🟢 **read-only** | `brew outdated`, `df -h`, any `--dry-run` | runs |
| 🟡 **normal** | `brew upgrade`, `npm update -g`, `rustup update` | runs |
| 🟠 **dangerous** | `rm`, `sudo`, editing a config, **any unknown command** | asks you |
| 🔴 **always ask** | `docker … prune`, `docker volume rm` | asks every time, even with `--yes` |
| ⛔ **blocked** | `rm -rf ~`, `curl … \| sh`, `dd of=/dev/…`, reading a private key or a credential file | never runs |

```mermaid
flowchart LR
    T([your task]) --> A[agent]
    A <-->|text and tool calls| M[(model)]
    A --> C{risk<br>classifier}
    C -->|read-only, normal| R[runner]
    C -->|dangerous| Y{{you approve<br>on a card}}
    C -->|blocked| X[rejected]
    Y -->|yes| R
    Y -->|no| A
    R -->|output, trimmed| A
    A -->|events| U[terminal or app]
```

API keys never reach the commands omega runs, and the agent cannot read them.
The same goes for what it could send out or leave behind:

- **The web.** The agent reads official documentation, the results of its own
  search and the sites you name. Any other address waits for your yes, because
  an address can carry what the agent has just read.
- **Notes for later runs.** A note written after reading the web is shown to
  you first, and notes are given to the model as records, not as orders.
- **omega's own settings.** A command that touches omega's configuration, a
  shell startup file, a login item or a scheduled job is asked every time,
  also with `--yes`.
- **What you approve is what runs.** A command with invisible or control
  characters is refused, and the card writes them out.
- **Scheduled runs** (`omega schedule install`) use omega's built-in steps and
  never the model.
- **The sudo password** is handed to sudo and to nothing else that asks.

Each security review and what it changed is in [TODO.md](TODO.md). The full
policy is in
[Safety, approvals and memory](docs/manual/safety.md), and how the loop works
in [How it works](docs/manual/development.md).

## The model you trust, at the size the job needs

Routine work runs on a small, cheap model. On the first failure omega switches
to a stronger one for the rest of the session. Which two is decided once a day
from current list prices and benchmark scores, not from a list built into the
program, and tokens and cost are always on screen.

| Provider | |
|---|---|
| **Anthropic** | Official Go SDK with conversation caching |
| **OpenAI** | Chat Completions with tool calling |
| **OpenRouter** | Hundreds of models behind one key |
| **OpenCode Zen** | Claude, Qwen, GLM, Kimi and more |
| **Ollama, LM Studio** | Local and free |
| **Any compatible endpoint** | MLX, llama.cpp, vLLM or a company gateway through a base URL |

`omega model list` shows the ranking, `omega model` fixes one.
[Models and cost](docs/manual/models.md) has the rest.

### Compare recommendations

```sh
omega analyze --reviewer openai:gpt-5.4-mini --reviewer anthropic:claude-sonnet-5-5
omega analyze --reviewer openrouter:~fast --reviewer openrouter:~smart
omega analyze --reviewer openai:gpt-5.4-mini@FAST --reviewer openai:gpt-5.5@DEEP
omega history --steps --last 5
```

On the desktop, open **Home → Compare models** and enter two to four
comma-separated choices, for example `openai:gpt-5.4-mini, anthropic:claude-sonnet-5-5`.
Use the provider credentials configured in Omega or append `@SLOT` if the
desktop process inherits the matching environment variable. Never paste keys
into the model field.

With dry run off, an eligible Homebrew, winget or Scoop finding with at least
one vote can offer **Apply**. Expand it to inspect the command and explicitly
confirm the manager-wide update. Its index can refresh during execution and
include additional packages. Omega checks the current policy and inventory,
expires the offer after ten minutes, and checks remaining updates afterwards.
Run a new comparison after applying a change. Other findings are advisory.

Both interfaces run the local checks once. Up to four distinct provider/model pairs
independently vote on follow-ups for failed checks, unreadable inventories and
pending updates. The report lists votes against the number requested, including
unavailable reviewers in the denominator. No vote can execute a command.
The review has a shared 45-second timeout. Each provider can charge for its
request. The review does not estimate cost or accept a cost limit.

Reviewers on the same provider share its usual key unless you specify a slot.
In the desktop comparison field, enter `openrouter:~fast, openrouter:~smart`
or `opencode:~fast, opencode:~smart`. Both models vote on every review with
findings. Each tier uses the provider override, then the saved catalogue
(if enabled), then the built-in default. If both resolve to the same model
(as with OpenCode Zen’s built-in defaults), set distinct `fast_model` and
`smart_model` values or use explicit model IDs. For the third
example, inject `OMEGA_OPENAI_API_KEY_FAST` and `OMEGA_OPENAI_API_KEY_DEEP`
through a secret manager such as `op run`. Only slot names belong on the
command line. Each reviewer receives candidate actions and recent structured
step results. Raw shell output and application names stay out of this request.
Explicit `--reviewer` also enables model calls with `--json`. It cannot be
combined with `--no-ai` or scheduled execution.

The CLI and desktop app share local maintenance history. Each summary retains
up to 100 built-in step outcomes, including verification and outdated counts
when available. `omega history --steps` prints these summaries as JSON.
The default retention is 100 runs, adjustable with `omega history --retain N`.
Preset AI tasks receive the latest result for up to 16 distinct steps from the
same machine and profile within 30 days. Prior results never grant approval.

## Local models

Ollama, LM Studio or any OpenAI-compatible endpoint work with no key and no
cost, and nothing leaves your machine but the documentation omega reads.
`omega setup` marks the local servers that are running. For an endpoint of your
own, choose **OpenAI-compatible endpoint** and give it the base URL, for
example `http://localhost:8080/v1`. What to expect from a local model is in
[Local models](docs/manual/models.md#local-models).

## Desktop app

The same agent in a window, for when a terminal is not where you want to be:
the same tasks, safety policy, configuration and keys as the command. On
**macOS** that window is a native SwiftUI app with a **menu bar extra** (free
disk, last run, shortcuts to analyze/quick); on **Windows and Linux** it is
the classic Wails/webview `omega-gui` binary.

<table>
<tr>
<td width="50%">
<img src="docs/assets/gui-confirm.png" alt="The omega app asking before it runs a fix">
<br><sub>Steps as they finish, and the fix waiting for your approval.</sub>
</td>
<td width="50%">
<img src="docs/assets/gui-home.png" alt="The app's home screen with the tasks as buttons">
<br><sub>Pick a task, or say what you need in words.</sub>
</td>
</tr>
</table>

```bash
brew install --cask lcajigasm/tap/omega-app             # macOS 13+: native Omega.app
```

| System | Download | Then |
|---|---|---|
| macOS, Apple Silicon and Intel (native) | [`omega-macos-universal.dmg`](https://github.com/lcajigasm/omega/releases/latest/download/omega-macos-universal.dmg) or `brew install --cask lcajigasm/tap/omega-app` | drag Omega to Applications (or let brew do it); notarized Developer ID build |
| Windows 10 and 11 (classic) | `omega-gui_<version>_windows_amd64.zip` or `arm64`, from the [latest release](https://github.com/lcajigasm/omega/releases/latest) | extract it and open `omega-gui.exe`; SmartScreen warns once: More info, then Run anyway |
| Linux (classic) | `omega-gui_<version>_linux_amd64.tar.gz` or `arm64`, from the [latest release](https://github.com/lcajigasm/omega/releases/latest) | extract it and run `./omega-gui`; it needs GTK 4 and WebKitGTK 6.0 |

Besides the tasks, the app has a **Tools** view with the checks that need no
model and no key: registry latency, listening ports, SSH keys, secrets left in
the shell history, large and duplicate files, stale build folders and the state
of your repositories. The **Skills** view manages the skills of your AI coding
agents: what is installed, which agent can see it, and installing, sharing,
updating and removing them. The **Configure** view has the disk limits and
the configuration assistants: what each tool takes, its limit, and the settings
and actions of each one. The **AI agents** view shows what closed agent
sessions left running and the sessions still open, and ends them in two clicks. Under **Full maintenance**, the
**Ultra: everything, deeper** card runs the whole of `omega ultra` in one
session, with the same evidence, checks and questions as the command (the
Automatic mode is off while it runs). On a Mac, when macOS blocks something for lack of a
privacy permission, the app and the command show a card that opens the right
pane of System Settings and retry once you have granted it.

The app and the command are separate installs that share their configuration
and API keys: have both, or only one. More in
[Install and set up](docs/manual/install.md#desktop-app).

## Also

- **Deterministic mode**: run `omega --no-ai` for completely deterministic maintenance without calling external AI models or needing API keys. It covers `full`, `quick`, `update`, `clean`, `analyze` and `health`; a request in your own words needs the AI.
- **CI/CD & Scripting ready**: structured JSON output with `--json` (or `--format json`), also for `omega steps --json` and `omega doctor --json`; with `--no-ai`, quiet mode `-q` and assertion flags `--fail-on-warning`, `--fail-on-outdated`, and `--fail-on-critical` with semantic exit codes.
- **Custom steps & lifecycle hooks**: define custom steps in `~/.config/omega/steps.d/*.toml` and configure lifecycle hooks (`pre_<task>`, `post_<task>`, `on_error`). A file omega cannot use is reported at startup and by `omega doctor`.
- **Help that answers**: `omega --help` groups the commands by what they are for; `omega docs ask "how do I…?"` answers from the manual in your language; `omega man` shows the man page with every command, option, example and exit status.
- **Autocompletions**: install completions automatically with `omega completion install`; they describe every command and complete providers, models, step ids, pending ids and run numbers.
- **Speaks five languages**: English, Spanish, French, German and Portuguese,
  in the command, in the app and on the [website](https://lcajigasm.github.io/omega/).
- **Remembers**: it learns from each run and starts there next time.
- **Works from the official documentation**: before a fix or a setting of its
  own, the agent reads what Apple, Microsoft, your Linux distribution and each
  tool's vendor document ([how](docs/manual/tools.md#tuning-your-tools-configuration)).
- **Runs unattended**: `omega unattended` checks, updates and cleans with one
  password and no questions; it never removes apps, never touches what starts
  at login, the menu bar, the Dock, shortcuts or your settings, and never
  closes an app you have open; plain output for scripts, cron, launchd and CI
  ([how](docs/manual/tasks.md#unattended-runs)).
- **Keeps a log** of every run, which `omega logs` reads back.
- **One Go binary**, MIT licensed.

## Manual

| | |
|---|---|
| [Install and set up](docs/manual/install.md) | [Tasks and the guided run](docs/manual/tasks.md) |
| [The interface](docs/manual/interface.md) | [Models and cost](docs/manual/models.md) |
| [Your tools: tune, dev, Docker](docs/manual/tools.md) | [Your Mac](docs/manual/mac.md) |
| [Linux](docs/manual/linux.md) | [Windows](docs/manual/windows.md) |
| [Safety, approvals and memory](docs/manual/safety.md) | [Reference: steps, configuration, commands](docs/manual/reference.md) |
| [Troubleshooting and FAQ](docs/manual/help.md) | [How it works, development and releasing](docs/manual/development.md) |
| [Assistants, disk limits, MCP and the manual](docs/manual/assistants.md) | |

`omega doctor` checks your setup and says when a newer release exists.

## Contributing

```bash
make build     # ./bin/omega
make test      # go test ./...
make lint      # gofmt and go vet
./bin/omega --demo                 # a scripted session: no API calls, no real commands
```

Captures in this README and on the website are recordings of the real
binaries, never drawings: see [CONTRIBUTING.md](CONTRIBUTING.md). The code
layout and the release process are in
[How it works, development and releasing](docs/manual/development.md).

## License

[MIT](LICENSE)
