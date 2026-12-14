#!/usr/bin/env bash
# Run from the repository root with the same stage as the Linux archive.
set -euo pipefail
version=$1 arch=$2 stage=$3
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
case $arch in
  amd64) target=x86_64; machine='Advanced Micro Devices X86-64' ;;
  arm64) target=aarch64; machine=AArch64 ;;
  *) exit 2 ;;
esac
export LC_ALL=C
readelf -h "$stage/omega" | grep -F "$machine"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
base="dist/omega_${version}_linux_${arch}"
mkdir -p dist "$work/deb/DEBIAN"
sed -e "s/^Version:.*/Version: $version/" -e "s/^Architecture:.*/Architecture: $arch/" \
  packaging/linux/deb/DEBIAN/control > "$work/deb/DEBIAN/control"
install -Dm755 "$stage/omega" "$work/deb/usr/bin/omega"
install -Dm644 "$stage/LICENSE" "$work/deb/usr/share/doc/omega/copyright"
dpkg-deb --root-owner-group --build "$work/deb" "$base.deb"
dpkg-deb -x "$base.deb" "$work/check"
cmp "$work/check/usr/bin/omega" "$stage/omega"
[[ $(dpkg-deb -f "$base.deb" Architecture) == "$arch" ]]
rpmbuild -bb --target "$target" --define "_topdir $work" --define "_sourcedir $(realpath "$stage")" \
  --define "omega_version $version" packaging/linux/omega.spec
cp "$work"/RPMS/*/*.rpm "$base.rpm"
[[ $(rpm -qp --qf '%{VERSION}-%{ARCH}' "$base.rpm") == "$version-$target" ]]
rpm2cpio "$base.rpm" | (cd "$work" && cpio -id)
cmp "$work/usr/bin/omega" "$stage/omega"
