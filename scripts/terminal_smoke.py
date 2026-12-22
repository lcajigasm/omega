"""Drive the Unix terminal programs without a terminal emulator or network."""
import fcntl
import os
import pty
import select
import signal
import struct
import subprocess
import sys
import tempfile
import termios
import time
from pathlib import Path


def exercise(command, env, steps):
    master, slave = pty.openpty()
    before = termios.tcgetattr(slave)

    def resize(width):
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 30, width, 0, 0))

    resize(100)
    proc = subprocess.Popen(command, env=env, stdin=slave, stdout=slave, stderr=slave)
    output = b""
    try:
        for needle, action in steps:
            deadline = time.monotonic() + 10
            while needle not in output:
                if not select.select([master], [], [], max(0, deadline - time.monotonic()))[0]:
                    raise RuntimeError((command, needle, output[-1500:]))
                output += os.read(master, 16384)
            output = b""
            if isinstance(action, int):
                resize(action)
                proc.send_signal(signal.SIGWINCH)
            else:
                os.write(master, action)
        deadline = time.monotonic() + 10
        while proc.poll() is None:
            if time.monotonic() > deadline:
                raise RuntimeError((command, "timeout", output[-1500:]))
            if select.select([master], [], [], 0.1)[0]:
                output += os.read(master, 16384)
        if proc.returncode != 0:
            raise RuntimeError((command, output[-1500:]))
        after = termios.tcgetattr(slave)
        # Darwin may set PENDIN when returning to canonical input.
        after[3] &= ~getattr(termios, "PENDIN", 0)
        if after != before:
            raise RuntimeError(f"{command} left terminal attributes changed {before} {after}")
    finally:
        if proc.poll() is None:
            proc.kill()
            proc.wait()
        os.close(master)
        os.close(slave)


def main(home):
    env = dict(os.environ, HOME=home, XDG_CONFIG_HOME=home, XDG_STATE_HOME=home,
               TERM="xterm-256color", OMEGA_ASCII="1", OMEGA_MOUSE="1",
               OMEGA_LANG="en", NO_COLOR="1", NO_TUI="")
    binary = str(Path(sys.argv[1]).resolve())
    driver = [str(Path(sys.argv[2]).resolve()), "-test.run=^TestTerminalDriver$"]
    exercise([binary, "shell"], env, [(b"omega>", b"help\n"), (b"exit, quit", b"\x04")])
    exercise([binary, "menu"], env, [(b"omega full", b"\x1b")])
    # Nested also appears in the parent preview. Wait for the one-row
    # submenu to render before sending Escape, even on a split PTY read.
    exercise(driver, dict(env, OMEGA_TEST_SCREEN="menu"), [
        (b"Second", b"\r"), (b"1 / 1", b"\x1b"), (b"Second", b"\x1b[<65;4;5M\r")])
    exercise(driver, dict(env, OMEGA_TEST_SCREEN="pick"), [
        (b"Beta", 70), (b"+" + b"-" * 68 + b"+", b"\x1b[B\r")])
    exercise(driver, dict(env, OMEGA_TEST_SCREEN="empty"), [
        (b"Choose item", b"\x1b[B\r\x03")])
    exercise(driver, dict(env, OMEGA_TEST_SCREEN="cancel"), [(b"Beta", b"\x1b")])


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as home:
        main(home)
