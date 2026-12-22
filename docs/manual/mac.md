# Your Mac

[omega](../../README.md) › [Manual](README.md) › Your Mac

- [Your Mac: login, background, menu bar, Dock and shortcuts](#your-mac-login-background-menu-bar-dock-and-shortcuts)
- [Privacy permissions, apps and leftovers](#privacy-permissions-apps-and-leftovers)

## Your Mac: login, background, menu bar, Dock and shortcuts

Apps add themselves to login, keep helpers running in the background, fill the
menu bar, pin themselves to the Dock and take global keyboard shortcuts that
other apps already use: ChatGPT, Claude, Copilot, Alfred and Raycast all default
to ⌥Space, Things to ⌃Space (macOS's input source switch). `omega mac` puts you
back in charge.

```bash
omega mac               # guided review with AI: cards for each area, applies what you pick
omega mac --auto        # the AI applies the low-risk suggestions itself and offers the rest
omega mac status        # overview of every area, changes nothing
omega mac login         # apps that open at login
omega mac background    # launch agents, daemons, app helpers and background tasks
omega mac menubar       # menu bar apps: quit, stop at login, hide
omega mac dock          # unpin apps that are gone or unused, Dock settings
omega mac shortcuts     # who keeps each contested shortcut
omega mac permissions   # privacy entries of binaries and apps that are gone
omega mac access        # the macOS permissions omega itself needs, and their setup
omega mac apps          # unused apps, Intel-only apps and leftovers
omega mac policy        # your rules and omega's defaults (policy edit to change them)
omega mac undo          # review reversible changes
```

The subcommands work without AI. Each one shows a card with omega's suggestions
already ticked; you untick or tick more and press Enter.

**Defaults.** omega sorts every app and job into a category and suggests from it:

| Category | Examples | Suggestion |
|---|---|---|
| updater | Google Updater/Keystone, Adobe, Microsoft AutoUpdate, Zoom | off at login and in the background: the app or Homebrew updates it |
| open when needed | ChatGPT, Claude, Slack, Spotify, Discord, Docker Desktop, browsers, editors | not at login, not in the background |
| essential | VPNs, 1Password, Little Snitch, Dropbox, Logitech, Karabiner, Alfred, Raycast, Bartender, Ice, Thaw | keep |
| Apple | `com.apple.*` | never touched |
| unknown | anything else | the AI works out what it is (developer, path, web search) and recommends |

Launch jobs whose program is no longer installed are always suggested for
removal, as are Dock apps that are gone; Dock apps not opened in 90 days are
offered (not ticked).

**Keyboard shortcuts.** omega reads macOS's own shortcuts
(`com.apple.symbolichotkeys`), the shortcuts apps store with the
KeyboardShortcuts and MASShortcut libraries (Shottr, Rectangle and many more),
and the known defaults of popular apps that only store a shortcut once you change
it. When two want the same combo, it suggests who keeps it: essential macOS
shortcuts first (screenshots, Mission Control), then shortcuts you set on purpose,
then launchers and utilities, then the rest of macOS, and last the apps that
claim a shortcut on install. You choose on a card; the others move to a free
combo (⌃⌥Space, ⌥⇧Space…), and omega writes it where it can or opens the app and
tells you where to change it. Input source shortcuts on a Mac with a single input
source count as unused.

**Your rules** live in `~/.config/omega/mac.toml` and always win over the
defaults. `omega mac shortcuts` and the AI (with the `mac_policy` tool) save your
decisions there, so the next review suggests the same:

```toml
[startup]
keep = ["Claude", "net.mullvad.*"]       # app name, bundle id or launchd label; * is a wildcard
disable = ["com.google.keystone.*"]

[menubar]
hide = ["Docker"]

[dock]
remove = ["App Store"]
add = ["/Applications/Ghostty.app"]
autohide = true
show_recents = false

[shortcuts.owners]
"opt+space" = "ChatGPT"
"ctrl+space" = "macOS"
"opt+shift+cmd+space" = "none"           # nobody: turn it off everywhere
```

**How changes are made.** Every change is a visible command and has an inverse,
recorded in `~/.local/state/omega/mac-journal.jsonl` for `omega mac undo`:

| Change | Command |
|---|---|
| launch agent or helper off | `launchctl bootout` + `launchctl disable gui/<uid>/<label>` (daemons need sudo, asked on the password card) |
| app no longer opens at login | System Events `delete login item`; an app that adds itself to the list is not there, so omega opens the Login Items pane and says so |
| macOS shortcut | `defaults write com.apple.symbolichotkeys … -dict-add <id>` + `activateSettings -u`, no logout needed |
| app shortcut (KeyboardShortcuts, MASShortcut) | quit the app, `defaults write`, open it again |
| Dock | edits `persistent-apps` and restarts the Dock |

Some things macOS only lets you change by hand: an app's switch under "Allow in
the Background", an app that adds itself to the login items, what is left over
in the system-wide privacy lists, menu bar visibility, and shortcuts of apps
that keep them in their own storage. omega knows which ones they are before it
tries: the agent does not offer them as changes it will apply, it lists them
together as what is left for you, opens the right settings pane or app once and
tells you what to change. `disable:<bundle id>` reaches the item that is on:
an app and its background entry share the id, and macOS keeps a switched-off
record for every app that once asked to open at login. Reading the login and background items uses `sfltool dumpbtm`, which
can take up to a minute; omega caches it for an hour and refreshes it after a change.

## Privacy permissions, apps and leftovers

### Permissions that point at nothing

macOS records a permission for a command-line binary by its path. An app that
ships its own `node` in a folder named after its version (Claude Desktop does)
gets a new entry with every update, and the old ones stay: System Settings →
Privacy & Security ends up with a row of items all called `node` and nothing to
tell them apart. Uninstalled apps leave their entries too.

```bash
omega mac permissions
```

omega reads the privacy database (TCC), names every binary with the version
found in its path (`node 2.0.14`), and marks:

| Entry | Suggestion |
|---|---|
| a binary whose path no longer exists | remove (ticked) |
| a bundle id with no app in `/Applications`, inside another app, in Application Support or known to Spotlight | review (not ticked) |
| an older version of a binary that still exists, when a newer version in the same place has the same permission (`claude-code/2.0.9/node` next to `2.0.31/node`, or two nvm versions) | review (not ticked) |
| Apple's own entries, the newest version of each binary, and anything else that still exists | keep |

Run `omega mac permissions --prune --dry-run` to count candidates and
manual decisions. A path, a system decision, an Automation target, an
ambiguous match or an unreadable policy requires individual review in
System Settings → Privacy & Security. An unavailable database means coverage
is incomplete. Full Disk Access cannot open a sealed database.

A reset is irreversible. For an eligible individual app, Omega checks the
current decision, uses Apple's per-client reset and verifies the result.
A failed command or an unreadable result cannot count as a verified reset.
Omega leaves the privacy databases and the privacy daemon under system control.
The Local Network list is outside this review.

### When macOS blocks omega itself

macOS gives a permission to the app that runs omega: your terminal, or the
desktop app. When a command of a session is stopped for lack of one (reading
the privacy database or Mail without Full Disk Access, a script that needs
Automation or Accessibility, a look into Documents you once refused), omega
does not just report it. A card names the permission and the app, and offers:

- **Open System Settings on that permission.** omega opens the right pane,
  waits while you turn it on, and runs the command again. Full Disk Access,
  Accessibility and the other system-wide permissions have no dialog of their
  own: this is the only way to grant them.
- **Have macOS ask me again**, for the permissions macOS asks about itself
  (Desktop, Documents, Downloads). omega forgets your earlier
  answer for that app with `tccutil reset`, and macOS shows its dialog when
  the command is retried.
- **Continue without it.** That part is left out and named in the summary.

Each permission is asked once per session. Full Disk Access usually takes
effect only after the app is quit and opened again; when the retry is still
blocked, omega says so instead of asking twice. Without anybody to answer (a
scheduled run) nothing is opened, and the summary says which permission was
missing. `omega mac permissions` and the other `omega mac` commands offer to
open the Full Disk Access pane too when they cannot read your list.

### The permissions omega needs for itself

```bash
omega mac access            # report, then help with what is missing
omega mac access --check    # report only; exit status 1 when something omega needs is missing
omega mac access --json     # the same checks as JSON
```

macOS gives each permission to a process, not to omega: the app omega runs in
holds it. A binary such as Homebrew's `omega` has none of its own and inherits
those of the terminal (Terminal, iTerm, Ghostty, Warp, VS Code, Claude) or of
omega's window. The scheduled maintenance is a launchd job with no app above
it, so macOS asks about the `omega` binary itself. `omega mac access` checks each
of these separately: the app running this omega, omega's window when it is
installed, and the scheduled job when there is one.

| Permission | What fails without it | Who needs it |
|---|---|---|
| Full Disk Access | reading the privacy database (`omega mac permissions`), Mail's and Safari's caches, `~/Library/Containers` | every holder |
| Automation → System Events | listing and removing login items | the terminal and omega's window |
| App Management | moving another developer's app to the Trash, Homebrew updating or removing casks | the terminal and omega's window |
| Developer Tools | nothing: macOS skips its malware scan of what the terminal runs, so updates and builds are faster | the terminal (optional) |

Each one shows **on**, **missing** or **cannot tell**. Every check only reads:
for the process running omega, Full Disk Access is tested by opening your
privacy database, the file only that permission opens; the rest comes from the
privacy databases. Your own database (where Automation is kept) is readable only
with Full Disk Access, so without it Automation shows *cannot tell*. When System
Settings lists Full Disk Access as on yet omega is still blocked, omega says the
app has to be quit and opened again, or that something (an AI agent's sandbox,
for example) runs omega in a sandbox no permission lifts.

In a terminal, omega then goes through what is missing, one permission at a
time, and asks before each:

- **Automation** has a dialog of its own. omega sends System Events a harmless
  Apple event (it asks its name) so macOS shows the dialog for the app running
  omega. After a refusal, review the System Events target in Settings.
  Other Automation decisions for the same app stay in place.
- **Full Disk Access, App Management and Developer Tools** can only be turned
  on by hand. omega opens System Settings on that list and shows the app (or the
  `omega` binary, for the scheduled job) in Finder, ready to drag into the list;
  it waits for Enter and checks again. Full Disk Access reaches a running app
  only after it is quit and opened again, so omega tells you to reopen it and
  run `omega mac access` again.

omega never writes a permission into `TCC.db`: macOS does not allow it, and
omega's safety rules block any command that tries. A Homebrew binary is
recorded by its path, which changes with every `brew upgrade omega`: give the
scheduled job its permission again after an upgrade. `omega doctor` shows one
line with what the app running it lacks.

### Apps and what they leave behind

```bash
omega mac apps
```

- **Apps to review**: not opened for 180 days (Spotlight's last-used date), or
  with no Apple silicon build on an Apple silicon Mac. Each shows its size and
  whether it came from Homebrew or the App Store. Nothing is ticked: you decide
  which apps go. A cask is removed with `brew uninstall --cask`; any other app
  is moved to the Trash.
- **Leftovers**: folders and files in `~/Library` (Application Support, Caches,
  Preferences, Saved Application State, HTTPStorages, WebKit, Logs) named after
  the bundle id of an app that is not installed, from 5 MB up. They are moved to
  one folder in the Trash; `omega mac undo` puts every file back. Leftovers of a
  vendor that still has another app installed are flagged, since the apps may
  share them. `~/Library/Containers` is not read: doing so makes macOS ask for
  the "data from other apps" permission.

Rules in `mac.toml` silence either list: `[permissions] keep = ["node"]`,
`[apps] keep = ["Xcode"]`.

## Read-only reviews

Run `omega mac review updates` for JSON with the original Software Update
listing and a decision for each patch, major upgrade and developer tool.
An empty `Deferred` field means the preliminary checks passed. Install the
chosen item in System Settings. Omega never requests a restart in this review.
It defers major upgrades, restart requests, managed or unknown enrollment,
unconfirmed volume ownership, battery operation and less than 10 GiB of free
APFS capacity. That threshold cannot guarantee that an installer will fit.
A volume owner still needs to authorize installation.

Use `omega update apps --json` for stable releases and `omega mac review beta`
for beta feeds (Sparkle beta channel, GitHub prereleases; never drafts).
Inspect `ownership` before following a handoff. Each copy gets one `owner`:
the App Store receipt, a Homebrew cask, MacPorts, an installer receipt or,
when no manager claims it, its own updater. Duplicate bundle IDs, two managers
or the same cask in both Homebrew prefixes give `choose manually` with the
`candidates`; nothing updates that app until you keep one. Casks are read
from each prefix's Caskroom, so `brew_installations` tells Apple silicon
(`/opt/homebrew`, arm64) from Intel (`/usr/local`, x86_64, Rosetta) and
`mixed_homebrew` is true when both exist. `rosetta_installed` and
`rosetta_receipt` report Rosetta. Receipts can outlive an installation.
Each update shows `provenance` (feed scheme and host, or the GitHub
repository), `update_signature` (`ed25519`, `dsa`, `none` or
`github-release`), the installed Team ID, the feed's `remote_team` and the
declared minimum OS. Feed declarations cannot authenticate a download: Omega
reads metadata only and leaves the working app in place. `blocked` names the
first reason to wait, and always says the installed copy is kept: unreadable
metadata, a plain-HTTP feed, a changed developer identity, a missing EdDSA
signature for an app that pins a key, an unverified installed signature, an
interrupted download (Sparkle cache or `~/Downloads`), a running app, or a
newer macOS requirement. Use the developer's updater to verify the package.

`omega mac review assets` maps DerivedData to workspaces, simulator devices
to runtimes and shared containers to app group entitlements. Missing owners
can mean insufficient access. All entries are protected, including archives,
symbols, keychains and active simulators. Review projects in Xcode before
removing anything. The System Data report compares measured bytes with
available space. Shared volumes, local snapshots and cloned blocks can overlap.
Purgeable bytes are omitted when unavailable. Permission failures can indicate
TCC restrictions. The scan skips redirected roots and uses filesystem metadata.

`omega mac review health` shows startup jobs, battery status, the latest
Time Machine backup and memory pressure. Review individual entries in
`omega mac login` or `omega mac background`. Use `omega mac undo` to reverse
recorded changes. New Dock setting and shortcut writes check for managed
preferences. Their undo commands compare the current value with the recorded
post-change fingerprint and stop if it changed. System shortcut checks are scoped to the individual shortcut.


## Diagnosing a Mac without AI

Start in the terminal where you normally run Omega. These commands do not
request new permissions. Check the holder listed for each permission. A
scheduled process can have different access from the terminal.

```bash
omega mac access --check
omega mac status
omega mac review health --report
omega mac review updates --report --share
omega mac review assets --asset xcode-derived --report
omega mac apps --owners
```

With `--report`, a complete review returns 0. Exit 2 means the JSON still
contains useful data but some checks were inconclusive. Keep the report
and inspect `sources` before deciding. Missing tools, denied permissions,
timeouts and unexpected output require different remedies. For example,
a failed simulator query can leave an empty filtered list.

```json
{"schema_version":1,"section":"assets","partial":true,"sources":[{"source":"xcrun simctl","status":"missing_tool"}],"data":[]}
```

Version 1 keeps the original response under `data`. Asset paths and owners
identify local objects. Sizes use bytes and backup ages use seconds, with
−1 for unknown age. Update `Reasons` are stable codes. Multiple blockers can
apply to one label. Treat advice and raw tool output as display text.

Use `--share` before sending a review to anyone. It replaces free text with
references consistent within that export. Counts, booleans and status codes
remain visible. The direct local view retains detail. The built-in asset
steps and MCP tool `omega_mac_review` use the shared representation. Check
`partial` in MCP responses. No approval to change the Mac follows from a review.

## Preview and recovery

```bash
omega mac permissions --prune --dry-run
omega mac undo --preview --page 1 --page-size 20
omega mac undo --preview --filter dock
```

Copy a timestamp from the preview. Use `omega mac undo --id TIMESTAMP` to
select one reversible operation. If interrupted, inspect `pending` first.
For a Dock item or launchd job, `omega mac undo --recover --id TIMESTAMP`
checks the result without repeating the command. If the state is uncertain,
inspect the target yourself. Only after resolving it manually, use
`omega mac undo --acknowledge --id TIMESTAMP` to retire the pending record.
Acknowledgment removes the executable inverse and does not claim success.

After a failed schedule replacement, run `omega schedule status --json`.
Check the task and next run against the previous schedule. If launchd is
unreachable, retry from a logged-in GUI session. Before uninstalling,
`omega uninstall omega` lists the recovery data that remains. Review
`omega restore --json` and remove the schedule with `omega schedule uninstall`
before removing the executable.
