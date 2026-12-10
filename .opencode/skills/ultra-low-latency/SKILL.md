---
name: ultra-low-latency
description: Apply when writing or reviewing hot loops, concurrency, SIMD, or CUDA slices. Enforces cache-friendly layout, zero allocation on hot paths, bounded latency, and coexistence with OBS and a DAW.
---

# Skill: Ultra-low-latency engineering

Latency is the time from click to answer. We protect it with simple
rules and measure it with benchmarks.

Every CPU hot path is Rust; GPU work is CUDA C++23. Go must not provide
a slower fallback path. If the engine is missing, the job fails; it
does not run a Go version.

## 1. Memory and CPU cache

- Keep hot data in one contiguous block, not a tree of pointers.
- Align hot structures to 64 bytes (`#[repr(align(64))]` in Rust).
- Keep read-mostly fields together and write-heavy fields apart.
- Avoid false sharing: one writer per cache line.
- Prefer arrays of values over arrays of pointers.
- No allocation inside a hot loop. Reuse buffers.
- Pre-size maps and slices when the size is known.

Example: a tidy toolbox is faster than a bag of loose screws, because
your hand goes straight to the right drawer.

## 2. Concurrency

- Use scoped threads or a bounded pool in Rust, and `errgroup` in Go.
- No lock held across I/O, a database call, or a GPU wait.
- Lock order is documented and always the same.
- Prefer atomics for counters, mutexes for groups of fields.
- Every queue is bounded and has a backpressure rule.
- Every worker has a stop signal and a join point.
- No goroutine or thread outlives the app window.

## 3. SIMD and GPU

- Use AVX2 only after a runtime CPU check.
- Inside Rust, keep a scalar path for CPUs without AVX2 and test it
  against the SIMD path. This is one Rust implementation, not a
  fallback to another language.
- Use pinned host memory for async copies.
- Use short CUDA slices, under 2 ms each, so the UI stays smooth.
- Record and wait on every stream before freeing memory.
- Keep at most 3.8 GB of VRAM in use at once.
- Leave 1.5 GB VRAM free when OBS or a DAW is running.

## 4. Latency budgets

- UI click to first paint: under 100 ms.
- Local API call: under 200 ms at p95.
- Search over 100k chunks: under 1 s at p95.
- Background job progress: a visible update every 1 s.
- App start: under 3 s on a warm cache.

Budgets are measured, not guessed. Record p50 and p95.

## 5. OBS and DAW coexistence

- Detect `obs64.exe` and `FL64.exe` before taking a GPU slice.
- Lower to below-normal priority when they run.
- Never spawn a background worker when the app window is closed.
- Release the GPU when a job finishes, not when the app exits.

## 6. What blocks

A change blocks when it allocates on a hot path, holds a lock across
I/O, uses an unbounded queue, breaks a latency budget, or steals the
reserved VRAM.

## 7. Output

Report each finding as: file, line, rule, fix. End with one line:
`PASS` or `FAIL`.
