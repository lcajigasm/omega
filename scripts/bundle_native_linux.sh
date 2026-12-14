#!/usr/bin/env bash
# Build the native GTK 4 + libadwaita Linux GUI and omega-gui-bridge.
# Usage: scripts/bundle_native_linux.sh [VERSION] [OUTDIR]
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VERSION="${1:-dev}"
VERSION="${VERSION#v}"
OUT="${2:-$ROOT/bin}"

mkdir -p "$OUT"

cd "$ROOT"
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=v${VERSION}" \
  -o "$OUT/omega-gui-bridge" ./cmd/omega-gui-bridge

make -C "$ROOT/linux" BIN="$OUT/omega-gui" all
cp "$ROOT/linux/io.github.lcajigasm.omega.desktop" "$OUT/io.github.lcajigasm.omega.desktop"
cp "$ROOT/linux/io.github.lcajigasm.omega.metainfo.xml" "$OUT/io.github.lcajigasm.omega.metainfo.xml"
cp "$ROOT/cmd/omega-gui/icon.png" "$OUT/io.github.lcajigasm.omega.png"

echo "$OUT/omega-gui"
