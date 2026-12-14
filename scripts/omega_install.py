"""Install or update the standalone CLI, or delegate to its package manager."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import platform
import re
import shutil
import subprocess
import tarfile
import tempfile
import zipfile

REPO = "lcajigasm/omega"


def manager(path):
    name = path.as_posix().lower()
    if "/cellar/omega/" in name:
        receipt = json.loads((path.parents[1] / "INSTALL_RECEIPT.json").read_text())
        if receipt["source"]["tap"] != "lcajigasm/tap":
            raise ValueError("unrelated Homebrew formula (possibly Xapian)")
        return ["brew", "upgrade", "lcajigasm/tap/omega"]
    if "/scoop/apps/omega/" in name or name.endswith("/scoop/shims/omega.exe"):
        return ["scoop", "update", "omega"]
    if "/winget/packages/lcajigasm.omega_" in name:
        return ["winget", "upgrade", "--exact", "--id", "lcajigasm.omega"]
    for tool, args, expected, command in (
        ("dpkg-query", ["-S"], f"omega: {path}", ["sudo", "apt", "install", "--only-upgrade", "omega"]),
        ("rpm", ["-qf", "--qf", "%{NAME}"], "omega", ["sudo", "dnf", "upgrade", "omega"]),
    ):
        if shutil.which(tool):
            result = subprocess.run([tool, *args, str(path)], capture_output=True, text=True)
            if result.returncode == 0:
                if result.stdout.strip() != expected:
                    raise ValueError(f"{path} belongs to another package")
                return command
    return None


def verified_binary(directory, version, system, arch):
    suffix = "zip" if system == "windows" else "tar.gz"
    name = f"omega_{version}_{system}_{arch}.{suffix}"
    subprocess.run(["gh", "release", "download", "v" + version, "--repo", REPO,
                    "-p", name, "-p", "SHA256SUMS", "-D", directory], check=True)
    archive = directory / name
    sums = directory / "SHA256SUMS"
    for asset in (sums, archive):
        subprocess.run(["gh", "attestation", "verify", asset, "--repo", REPO,
                        "--signer-workflow", REPO + "/.github/workflows/release.yml"], check=True)
    digest = hashlib.sha256(archive.read_bytes()).hexdigest()
    if sums.read_text().splitlines().count(f"{digest}  {name}") != 1:
        raise ValueError("checksum mismatch")
    # Read a single member in memory. Never unpack paths or links to disk.
    if system == "windows":
        with zipfile.ZipFile(archive) as z:
            data = z.read("omega.exe")
        offset = int.from_bytes(data[60:64], "little")
        valid = data.startswith(b"MZ") and data[offset:offset+6] == b"PE\0\0" + (
            b"\x64\x86" if arch == "amd64" else b"\x64\xaa")
    else:
        with tarfile.open(archive, "r:gz") as tar:
            member = tar.getmember("omega")
            if not member.isfile():
                raise ValueError("expected regular file")
            data = tar.extractfile(member).read()
        if system == "linux":
            valid = data.startswith(b"\x7fELF\x02\x01") and data[18:20] == (
                b"\x3e\0" if arch == "amd64" else b"\xb7\0")
        else:
            valid = data.startswith(b"\xcf\xfa\xed\xfe" + (
                b"\x07\0\0\x01" if arch == "amd64" else b"\x0c\0\0\x01"))
    if not valid:
        raise ValueError("wrong binary architecture")
    return data


def install(path, version):
    if not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", version):
        raise ValueError("expected X.Y.Z")
    system = {"linux": "linux", "windows": "windows", "darwin": "darwin"}[platform.system().lower()]
    arch = {"x86_64": "amd64", "amd64": "amd64", "arm64": "arm64", "aarch64": "arm64"}[platform.machine().lower()]
    path.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=path.parent) as tmp:
        stage = Path(tmp)
        data = verified_binary(stage, version, system, arch)
        new = stage / "new"
        new.write_bytes(data)
        new.chmod(0o755)
        if path.exists():
            backup = stage / "previous"
            shutil.copy2(path, backup)
            os.replace(backup, str(path) + ".previous")
        os.replace(new, path)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=["install", "update", "rollback", "status"])
    parser.add_argument("version", nargs="?")
    parser.add_argument("--path", type=Path)
    args = parser.parse_args()
    default = "omega.exe" if os.name == "nt" else "omega"
    path = args.path or Path(shutil.which("omega") or Path.home() / ".local/bin" / default)
    path = path.resolve()
    command = manager(path) if path.exists() else None
    print(path, command or "standalone")
    if args.action == "status":
        return
    if command:
        if args.action != "update" or args.version:
            parser.error("use the owning package manager for this operation")
        subprocess.run(command, check=True)
    elif args.action == "rollback":
        os.replace(str(path) + ".previous", path)
    else:
        if not args.version:
            parser.error("provide a release version X.Y.Z")
        install(path, args.version)


if __name__ == "__main__":
    main()
