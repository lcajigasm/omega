---
name: omega-mcp-caches
description: >-
  Use omega MCP and CLI for caches, disk limits, and safe cleanup. Use when an
  agent might run rm, find -delete, or manual cache paths on a machine with
  omega installed.
disable-model-invocation: false
---

# Use omega MCP — never `rm` caches

On machines where **omega** is installed, do **not** delete cache folders with
`rm -rf`, `find … -delete`, or ad-hoc scripts under `~/Library/Caches`,
`~/.npm`, Docker, Xcode DerivedData, assistant app caches, etc.

omega knows **per-tool limits**, **budgets**, **allowlists**, and **undo**
(quarantine). Raw deletes bypass safety classification and often remove data
tools re-download or break running apps.

## When this applies

- User asks to "free space", "clear caches", or "clean node/docker/xcode".
- You are about to run shell cleanup on paths omega already manages.
- Session hooks or disk warnings suggest maintenance ([`docs/hooks`](../hooks/README.md)).

## Do this instead

1. **Read first** — call MCP `omega_docs` (or `omega_help`) for the command you need.
2. **Inspect** — `omega_disk_limits`, `omega_analyze`, `omega_disk large`, `omega_doctor` (read-only MCP tools).
3. **Change limits** — `omega_set_limit` only after the user agrees (it edits tool configs).
4. **Free space** — `omega_free_space` with **`dry_run: true`** first; after explicit user approval, send `dry_run: false` with the returned `preview_id` (destructive). The latest preview is single-use, session-specific and valid for five minutes. If it expires or the selection changes, preview again and obtain fresh approval.
5. **Deeper work** — CLI with JSON when orchestrating: `omega disk limits enforce --dry-run`, `omega plan … --json`, `omega disk tree` (see [`docs/AGENTS.md`](../AGENTS.md)).

## Never

- `rm -rf` on cache trees omega documents in [`docs/manual/assistants.md`](../manual/assistants.md) disk limits table.
- Bypass omega to "be faster" on the same paths `omega disk limits` lists.
- Run `omega_free_space` with `dry_run: false` without the user confirming the listed actions.

## Install the skill (Cursor / Codex)

Copy or symlink this folder into the project:

```text
.cursor/skills/omega-mcp-caches/
```

Or reference this file from team docs / `omega assist cursor` (omega can register MCP; point agents at this skill in your rules).

## MCP entrypoint

```bash
omega mcp
```

Register via `omega assist <tool>` or product-specific MCP config ([`docs/manual/assistants.md`](../manual/assistants.md)).