# Reference

[omega](../../README.md) › [Manual](README.md) › Reference

- [Step catalogue](#step-catalogue)
- [Languages](#languages)
- [Configuration](#configuration)
- [Command reference](#command-reference)

## Step catalogue

`omega steps` shows what is available on your machine. The agent uses these with
`run_step`, and you can run them without AI with `omega steps run <id>…`.

| id | Category | Command | Risk |
|---|---|---|---|
| `disk` | check | `df -h /` + size of caches, logs and Trash | read-only |
| `brew-outdated` | check | `brew outdated --verbose` | read-only |
| `brew-doctor` | check | `brew doctor` | read-only |
| `macos-check` | check | `softwareupdate --list` | read-only |
| `health` | check | uptime and load, the disk's SMART status, battery condition, memory pressure, swap, Time Machine | read-only |
| `security` | check | FileVault, the firewall, Gatekeeper, System Integrity Protection, automatic updates | read-only |
| `system-logs` | check | crash reports, failing launch agents, sleep blockers, processes logging faults, log sizes | read-only |
| `dev-artifacts` | check | build folders (`node_modules`, `target`, `.venv`, `Pods`…) in projects untouched for 60 days, largest first | read-only |
| `shell-startup` | check | time three interactive zsh starts | read-only |
| `docker-df` | check | `docker system df` + Docker Desktop disk image | read-only |
| `docker-start` | check | start Docker Desktop/OrbStack and wait for it | dangerous |
| `orbstack-assess` | check | read-only Docker Desktop → OrbStack migration report | read-only |
| `orbstack-switch` | check | `omega docker migrate -y` (install, copy data, switch, stop Desktop) | dangerous |
| `brew` | update | `brew update && brew upgrade` | normal |
| `brew-greedy` | update | `brew upgrade --cask --greedy` | dangerous |
| `mas` | update | `mas upgrade` | normal |
| `npm` | update | `npm update -g` | normal |
| `pnpm` | update | `pnpm update -g` | normal |
| `bun` | update | `bun upgrade` | normal |
| `pipx` | update | `pipx upgrade-all` | normal |
| `uv` | update | `uv tool upgrade --all` | normal |
| `rustup` | update | `rustup update` | normal |
| `cargo` | update | `cargo install-update -a` | normal |
| `gh-ext` | update | `gh extension upgrade --all` | normal |
| `mise` | update | `mise upgrade` | normal |
| `asdf` | update | `asdf plugin update --all` | normal |
| `gem` | update | `gem update` (not macOS's own Ruby) | normal |
| `composer` | update | `composer global update` | normal |
| `deno`, `poetry`, `flutter`, `gcloud`, `claude-code` | update | each tool's self-update, only when it was not installed by Homebrew | normal |
| `conda` | update | `conda update -n base -y conda` | normal |
| `go-bins` | update | `gup update` (binaries from `go install`) | normal |
| `dotnet-tools` | update | `dotnet tool update --global --all` | normal |
| `vscode-ext` | update | `code --update-extensions` | normal |
| `tldr`, `helm-repos` | update | `tldr --update`, `helm repo update` | normal |
| `tmux-plugins`, `nvim-plugins` | update | tpm `update_plugins all`, lazy.nvim sync | normal |
| `omz` | update | Oh My Zsh upgrader | dangerous |
| `macos` | update | `sudo softwareupdate --install --all` | dangerous |
| `brew-cleanup` | clean | `brew cleanup --prune=all` | dangerous |
| `brew-autoremove` | clean | `brew autoremove` | dangerous |
| `npm-cache` | clean | `npm cache clean --force` | dangerous |
| `pnpm-store` | clean | `pnpm store prune` | dangerous |
| `pip-cache` | clean | `pip3 cache purge` | dangerous |
| `uv-cache` | clean | `uv cache prune` | dangerous |
| `go-cache` | clean | `go clean -cache` | dangerous |
| `go-modcache` | clean | `go clean -modcache` | dangerous |
| `yarn-cache`, `bun-cache`, `deno-cache` | clean | `yarn cache clean`, `bun pm cache rm`, `deno clean` | dangerous |
| `cargo-cache` | clean | `cargo cache --autoclean` | dangerous |
| `gem-cleanup`, `composer-cache`, `cocoapods-cache` | clean | `gem cleanup`, `composer clear-cache`, `pod cache clean --all` | dangerous |
| `gradle-cache` | clean | empty `~/.gradle/caches` and `~/.gradle/daemon` | dangerous |
| `conda-clean`, `nuget-cache`, `flutter-cache` | clean | `conda clean --all -y`, `dotnet nuget locals all --clear`, `flutter pub cache clean -f` | dangerous |
| `mise-prune`, `pre-commit-gc` | clean | `mise prune -y`, `pre-commit gc` | dangerous |
| `playwright-cache` | clean | empty `~/Library/Caches/ms-playwright` | dangerous |
| `ios-device-support` | check | `omega mac review assets` (read-only) | safe |
| `xcode-derived` | check | `omega mac review assets` (read-only) | safe |
| `simulators` | check | `omega mac review assets` (read-only) | safe |
| `docker-containers` | clean | `docker container prune -f` | always ask |
| `docker-images` | clean | `docker image prune -f` | always ask |
| `docker-images-all` | clean | `docker image prune -a -f` | always ask |
| `docker-build-cache` | clean | `docker builder prune -a -f` | always ask |
| `docker-volumes` | clean | `docker volume prune -a -f` (deletes data) | always ask |
| `docker` | clean | `docker system prune -a -f` | always ask |
| `trash` | clean | empty `~/.Trash` | dangerous |
| `topgrade-preview` | backend | `topgrade --dry-run` | read-only |
| `topgrade` | backend | `topgrade --yes` | dangerous |
| `mole-clean-preview` | backend | `mo clean --dry-run` | read-only |
| `mole-clean` | backend | `mo clean` | dangerous |
| `mole-optimize-preview` | backend | `mo optimize --dry-run` | read-only |
| `mole-optimize` | backend | `mo optimize` | dangerous |
| `mole-update` | backend | `mo update` | normal |

On Linux the catalogue has the developer-tool steps above (everything that is
not Homebrew casks, the Mac App Store, macOS, Xcode or Mole) plus these, each
one only when its binary is installed:

| id | Category | Command | Risk |
|---|---|---|---|
| `disk` | check | `df -h /` + size of `~/.cache`, Trash, `/var/cache` and `/var/log` | read-only |
| `apt-outdated` `dnf-outdated` `pacman-outdated` `zypper-outdated` | check | `apt list --upgradable`, `dnf check-update`, `pacman -Qu`, `zypper list-updates` | read-only |
| `flatpak-outdated` `snap-outdated` | check | `flatpak remote-ls --updates`, `snap refresh --list` | read-only |
| `journal-size` | check | `journalctl --disk-usage` | read-only |
| `health` | check | uptime and load, a pending restart, memory and swap, inodes, disks, battery | read-only |
| `security` | check | the firewall, automatic security updates, SSH logins, disk encryption | read-only |
| `firmware-check` | check | `fwupdmgr get-updates` | read-only |
| `firmware` | update | `fwupdmgr refresh` and `fwupdmgr update` | dangerous |
| `system-logs` | check | failed units, errors since boot, core dumps, journal and log sizes | read-only |
| `apt` | update | `sudo apt-get update && sudo apt-get -y upgrade` (non-interactive, keeps edited configuration files) | dangerous |
| `dnf` | update | `sudo dnf upgrade --refresh -y` | dangerous |
| `pacman` | update | `sudo pacman -Syu --noconfirm` | dangerous |
| `zypper` / `zypper-dup` | update | `sudo zypper update`, or `dist-upgrade` on Tumbleweed | dangerous |
| `flatpak` | update | `flatpak update -y` | normal |
| `snap` | update | `sudo snap refresh` | dangerous |
| `apt-clean` `dnf-clean` `pacman-cache` `zypper-clean` | clean | the package cache (`pacman-cache` keeps two versions with `paccache`) | dangerous |
| `apt-autoremove` `dnf-autoremove` `pacman-orphans` | clean | packages nothing depends on any more | dangerous |
| `flatpak-unused` | clean | `flatpak uninstall --unused` | dangerous |
| `snap-old` | clean | removes the disabled revisions snapd keeps | dangerous |
| `journal-vacuum` | clean | `sudo journalctl --vacuum-time=2weeks` | dangerous |
| `thumbnail-cache` | clean | empties `~/.cache/thumbnails` | dangerous |
| `trash` | clean | empties `~/.local/share/Trash` | dangerous |

Every step that uses `sudo` is dangerous: omega asks before running it and asks
for the password in its own interface. `omega steps` lists the catalogue of the
system you are on.

Disable steps you never want to run with
`omega config set skip_steps macos,docker,brew-greedy`. Ids of the other
system are accepted, so one configuration can be shared between a Mac and a
Linux machine.

## Languages

The interface (TUI, plain output, help, cards, prompts and errors) is available in
English, Spanish, French, German and Portuguese. The language is chosen from
`OMEGA_LANG`, then `language` in the configuration (`auto` by default), then the
system locale (`LC_ALL`, `LC_MESSAGES`, `LANG`), then English. The agent replies
in the same language.

```bash
omega config set language es
OMEGA_LANG=fr omega analyze
```

## Configuration

File: `~/.config/omega/config.toml` (`omega config path`). Honours
`XDG_CONFIG_HOME`. `omega config check` reports an approval, language, effort,
timeout, `max_turns`, `profile` or `skip_steps` value omega would misread. Saving writes a temporary
file and replaces the config only after it is valid, so a bad edit does not
wipe the previous one.

Your routines (`omega custom`) live beside it in `~/.config/omega/custom.toml`:
`default` names the routine `omega custom` runs, and each `[routines.<name>]`
has `steps` (in running order), `stop_on_fail`, `only_below_free_gb` and
`days` (`mon` … `sun`; a scheduled run skips the other days). See
[Your own routine](tasks.md#your-own-routine).

```toml
provider = "anthropic"          # active provider
model = ""                      # empty or "auto": automatic; or a fixed model id
effort = "medium"               # Claude models only: low|medium|high|xhigh|max
approval = "dangerous"          # dangerous | all | never
language = "auto"               # en | es | fr | de | pt | auto (system locale)
command_timeout = "45m"         # time limit per command
# max_turns = 160               # agent turn ceiling; 0 is no limit; unset uses 80 (200 for a single-session omega full)
# profile = "laptop"            # laptop | desk | ci | dev; empty means unset
# smart_cost_ratio = 2.0       # maximum smart/fast token price ratio at diagnostic startup (0 starts fast)
# model_catalog = "off"         # do not download the public model catalogue (automatic mode then uses built-in names)
# telemetry = "off"             # "on" appends anonymous local events (name, OS, arch, version, time). Never prompts or paths.
# feedback = "ask"              # "off" never offers a GitHub issue after a suite; "ask" (default) offers occasionally when relevant
skip_steps = ["macos"]

[disk_budgets]                    # omega disk limits set <check> <size>
"claude-desktop.vm" = "8.0 GB"

[providers.anthropic]
fast_model = "claude-haiku-5-5"     # optional: override the automatic tiers
smart_model = "claude-sonnet-5-5"
# ultra_model = "claude-opus-5-5"   # omega ultra: the most capable model, used when a step fails and for the deep clean

[providers.ollama]
model = "qwen3:14b"
base_url = "http://localhost:11434/v1"   # optional

[providers.custom]
base_url = "http://localhost:8080/v1"    # required for custom
model = "my-model"
```

| Path | Contents |
|---|---|
| `~/.config/omega/config.toml` | configuration |
| `~/.config/omega/notes.md` | the agent's memory |
| `~/.config/omega/mac.toml` | your rules for `omega mac` |
| `~/.local/state/omega/mac-journal.jsonl` | changes made by `omega mac`, for `omega mac undo` |
| `~/.local/state/omega/backups/<tool>/` | the copy of a tool's file kept before `omega assist` or `omega disk limits` changed it |
| `~/.local/state/omega/runs/*.log` | log of each run (commands, output, approvals, denials, tokens and cost). omega keeps the newest 30 |
| macOS Keychain, service `omega-cli` | API keys on macOS |
| Secret Service, attributes `service=omega-cli account=<provider>` | API keys on Linux with a keyring |
| `~/.config/omega/keys` (mode `0600`) | API keys on Linux without a keyring |
| Windows Credential Manager, generic credential `omega-cli:<provider>` | API keys on Windows |

## Profiles

`profile` in `config.toml` is `laptop`, `desk`, `ci` or `dev`. Empty means unset.
`omega config set profile laptop` (and the same for `desk`, `ci` and `dev`)
rejects any other name. Loading the file applies the preset, and
`omega config show` prints the result.

| Profile | Preset |
|---|---|
| `laptop` | Skips the heavy steps `docker-images-all`, `docker` and `simulators`. If `command_timeout` is still the default `45m`, it becomes `15m`. A timeout you already chose is left as it is. |
| `desk` | The current default. Clears those profile-owned skips and does not change `command_timeout`. Other `skip_steps` stay. |
| `ci` | Skips `trash` and `recycle-bin` by writing them into `skip_steps`, the same bins a scheduled run already skips on its own. If this process is already a scheduled run, they are not written again. |
| `dev` | Keeps update steps and does not skip `brew` (`brew` is removed from `skip_steps` if it was there). |
| unset | Does not add or clear skips. |

`macos` and any other skip you set yourself are kept. The profile owns only
`docker-images-all`, `docker`, `simulators`, `trash` and `recycle-bin`.

## Teaching a step

`omega teaching brew` (alias `omega teach`) prints what topgrade would do,
what Mole would do, and why omega's catalogue step differs. The notes are
static for `brew`, `apt`, `trash`, `clean` and `docker`. An unknown id is an
error. Nothing is downloaded. `--json` prints the same four texts as JSON.

```bash
omega teaching brew
omega teach docker
omega cost estimate --tokens 1000
```

## Energy estimate

A local model run can be given a planning figure for output tokens:
0.3 watt-hours per 1,000 output tokens. That is an estimate, not a
measurement. Kilograms use `grid_kg_per_kwh_assumption` = 0.4 kg/kWh after
converting watt-hours to kilowatt-hours. It is not a reading of the grid.

`omega cost estimate --tokens N` prints `energy_wh_estimate`, `energy_note`,
`grid_kg_per_kwh_assumption` and `energy_kg_estimate`. The same
`energy_wh_estimate` and `energy_note` fields are added to a deterministic
JSON report, and to the session stats sent to the app, only when the token
cost is known or the provider is local (`ollama`, `lmstudio`, `custom`).

## Command reference

```text
omega [task] [options]
```

`update`, `clean`, `analyze`, `health` and `tune` are commands of their own, like `full`, `quick` and `fix`: `omega health --help` shows the help of the health check. `omega update` still works as it always did, and `omega update brew and npm` (three words or more) is still a request in your own words. Every help is in your language, and its options come in groups: the command's own, **Agent options** (the run with a model) and **Options without AI** (with `--no-ai`). For routine tasks, `--no-ai`, `--json`, `--format json` and scheduled runs select the built-in steps. Explicit `--format text`, `-q`, `-v` and `--fail-on-*` require this mode. For example, use `omega health --no-ai --format text --fail-on-warning`. Combining `--json` with `--format text` is invalid. Ambiguous options exit with 64 before hooks or provider lookup, even when no key is configured. Without those options, a missing key still allows supported routine tasks to fall back to built-in steps.

Ctrl+C or SIGTERM cancels the active inventory probe, hook or installation and skips the remaining steps. Changes already made are kept.

| Flag | Description |
|---|---|
| `--provider` | `anthropic`, `openai`, `openrouter`, `opencode`, `ollama`, `lmstudio`, `custom` |
| `-m, --model` | model for this run (no escalation) |
| `--effort` | effort for Claude models |
| `-p, --prompt` | free-form task in natural language |
| `--auto` | apply low-risk improvements without offering them first |
| `-y, --yes` | approve everything except blocked commands and Docker cleanups |
| `-n, --dry-run` | read-only mode |
| `--sudo` | ask for sudo at the start and keep it alive |
| `--no-tui` | plain text output |
| `--once` | exit when the agent finishes instead of asking for more |
| `--only`, `--skip` | `omega full` and `omega ultra`: the stages to run or leave out, by id |
| `-U, --unattended` | `omega full` only: the upkeep stages (doctor, analyze, health, update, clean, docker) with no questions, the sudo password asked once ([more](tasks.md#unattended-runs)) |
| `-v, --version` | version |
| `--no-ai` | run deterministically without calling an AI model. Only `full`, `quick`, `update`, `clean`, `analyze` and `health` exist without it: any other task, and a request in your own words, is an error |
| `--json` | one JSON report on stdout; implies `--no-ai`. `omega full` has none |
| `--format json\|text` | `json` is the same as `--json`, `text` the default; anything else is an error |
| `-q, --quiet` | with `--no-ai`: suppress the progress lines |
| `-v, --verbose` | with `--no-ai`: show the output of every command |
| `--debug` | print debug-level logs to stderr |
| `--fail-on-warning` | with `--no-ai`: exit with 2 if a check warns |
| `--fail-on-outdated` | with `--no-ai`: exit with 2 if outdated packages are found |
| `--fail-on-critical` | with `--no-ai`: exit with 1 if any step fails, checks included (a step that changes something and fails already does) |
| `--max-cost` | finite, nonnegative estimated session cost in USD. `0` (the default) is unlimited. NaN and infinities exit with 64 |
| `--max-turns` | stop after this many turns of the model; `0` is no limit. When omitted, `max_turns` in `config.toml` applies, else `80` (`200` for a single-session `omega full`) |

### Exit status

| Status | Meaning |
|---|---|
| `0` | the run worked |
| `1` | something failed: a step, a check of `omega doctor`, the model or the provider |
| `2` | the run worked, but `--fail-on-warning` or `--fail-on-outdated` found what they look for |
| `64` | a command line omega cannot use: an unknown command, option or value, options that cannot go together, the wrong number of arguments. The message ends with the help to read, and a mistyped word gets the closest names (a typo in `omega config set` offers it); asking for the help of a word that is not a command fails the same way |

A run with `--no-ai` follows the same confirmation rules as the agent: a dangerous step asks at the terminal unless `--yes` was given, `approval = "all"` asks before every step that is not read-only, and the Docker cleanups always ask. With nobody at a terminal such a step is skipped and named. The configuration must load and be valid: a `config.toml` that cannot be read stops the run instead of running with the defaults.

The run without AI speaks your language, its summary included. The JSON report keeps its field names in every language. It has `task`, `timestamp`, `dry_run`, `steps_run` (always a list; each step with `id`, `name`, `category`, `command`, `success`, `exit_code`, `duration` in nanoseconds, `duration_ms` and `output`), `would_run` (under `--dry-run`: the steps that would have run), `skipped` (the steps nobody could confirm, with a `reason`), `outdated_count`, `warning_count`, `total_duration` (nanoseconds), `total_duration_ms` and `summary`.

### JSON for scripts

`--json` writes one document to stdout and nothing else: progress, questions and warnings go to stderr or are left out. The run report (`--no-ai --json`), `omega plan create|show --json` and `omega history --json` are objects with `schema` (`omega.report`, `omega.plan`, `omega.history`) and `schema_version` (now `1`). The published schemas are [report.v1](../schemas/report.v1.json), [plan.v1](../schemas/plan.v1.json) and [history.v1](../schemas/history.v1.json). `schema_version` only grows when a field is removed, renamed or changes meaning; new optional fields keep it, so read the fields you need and ignore the rest. A plan's own `version` is its file format (1 paths, 2 native action), not the JSON contract. Lists keep their shape: `omega restore --json` is a bare array (`[]` when nothing is in quarantine), as are `history --compare` and `history --anonymous`. Check the version before you read, for example `jq -e '.schema_version == 1'` or `(omega history --json | ConvertFrom-Json).schema_version -eq 1` in PowerShell.

When several outcomes apply, the exit status follows this order: a command line omega cannot use exits with `64` before anything runs (even before the configuration or the provider is read); a cancelled run (Ctrl-C) or a failed step exits with `1`, and its report is still written with what did run; only a run that worked can exit with `2` for `--fail-on-warning` or `--fail-on-outdated`.

| Subcommand | Description |
|---|---|
| `omega setup` | setup wizard |
| `omega model [model\|auto] [--provider p]` | choose the model on a card, or set it directly |
| `omega model list [provider] [filter] [--json] [--refresh]` | list models with score and prices (`omega models` still works) |
| `omega docker` | measure Docker and clean what you select |
| `omega menu` | home screen: every command on one screen, started with Enter |
| `omega full [--only a,b] [--skip a,b]` | everything, stage by stage in one interface: choose the stages, see what each does and why, skip, repeat or stop |
| `omega ultra [--review] [--only a,b] [--skip a,b]` | every stage of `omega full` plus the deep clean (`deep`) and every review (`care`), on stronger models: a read-only audit first, then one interactive plan you review and tick; `--review` reopens the saved plan without auditing again; needs a terminal and refuses `--yes`, `--auto`, `--no-ai` and `--json` ([more](tasks.md#everything-deeper-omega-ultra)); `omega deep` is the same |
| `omega magic [--check] [--review] [--only a,b] [--skip a,b]` | checks that omega has every required permission first (Full Disk Access, Automation, App Management on macOS, plus provider and sudo readiness), guides you through granting any that are missing, and then runs the complete two-stage ultra suite ([more](tasks.md#permissions-first-then-the-whole-suite-omega-magic)) |
| `omega unattended [--only a,b] [--skip a,b]` | `omega full --unattended`: upkeep only (checks, updates, caches) with no questions, the sudo password asked once and every approval answered yes; it never changes how you set up the machine |
| `omega mac [status\|login\|background\|menubar\|dock\|shortcuts]` | review what runs at login and in the background, the menu bar, the Dock and shortcut conflicts (AI-guided without a subcommand) |
| `omega mac permissions` | remove privacy entries of binaries and apps that are gone |
| `omega mac access [--check] [--json]` | check the macOS permissions omega needs (Full Disk Access, Automation, App Management, Developer Tools) for the app running it, omega's window and the scheduled job, and help set up what is missing ([more](mac.md#the-permissions-omega-needs-for-itself)) |
| `omega mac apps` | unused apps, Intel-only apps and leftovers of removed apps |
| `omega dev [status\|install [tool…]\|activate]` | review, install and activate languages and developer tools (AI-guided without a subcommand) |
| `omega mac policy [edit]` | your rules (`mac.toml`) and omega's defaults |
| `omega mac undo` | revert changes made by `omega mac` |
| `omega auth set\|remove\|status [--json]` | manage API keys (validated before saving); the JSON has the masked key only |
| `omega config show [--json]\|path\|edit\|check\|set <key> <value>` | configuration (`check` validates it and names the keys omega does not know, such as a mistyped `aproval`; `omega doctor` names them too) |
| `omega steps [--json] [--installed] [--category check\|update\|clean\|backend]` | step catalogue and availability |
| `omega steps show <id> [--json]` | everything about one step: full command, what it does, risk (and whether it always asks), whether it is installed and how to install it, and its last runs by `omega custom` |
| `omega steps run <id>… [-y] [-n]` | run steps without AI; `-n` shows the commands only. `-y` does not answer for a step that always asks, and a step nobody could confirm makes the command fail |
| `omega custom [routine] [--show [--json]\|--dry-run\|-y]` | run a routine (the default one without a name): the steps you chose, in your order, here and without any AI model. A scheduled run on a day the routine does not list does nothing; one started by hand warns and runs |
| `omega custom --set [routine] [id…] [--stop-on-fail id,…] [--only-below-free-gb N] [--days mon,…]` | choose a routine's steps and order in an editor (keys: space add/remove, ⇧↑↓ reorder, `f` stop if it fails, `b` free-space limit, `w` days, `i` ask your model for a recommendation, `d` send machine data with it; each step shows its last duration and the space it freed); with ids, set it directly; with only options, change just those. A first word that is not a step id names the routine. `--days ""` clears the days, `--only-below-free-gb 0` the limit |
| `omega custom --list [--json]`, `omega custom <routine> --default`, `omega custom [routine] --clear` | list the routines with their options, choose the one `omega custom` runs, delete one |
| `omega history [-n N] [--task t] [--since 7d\|2026-11-01] [--json]` | the latest runs, what is still pending and the newest notes on one screen |
| `omega notes [--last N] [--grep text] [--json] [clear]` | the agent's memory, newest first |
| `omega notes compact [--dry-run] [-y]` | remove the notes that repeat a newer one (same words once dates, case and punctuation are left aside), after showing them and a yes; the old file stays as `notes.md.bak`. No AI |
| `omega pending [--all] [--json]` | what earlier runs left for you to do by hand, with how long it has been there; `--all` adds what is postponed, dismissed or done |
| `omega pending dismiss\|snooze <id> <3d\|2w\|1m>\|reopen\|done <id>` | stop runs from repeating an item, postpone it, bring it back or mark it done |
| `omega logs [-n N] [--task t] [--failed] [--json]` | list run transcripts, newest first |
| `omega logs view [n\|file] [--tools]` | print one transcript (the latest if omitted); `--tools` keeps only the tool calls and what they returned |
| `omega doctor [--json]` | check config, key shape, provider, the configured model, your own steps and installed steps, and on macOS the permissions of the app running omega; no chat, no tokens |
| `omega completion zsh\|bash\|fish\|powershell\|install` | completion script, with a description for every command, and automatic installer (`install` reads `$SHELL`; on Windows it writes the PowerShell script and prints the line for your profile). Values complete too: `--provider`, `--effort`, `--format`, `--model` (from the stored catalogue, never the network), `schedule install --task/--interval`, the ids of `pending`, `steps run`, `steps show` and `custom`, and the numbers of `logs view` |
| `omega quick` | the short safe round: with `--no-ai` or no API key it preserves the Trash and clears temporary caches (asking first), shows the battery and the free disk space and counts pending updates |
| `omega net flush\|ping\|ports\|kill\|audit` | network, DNS cache flush, registry ping, port conflict hunter and hosts audit |
| `omega git status\|clean\|gc\|worktrees\|graveyard` | git hygiene across dev folders: pending work, merged branches, agent worktrees (owner + safe-to-drop), idle repos, `git gc` |
| `omega skills [list\|audit]` | the skills of your AI coding agents, who sees each one and what is wrong with them; `--json` for the inventory |
| `omega skills install <folder\|git-url\|owner/repo>` | install the skills of a folder or a repository for every agent (`--skill`, `--to`, `--copy`, `--force`) |
| `omega skills sync\|update\|remove` | share skills with every installed agent, update them from their source, remove them |
| `omega agents [list]` | what closed AI agent sessions left running and the open sessions; `--json` for the report (also `omega claude`) |
| `omega agents kill [pid\|session-id]...` | end what closed sessions left: everything, one process or one session's worth (`--yes`); shared daemons only by PID |
| `omega agents end <pid\|session-id>` | end an open agent session and what it runs (`--yes`) |
| `omega agents idle [--after 2h]` | end the Claude Code sessions idle for longer than `--after`, 30 minutes at least (`--yes`) |
| `omega agents watch [--after 2h] [--every 0]` | report idle sessions and leftovers without ending them; `--every 5m` keeps looking until you stop it |
| `omega assist [tool]` | configuration assistants for Claude Code, Claude Desktop, ChatGPT/Codex, Grok, Docker, Cursor, VS Code, Gemini CLI, Homebrew, Xcode and Ollama; `--yes` applies every recommendation, `--json` |
| `omega assist apply <check> [value]` | apply one check with its recommended value or yours (`--yes`) |
| `omega disk limits [--json]` | what each tool takes on disk and how it is limited |
| `omega disk limits apply\|set <check> <value>\|enforce` | write the recommended limits, set one (a budget: `8GB` or `off`), free what is over its limit (`--yes`, `--dry-run`) |
| `omega mcp` | MCP server on stdin/stdout so AI agents can use omega's commands |
| `omega docs [page]`, `omega docs search <words>`, `omega docs ask <question>` | the manual inside omega: a page, an offline search, an answer from your model |
| `omega disk duplicates\|large\|artifacts` | duplicate file finder by SHA-256, large files, and dev build artifact cleanup |
| `omega audit ssh\|secrets` | SSH directory & key permissions audit, and shell history secret leak scanner |
| `omega privacy [--clean]` | review OS telemetry and safely clean browser caches |
| `omega uninstall <app>` | finds one app by its exact name and what it left behind (preferences, caches, app support), and moves it all to the Trash after asking |
| `omega schedule install\|status\|uninstall` | automated background maintenance with native daemons (launchd, systemd, Windows Task Scheduler); `--interval daily\|weekly\|monthly`, `--task quick\|update\|clean\|full\|analyze\|health\|custom`. The job runs `omega <task> --yes --no-tui --no-ai`: the built-in steps, never the model, and it never empties the Trash |
| `omega rollback` | inspect and restore safety filesystem snapshots (APFS, Btrfs, Windows System Restore) |
| `omega restore [path]` | list copies or restore the latest by path, one generation with `--id`, or unexpired copies with `--all`. Occupied destinations are preserved. |
| `omega purge` | permanently remove expired copies after confirmation. Preview with `--dry-run` or `--json`. Without a terminal, deletion requires `--yes`. The old `omega restore --expired` exits with 64 without deleting anything. |
| `omega plan [path…]` | write a content-addressed cleanup plan (SHA-256); `omega plan show`; `omega plan apply [--yes] [file]` checks the digest, identities and contents before acting. Purge actions require `--allow-purge`. Older plans without snapshots must be regenerated. Use `omega plan check --json` for a read-only check (validity and cause, exit 0 or 1) |
| `omega export [file]` | write the machine's blueprint to omega-blueprint.json (mode `0600`): Homebrew formulae and casks, global npm packages, pipx packages, the developer tools found (for reference), omega's settings and your routines (`custom.toml`). What could not be listed is named |
| `omega export diff <a.json> <b.json>` | packages and settings in one blueprint and not the other (hostname, date and version ignored); `--json` |
| `omega rescue [--log file] [--snapshot]` | name the first failed catalogue step in a run transcript. `--snapshot` creates a restore point; restoring stays `omega rollback` |
| `omega telemetry [status\|on\|off\|path]` | anonymous local events, off until `on`. A line is a name, the OS, the architecture, the version and the time |
| `omega steps verify <file>` | check the HMAC-SHA256 of a community step (`--key` or `~/.config/omega/steps.key`) |
| `omega steps sign --id ID --command CMD` | print that HMAC. omega does not ship a key |
| `omega bootstrap <file> [-n] [-y] [-f]` | show what a blueprint would install and restore, then do it after a yes at the terminal (or with `-y`); `-n` shows the plan only. Routines that differ from this machine's `custom.toml` replace it only after a yes at the terminal or with `--force` (the old file stays as `custom.toml.bak`) |
| `omega shell` | interactive maintenance REPL console |
| `omega man [--output dir]` | the man page (in English in every language): shown with `man` at a terminal, printed as troff anywhere else (`omega man > omega.1`); `--output` writes `dir/omega.1` |
| `omega fix ["error…"]`, `… \| omega fix -`, `omega fix --log <file>` | the model diagnoses an error and fixes it: one you describe or paste, one read from stdin, or a log file; with nothing given, why topgrade fails. Choose one source, including `--prompt`. Empty input or more than 256 KiB (262144 bytes) exits with 64. Select a smaller excerpt yourself. Omega masks recognized credentials before sending or recording the input. Review logs for other sensitive data and prefer stdin to keep text out of shell history. Agent options only |

`omega logs --json` and `omega history --json` give each run with `n` (the number `logs view` takes), `file`, `path`, `when`, `task`, `model`, `cost_usd`, `failed_tools`, `ended` and `bytes`. `omega pending --json` gives the items as they are stored (`id`, `text`, `status`, `first_seen`, `last_seen`, `seen`, `until`); `omega notes --json` the notes with `day` and `text`.

`omega logs view` prints the newest transcript, `omega logs view 2` prints the second row of `omega logs`, and `omega logs view <file>` prints that file. A new run deletes older transcripts until 30 remain.

`omega doctor` prints the version and, after asking GitHub for the latest release, whether a newer one exists (an old version is reported, not counted as a failure). It then loads the config, checks that a cloud key is present and shaped like a key (no spaces, not a URL, long enough), and asks the provider whether it is reachable. A cloud provider is asked for its model list. A local one is probed at `<base_url>/models`. Neither call sends a chat message. When `model`, `fast_model` or `smart_model` is set to a name other than `auto`, and the provider returned at least one model id, doctor fails if that name is not in the list. A file in `steps.d` that does not parse, or a step in one that omega leaves out, counts as a failed check. The command then lists catalogue steps that are installed on this machine. It exits with status 1 when the config, the key, the provider or a configured model check fails. A missing optional tool does not.

`omega steps --json` prints the catalogue as a JSON list. Each step has `id`, `name`, `command`, `category_id` (`check`, `update`, `clean` or `backend`), `risk_id` (`read-only`, `normal` or `dangerous`), `available` (what it needs is installed) and `skipped` (turned off in `skip_steps`). `category`, `risk`, `dangerous` and `installed` are there too; `category` and `risk` are in your language, so a program should read the `_id` fields.

`omega doctor --json` prints one JSON document and nothing else: `ok`, `lines` (the report as text), `version`, `config` (`path`, `ok`, and `error` when it is not), `provider` (`name`, `ok`), `custom_step_problems` and `steps` (the same list as `omega steps --json`). It exits with status 1 when `ok` is false.

`omega restore --json` always returns an array, including `[]` for an empty journal. Each entry has `id`, `original`, `moved`, `size` in bytes, `category`, `moved_at`, `expires_at` and `expired`. Optional `size_incomplete` is true when the size understates the tree (unreadable paths during the walk). Dates use RFC 3339. A zero TTL uses the default retention. Moving the same path again creates a separate generation. For conflicts, move the current file somewhere safe before retrying by ID.

`omega purge --json` reports `dry_run`, total `size` and `entries`. With `--yes`, check each entry’s `deleted` flag and optional `error`. The optional `audit_error` indicates an incomplete audit trail. Failed items stay in the journal and the command exits with 1. Check the audit log with `omega doctor --json`. If a plan partially succeeds, review the printed pending plan before retrying.

`omega bootstrap` inventories the requested package managers on every run. Already installed packages are skipped. If a listing fails, fix the indicated manager and rerun the same blueprint. `omega bootstrap` refuses a blueprint in which a package name is anything but a name (letters, digits and `@ / . _ + -`, not starting with `-`), and never runs anything without showing it first. It restores omega's settings except `approval` and a provider's `base_url`, which keep the value this machine has, and keeps the previous file as `config.toml.bak`. The developer tools listed in a blueprint are not installed; `omega dev install` does that. It exits with an error when an installation fails.

Your own steps live in `~/.config/omega/steps.d/*.toml`. A step needs an `id` and a `command`; `category` is `check`, `update`, `clean` (the default) or `backend`, and `risk` is `read-only`, `normal` (the default) or `dangerous`. A step whose command the safety policy blocks, or whose `id` is one of omega's own steps, is left out, and a file that another user of the machine can write (or that belongs to another user) is not read. That, a file that does not parse, or a step with another category or risk, is reported on stderr when omega starts and by `omega doctor` and `omega config check`. The same files may hold `[hooks]`: `pre_<task>` runs before a task and stops it when it fails, `post_<task>` runs after it, and `on_error` runs when the task failed. Hooks run with and without `--no-ai`; under `--dry-run` they are named, not run. A request in your own words has no hooks.

`omega config edit` and `omega mac policy edit` open `$VISUAL`, then `$EDITOR` (either may hold arguments, as in `code -w`), then `nano`, or `notepad` on Windows.

A 429, a 5xx or a dropped connection on Anthropic or an OpenAI-compatible provider is retried three times. The wait is the `Retry-After` value when the server sends one (a number of seconds or an HTTP date), and never more than 30 seconds. Otherwise the wait is 2s, then 4s, then 8s. Any other 4xx is reported immediately.
