# Agent hooks (optional)

Small snippets you can wire into **Claude Code**, **Cursor**, or **Codex** hooks so
sessions start with a disk check and worktree teardown nudges cleanup.

**omega task hooks** (topgrade-style `pre_*` / `post_*` around `omega update`,
`full`, `clean`, …) live in `~/.config/omega/steps.d/*.toml` — see
[`docs/examples/steps.d-hooks.example.toml`](../examples/steps.d-hooks.example.toml)
and `omega migrate from-topgrade` for a `steps_d_fragment` when importing
topgrade custom commands.

Copy the shell scripts somewhere on your `PATH` (or reference them by absolute path).
Adjust the free-space threshold (default **15 GB**) in `session-start.sh`.

## Claude Code (`settings.json`)

Merge into `~/.claude/settings.json` (paths must exist on your machine):

```json
{
  "hooks": {
    "SessionStart": [{ "matcher": "", "hooks": [{ "type": "command", "command": "docs/hooks/session-start.sh" }] }],
    "WorktreeRemove": [{ "matcher": "", "hooks": [{ "type": "command", "command": "docs/hooks/worktree-remove.sh" }] }]
  }
}
```

## Cursor / Codex

Use the same commands in your product’s hook or lifecycle configuration when it
runs a shell command on session start or after removing a worktree. Point at the
scripts in this repo or your installed copy.

## What they do

| Hook | Script | Behavior |
|------|--------|----------|
| SessionStart | `session-start.sh` | Warns when free space on `$HOME`’s volume is below the threshold; suggests `omega disk` and `omega git worktrees`. |
| WorktreeRemove | `worktree-remove.sh` | Prints a one-line reminder to run `omega git worktrees` and `git worktree prune` where metadata is stale (no deletion). |

Neither script deletes files or calls `git worktree remove --force`.