# Reproducible dirty-machine benchmark

[omega](../../README.md) › [Manual](README.md) › Benchmark

## Synthetic trees

Run on macOS or Linux with Python 3.10+ and the same Go toolchain, storage,
power profile and background load. Allow at least 3 million file creations
across the large run and enough free inodes and space for one tree at a time.
Each batch creates a private directory under the system temporary directory or
an existing `OMEGA_BENCH_DIR`. Only this new child is removed. Set
`OMEGA_BENCH_KEEP=1` to retain every tree. Reports contain the host name.

```bash
export GOMAXPROCS=2
make benchmark
cp bin/benchmark-out/benchmark.json /tmp/omega-base-10k.json
# After rebuilding the candidate on the same host
OMEGA_BENCH_BASE=/tmp/omega-base-10k.json scripts/benchmark_dirty.sh bin/candidate
OMEGA_BENCH_FILES=1000000 scripts/benchmark_dirty.sh bin/million
```

Each of three batches writes 8-byte files in groups of 1,000. The default is
10,000 files. Increase `OMEGA_BENCH_RUNS` to 20 or more for a useful p95.
`first` is the first traversal of a fresh tree with a fresh application profile.
`warm` repeats it immediately. Writes can populate the kernel cache. For a
cold OS cache, use a disposable VM and restore a powered-off snapshot with
the tree prebuilt before scanning. This script never flushes host caches.

The harness verifies file counts and logical bytes against the CLI, changes
one file without changing its size, requires `plan check` to exit 1, rebuilds
the plan and checks it again. It never applies a plan. The expected
“planned item changed” messages go to stderr. Any unexpected result fails
the run. Each process has closed stdin and receives zero human answers.

`benchmark.json` includes the binary digest, machine and volume metadata,
raw elapsed times, nearest-rank p50/p95, peak resident bytes per CLI process
from wait4, logical bytes covered (not physical I/O), and verified recovery
count. Recovery time measures rebuilding the plan. A baseline from another
machine, device, file count or batch count is rejected. Review any phase
whose time or peak RSS exceeds the paired baseline by more than 15% in all
three final batches. The report is written before the nonzero exit.
Keep baselines outside the output directory.

## Recovery and failure checks

```bash
python3 scripts/qa_fixture.py bin/omega
go test -count=1 -run 'TestInterruptedCommit|TestOverlapAndCancellation|TestTimeoutKillsWhatIgnoresTerm|TestLinuxExitCodes' ./internal/quarantine ./internal/plan ./internal/runner ./internal/steps
python3 scripts/qa_reports_test.py
```

The Unix fixture installs a temporary copy, declines a plan, replaces its
target, checks refusal, applies a fresh plan, restores by ID and repeats.
It compares workspace contents, modes, inode numbers and CLI version. The
manager double records arguments and proxy environment, emits a diagnostic
and creates a marker only after retry. Fault strings exercise CLI error
propagation, not actual network outages, disk exhaustion or clock changes.
Separate Go tests cover interrupted journal writes, cancellation and stubborn
children. CI also checks a missing key on Linux and Windows.

[Weekly QA](../../.github/workflows/qa.yml) records native runner architecture
and image IDs. Containers check catalogue detection only, one representative
per Linux family. Tags move, so replay with the recorded image and retain
its registry digest in the lab. macOS 15 and 26 cover hosted runners.
Older macOS releases, Windows 11 x64 desktop, Windows 10 editions, terminal
hosts and remaining distribution variants need separate lab evidence.
Windows Server 2025 is a server check. Runner availability depends on the
repository plan. For service and reboot trials, snapshot a disposable VM,
record service state and boot ID, interrupt after the first committed action,
resume, compare the journal and restore the snapshot. Record firmware,
power and platform permission checks separately on authorized physical
devices. A missing row is unverified.

## Paired tool comparison

Use independent clones of one powered-off image per scenario. Pin each
binary by version and SHA-256, use identical permissions and inputs, disable
unrelated scheduled jobs, and record the workload script digest. Measure
elapsed seconds through rebuilding caches and reopening the same workload.
Count prompts, errors and matching witness hashes, including permissions.
For manager coverage, list verified manager IDs. For recovery, use a second
clone with the identical initial deletion and check restored witnesses.
Never run these experiments on a working profile.

Supply a JSON object with all four keys. Pair `cleanup` and `recovery` with
`mole` on macOS, `managers` with `topgrade`, and `agents` with `void`.
Each value maps `omega` and the peer name to observations. For unavailable
features use `{"unsupported":"specific reason"}` instead of a pair.
Each observation requires the following fields.

| Fields | Values |
|---|---|
| platform, permissions | OS version and architecture, effective privilege profile |
| image_sha256, workload_sha256, binary_sha256 | 64 lowercase hex characters each |
| version | Exact installed release |
| before_bytes, rebuilt_bytes | Used bytes before the trial and after rebuilding |
| seconds, questions, errors | Elapsed time and actual event counts |
| preserved, expected | Matching and total witness counts |
| managers | Array of manager IDs for the managers scenario |

```bash
python3 scripts/benchmark_compare.py observations.json > comparison.json
```

The validator retains negative savings, errors, losses and unsupported
scenarios. Keep the complete report with the input and trial logs. It
does not execute third-party software or publish results. The unit test
contains synthetic observations only.
