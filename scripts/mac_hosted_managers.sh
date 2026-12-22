#!/bin/bash
# Only run in an ephemeral, GitHub-hosted arm64 machine.
set -euo pipefail
[[ ${RUNNER_ENVIRONMENT:-} == github-hosted && $(uname -sm) == 'Darwin arm64' ]]
work=$(mktemp -d)
export HOMEBREW_TEMP="$work/brew-tmp"
mkdir -p "$HOMEBREW_TEMP"
cd "$work"
pkg=MacPorts-2.12.7-26-Tahoe.pkg
curl -fsSL "https://github.com/macports/macports-base/releases/download/v2.12.7/$pkg" -o "$pkg"
echo "588f14ccd3c6199559a070a80e6cddd6871721a08cc434775bf54378fd667910  $pkg" | shasum -a 256 -c -
pkgutil --check-signature "$pkg"
sudo installer -pkg "$pkg" -target /
portdir=$(mktemp -d /private/tmp/omega-port.XXXXXX)
chmod 755 "$portdir"
cat > "$portdir/Portfile" <<'PORT'
PortSystem 1.0
name omega-receipt
version 1.0
categories test
maintainers nomaintainer
description Local receipt verification
long_description ${description}
homepage https://github.com/lcajigasm/omega
distfiles
use_configure no
build {}
destroot {
    set dir ${destroot}${prefix}/share/omega-receipt/Receipt.app/Contents
    xinstall -d ${dir}
    set fd [open ${dir}/Info.plist w]
    puts $fd {<plist version="1.0"><dict><key>CFBundleIdentifier</key><string>org.omega.receipt</string></dict></plist>}
    close $fd
}
PORT
sudo /opt/local/bin/port -N -D "$portdir" install
/opt/local/bin/port provides /opt/local/share/omega-receipt/Receipt.app/Contents/Info.plist

# Use the same Homebrew revision in both standard layouts.
export HOMEBREW_NO_AUTO_UPDATE=1 HOMEBREW_NO_ANALYTICS=1 HOMEBREW_NO_INSTALL_FROM_API=1
if [[ ! -x /usr/local/bin/brew ]]; then
    sudo mkdir -p /usr/local/{bin,Homebrew,Caskroom,Cellar}
    sudo chown "$(id -un)" /usr/local/{bin,Homebrew,Caskroom,Cellar}
    sudo install -d -o "$(id -un)" /usr/local/var/homebrew/{locks,linked} /usr/local/{opt,etc,share/zsh/site-functions,share/fish/vendor_completions.d,etc/bash_completion.d,lib/pkgconfig,include,sbin,share/man/man1}
    sudo chown "$(id -un)" /usr/local/{lib,share/fish,share/man,share/zsh,var/homebrew}
    git clone --local "$(brew --repository)" /usr/local/Homebrew
    ln -s ../Homebrew/bin/brew /usr/local/bin/brew
fi
mkdir -p OmegaFixture.app/Contents/MacOS
cp /usr/bin/true OmegaFixture.app/Contents/MacOS/demo
echo '<plist version="1.0"><dict><key>CFBundleIdentifier</key><string>org.omega.fixture</string><key>CFBundleExecutable</key><string>demo</string></dict></plist>' > OmegaFixture.app/Contents/Info.plist
tar czf fixture.tar.gz OmegaFixture.app
for root in /opt/homebrew /usr/local; do
    cmd=("$root/bin/brew")
    if [[ $root == /usr/local ]]; then cmd=(arch -x86_64 "$root/bin/brew"); fi
    [[ $("${cmd[@]}" --prefix) == "$root" ]]
    repo=$("${cmd[@]}" --repository)
    tap="$repo/Library/Taps/omega/homebrew-managers/Casks"
    mkdir -p "$tap" "$repo/Library/Taps/homebrew/homebrew-core/Formula"
    sudo install -d -o "$(id -un)" "$root/omega-test"
    cat > "$tap/omega-fixture.rb" <<CASK
cask "omega-fixture" do
  version "1.0"
  sha256 "$(shasum -a 256 fixture.tar.gz | cut -d' ' -f1)"
  url "file://$work/fixture.tar.gz"
  name "Omega Fixture"
  homepage "https://github.com/lcajigasm/omega"
  app "OmegaFixture.app"
end
CASK
    "${cmd[@]}" install --cask --appdir="$root/omega-test" omega/managers/omega-fixture
    find "$root/Caskroom/omega-fixture" -maxdepth 6 -print
done
