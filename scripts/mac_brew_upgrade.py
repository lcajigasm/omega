"""Offline Homebrew upgrade test with a disposable prefix and local CLI builds."""
import argparse
import hashlib
import datetime
import json
import os
import plistlib
from pathlib import Path
import shutil
import subprocess
import tarfile
import tempfile

ROOT = Path(__file__).resolve().parents[1]


def verify(prefix, old, new, hosted=None):
    home = (hosted or prefix.parent) / "test-home"
    home.mkdir(exist_ok=True)
    (home / "tmp").mkdir(exist_ok=True)
    env = dict(HOME=str(home), PATH=f"{prefix}/bin:/usr/bin:/bin:/usr/sbin:/sbin",
               HOMEBREW_NO_AUTO_UPDATE="1", HOMEBREW_NO_INSTALL_FROM_API="1",
               HOMEBREW_NO_ANALYTICS="1", HOMEBREW_NO_INSTALL_CLEANUP="1",
               HOMEBREW_NO_ENV_HINTS="1", HOMEBREW_NO_INSTALLED_DEPENDENTS_CHECK="1",
               HOMEBREW_TEMP=str(home / "tmp"), HOMEBREW_CACHE=str(home / "cache"), HOMEBREW_LOGS=str(home / "logs"),
               GIT_ALLOW_PROTOCOL="file", LANG="en_US.UTF-8", OMEGA_LANG="en")
    brew = prefix / "bin/brew"

    def run(*cmd):
        return subprocess.check_output(cmd, env=env, cwd=home, text=True).strip()

    if Path(run(brew, "--prefix")).resolve() != prefix.resolve():
        raise RuntimeError("Unexpected Homebrew prefix")
    repo = Path(run(brew, "--repository"))
    (repo / "Library/Taps/homebrew/homebrew-core/Formula").mkdir(parents=True, exist_ok=True)
    tap = repo / "Library/Taps/omega/homebrew-fixture"
    formula = tap / "Formula/omega.rb"
    formula.parent.mkdir(parents=True, exist_ok=True)
    body = (ROOT / "Formula/omega.rb").read_text()
    install = body[body.index("  def install"):body.index("  def caveats")]
    cli = prefix / "bin/omega"
    if hosted and (cli.exists() or (prefix / "Cellar/omega").exists()):
        raise RuntimeError("Not a clean runner")
    for version, binary, action in [("1.0", old, "install"), ("2.0", new, "upgrade")]:
        archive = home / f"omega-{version}.tar.gz"
        with tarfile.open(archive, "w:gz") as package:
            package.add(binary, arcname="omega")
        digest = hashlib.sha256(archive.read_bytes()).hexdigest()
        formula.write_text(f'''class Omega < Formula
  desc "Local upgrade fixture"
  homepage "https://github.com/lcajigasm/omega"
  url "{archive.as_uri()}"
  version "{version}"
  sha256 "{digest}"
{install}
end
''')
        print(run(brew, action, "--build-from-source", "omega/fixture/omega"))
        if cli.resolve() != (prefix / "Cellar/omega" / version / "bin/omega").resolve():
            raise RuntimeError("Unexpected CLI symlink")
        if run(cli, "--version") != run(binary, "--version"):
            raise RuntimeError("Incorrect version")
        if hosted and action == "install":
            slot = datetime.datetime.now().replace(second=0, microsecond=0) + datetime.timedelta(hours=6)
            run(cli, "schedule", "install", "--interval", "daily", "--hour", str(slot.hour), "--minute", str(slot.minute))
    print(run(brew, "cleanup", "omega/fixture/omega"))
    if (prefix / "Cellar/omega/1.0").exists():
        raise RuntimeError("Previous keg retained")
    if run(cli, "--version") != run(new, "--version"):
        raise RuntimeError("CLI broken after removing previous keg")
    if hosted:
        try:
            status = json.loads(run(cli, "schedule", "status", "--json"))
            job = plistlib.loads((home / "Library/LaunchAgents/com.omega.maintenance.plist").read_bytes())
            if not status["installed"] or job["ProgramArguments"][0] != str(cli) or datetime.datetime.fromisoformat(status["next"].replace("Z", "+00:00")).astimezone().replace(tzinfo=None) != slot:
                raise RuntimeError(f"Unexpected schedule {status}")
            print("Scheduled link and next daily run OK", status["next"])
        finally:
            run(cli, "schedule", "uninstall")
    completion = prefix / "share/zsh/site-functions/_omega"
    run("/bin/zsh", "-n", completion)
    if "omega" not in completion.read_text():
        raise RuntimeError("Missing completion")
    print("Homebrew upgrade and zsh completion OK")


if __name__ == "__main__":
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("previous", type=Path)
    args.add_argument("current", type=Path)
    args.add_argument("--layout", choices=["opt/homebrew", "usr/local"], default="opt/homebrew")
    args.add_argument("--hosted", action="store_true", help="Use the real prefix on disposable GitHub runners")
    options = args.parse_args()
    base = Path(subprocess.check_output(["brew", "--repository"], text=True).strip())
    with tempfile.TemporaryDirectory(prefix=".omega-brew-", dir=ROOT) as directory:
        if options.hosted:
            if os.getenv("RUNNER_ENVIRONMENT") != "github-hosted" or os.getenv("RUNNER_OS") != "macOS":
                raise RuntimeError("Requires a disposable GitHub macOS runner")
            verify(Path("/") / options.layout, options.previous.resolve(), options.current.resolve(), Path(directory))
            raise SystemExit
        target = Path(directory).resolve() / options.layout
        (target / "bin").mkdir(parents=True)
        shutil.copy2(base / "bin/brew", target / "bin/brew")
        shutil.copytree(base / "Library/Homebrew", target / "Library/Homebrew", symlinks=True)
        verify(target, options.previous.resolve(), options.current.resolve())
