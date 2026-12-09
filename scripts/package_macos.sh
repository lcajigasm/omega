#!/usr/bin/env bash
# Build Omega.app (native SwiftUI + Go bridge) as a universal binary and wrap
# it in a disk image for GitHub Releases / the omega-app cask.
#
#   scripts/package_macos.sh VERSION [OUTDIR]     # OUTDIR defaults to dist
#
# The release workflow runs this on a macOS runner; `make gui-dmg` runs it
# here. With MACOS_SIGN_IDENTITY set (the release workflow sets it) the app is
# signed with that Developer ID, notarized, and the notarization ticket is
# stapled onto Omega.app itself (required for Gatekeeper after brew/cask or a
# Finder copy out of the DMG). The disk image is then notarized and stapled
# too. Needs APPLE_API_KEY_PATH, APPLE_API_KEY_ID and APPLE_API_ISSUER_ID.
# A signed release requires a universal app (arm64 + x86_64). Without the
# identity the app is ad-hoc signed for local smoke builds only.
set -euo pipefail

ver="${1:?usage: scripts/package_macos.sh VERSION [OUTDIR]}"
ver="${ver#v}"
out="${2:-dist}"
cd "$(dirname "$0")/.."
ROOT="$PWD"

export MACOSX_DEPLOYMENT_TARGET=13.0

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

# Go bridge: no cgo, easy universal lipo.
for arch in arm64 amd64; do
  GOOS=darwin GOARCH="$arch" CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X main.version=v${ver}" \
    -o "$work/omega-gui-bridge-$arch" ./cmd/omega-gui-bridge
done
lipo -create -output "$work/omega-gui-bridge" \
  "$work/omega-gui-bridge-arm64" "$work/omega-gui-bridge-amd64"

# SwiftUI frontend: build both arches when the toolchain can.
# Runs in a subshell so the caller's cwd stays $ROOT.
build_swift() {
  local arch="$1" dest="$2"
  (
    cd "$ROOT/macos"
    local triple
    case "$arch" in
      arm64) triple="arm64-apple-macosx13.0" ;;
      x86_64|amd64) triple="x86_64-apple-macosx13.0"; arch="x86_64" ;;
      *) echo "unknown arch: $arch" >&2; exit 1 ;;
    esac
    # -parse-as-library keeps @main valid when SPM builds a single-arch product.
    swift build -c release --product OmegaApp --arch "$arch" \
      -Xswiftc "-parse-as-library" \
      -Xswiftc "-target" -Xswiftc "$triple"
    local bin
    bin="$(swift build -c release --show-bin-path --arch "$arch")/OmegaApp"
    if [ ! -x "$bin" ]; then
      for cand in \
        "$ROOT/macos/.build/${arch}-apple-macosx/release/OmegaApp" \
        "$ROOT/macos/.build/release/OmegaApp" \
        "$ROOT/macos/.build/apple/Products/Release/OmegaApp" \
        "$ROOT/macos/.build/out/Products/Release/OmegaApp"
      do
        if [ -x "$cand" ]; then
          bin="$cand"
          break
        fi
      done
    fi
    if [ ! -x "$bin" ]; then
      echo "OmegaApp binary not found after swift build --arch $arch" >&2
      find "$ROOT/macos/.build" -name OmegaApp -type f 2>/dev/null | head -20 >&2 || true
      exit 1
    fi
    cp "$bin" "$dest"
  )
}

if ! build_swift arm64 "$work/OmegaApp-arm64" 2>"$work/swift-arm64.err"; then
  cat "$work/swift-arm64.err" >&2
  exit 1
fi

universal=0
if build_swift x86_64 "$work/OmegaApp-x86_64" 2>"$work/swift-x86_64.err"; then
  lipo -create -output "$work/OmegaApp" "$work/OmegaApp-arm64" "$work/OmegaApp-x86_64"
  universal=1
else
  if [ -n "${MACOS_SIGN_IDENTITY:-}" ]; then
    echo "::error::x86_64 Swift build failed; a notarized release must be universal" >&2
    cat "$work/swift-x86_64.err" >&2
    exit 1
  fi
  echo "warning: x86_64 Swift build failed; packaging host arch only" >&2
  cat "$work/swift-x86_64.err" >&2 || true
  cp "$work/OmegaApp-arm64" "$work/OmegaApp"
fi

stage="$work/stage"
app="$stage/Omega.app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp "$work/OmegaApp" "$app/Contents/MacOS/OmegaApp"
cp "$work/omega-gui-bridge" "$app/Contents/MacOS/omega-gui-bridge"
sed "s/@VERSION@/${ver}/g" "$ROOT/macos/Resources/Info.plist" > "$app/Contents/Info.plist"
cp "$ROOT/macos/Resources/omega.icns" "$app/Contents/Resources/omega.icns"

if [ -n "${MACOS_SIGN_IDENTITY:-}" ]; then
  # Nested first: Go bridge needs entitlements under hardened runtime.
  codesign --force --options runtime --timestamp \
    --entitlements "$ROOT/macos/Resources/bridge.entitlements" \
    --sign "$MACOS_SIGN_IDENTITY" "$app/Contents/MacOS/omega-gui-bridge"
  codesign --force --options runtime --timestamp \
    --sign "$MACOS_SIGN_IDENTITY" "$app/Contents/MacOS/OmegaApp"
  codesign --force --options runtime --timestamp \
    --sign "$MACOS_SIGN_IDENTITY" "$app"
  codesign --verify --deep --strict --verbose=2 "$app"

  # Notarize the app itself and staple the ticket onto Omega.app. A ticket on
  # the DMG alone is not enough: brew and Finder copy the .app out, and
  # Gatekeeper then requires a stapled ticket on the bundle (syspolicy_check
  # "Notary Ticket Missing").
  app_zip="$work/Omega.zip"
  ditto -c -k --keepParent "$app" "$app_zip"
  xcrun notarytool submit "$app_zip" --wait \
    --key "$APPLE_API_KEY_PATH" --key-id "$APPLE_API_KEY_ID" --issuer "$APPLE_API_ISSUER_ID"
  xcrun stapler staple "$app"
  xcrun stapler validate "$app"
  if command -v syspolicy_check >/dev/null 2>&1; then
    syspolicy_check distribution "$app"
  fi
else
  codesign --force --sign - "$app"
fi

ln -s /Applications "$stage/Applications"
mkdir -p "$out"
dmg="$out/omega-macos-universal.dmg"
# Keep the historical asset name even when a local smoke build is arm64-only.
hdiutil create -quiet -volname omega -srcfolder "$stage" -ov -format UDZO "$dmg"
if [ -n "${MACOS_SIGN_IDENTITY:-}" ]; then
  codesign --force --timestamp --sign "$MACOS_SIGN_IDENTITY" "$dmg"
  xcrun notarytool submit "$dmg" --wait \
    --key "$APPLE_API_KEY_PATH" --key-id "$APPLE_API_KEY_ID" --issuer "$APPLE_API_ISSUER_ID"
  xcrun stapler staple "$dmg"
  xcrun stapler validate "$dmg"
fi
if [ "$universal" = 1 ]; then
  echo "universal: arm64+x86_64" >&2
else
  echo "host-arch only (not for release)" >&2
fi
echo "$dmg"
