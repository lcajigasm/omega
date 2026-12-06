#!/usr/bin/env bash
# Build Omega.app as a universal binary and wrap it in a disk image.
#
#   scripts/package_macos.sh VERSION [OUTDIR]     # OUTDIR defaults to dist
#
# The release workflow runs this on a macOS runner; `make gui-dmg` runs it
# here. With MACOS_SIGN_IDENTITY set (the release workflow sets it) the app is
# signed with that Developer ID and the disk image is notarized, which also
# needs APPLE_API_KEY_PATH, APPLE_API_KEY_ID and APPLE_API_ISSUER_ID. Without
# it the app is ad-hoc signed: enough for Apple Silicon to start it, not
# enough for Gatekeeper.
set -euo pipefail

ver="${1:?usage: scripts/package_macos.sh VERSION [OUTDIR]}"
ver="${ver#v}"
out="${2:-dist}"
cd "$(dirname "$0")/.."

export CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=13.0
export CGO_CFLAGS=-mmacosx-version-min=13.0 CGO_LDFLAGS=-mmacosx-version-min=13.0

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

for arch in arm64 amd64; do
  GOOS=darwin GOARCH="$arch" go build -trimpath -tags gui,production \
    -ldflags "-s -w -X main.version=v${ver}" -o "$work/omega-gui-$arch" ./cmd/omega-gui
done

app="$work/stage/Omega.app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
lipo -create -output "$app/Contents/MacOS/omega-gui" "$work/omega-gui-arm64" "$work/omega-gui-amd64"
sed "s/@VERSION@/${ver}/g" cmd/omega-gui/Info.plist > "$app/Contents/Info.plist"
cp cmd/omega-gui/omega.icns "$app/Contents/Resources/omega.icns"
if [ -n "${MACOS_SIGN_IDENTITY:-}" ]; then
  codesign --force --options runtime --timestamp --sign "$MACOS_SIGN_IDENTITY" "$app"
else
  codesign --force --sign - "$app"
fi

ln -s /Applications "$work/stage/Applications"
mkdir -p "$out"
dmg="$out/omega-macos-universal.dmg"
hdiutil create -quiet -volname omega -srcfolder "$work/stage" -ov -format UDZO "$dmg"
if [ -n "${MACOS_SIGN_IDENTITY:-}" ]; then
  codesign --force --timestamp --sign "$MACOS_SIGN_IDENTITY" "$dmg"
  # Apple checks the image and the app inside it. stapler fails when the
  # notary did not accept them, so a rejected image is never published.
  xcrun notarytool submit "$dmg" --wait \
    --key "$APPLE_API_KEY_PATH" --key-id "$APPLE_API_KEY_ID" --issuer "$APPLE_API_ISSUER_ID"
  xcrun stapler staple "$dmg"
fi
echo "$dmg"
