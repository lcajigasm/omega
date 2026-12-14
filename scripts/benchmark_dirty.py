"""Measure standalone omega processes on synthetic trees (Linux and macOS)."""
import hashlib
import json
import math
import os
from pathlib import Path
import platform
import shutil
import subprocess
import sys
import tempfile
import time

from qa_fixture import profile


def measure(binary, home, args, expected=0):
    with tempfile.TemporaryFile() as output:
        start = time.monotonic_ns()
        with subprocess.Popen([binary, *args], env=profile(home), cwd=home,
                              stdin=subprocess.DEVNULL, stdout=output) as child:
            _, status, usage = os.wait4(child.pid, 0)
            child.returncode = os.waitstatus_to_exitcode(status)
            elapsed = (time.monotonic_ns() - start) / 1e6
            if child.returncode != expected:
                raise RuntimeError((args, child.returncode))
        output.seek(0)
        data = json.load(output) if expected == 0 else None
    rss = usage.ru_maxrss * (1024 if sys.platform == "linux" else 1)
    return dict(ms=elapsed, peak_bytes=rss), data


def batch(binary, count, home):
    tree = home / "tree"
    for start in range(0, count, 1000):
        group = tree / str(start)
        group.mkdir(parents=True)
        for i in range(start, min(start + 1000, count)):
            (group / str(i)).write_bytes(b"omegaQA\n")
    result = {}
    for phase in ("first", "warm"):
        result[phase], listing = measure(binary, home, ["disk", "large", "--json",
                                                       "--min", "1B", "--limit", "1", tree])
        if listing["stats"]["files"] != count or listing["total"] != count:
            raise ValueError(listing)
    args = ["plan", "--json", tree]
    result["plan"], plan = measure(binary, home, args)
    if plan["mutations"][0]["size"] != count * 8:
        raise ValueError(plan)
    # Force stale evidence and recover by rebuilding, never applying.
    (tree / "0" / "0").write_bytes(b"changed!")
    result["failure"], _ = measure(binary, home, ["plan", "check"], 1)
    result["recovery"], updated = measure(binary, home, args)
    if updated["mutations"][0]["snapshot"] == plan["mutations"][0]["snapshot"]:
        raise ValueError("unchanged snapshot")
    subprocess.run([binary, "plan", "check"], env=profile(home), cwd=home,
                   stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, check=True)
    return result


def summarize(rows):
    summary = {}
    for phase in rows[0]:
        times = sorted(row[phase]["ms"] for row in rows)
        summary[phase] = {f"p{p}_ms": times[math.ceil(len(rows)*p/100)-1] for p in (50, 95)}
        summary[phase]["peak_bytes"] = max(row[phase]["peak_bytes"] for row in rows)
    return summary


def main(binary, out):
    out.mkdir(parents=True, exist_ok=True)
    runs = int(os.getenv("OMEGA_BENCH_RUNS", "3"))
    count = int(os.getenv("OMEGA_BENCH_FILES", "10000"))
    if runs < 3 or count < 1:
        raise ValueError("need >=3 batches and >=1 file")
    machine = dict(host=platform.node(), platform=platform.platform(), cpu=platform.processor(),
                   files=count, batches=runs, schema=1, device=os.stat(
                       os.getenv("OMEGA_BENCH_DIR") or tempfile.gettempdir()).st_dev)
    rows = []
    for _ in range(runs):
        home = Path(tempfile.mkdtemp(dir=os.getenv("OMEGA_BENCH_DIR"))).resolve()
        try:
            rows.append(batch(binary, count, home))
        finally:
            if os.getenv("OMEGA_BENCH_KEEP") == "1":
                print(home)
            else:
                shutil.rmtree(home)
    summary = summarize(rows)
    report = dict(machine=machine, sha256=hashlib.sha256(binary.read_bytes()).hexdigest(),
                  fixture_bytes=count*8, human_interventions=0, failures_recovered=len(rows),
                  disk_large_ms=summary["first"]["p50_ms"], plan_ms=summary["plan"]["p50_ms"],
                  samples=rows, summary=summary, regressions=[])
    if os.getenv("OMEGA_BENCH_BASE"):
        base = json.loads(Path(os.environ["OMEGA_BENCH_BASE"]).read_text())
        if base["machine"] != machine:
            raise ValueError("incomparable baseline")
        for phase in summary:
            for metric in ("ms", "peak_bytes"):
                if all(new[phase][metric] > 1.15 * old[phase][metric]
                       for new, old in zip(rows[-3:], base["samples"][-3:], strict=True)):
                    report["regressions"].append([phase, metric])
    (out / "benchmark.json").write_text(json.dumps(report, indent=2) + "\n")
    print(summary)
    if report["regressions"]:
        sys.exit(f"Review regressions {report['regressions']}")


if __name__ == "__main__":
    main(Path(sys.argv[1]).resolve(), Path(sys.argv[2]))
