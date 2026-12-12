# Roadmap

Current release on `main` is tracked by Homebrew (`Formula/omega.rb`) and
GitHub tags (see `git describe`). This file is the **product direction**
overview; the live prioritized backlog is [`TODO.md`](../TODO.md)
(competitive audit of December 2026).

## Where we are

omega is cross-platform maintenance with AI: update multi-PM, deep clean,
Mac hygiene, risk policy, offline/`--no-ai`, MCP, disk limits for agents,
quarantine/restore, plan digests, and desktop apps (SwiftUI on macOS; Wails
elsewhere).

**Windows and Linux are supported** for the CLI (steps, keys, safety,
CI). Older notes that called Windows “unsupported” are obsolete.

## Trust (done / nearly done)

- [x] Quarantine + Trash-first + `omega restore` + plan digests
- [x] Honest `--offline` removed; `--debug` → slog
- [x] sudo `realSudo` / Windows askpass peer auth
- [x] OrbStack migration end-to-end (`omega docker migrate`)
- [x] MCP JSON contract versioned (scan/plan/apply/restore) — see [`docs/AGENTS.md`](AGENTS.md)

## Next product waves (from TODO.md)

1. **Mac parity:** interactive disk treemap/GUI, Mole-level leftovers polish,
   Optimize with skip reasons, System Data honesty, non-brew app updates,
   menu bar.
2. **topgrade parity:** Nix/home-manager/apk/AUR/bootc/rpm-ostree/MacPorts
   (steps landing), Windows Update install + UAC, winget/Scoop packaging,
   `omega migrate from-topgrade`.
3. **Agent-era:** usage-by-agent, worktree safe-to-drop, DB compact,
   model weight dedup, hooks, allowlisted delete roots.
4. **Engineering:** `appapi` extract, race/lint CI, GUI contract tests,
   OpenCode provider tests, Preapproved vs AlwaysConfirm (UI).

## Do not claim “#1” until

The acceptance criteria in [`TODO.md` §10](../TODO.md) are demonstrable:
quarantine everywhere that matters, Mac demos vs Mole, PM coverage vs
topgrade, agent benchmarks vs Void, Win/Linux elevation & packaging, and
an honest public comparison page.

## Historical shipped notes

Detail for 0.7–0.13 lives in git history (`git log -- docs/ROADMAP.md`).
Use `TODO.md` for what is open now.
