#!/usr/bin/env sh
# SessionStart: warn when disk space is low (Void-style guard, read-only).
# Usage: hook command pointing at this script.
set -eu
THRESHOLD_GB="${OMEGA_HOOK_FREE_GB:-15}"
free_kb=$(df -k "${HOME:-.}" 2>/dev/null | awk 'NR==2 {print $4}')
[ -n "$free_kb" ] || exit 0
free_gb=$((free_kb / 1024 / 1024))
[ "$free_gb" -lt "$THRESHOLD_GB" ] || exit 0
printf 'omega hook: low disk — about %d GB free on %s (threshold %s GB).\n' "$free_gb" "${HOME:-~}" "$THRESHOLD_GB"
printf 'Consider: omega disk   and   omega git worktrees\n'