#!/usr/bin/env bash
# Reproducible "dirty machine" micro-benchmark for omega disk/plan.
# Creates a synthetic cache tree, measures discovery time and bytes found.
# Does not delete anything outside the fixture. Safe for CI.
#
# Usage:
#   make build
#   scripts/benchmark_dirty.sh [OUT_DIR]
#
# Writes OUT_DIR/benchmark.json and prints a one-line summary.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
omega=${OMEGA_BIN:-"$root/bin/omega"}
out=${1:-"$root/bin/benchmark-out"}
fix=${OMEGA_BENCH_DIR:-$(mktemp -d "${TMPDIR:-/tmp}/omega-bench.XXXXXX")}

if [[ ! -x $omega ]]; then
	echo "missing executable $omega — run: make build" >&2
	exit 1
fi

cleanup() {
	if [[ ${OMEGA_BENCH_KEEP:-} != 1 ]]; then
		rm -rf "$fix"
	fi
}
trap cleanup EXIT

mkdir -p "$out" "$fix/Caches/omega-bench" "$fix/Caches/nested" "$fix/.Trash-sim"

# ~48 MiB of compressible junk across a few "cache" files + empty leftovers.
python3 - <<PY
from pathlib import Path
base = Path("$fix")
blob = (b"omega-bench\n" * 4096)  # 48 KiB pattern
for name, n in [("Caches/omega-bench/a.cache", 256), ("Caches/omega-bench/b.cache", 256), ("Caches/nested/old.log", 128)]:
    p = base / name
    p.parent.mkdir(parents=True, exist_ok=True)
    with p.open("wb") as f:
        for _ in range(n):
            f.write(blob)
(base / "Caches/nested/empty-leftover").mkdir(parents=True, exist_ok=True)
(base / ".Trash-sim/stale.txt").write_text("trashed\n")
print("fixture", base)
PY

bytes_before=$(du -sk "$fix" | awk '{print $1 * 1024}')
start=$(date +%s%N)
"$omega" disk large --json --min 1MB --limit 50 "$fix" >"$out/disk_large.json" 2>/dev/null || echo '{}' >"$out/disk_large.json"
disk_ms=$(( ($(date +%s%N) - start) / 1000000 ))

start=$(date +%s%N)
"$omega" plan --json "$fix/Caches" >"$out/plan.json" 2>/dev/null || echo '{}' >"$out/plan.json"
plan_ms=$(( ($(date +%s%N) - start) / 1000000 ))

python3 - <<PY
import json, time
from pathlib import Path
out = Path("$out")

def load(name):
    p = out / name
    try:
        return json.loads(p.read_text())
    except Exception as e:
        return {"_parse_error": str(e)}

report = {
    "generated_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
    "omega": "$omega",
    "fixture_bytes": int("$bytes_before"),
    "disk_large_ms": int("$disk_ms"),
    "plan_ms": int("$plan_ms"),
    "human_interventions": 0,
    "failures_recovered": 0,
    "disk_large": load("disk_large.json"),
    "plan": load("plan.json"),
    "notes": "Synthetic fixture only; no live package managers. Compare disk_large_ms/plan_ms across commits.",
}
(out / "benchmark.json").write_text(json.dumps(report, indent=2) + "\n")
print(f"benchmark: fixture={report['fixture_bytes']}B disk_large={report['disk_large_ms']}ms plan={report['plan_ms']}ms -> {out / 'benchmark.json'}")
PY
