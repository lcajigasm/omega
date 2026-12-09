#!/usr/bin/env bash
# Build the SwiftUI macOS app + omega-gui-bridge as bin/Omega.app (native).
# Optional second argument: output .app path (default bin/Omega.app).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VERSION="${1:-dev}"
VERSION="${VERSION#v}"
OUT="${2:-$ROOT/bin/Omega.app}"
BRIDGE_TMP="$ROOT/bin/omega-gui-bridge"

cd "$ROOT"
go build -trimpath -ldflags "-s -w -X main.version=v${VERSION}" -o "$BRIDGE_TMP" ./cmd/omega-gui-bridge

cd "$ROOT/macos"
swift build -c release --product OmegaApp
BIN="$(swift build -c release --show-bin-path)/OmegaApp"

rm -rf "$OUT"
mkdir -p "$OUT/Contents/MacOS" "$OUT/Contents/Resources"
cp "$BIN" "$OUT/Contents/MacOS/OmegaApp"
cp "$BRIDGE_TMP" "$OUT/Contents/MacOS/omega-gui-bridge"
cp "$ROOT/macos/Resources/omega.icns" "$OUT/Contents/Resources/omega.icns"
sed "s/@VERSION@/${VERSION}/g" "$ROOT/macos/Resources/Info.plist" > "$OUT/Contents/Info.plist"
codesign --force --sign - "$OUT"
echo "$OUT"
