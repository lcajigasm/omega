# GUI parity: macOS SwiftUI vs Wails (`app.js`)

[omega](../../README.md) › [Manual](README.md) › GUI parity checklist

Living checklist for **navigation**, **features**, and **`guirpc` / Wails RPC**
usage. Both macOS (`macos/Sources/OmegaApp`) and Win/Linux (`cmd/omega-gui/frontend`)
talk to the same backend via `internal/guiapp` — Wails binds methods directly;
macOS uses `omega-gui-bridge` (`internal/guirpc`).

Last reviewed: 2026-12-12.

## Sidebar / nav (nine views)

| View | `gui.nav.*` key | SwiftUI | Wails | Notes |
|------|-----------------|---------|-------|-------|
| Home | `home` | ✓ | ✓ | Task grid + free-text ask |
| Session | `session` | ✓ | ✓ | Confirm / choose / password cards |
| History | `history` | ✓ | ✓ | Past runs + transcript |
| Tools | `tools` | ✓ | ✓ | |
| Skills | `skills` | ✓ | ✓ | |
| Configure | `configure` | ✓ | ✓ | Disk + assistant checks |
| Agents | `agents` | ✓ | ✓ | |
| System | `system` | partial | ✓ | See gaps below |
| Settings | `settings` | partial | ✓ | See gaps below |

## Feature gaps (by view)

| Area | Wails `app.js` | SwiftUI | Gap |
|------|----------------|---------|-----|
| Disk treemap | Status → scan, bar rows, Trash/`DiskTreeTrash`, dry-run | — | **Swift missing UI** (RPC exists) |
| Routines | System → edit/save `custom.toml` schedules | — | **Swift missing** `Routines` / `SaveRoutine` |
| Clear notes | System | read-only notes | **Swift missing** `ClearNotes` |
| Model picker | Settings → `Models` / `SetModel` | model shown read-only | **Swift missing** picker |
| Stop running tool | `StopTool` | — | **Swift missing** cancel |
| Resume session | `Session` on startup | always fresh `Start` | **Swift missing** restore |
| Menu bar / monitor | — | `MenuBarExtra` + `Monitor` poll | **Wails/Win/Linux missing** tray ([monitor.md](monitor.md)) |
| Quit bridge | `Quit` RPC | `NSApp.terminate` | Swift does not call `Quit` (lifecycle only) |
| Design tokens | `app.css` (`--bg`, `--accent`, mono, badges) | `NSColor` / SF Symbols | Visual parity informal only; shared copy via `Info.text` i18n keys |
| Keyboard nav | Digit shortcuts 1–9 views | — | **Swift missing** |
| Configure/agents badges | Nav badge dots | — | **Swift missing** badges |

## `guirpc` method parity

Methods are defined in `internal/guirpc/server.go` `dispatch`. ✅ = wired in UI; ⚪ = backend only / lifecycle.

| Method | Wails | SwiftUI | Purpose |
|--------|-------|---------|---------|
| `Info` | ✅ | ✅ | i18n strings, tasks, provider state |
| `Session` | ✅ | ⚪ | Resume in-flight session |
| `Settings` | ✅ | ✅ | |
| `SetSetting` | ✅ | ✅ | language, approval, … |
| `Models` | ✅ | ⚪ | |
| `SetModel` | ✅ | ⚪ | |
| `Steps` | ✅ | ✅ | |
| `Routines` | ✅ | ⚪ | |
| `SaveRoutine` | ✅ | ⚪ | |
| `SkipStep` | ✅ | ✅ | |
| `Check` | ✅ | ✅ | doctor-style lines |
| `Monitor` | ⚪ | ✅ (menubar) | Disk % / plan actions ([monitor.md](monitor.md)) |
| `DiskTree` | ✅ | ⚪ | |
| `DiskTreeTrash` | ✅ | ⚪ | |
| `Runs` | ✅ | ✅ | |
| `RunText` | ✅ | ✅ | |
| `Notes` | ✅ | ✅ | |
| `ClearNotes` | ✅ | ⚪ | |
| `Tools` | ✅ | ✅ | |
| `RunTool` | ✅ | ✅ | |
| `StopTool` | ✅ | ⚪ | |
| `Skills` | ✅ | ✅ | |
| `SkillAction` | ✅ | ✅ | |
| `Configure` | ✅ | ✅ | |
| `ConfigureApply` | ✅ | ✅ | |
| `ConfigureEnforce` | ✅ | ✅ | |
| `Agents` | ✅ | ✅ | |
| `AgentEnd` | ✅ | ✅ | |
| `Providers` | ✅ | ✅ | |
| `SaveSetup` | ✅ | ✅ | |
| `Start` | ✅ | ✅ | |
| `Send` | ✅ | ✅ | |
| `Confirm` | ✅ | ✅ | |
| `Choose` | ✅ | ✅ | |
| `Password` | ✅ | ✅ | |
| `SetMode` | ✅ | ✅ | |
| `Stop` | ✅ | ✅ | |
| `Busy` | ⚪ | ⚪ | Wails uses local busy flags |
| `Closing` | ⚪ | ⚪ | Wails window hook → `App.Closing()` |
| `Quit` | ✅ | ⚪ | |
| `Shutdown` | ⚪ | ⚪ | Wails `OnShutdown` → `App.Shutdown()` |

Event push: both handle `kind: "event"`, `name: "omega"` (session messages).

## Suggested closure order (P1 leftovers)

1. SwiftUI **Disk treemap** + **routines** (largest user-visible gaps on macOS).
2. Swift **model picker** + **Session** restore + **StopTool**.
3. Win/Linux **system tray** polling `Monitor` (see [monitor.md](monitor.md)).
4. Optional: shared design token doc once treemap exists on both.