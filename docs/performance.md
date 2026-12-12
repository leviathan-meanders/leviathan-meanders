# Performance notes

The gate has one measured hot path: the private deny-list matcher.

## Deny-list matcher

- Input: 50 MB of text.
- Names: 200 private names.
- Command: `go test ./internal/gate -run=^$ \
  -bench=BenchmarkDenyMatcher200x50MB -benchmem -count=5 \
  -benchtime=1x`
- Machine: development laptop, Windows 11, 16 GB RAM class.

Five samples on 2026-12-10:

| Statistic | Time |
|---|---:|
| p50 | 0.79 s |
| p95 | 1.13 s |
| Worst | 1.13 s |

Throughput was 44 to 65 MB/s. The Tier 1 budget is 60 seconds, so the
matcher used about 2% of the budget at p95.

## Regression guard

The full heavy job runs the benchmark five times with `GOMAXPROCS=1` and
compares the best `ns/op` and the best `allocs/op` with the parent
commit. It fails when either grows by more than 10%. Shared GitHub
runners are noisy. A guard failure turns `main` red and freezes work
(ADR-0019), and blocks a release. The noise of a few heavy runs is
measured and recorded here. If noise alone trips the guard, or the
noise nears 10%, the fix is more samples (`-benchtime=3x` or more),
committed with `Fixes #N` (spec 00 §3.9.1).

## Other paths

The gate reads the index in one `git cat-file --batch` per chunk, reads
skills and workflows in one batch each, and walks the cache once. The
5 MB binary scan cap and the 128 MB staged-text cap keep memory bounded.
The full-tree check has a 512 MB cap and fails closed above it.

The cache walk has no recorded timing yet. When Baby Step 4b
re-measures the entry cap (ADR-0003), it adds a benchmark of the walk
at 200,000 entries on Windows and Linux and records p50, p95, and the
worst case here, so its share of the Tier 1 budget is known.

## Hot-path benchmark format

Every Rust or CUDA hot path records, for each run (REQ-00-042):

- The input size and shape.
- p50, p95, and the worst case.
- Allocations per operation (Rust) or bytes moved (CUDA).
- The machine, toolchain, commit, and build flags.

No Rust or CUDA hot path exists yet, so this page has no engine
numbers. CUDA numbers come from the local RTX 3050 only.
