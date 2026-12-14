"""Exercise the unpacked CLI under a clean profile on each native runner."""
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile


def smoke(root):
    windows = os.name == "nt"
    name = "omega.exe" if windows else "omega"
    stage = root / "stage"
    stage.mkdir()
    shutil.copy2(name, stage)
    shutil.copy2("LICENSE", stage)
    archive = shutil.make_archive(str(root / "omega"), "zip" if windows else "gztar", stage)
    install = root / "Instalación Ω"
    shutil.unpack_archive(archive, install)
    assert (install / "LICENSE").read_bytes() == Path("LICENSE").read_bytes()
    home = root / "Perfil vacío"
    home.mkdir()
    env = {k: v for k, v in os.environ.items() if not k.startswith("OMEGA_")}
    for key in ("HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME",
                "XDG_STATE_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME"):
        env[key] = str(home)
    env.update(OMEGA_LANG="en", TERM="dumb", NO_COLOR="1")

    def run(*args, stdin="", fails=False):
        p = subprocess.run([install / name, *args], cwd=home, env=env, input=stdin,
                           capture_output=True, encoding="utf-8", timeout=15)
        if bool(p.returncode) != fails:
            raise RuntimeError((args, p.returncode, p.stdout, p.stderr))
        return p.stdout + p.stderr if fails else p.stdout

    assert "omega version ci" in run("--version")
    # Confirm actual process statuses, including the deprecated destructive flag.
    for args in (("restore", "--all", "--expired"), ("restore", "--json", "--all"),
                 ("plan", "show", "a", "b"), ("purge", "--dry-run", "--yes"),
                 ("unknown-command-xyz",), ("health", "--max-cost=NaN")):
        result = subprocess.run([install / name, *args], cwd=home, env=env, input="",
                                capture_output=True, encoding="utf-8", timeout=15)
        assert result.returncode == 64 and not result.stdout and "--help" in result.stderr, result
    assert json.loads(run("restore", "--json")) == []
    preview = json.loads(run("purge", "--json"))
    assert preview["dry_run"] and preview["entries"] == []
    run("config", "check")
    # Cobra's dynamic completion is the live public command list.
    commands = {line.split("\t")[0] for line in run("__complete", "").splitlines()
                if not line.startswith(":")}
    help_text = run("--help").split("Usage:")[1].split("Options:")[0]
    shown = set(re.findall(r"^  ([a-z][\w-]+)  +", help_text, re.M))
    assert commands and commands == shown, commands ^ shown
    assert "__complete" in run("completion", "bash")
    run("man", "--output", "Guía")
    manual = (home / "Guía" / "omega.1").read_text(encoding="utf-8")
    section = manual.split(".SH COMMANDS")[1].split(".SH OPTIONS")[0]
    documented = set(re.findall(r"^\\fBomega ([\w-]+)\\fR", section.replace(r"\-", "-"), re.M))
    # Cobra adds the synthetic help command after the manual tree is built.
    assert documented == commands - {"help"}, documented ^ commands
    request = json.dumps({"jsonrpc": "2.0", "id": 1, "method": "tools/list"})
    tools = json.loads(run("mcp", stdin=request + "\n"))["result"]["tools"]
    names = [tool["name"] for tool in tools]
    assert names and len(names) == len(set(names))
    assert "Tools: " + ", ".join(names) + "." in run("mcp", "--help")

    # Keep a pipe open without writing. Closing stdin immediately would
    # hide a command that tried to read a confirmation before returning.
    for command, hint in (("menu", "terminal"), ("full", "--unattended")):
        with subprocess.Popen([install / name, command], cwd=home, env=env,
                              stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                              stderr=subprocess.STDOUT, encoding="utf-8") as child:
            try:
                code = child.wait(timeout=10)
            except subprocess.TimeoutExpired:
                child.kill()
                raise
            message = child.stdout.read()
            assert code != 0 and hint in message, (command, code, message)
    run("shell")  # EOF must leave the console.
    if sys.platform != "darwin":
        assert "only works on macOS" in run("mac", "policy", fails=True)
    else:
        assert "omega mac policy" in run("mac", "policy")
    page = home / "Guía" / "omega.1"
    original = page.read_bytes()
    page.chmod(0o444)
    try:
        if windows or os.geteuid() != 0:
            assert "omega.1" in run("man", "--output", "Guía", fails=True)
            assert page.read_bytes() == original
    finally:
        page.chmod(0o600)


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as tmp:
        smoke(Path(tmp))
