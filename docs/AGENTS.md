# JSON contract for agents and MCP

omega exposes many `--json` flags. Those payloads are stable per command, but
fields differ between commands. When you build orchestration (Roomy-style
scan → plan → apply → restore), wrap outputs in the **envelope** so clients can
route on `kind` and reject unknown `schema_version` values.

## Envelope (schema version 1)

```json
{
  "schema_version": 1,
  "kind": "plan",
  "source": "omega plan ~/Library/Caches/foo --json",
  "generated_at": "2026-12-12T12:00:00Z",
  "payload": { }
}
```

| Field | Meaning |
|-------|---------|
| `schema_version` | Always `1` today. Bump only when required envelope fields change. |
| `kind` | One of `scan`, `plan`, `apply`, `restore`. |
| `source` | CLI invocation that produced the payload (optional but recommended). |
| `generated_at` | UTC timestamp when the envelope was built. |
| `payload` | The same JSON document the command would print with `--json`. |

Go: `github.com/lcajigasm/omega/internal/agentcontract` (`Wrap`, `Parse`,
`DecodePayload`).

Legacy CLI output has **no** envelope. Detect: top-level `schema_version` and
`kind` present → envelope; otherwise treat the document as the payload alone.

## Kind → commands (payload shapes)

### `scan` (read-only discovery)

| Command | Payload highlights |
|---------|-------------------|
| `omega disk large --json` | `folder`, `min_bytes`, `files[]`, `stats` |
| `omega disk tree --json` | `folder`, `tree`, `stats` |
| `omega disk duplicates --json` | `folder`, `groups[]`, `wasted` |
| `omega audit secrets --json` | findings list from secscan |
| `omega <task> --no-ai --json` (analyze / health) | `DeterministicReport` with `dry_run: true` semantics where applicable |

### `plan` (mutations to approve)

| Command | Payload |
|---------|---------|
| `omega plan <paths> --json` | [`internal/plan`](../internal/plan/plan.go) `Plan` (`version`, `digest`, `mutations[]`) |
| `omega plan show --json` | Same `Plan` document |

### `apply` (executed work)

| Command | Payload |
|---------|---------|
| `omega <task> --no-ai --json` | `DeterministicReport` (`task`, `steps_run`, `skipped`, `summary`, …) |
| `omega plan apply` | Human-readable today; journal entries land under quarantine — use `restore --json` after apply |

### `restore` (undo / journal)

| Command | Payload |
|---------|---------|
| `omega restore --json` | Array of `{id, original, moved, size, moved_at, category, expired}` |

## MCP

`omega mcp` tools return scrubbed text or tool-specific JSON. Prefer reading
`omega_docs` for command semantics, then calling CLI with `--json` and wrapping
with `agentcontract.Wrap` in your integration layer until native envelope output
is wired command-by-command.

**Agent skill (repo):** [`docs/skills/omega-mcp-caches/SKILL.md`](skills/omega-mcp-caches/SKILL.md) —
use omega MCP for caches and disk cleanup; do not `rm` cache trees by hand.
Copy to `.cursor/skills/omega-mcp-caches/` for Cursor project skills.

## Custom steps and hooks (topgrade-style pre/post)

User-defined steps and lifecycle hooks live in
`~/.config/omega/steps.d/*.toml` — not in the envelope schema. See
[`docs/examples/steps.d-hooks.example.toml`](examples/steps.d-hooks.example.toml)
and `omega migrate from-topgrade` for migrating topgrade `commands` and
`pre_*` / `post_*` patterns.