---
name: google-benchmark
description: Apply when adding or reviewing performance-sensitive code. Requires a benchmark for every hot path, Google Benchmark for C++, testing.B for Go, and a stated regression threshold.
---

# Skill: Google Benchmark

A benchmark is a scale. Without it, "faster" is only a feeling.

## 1. What needs a benchmark

- Every hot path: parsing, scoring, ranking, linking, embedding maths.
- Every CUDA kernel that runs more than once per request.
- Every database query that runs on a page load.
- Every function that a profile shows above 5% of total time.

Every hot-path benchmark runs the C++23 engine. There is no Go
fallback to benchmark.

Cold setup code does not need one. Say why in the pull request.

## 2. C++23 and CUDA rules

- Use Google Benchmark (`benchmark::State`).
- Call `benchmark::DoNotOptimize` on inputs and outputs so the
  compiler cannot delete the work.
- Call `benchmark::ClobberMemory` when the function writes memory.
- Report time, CPU time, and bytes per second where it makes sense.
- Run each kernel with a warm-up and at least three repeats.
- Record the GPU model and driver version with the result.
- Keep one benchmark file per module, not one giant file.

## 3. Go rules

- Use `testing.B` with `b.ResetTimer()` after setup.
- Use `b.ReportAllocs()` and record allocations per operation.
- Use `benchstat old.txt new.txt` to compare two runs.
- Never benchmark with a debug build or a race build.
- Pin `GOMAXPROCS` and record it.
- One benchmark file per package, named `*_bench_test.go`.

## 4. What a result must state

- The machine: CPU, RAM, GPU, driver.
- The build: commit SHA and flags.
- The input size and shape.
- p50, p95, and the worst case.
- Allocations per operation.
- The budget it is compared against.

## 5. Regression threshold

- A hot path over 10% slower blocks the change.
- A hot path over 10% more allocations blocks the change.
- A CUDA kernel over 10% slower blocks the change.
- A change that improves speed but hurts correctness blocks first.

## 6. Budgets

- App RAM: 8 GB hard cap, about 3 GB nominal.
- VRAM: 6 GB hard cap, 3.8 GB soft cap per slice.
- Cache: under 2 GB in `./.cache/`.
- Keep 1.5 GB VRAM and 2 CPU threads free when OBS or a DAW runs.

## 7. What blocks

A change blocks when a hot path has no benchmark, when a benchmark is
disabled or weakened, or when the threshold is crossed without a
written reason.

## 8. Output

Report each finding as: file, line, rule, fix. End with one line:
`PASS` or `FAIL`.
