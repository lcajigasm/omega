"""Unix black-box checks. All writes and manager effects belong to a fresh profile."""
import json
import os
from pathlib import Path
import shutil
import signal
import subprocess
import sys
import tempfile
import time


def profile(home):
    return dict(HOME=str(home), PATH=f"{home}:/usr/bin:/bin", TERM="dumb",
                XDG_CONFIG_HOME=str(home / "config"), XDG_STATE_HOME=str(home / "state"),
                XDG_DATA_HOME=str(home / "data"), XDG_CACHE_HOME=str(home / "cache"),
                OMEGA_LANG="en", NO_COLOR="1", GOMAXPROCS="2")


def exercise(home, binary):
    omega = home / "omega"
    shutil.copy2(binary, omega)
    env = profile(home)

    def run(*args, code=0):
        p = subprocess.run([omega, *args], env=env, cwd=home, input="", text=True,
                           capture_output=True, timeout=15)
        assert p.returncode == code, p
        return p.stdout + p.stderr

    version = run("--version")
    work = home / "workspace"
    work.mkdir()
    target = work / "cache Ω"
    witness = work / "keep"
    for path in (target, witness):
        path.write_text(path.name, encoding="utf-8")
        path.chmod(0o640)

    def snapshot():
        return {p.name: (p.read_bytes(), p.stat().st_mode, p.stat().st_ino)
                for p in work.iterdir()}

    before = snapshot()
    for _ in range(2):
        run("plan", target)
        run("plan", "check")
        run("plan", "apply", code=1)
        assert snapshot() == before
        target.rename(work / "saved")
        target.write_text("replacement")
        changed = snapshot()
        run("plan", "apply", "--yes", code=1)
        assert snapshot() == changed
        (work / "saved").replace(target)
        run("plan", target)
        run("plan", "apply", "--yes")
        assert snapshot() == {"keep": before["keep"]}
        entries = json.loads(run("restore", "--json"))
        assert len(entries) == 1
        run("restore", "--id", entries[0]["id"])
        assert snapshot() == before and run("--version") == version
        assert json.loads(run("restore", "--json")) == []

    # A login shell can replace PATH. Run the supplied script without login files.
    shell = home / "qa-shell"
    shell.write_text("""#!/bin/sh
export PATH="$HOME:/usr/bin:/bin"
for script do :; done
exec /bin/sh -c "$script"
""")
    shell.chmod(0o700)
    env["SHELL"] = str(shell)
    fake = home / "brew"
    fake.write_text("""#!/bin/sh
printf '%s|%s|%s|%s|%s\\n' "$#" "$1" "$2" "$HOME" "$HTTPS_PROXY" >> "$HOME/calls"
if test -f "$HOME/linger"; then
    "$HOME/linger-child" &
fi
if test -s "$HOME/fault"; then
    cat "$HOME/fault" >&2
    exit 42
fi
echo 'qa-package 1.0 < 2.0'
touch "$HOME/observed"
""")
    fake.chmod(0o700)
    env["HTTPS_PROXY"] = "http://127.0.0.1:1"
    fault = home / "fault"
    effect = home / "observed"
    calls = home / "calls"
    for steps in (["brew-outdated"], ["disk", "brew-outdated"]):
        for reason in ("connection reset", "proxy authentication required", "repository unavailable",
                       "certificate not yet valid", "no space left on device", "permission denied",
                       "locked by another process"):
            fault.write_text(reason + "\n")
            calls.write_text("")
            output = run("steps", "run", *steps, code=1)
            assert reason in output and not effect.exists(), output
            fault.unlink()
            run("steps", "run", *steps)
            assert effect.is_file()
            effect.unlink()
            expected = f"2|outdated|--verbose|{home}|{env['HTTPS_PROXY']}"
            assert calls.read_text().splitlines() == [expected, expected], calls.read_text()
    # A background child that keeps the output pipe open must not hold the
    # step open indefinitely or turn a finished query into a failure.
    child = home / "linger-child"
    child.write_text("""#!/bin/sh
echo $$ > "$HOME/linger.pid"
exec sleep 120
""")
    child.chmod(0o700)
    (home / "linger").write_text("")
    started = time.monotonic()
    try:
        run("steps", "run", "brew-outdated")
        assert time.monotonic() - started < 14, "persistent child held the step open"
        assert effect.is_file()
    finally:
        pid = home / "linger.pid"
        if pid.exists():
            try:
                os.kill(int(pid.read_text()), signal.SIGKILL)
            except ProcessLookupError:
                pass
        (home / "linger").unlink()
    effect.unlink()
    if sys.platform.startswith("linux"):
        dnf = home / "dnf"
        dnf.write_text("""#!/bin/sh
echo "$@" >> "$HOME/dnf.calls"
echo qa-dnf-diagnostic >&2
exit "$(cat "$HOME/rc")"
""")
        dnf.chmod(0o700)
        for steps in (["dnf-outdated"], ["disk", "dnf-outdated"]):
            for rc in (0, 100, 1, 127):
                (home / "rc").write_text(str(rc))
                log = home / "dnf.calls"
                log.write_text("")
                output = run("steps", "run", "--yes", *steps, code=int(rc not in (0, 100)))
                assert log.read_text().splitlines() == ["check-update"]
                if rc in (1, 127):
                    assert "qa-dnf-diagnostic" in output, output
    assert snapshot() == before


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as tmp:
        exercise(Path(tmp), sys.argv[1])
