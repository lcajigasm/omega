#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
exec python3 "$root/scripts/benchmark_dirty.py" "${OMEGA_BIN:-$root/bin/omega}" "${1:-$root/bin/benchmark-out}"
