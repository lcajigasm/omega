# omega for teams (outline)

[omega](../../README.md) › [Manual](README.md) › Teams and fleet

**Status:** outline only — central fleet control is not shipped yet. Today you
can already standardize machines with **schedules**, **blueprints**, and shared
**policy** files; this page describes that plus planned org features.

## What works today (per machine)

| Concern | Mechanism | Docs |
|---------|-----------|------|
| Scheduled maintenance | `omega schedule install`, launchd / Task Scheduler / cron | [Tasks](tasks.md), [Reference](reference.md) |
| Reproducible setup | `omega export` → `omega-blueprint.json`, `omega bootstrap` | [Tools](tools.md), `omega export --help` |
| Risk / approvals | `approval` in `config.toml`, step risk, `AlwaysConfirm` | [Safety](safety.md) |
| Unattended runs | `--yes`, `--json`, exit codes for CI | [Tasks](tasks.md) |
| Agent integrations | `omega mcp`, JSON envelope ([AGENTS.md](../AGENTS.md)) | [Assistants](assistants.md) |
| Custom steps / hooks | `~/.config/omega/steps.d/*.toml` | [examples](../examples/steps.d-hooks.example.toml) |

### JSON and exit codes (automation)

- Prefer `--json` on analyze, disk, plan, restore, and deterministic tasks for
  parsers (envelope convention in [`docs/AGENTS.md`](../AGENTS.md)).
- Treat non-zero exit as failure; capture stderr for humans; scrub secrets
  before logging (`internal/secrets` applies to GUI/MCP JSON).

### Blueprint workflow (onboarding a laptop)

1. Golden machine: run `omega export -o omega-blueprint.json`.
2. Store the file in your secrets-safe store (repo is **not** recommended — keys
   and paths are in settings).
3. New machine: install omega, `omega bootstrap omega-blueprint.json` (asks
   before writes; backs up existing config).

### Fleet schedule (without a control plane)

- Same **routine** in `custom.toml` on each machine, or identical `steps.d`
  fragments checked into dotfiles.
- Install matching schedulers (`omega schedule install --task quick` etc.).
- Optional: shared hook scripts from [`docs/hooks`](../hooks/README.md) in
  your dotfiles repo.

## Planned (product backlog)

These items are **not** implemented as a single product surface; they appear in
[ROADMAP.md](../ROADMAP.md) / TODO as direction:

| Theme | Intent |
|-------|--------|
| **Org policy** (planned CLI; not shipped) | Shared deny rules, step allowlists, signed policy bundles |
| **Fleet schedule** | Push or pull desired `custom.toml` / scheduler definitions |
| **Blueprint registry** | Versioned blueprints + drift report between two hosts |
| **Telemetry** | Opt-in crash/feature stats only (no prompts, no paths) |

Until then, treat **git-backed dotfiles + blueprint export + MCP/JSON in CI** as
the supported team pattern.

## Related GUI parity

macOS native vs Win/Linux Wails: [gui-parity.md](gui-parity.md).