"""Validate paired observations from disposable machines. Never launch a manager."""
import json
import math
from pathlib import Path
import re
import sys

PAIRS = {"cleanup": "mole", "recovery": "mole", "managers": "topgrade", "agents": "void"}


def compare(pairs):
    if set(pairs) != set(PAIRS):
        raise ValueError("supply all four scenarios, including unsupported ones")
    for name, peer in PAIRS.items():
        pair = pairs[name]
        if set(pair) == {"unsupported"} and isinstance(pair["unsupported"], str) and pair["unsupported"].strip():
            continue
        if set(pair) != {"omega", peer}:
            raise ValueError(name)
        for key in ("image_sha256", "permissions", "platform", "before_bytes", "workload_sha256"):
            if pair["omega"][key] != pair[peer][key] or pair[peer][key] in ("", None):
                raise ValueError(f"{name}: mismatched {key}")
        if peer == "mole" and not pair[peer]["platform"].startswith("macOS "):
            raise ValueError("Mole requires macOS")
        for tool, row in pair.items():
            for key in ("image_sha256", "workload_sha256", "binary_sha256"):
                if not re.fullmatch("[0-9a-f]{64}", row[key]):
                    raise ValueError(key)
            if not row["version"] or row["version"] == "latest":
                raise ValueError(tool)
            for key in ("before_bytes", "rebuilt_bytes", "questions", "errors", "preserved", "expected"):
                if type(row[key]) is not int or row[key] < 0:
                    raise ValueError(key)
            if not math.isfinite(row["seconds"]) or row["seconds"] < 0 or row["preserved"] > row["expected"]:
                raise ValueError(name)
            if name == "managers" and not isinstance(row["managers"], list):
                raise ValueError("manager IDs required")
            row["net_bytes"] = row["before_bytes"] - row["rebuilt_bytes"]
        if pair["omega"]["expected"] != pair[peer]["expected"]:
            raise ValueError("different witness counts")
    return pairs


if __name__ == "__main__":
    print(json.dumps(compare(json.loads(Path(sys.argv[1]).read_text())), indent=2, allow_nan=False))
