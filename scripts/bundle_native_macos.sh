#!/usr/bin/env bash
# Build the SwiftUI macOS app + omega-gui-bridge as bin/Omega.app (native).
# Local/dev only: ad-hoc signed, distinct bundle id so Spotlight/Dock never
# confuse it with the notarized Homebrew cask at /Applications/Omega.app.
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
# -parse-as-library keeps @main valid (main.swift / top-level rules on newer Swift).
swift build -c release --product OmegaApp \
  -Xswiftc "-parse-as-library"
BIN="$(swift build -c release --show-bin-path)/OmegaApp"

rm -rf "$OUT"
mkdir -p "$OUT/Contents/MacOS" "$OUT/Contents/Resources"
cp "$BIN" "$OUT/Contents/MacOS/OmegaApp"
cp "$BRIDGE_TMP" "$OUT/Contents/MacOS/omega-gui-bridge"
cp "$ROOT/macos/Resources/omega.icns" "$OUT/Contents/Resources/omega.icns"
sed "s/@VERSION@/${VERSION}/g" "$ROOT/macos/Resources/Info.plist" > "$OUT/Contents/Info.plist"
# Distinct from the release/cask bundle so an ad-hoc local build cannot steal
# Launch Services / Spotlight away from /Applications/Omega.app (Gatekeeper
# would then show the "cannot verify omega" dialog for the unsigned copy).
/usr/libexec/PlistBuddy -c 'Set :CFBundleIdentifier io.github.lcajigasm.omega.dev' "$OUT/Contents/Info.plist"
/usr/libexec/PlistBuddy -c 'Set :CFBundleDisplayName omega-dev' "$OUT/Contents/Info.plist"
/usr/libexec/PlistBuddy -c 'Set :CFBundleName Omega-dev' "$OUT/Contents/Info.plist"
codesign --force --sign - "$OUT"
echo "$OUT"
