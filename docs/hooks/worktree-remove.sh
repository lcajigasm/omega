#!/usr/bin/env sh
# WorktreeRemove: trim stale git metadata only (no rm, no --force).
set -eu
printf 'omega hook: after removing a worktree, check leftovers with:\n'
printf '  omega git worktrees\n'
printf '  git worktree prune   # in repos that still list prunable entries\n'