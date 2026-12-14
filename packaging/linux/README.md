# Linux CLI packages

On Ubuntu with rpm, cpio, binutils and dpkg installed, run
`scripts/package_cli.sh 1.2.3 arm64 /path/to/stage` from the repository root.
The stage must contain the release omega binary and LICENSE. The script checks
the ELF machine, builds both packages, checks metadata and compares each
unpacked executable with the original. Use amd64 for x86-64.

Download the matching .deb or .rpm and SHA256SUMS into an empty directory.
Set asset to the exact basename, then verify before installing.

```bash
set -euo pipefail
for file in SHA256SUMS "$asset"; do
  gh attestation verify "$file" --repo lcajigasm/omega --signer-workflow lcajigasm/omega/.github/workflows/release.yml
done
awk -v file="$asset" '$2 == file' SHA256SUMS | sha256sum -c -
case "$asset" in
  *.deb) test "$(dpkg-deb -f "$asset" Architecture)" = "$(dpkg --print-architecture)" && sudo apt install "./$asset" ;;
  *.rpm) test "$(rpm -qp --qf '%{ARCH}' "$asset")" = "$(uname -m)" && sudo dnf install "./$asset" ;;
esac
```

These packages install only the CLI and license. No service is enabled.
