# How it works, development and releasing

[omega](../../README.md) › [Manual](README.md) › How it works, development and releasing

- [How it works](#how-it-works)
- [Development](#development)
- [Releasing](#releasing)

## How it works

```text
            ┌──────────────┐   events   ┌──────────────────────┐
  task ───▶ │    agent     │ ─────────▶ │  TUI / plain output  │ ──▶ you
            │ (loop + AI)  │ ◀───────── │ (approvals, cards)   │
            └──────┬───────┘  decisions └──────────────────────┘
                   │ tools
   ┌───────────────┼───────────────────────────────────────────────┐
   │ system_info  list_steps  run_step  run_command  disk_usage   │
   │ read_file  write_file  remember  propose_actions             │
   │ config_hints  official_docs  web_search  fetch_url           │
   │ mac_inventory  mac_change  mac_policy                        │
   └───────────────┬───────────────────────────────────────────────┘
                   │ risk classifier (safety)
                   ▼
           runner: zsh -lc, stdin closed, timeout, live output
```

1. omega sends the model a system prompt (role, workflow, rules, disabled steps
   and notes from previous runs) and the task.
2. The model answers with text and/or tool calls.
3. Each call goes through the approval policy: it runs, you are asked, or it is
   rejected. Read-only calls from the same answer run together; a change, or a
   question, keeps the batch in order. Results go back to the model trimmed to
   the first 2 KB and the last 8 KB, including when a single line is huge.
4. When a catalogue step fails and the model is on the fast tier, omega switches
   to the smart tier for the rest of the session.
5. The loop continues until the model stops asking for tools. In interactive
   mode you can keep the conversation going.

Code layout:

```text
cmd/omega/             entry point
cmd/omega-gui/         desktop app (Wails webview, build tag gui) and its frontend
cmd/omega-gui-bridge/  headless JSON bridge for the native macOS app (no webview)
macos/                 SwiftUI native macOS app (OmegaNative.app)
internal/cli/          commands (setup, model, docker, mac, auth, config, steps, notes, logs, doctor), key checks
internal/agent/        agent loop, tools, config hints, web tools, prompt, events, run log
internal/llm/          providers (Anthropic SDK, OpenAI-compatible, OpenCode), tiers, prices
internal/safety/       command risk classifier
internal/runner/       command execution in its own session with live output
internal/sudo/         sudo bridge: wrapper, askpass helper and password checks
internal/steps/        step catalogue
internal/macos/        login and background items, menu bar, Dock, keyboard shortcuts, defaults, undo journal
internal/ui/           TUI (Bubble Tea, glamour), selection cards, plain output
internal/skills/       skills of the AI coding agents: inventory, audit, install, share, update, remove
internal/gui/          bridge between the agent's events and any desktop frontend
internal/guiapp/       shared desktop backend (sessions, settings, tools) used by Wails and the native app
internal/guirpc/       newline JSON protocol between omega-gui-bridge and the SwiftUI app
internal/i18n/         translations (en, es, fr, de, pt)
internal/demo/         scripted session for screenshots
internal/site/         builds the website: one page per language in internal/i18n
internal/config/       configuration and paths
internal/secrets/      API keys: macOS Keychain, Windows Credential Manager, Linux Secret Service or a 0600 file
site/                  the website's templates and its strings in each language
docs/                  website as GitHub Pages serves it (built from site/) and README assets
docs/manual/           this manual
Formula/omega.rb       template of the Homebrew formula (not an install path)
Casks/omega-app.rb     the desktop app's cask, copied to the tap by a release
```

## Development

```bash
make build     # builds ./bin/omega
make test      # risk classifier, agent loop, model plan, cards, translations, omega mac
make lint      # gofmt + go vet
make cross     # linux, macOS and windows binaries under ./bin
./bin/omega --demo                 # scripted session, no API calls, no real commands
scripts/capture.sh                 # re-record README and Pages captures from that binary
```

### Go modules: no public library API

There is **no** `pkg/` and no supported Go SDK. Import paths under
`github.com/lcajigasm/omega/internal/...` are for this repository only; they
may move or break without a major version bump. External integrations should
use the **CLI** (`omega … --json`), **MCP** (`omega mcp`), or the versioned
JSON envelope in [`docs/AGENTS.md`](../AGENTS.md) /
`internal/agentcontract` — treating the CLI process as the boundary, not
linking against omega as a library.

### Binary size and Charm stack

After `make build`, `make audit-binary` (or `scripts/binary_audit.sh`) prints
the stripped CLI size and every `charmbracelet/*` package linked into
`./cmd/omega`. Baseline on darwin/arm64 around **v0.47** (trimpath, `-s -w`):
about **37–39 MB**. The live TUI stack is Bubble Tea + Bubbles + Lip Gloss +
Glamour; `huh` / `harmonica` may still appear in `go.mod` without being
linked into the CLI — drop unused requires when a release notes a size
regression.

### Website

The website is in the languages the app speaks. `site/` holds the pages as
templates (`index.html`, `privacy.html`, `404.html`) and one table of strings
per language (`site/i18n/en.json`, `es.json`, `fr.json`, `de.json`,
`pt.json`). `make site` writes `docs/`: English at the root and each other
language in its folder (`docs/es/`, `docs/fr/`, ...). GitHub Pages serves
`docs/` as it is, so the built pages are committed.

```bash
make site                          # writes docs/*.html and docs/<lang>/*.html from site/
```

To change a text, edit it in `site/i18n/en.json` and in the other four
tables, then run `make site`. To change the layout, edit the template. Do not
edit `docs/*.html` by hand: `go test ./internal/site` fails when `docs/` is
not what `site/` builds, when a language the app has is missing or lacks a
string, and when a translation changes a command, a key or the markup.
The styles, the script and the captures (`docs/styles.css`, `docs/main.js`,
`docs/assets/`) are shared by every language and edited in place.

Two parts of the page come from the program itself, not from the tables.
The step catalogue (`docs/catalog.json` and one per language) is
`internal/steps` written out, with each step's command and risk, so it
changes when the catalogue does. The risk examples are classified by
`internal/safety` when the page is built, and the box where a visitor types
a command runs that same package in the browser: `make site` compiles
`internal/site/wasm` to `docs/classify.wasm` and copies Go's loader next to
it (`docs/wasm_exec.js`). Run `make site` after changing the catalogue or the
classifier; the test catches a stale catalogue, not a stale `classify.wasm`.

The page's captures are the ones under `docs/assets/`. The session at the top
moves a camera over two of them (`confirm.png`, `summary.png`): each step in
the template names a rectangle of the capture in its own pixels, so check
those rectangles after recording the captures again.

### Wiki

The [GitHub wiki](https://github.com/lcajigasm/omega/wiki) holds this manual,
page by page. It is a copy: edit `docs/manual/`, then write the wiki's pages
from it into a clone of `omega.wiki.git` and push that.

```bash
git clone https://github.com/lcajigasm/omega.wiki.git ../omega.wiki
scripts/sync_wiki.py docs/manual ../omega.wiki   # every page but Home, Roadmap, sidebar and footer
```

### Desktop app

The desktop app is the same agent in a window. On **macOS** it is a native
SwiftUI app (`macos/`, `make gui-app`); on **Linux and Windows** it is still the
Wails webview binary (`cmd/omega-gui`). Both share a sidebar of views that stay
one click away while a session runs.
**Maintenance** has the tasks and a field to ask in words; **Session** has the
steps with their live output and the cards for approvals, selections and the
sudo password; **History** reads the saved transcripts; **Tools** runs the
checks that need no model and no key (registry latency, listening ports, hosts
and proxies, SSH keys, secrets left in the shell history, the privacy review,
large and duplicate files, stale build folders, repositories, the schedule,
snapshots and the blueprint export), each one the `omega` command of the same
name with what it prints shown in the window; **Skills** lists the skills of
your AI coding agents and installs, shares, updates and removes them, as
`omega skills` does; **Status** runs the
checks of `omega doctor`, turns steps on and off and shows the notes; and
**Settings** has the provider and its key, the model, the language and the
rest of `omega config set`. The language changes at once, without restarting.
The native macOS app and the Wails window share the agent, the safety policy,
the configuration and the translations with the command through
`internal/guiapp` (Wails binds it directly; SwiftUI talks to
`omega-gui-bridge` via `internal/guirpc`). What the views ask of omega is in
`internal/cli/guiapi.go`, and the tools in `internal/cli/toolsapi.go`: a list
of commands the app may run, so a tool is never anything the terminal does not
have. The commands that delete (`omega git clean`, `omega uninstall`,
`omega privacy --clean`) ask on a terminal and are not offered in the window.
Removing a skill is: the button asks for a second click, links are deleted and
folders go to the trash. On Linux/Windows the window is still built with
[Wails](https://wails.io) on the system webview.

A release publishes
`omega-macos-universal.dmg` (`Omega.app`, Apple Silicon and Intel),
`omega-gui_<version>_linux_{amd64,arm64}.tar.gz` and
`omega-gui_<version>_windows_{amd64,arm64}.zip`, and on macOS it installs with
`brew install --cask lcajigasm/tap/omega-app`. Release builds of `Omega.app`
are Developer ID signed, notarized, and stapled (ticket on the `.app` and on
the DMG) so Gatekeeper accepts them after brew or a Finder copy. Local
`make gui-app` / `make gui-dmg` stays ad-hoc signed and not notarized, so a
quarantined local build still needs
`xattr -dr com.apple.quarantine ./bin/Omega.app` once.
The Windows build is Authenticode-signed when the release secret `WINDOWS_CERT_PFX` (a base64 `.pfx`) and `WINDOWS_CERT_PASSWORD` are set. Without them the zip stays unsigned and SmartScreen warns. A certificate that is new still warns until SmartScreen has seen the signed binary enough times to give it reputation; signing does not clear that history by itself.
The command stays its own formula; the two share configuration and keys.

![The omega app asking before it runs a fix](../assets/gui-confirm.png)

*Recorded from the app by `scripts/capture_gui.mjs`, in its demo mode.*

```bash
make gui                           # Wails webview binary (Linux/Windows; optional on macOS)
make gui-app                       # macOS: native SwiftUI ./bin/Omega.app (ad-hoc, omega.dev)
make gui-dmg                       # macOS: native app in ./bin/omega-macos-universal.dmg
make gui-bridge                    # headless JSON bridge embedded in Omega.app
make gui-wails-app                 # macOS only: deprecated Wails bundle as ./bin/OmegaWails.app
./bin/omega-gui --demo             # Wails scripted session (captures / Linux/Windows)
open bin/Omega.app --args --demo   # native macOS app (bundle id …omega.dev)
node scripts/capture_gui.mjs       # re-record the Wails captures (docs/assets/gui-*.png)
```

On macOS, **Omega.app is native SwiftUI** (`macos/`). It talks to
`omega-gui-bridge` over newline-delimited JSON (`internal/guirpc`). Local
`make gui-app` uses bundle id `io.github.lcajigasm.omega.dev` and display
name `omega-dev` so Spotlight/Dock do not confuse it with the notarized
Homebrew cask (`io.github.lcajigasm.omega` in `/Applications`). Opening the
ad-hoc local copy under the production id is what triggers Gatekeeper's
"Apple cannot verify omega" dialog. The Wails webview app is deprecated on
Darwin (still built for Linux/Windows releases and as `make gui-wails-app`
for comparison). Both frontends call the same backend in `internal/guiapp`.
Building `gui-app` needs the Swift toolchain (full Xcode preferred; Command
Line Tools work for the current sources).

On Linux it needs `libgtk-4-dev` and `libwebkitgtk-6.0-dev` to build and GTK 4
with WebKitGTK 6.0 to run. The agent's events reach the window through
`internal/gui`, which has no toolkit in it and is tested like the rest.

Terminal captures in the README are produced only by `scripts/capture.sh`
(see [CONTRIBUTING.md](../../CONTRIBUTING.md)).

To teach `omega mac` about an app, add its bundle id to a category in
`internal/macos/policy.go`, or its default global shortcut to `knownAppHotkeys` in
`internal/macos/hotkeys.go`. To add a step, edit `internal/steps/steps.go` (and add a `step.<id>`
translation). To add configuration hints, edit `internal/agent/hints.go`. To add a
provider, implement `llm.Provider` in `internal/llm/` and register it in
`llm.Providers` and `llm.New`.

## Releasing

A release is one click. With CI green on `main`, start the release workflow
and say which part of the version goes up:

```bash
gh workflow run release.yml -f bump=minor     # 0.18.0 -> 0.19.0; patch and major work the same
gh workflow run release.yml -f version=1.0.0  # or name the version
```

The same form is in the Actions tab, under **release** → **Run workflow**.
The workflow works out the next version from the latest tag
(`scripts/next_version.sh`), runs the linter and the tests on `main`, creates
the tag on that commit and publishes everything below. It refuses to start
from a branch other than `main` or for a tag that exists. Pushing a tag
`vX.Y.Z` by hand still releases that tag the same way.

The workflow builds the archives, publishes them with `SHA256SUMS` on GitHub
Releases, and rewrites `Formula/omega.rb` in this repository (version and the
sha256 of each archive) on `main`. That commit goes on top of `main` as it is
when the builds end, which may be ahead of the tag. That file is a template,
not an install path. The workflow does not move the tag.

The same run builds the desktop apps: on macOS the **native** universal disk
image (`scripts/package_macos.sh` → `omega-macos-universal.dmg` with
`Omega.app`), and on Linux/Windows the **classic** Wails `omega-gui` archives.
`package_macos.sh` signs nested binaries, notarizes and staples `Omega.app`,
then builds, notarizes and staples the DMG. The homebrew-tap update refuses a
new `omega-app` cask bump unless the released `.app` has a stapled notary
ticket. `SHA256SUMS` lists every archive, and `Casks/omega-app.rb` here gets
this version and the sha256 of the macOS disk image (the Linux/Windows builds
are not Homebrew casks).

The same run pushes the container image to GitHub Packages
(`ghcr.io/lcajigasm/omega`, from the `Dockerfile`) for linux/amd64 and
linux/arm64, tagged with the version, its minor and `latest`, with a
provenance attestation and an SBOM. It uses the workflow's own token. CI
builds and runs the same image on every pull request. To build it here:

```bash
docker build --build-arg VERSION=$(git describe --tags --always) -t omega .
```

`brew install` reads [`lcajigasm/homebrew-tap`](https://github.com/lcajigasm/homebrew-tap).
When `HOMEBREW_TAP_TOKEN` is set here, the release **pushes** that tap's
`Formula/omega.rb` and `Casks/omega-app.rb` as soon as the archives are
published (same checksums as the formula commit on this repo), so brew sees
the new tag within a minute. The token is a fine-grained PAT with
**Contents: Read and write** on `lcajigasm/homebrew-tap` only (Actions is not
required). A rejected or expired token fails the release's tap step so it is
fixed instead of leaving brew on the previous version.

The tap's own `update` workflow still runs on a schedule (and for other
formulae). GitHub often delays those cron events; treat it as a backstop, not
the primary path. Without the secret the release is still complete and
`verify-taps` waits for the schedule.

`verify-taps` reads `Formula/omega.rb` and `Casks/omega-app.rb` from the tap
on the public GitHub API (no token) and compares their version with the tag.
It tries again every 5 minutes for up to 75 minutes, and the run fails if
either is still on another version. A release created by the workflow token
does not start other workflows, so the release job starts this one. Check a
tag by hand with:

```bash
gh workflow run verify-taps.yml --ref main -f tag=v0.10.0
```
