# Linux packages (templates)

These files are **not** built or published by CI. They sit next to the GitHub
release tarball so a maintainer can cut `.deb`, RPM and AppImage without
inventing the metadata.

| Format | Path | What is still manual |
|---|---|---|
| Debian | [`deb/DEBIAN/control`](deb/DEBIAN/control) | Version, arch, install `omega` into `/usr/bin`, `dpkg-deb --build` |
| RPM | [`omega.spec`](omega.spec) | Version, source tarball, `%build` with Go, Copr or a distro review |
| AppImage | — | Bundle `omega-gui` plus GTK/WebKit from [`scripts/install_webview_deps.sh`](../../scripts/install_webview_deps.sh); no AppImage recipe in-tree yet because the webview .so set differs by distro |

The CLI tarball from the release workflow remains the supported Linux install.
A `.deb` / RPM / AppImage that is not in a release asset is not "shipped".
