import hashlib
import io
from pathlib import Path
import subprocess
import sys
import tarfile
import tempfile
import unittest
from unittest.mock import patch

import omega_install as cli


class InstallerTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.path = Path(tmp.name) / "omega"
        self.path.write_bytes(b"old")
        self.data = b"\x7fELF\x02\x01" + bytes(12) + b"\x3e\0"
        self.fail = ""
        for key in ("schedule", "keys", "journal.json"):
            (self.path.parent / key).write_text("pending")

    def gh(self, args, check):
        if args[1] == "attestation":
            if self.fail == "signature":
                raise subprocess.CalledProcessError(1, args)
            self.assertIn("--signer-workflow", args)
            return
        archive = args[-1] / "omega_1.2.3_linux_amd64.tar.gz"
        with tarfile.open(archive, "w:gz") as tar:
            member = tarfile.TarInfo("omega")
            member.size = len(self.data)
            tar.addfile(member, io.BytesIO(self.data))
        digest = hashlib.sha256(archive.read_bytes()).hexdigest()
        (archive.parent / "SHA256SUMS").write_text(f"{digest}  {archive.name}\n")
        if self.fail == "hash":
            archive.write_bytes(b"tampered")

    @patch("platform.system", return_value="Linux")
    @patch("platform.machine", return_value="x86_64")
    def test_update(self, *_):
        with patch.object(subprocess, "run", self.gh):
            for self.fail in ("signature", "hash", "architecture"):
                with self.subTest(self.fail):
                    original = self.data
                    if self.fail == "architecture":
                        self.data = b"MZ"
                    with self.assertRaises((ValueError, subprocess.CalledProcessError)):
                        cli.install(self.path, "1.2.3")
                    self.assertEqual(self.path.read_bytes(), b"old")
                    self.data = original
            self.fail = ""
            cli.install(self.path, "1.2.3")
            self.assertEqual(self.path.read_bytes(), self.data)
        with patch.object(sys, "argv", ["install", "rollback", "--path", str(self.path)]), patch.object(cli, "manager", return_value=None):
            cli.main()
        self.assertEqual(self.path.read_bytes(), b"old")
        for key in ("schedule", "keys", "journal.json"):
            self.assertEqual((self.path.parent / key).read_text(), "pending")

    def test_delegate_update(self):
        for tool, owner, expected in (("rpm", "omega", "dnf"), ("dpkg-query", f"omega: {self.path.resolve()}", "apt")):
            with self.subTest(tool), patch.object(cli.shutil, "which", side_effect=lambda name: name == tool), patch.object(subprocess, "run") as run, patch.object(sys, "argv", ["install", "update", "--path", str(self.path)]):
                run.return_value = subprocess.CompletedProcess([], 0, stdout=owner)
                cli.main()
                self.assertEqual(run.call_args.args[0][1], expected)
                self.assertEqual(self.path.read_bytes(), b"old")

    def test_managers(self):
        self.assertEqual(cli.manager(Path("/scoop/apps/omega/current/omega.exe"))[0], "scoop")
        self.assertEqual(cli.manager(Path("/WinGet/Packages/lcajigasm.omega_src/omega.exe"))[0], "winget")
        brew = self.path.parent / "Cellar/omega/1/bin/omega"
        brew.parent.mkdir(parents=True)
        receipt = brew.parents[1] / "INSTALL_RECEIPT.json"
        receipt.write_text('{"source":{"tap":"homebrew/core"}}')
        with self.assertRaises(ValueError):
            cli.manager(brew)
        receipt.write_text('{"source":{"tap":"lcajigasm/tap"}}')
        self.assertEqual(cli.manager(brew)[-1], "lcajigasm/tap/omega")


if __name__ == "__main__":
    unittest.main()
