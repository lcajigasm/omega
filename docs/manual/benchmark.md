# Reproducible dirty-machine benchmark

[omega](../../README.md) › [Manual](README.md) › Benchmark

A CI-safe micro-benchmark that builds a synthetic cache tree and times
`omega disk large` and `omega plan` against it. It does **not** run live
package managers or delete user data.

```bash
make build
make benchmark          # or: scripts/benchmark_dirty.sh
# → bin/benchmark-out/benchmark.json
```

| Field | Meaning |
|---|---|
| `fixture_bytes` | Size of the synthetic tree |
| `disk_large_ms` | Wall time for discovery |
| `plan_ms` | Wall time to build a plan digest over the caches folder |
| `human_interventions` | Always `0` in this harness (no TTY prompts) |
| `failures_recovered` | Reserved for a future failure→fix scenario |

Compare `disk_large_ms` / `plan_ms` across commits on the same runner. Keep
`OMEGA_BENCH_KEEP=1` to inspect the fixture directory after the run.
