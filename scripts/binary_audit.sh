#!/usr/bin/env bash
# Report CLI binary size and the Charm TUI stack pulled into ./cmd/omega.
# Run after `make build`. Exit 0 always; this is an audit, not a gate.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
bin=${1:-"$root/bin/omega"}

if [[ ! -f $bin ]]; then
	echo "missing $bin — run: make build" >&2
	exit 1
fi

bytes=$(wc -c <"$bin" | tr -d ' ')
human=$(du -h "$bin" | awk '{print $1}')
echo "binary: $bin"
echo "size:   $human ($bytes bytes)"
echo
echo "direct module deps (go.mod require):"
go -C "$root" list -m -f '{{.Path}} {{.Version}}' \
	github.com/charmbracelet/bubbles \
	github.com/charmbracelet/bubbletea \
	github.com/charmbracelet/glamour \
	github.com/charmbracelet/huh \
	github.com/charmbracelet/lipgloss \
	github.com/charmbracelet/harmonica 2>/dev/null || true
echo
echo "charmbracelet packages linked into cmd/omega:"
go -C "$root" list -deps -f '{{if not .Standard}}{{.ImportPath}}{{end}}' ./cmd/omega |
	grep charmbracelet | sort -u
