---
name: misra-safety-rules
description: Apply when writing or reviewing Rust in engine_rust/ or C++23 CUDA in engine_cuda/. Enforces the Rust safety profile (fmt, clippy, deny, audit, fuzz, mutants, Miri, no unsafe without SAFETY, no panic or unwinding across FFI), and for CUDA MISRA C++:2023, NASA Power of Ten, Google C++ Style, and DO-178C-aligned verification. No fallback on any hot path.
---

# Skill: hot-path safety and verification rules

This is the safety profile for every hot path (ADR-0001). Rust is the
only implementation for CPU hot paths. C++23 is used only for CUDA.
Go owns the host. There is no fallback in any direction.

Example: Rust is a car with the roll cage built in. CUDA C++ is a car
where we weld the roll cage on ourselves, so it gets the full checklist.

## Part A: Rust (`engine_rust/`)

### A1. Tools that must be clean

- `rust-toolchain.toml` pins the toolchain.
- `cargo fmt --check`.
- `cargo clippy` with `-D warnings`. No `#[allow]` to silence a lint.
- `cargo test`.
- `cargo deny check`: licences, bans, and sources.
- `cargo audit`: no known vulnerability.
- `cargo fuzz`: a target for every parser or external-data reader.
- `cargo-mutants`: at least 95% on changed code.
- Miri: on every module with `unsafe` or tricky aliasing.

### A2. Unsafe code

- No `unsafe` without a `// SAFETY:` comment that states the invariant
  and why it holds.
- Every `unsafe` block has a named reviewer in the review report.
- Keep `unsafe` blocks small and inside one module per boundary.
- Prefer safe abstractions: slices, `Option`, `Result`, iterators.

### A3. Panics and errors

- No panic on a hot path: no `unwrap`, `expect`, `panic!`, unchecked
  indexing, or overflowing arithmetic. Use `get`, `checked_*`, and
  typed errors.
- Fallible functions return `Result` with a typed error.
- Overflow checks stay on in release builds for safety-critical math,
  or the math uses `checked_*` explicitly.

### A4. Memory and loops

- Bounded allocation: check sizes before allocating.
- No allocation in a hot loop after init. Reuse buffers.
- No recursion and no unbounded loop on a hot path.
- Every loop has a visible bound or a clear stop condition.
- No floating-point equality without an epsilon.

### A5. The FFI boundary

- Go calls Rust through one small versioned C ABI or IPC frame.
- Every `extern "C"` function catches panics (`catch_unwind`) and
  returns an error code. Nothing unwinds across FFI.
- Only `#[repr(C)]` fixed-width types cross the boundary.
- Every pointer is checked for null and length, and is valid for the
  whole call.
- The ABI has a version number and a size check.
- A bad input returns an error code, never a crash.

## Part B: C++23 CUDA (`engine_cuda/`)

C++ is allowed only for CUDA device code and thin launch wrappers. A
C++ CPU hot path blocks the change.

### B1. The four standards

1. **MISRA C++:2023** for type safety, checked arithmetic, bounded
   loops, no undefined behavior, and no narrowing.
2. **NASA Power of Ten** for simple control flow, fixed loop bounds, no
   dynamic allocation after init, small functions, assertions, and
   checked return values.
3. **Google C++ Style Guide** for naming, formatting, and ownership.
4. **DO-178C-aligned verification** for requirements traceability,
   configuration management, quality assurance, independent review,
   structural coverage, and evidence. We adopt the objectives. We do
   not claim certification.

### B2. Control flow, types, and memory

- No `goto`, `setjmp`, `longjmp`, or recursion.
- Every loop has a fixed bound. No `switch` without a `default`.
- Fixed-width types only. No implicit narrowing. No signed overflow.
- Division and modulo check for zero first.
- No raw `new` or `delete`. No exceptions. No RTTI.
- Keep functions at 60 lines or fewer.

### B3. CUDA rules

- Check every CUDA call and every kernel launch.
- No dynamic allocation inside a kernel.
- No host memory access from device code.
- Shared memory is sized at compile time and checked.
- Every stream is joined or recorded before its memory is freed.
- Kernels are deterministic for a fixed input and seed.
- A kernel never writes outside its grid bounds.

### B4. The Rust to CUDA boundary

- Plain C types and fixed-width structs only.
- No C++ exception and no Rust panic crosses it.
- The ABI has a version number and a size check.

## Part C: Evidence for every hot-path change

- A requirement ID from the owning spec.
- A trace from requirement to function to test.
- A configuration record: source hash, toolchain, and build flags.
- Static analysis: clippy for Rust; `clang-tidy` for CUDA.
- Dynamic results: Miri where it applies; compute-sanitizer for every
  touched kernel.
- A fuzz result for any parser or external-data reader.
- MC/DC coverage on safety-critical CUDA decisions.
- A benchmark with p50, p95, worst case, and input size.
- An independent review verdict.

CUDA evidence runs locally on the RTX 3050; GitHub has no GPU.

## Part D: No fallback

- Go must not contain a slower version of a hot-path algorithm.
- When a CUDA job fails, neither Rust nor Go runs a CPU path instead.
  The job fails with a typed error.
- If the engine is missing, the job fails with a typed error and a
  Repair action.
- Hot-path tests run against the real engine, not a Go mock.
- A performance regression blocks the change.

## What blocks

Any `unsafe` without `// SAFETY:`, a panic path on a hot path,
unwinding across FFI, a clippy warning, a `cargo deny` or `cargo audit`
failure, undefined behavior, an unchecked CUDA call, an unbounded
loop, a narrowing conversion, a C++ CPU hot path, a Go implementation
of a hot path, or missing evidence.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
