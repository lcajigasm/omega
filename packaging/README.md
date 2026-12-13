# Distribution manifests (not published from this repo yet)

Repo-ready stubs for package managers where [topgrade](https://github.com/topgrade-rs/topgrade)
ships. Maintainers copy these into their buckets/flakes and bump version + SHA256 on each
release.

| Channel | Path | Notes |
|---------|------|--------|
| **Homebrew tap** (official) | [`Formula/omega.rb`](../Formula/omega.rb) + [`lcajigasm/homebrew-tap`](https://github.com/lcajigasm/homebrew-tap) | CLI formula; cask `omega-app` for the desktop app |
| **winget** | [`winget/manifests/`](winget/manifests/) | Template manifest; publish to [winget-pkgs](https://github.com/microsoft/winget-pkgs) |
| **Scoop** | [`scoop/omega.json`](scoop/omega.json) | Extra bucket manifest; `checkver` follows GitHub releases |
| **AUR** | — | No PKGBUILD in-tree yet; mirror the Homebrew tarball URL + `make build` |
| **nixpkgs** | — | Upstream packaging lives in NixOS/nixpkgs when a maintainer adds it |
| **deb / RPM** | [`linux/`](linux/) | Control file and spec template; not built in CI. The release tarball stays the supported install |
| **AppImage** | [`linux/README.md`](linux/README.md) | No recipe in-tree: WebKit `.so` set differs by distro |

## Homebrew name collision

[`homebrew-core`](https://formulae.brew.sh/formula/omega) already ships **omega**, the
[Xapian](https://xapian.org/) search engine. This project is **`lcajigasm/tap/omega`** only.
Do not try to rename the core formula; document the tap in docs and use a distinct cask id
(`omega-app`) for the GUI.

## Publishing checklist (winget / Scoop)

1. Cut a GitHub release with Windows zip(s) and `SHA256SUMS`.
2. Update version strings and installer hashes in the manifest(s) below.
3. Open PR to winget-pkgs / your Scoop bucket; link release URL.
4. Smoke-test: `omega --version`, `omega doctor`, `omega steps`.

## Windows / Linux menu bar monitor

macOS uses the native SwiftUI app (`OmegaApp --menubar` or the menu extra bundled with the
full app). Win/Linux tray apps are not shipped yet; poll the GUI bridge `Monitor` RPC or
schedule `omega quick` / `omega analyze` until a Wails systray lands — see
[`docs/manual/monitor.md`](../docs/manual/monitor.md).

## Desktop GUI installers (planned)

| Format | Platform | Status |
|--------|----------|--------|
| **`.msix`** | Windows | Not in CI yet — ship beside existing zip from `make gui`; needs Publisher ID + Authenticode for SmartScreen |
| **AppImage** | Linux | Not in CI yet — bundle `omega-gui` + WebView deps from [`scripts/install_webview_deps.sh`](../scripts/install_webview_deps.sh) |
| **`.deb`** | Debian/Ubuntu | Not in CI yet — depends on `libwebkit2gtk` / distro webview package |

Win/Linux share the Wails frontend ([`cmd/omega-gui`](../cmd/omega-gui)); macOS releases use
SwiftUI + `omega-gui-bridge`. Feature parity notes live in [`TODO.md`](../TODO.md) §5.4.