"""Render both manifests from the actual Windows archives and validate schemas."""
import hashlib
import json
from pathlib import Path
import re
import sys
import urllib.request
import zipfile

import jsonschema
import yaml


def validate(data, url):
    with urllib.request.urlopen(url, timeout=30) as response:
        schema = json.load(response)
    jsonschema.validate(data, schema)


def render(version, dist):
    if not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", version):
        raise ValueError(version)
    winget = yaml.safe_load(next(Path("packaging/winget").rglob("*.yaml")).read_text().replace("0.0.0", version))
    scoop = json.loads(Path("packaging/scoop/omega.json").read_text().replace("0.0.0", version))
    installers = {i["Architecture"]: i for i in winget["Installers"]}
    for arch, key, bucket in (("amd64", "x64", "64bit"), ("arm64", "arm64", "arm64")):
        archive = dist / f"omega_{version}_windows_{arch}.zip"
        with zipfile.ZipFile(archive) as z:
            if z.namelist().count("omega.exe") != 1 or z.testzip():
                raise ValueError(archive)
        url = f"https://github.com/lcajigasm/omega/releases/download/v{version}/{archive.name}"
        item, entry = installers[key], scoop["architecture"][bucket]
        if item["InstallerUrl"] != url or entry["url"] != url:
            raise ValueError(url)
        entry["hash"] = hashlib.sha256(archive.read_bytes()).hexdigest()
        item["InstallerSha256"] = entry["hash"].upper()
    for arch, installer in installers.items():
        manifest = dict(winget, Installers=[installer])
        validate(manifest, "https://raw.githubusercontent.com/microsoft/winget-cli/master/schemas/JSON/manifests/v1.6.0/manifest.singleton.1.6.0.json")
        (dist / f"omega-winget-{arch}.yaml").write_text(yaml.safe_dump(manifest, sort_keys=False))
    validate(scoop, "https://raw.githubusercontent.com/ScoopInstaller/Scoop/master/schema.json")

    (dist / "omega-scoop.json").write_text(json.dumps(scoop, indent=2) + "\n")


if __name__ == "__main__":
    render(sys.argv[1], Path("dist"))
