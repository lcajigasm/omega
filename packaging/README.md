# CLI distribution and recovery

The published Homebrew formula is `lcajigasm/tap/omega`. The unqualified name
can select Xapian. Check `brew info lcajigasm/tap/omega` and the repository URL.
Release automation checks the formula and cask in the public tap against the tag.

GitHub Releases is the download channel. Check the asset list for your tag.
The release workflow builds [Debian and RPM packages](linux/README.md) and
validates a Scoop recipe and one WinGet singleton per architecture against
upstream JSON schemas. These recipes do not publish a bucket or register a
WinGet package. No apt or dnf repository is configured by these packages.
Each release asset has a Syft SPDX inventory alongside it. Coverage depends on
the formats Syft can inspect, particularly for disk images.

## Migration and updates

From a trusted checkout, use Python 3 and an authenticated GitHub CLI.
Run `python3 scripts/omega_install.py status` to inspect the executable on PATH.
Supply `--path` to select another executable. The helper resolves symlinks.
For a managed install run `python3 scripts/omega_install.py update`. The helper
delegates to Homebrew, apt, dnf, Scoop or WinGet. A manager can offer updates
only from configured sources. For local deb/RPM files verify and install the
new package with the same manager. For standalone installations use
`python3 scripts/omega_install.py update X.Y.Z`, replacing X.Y.Z with the
release number. Both the archive and checksum list require attestations from
the release workflow. The helper checks the hash and reads only the named
binary into memory to verify its architecture before writing it to disk.

Before switching channels record `omega schedule status` and run
`omega schedule uninstall` if installed. Keep the same account and data
directories. After migration check `omega --version`, `omega auth status` and
`omega restore --json`, then recreate the schedule with its saved settings.

## Rescue and removal

For a standalone installation use `python3 scripts/omega_install.py rollback`
to consume the adjacent .previous backup. Use the same --path if necessary.
Run `omega uninstall omega` for a read-only checklist, even with --yes.
Stop scheduled runs first. Recover wanted copies with `omega restore --id ID`
before expiry. Remove unwanted credentials with `omega auth remove PROVIDER`
and unset environment keys separately. Uninstall through the owning manager
or remove just the standalone executable and its .previous backup. Config,
logs, remaining keys and quarantine survive. Reinstall under the same account
to inspect or recover remaining copies.

## Without AI

Start with `omega analyze --no-ai`, then preview `omega quick --no-ai --dry-run`.
Review the steps before running `omega quick --no-ai`. No provider key is needed.
Package managers may still access the network.

## Reference generation

Run from the repository root with a fresh output directory.

```sh
OMEGA_LANG=en OMEGA_GENERATE_DOCS="$PWD/dist/reference" go test -count=1 ./internal/cli -run '^TestDistributionReference$'
```

The release workflow keeps the command reference, man pages, four completions
and capability matrix in the cli-reference workflow artifact. Regular Go tests
check documented commands and Linux support claims.
