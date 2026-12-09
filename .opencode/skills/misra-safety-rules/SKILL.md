---
name: misra-safety-rules
description: Apply when writing or reviewing C++23 and CUDA in engine_cpp/. Enforces MISRA C++:2023, NASA Power of Ten, Google C++ Style, DO-178C-aligned verification, and no Go fallback on hot paths.
---

# Skill: C++ safety and verification rules

This is the safety profile for every hot path. C++ is the only
implementation. There is no Go fallback.

## 1. The four standards

1. **MISRA C++:2023** for type safety, checked arithmetic, bounded
   loops, no undefined behavior, and no narrowing.
2. **NASA Power of Ten** for simple control flow, fixed loop bounds, no
   dynamic allocation after init, small functions, assertions, and
   checked return values.
3. **Google C++ Style Guide** for naming, formatting, ownership, and
   Abseil use.
4. **DO-178C-aligned verification** for requirements traceability,
   configuration management, quality assurance, independent review,
   structural coverage, and evidence. We adopt the objectives. We do
   not claim certification.

## 2. Deterministic control flow

- No `goto`, `setjmp`, `longjmp`, or recursion.
- Every loop has a visible bound or a clear stop condition.
- No `switch` without a `default`.
- No floating-point equality without an epsilon.
- No signed overflow. Use unsigned or checked math.
- Every function has one exit style.

Example: a `while (true)` loop is a car with no brakes. We require a
brake pedal and a distance limit.

## 3. Types and arithmetic

- Fixed-width types only: `int32_t`, `uint64_t`, `size_t`.
- No implicit narrowing. Use `absl::checked_cast` or a checked helper.
- No mixing signed and unsigned in a comparison.
- Division and modulo check for zero first.
- Array indexes are `size_t` and checked against the size.
- Money and counts use integers. No `float` for exact values.

## 4. Memory safety

- No raw `new` or `delete`. Use `std::unique_ptr` and containers.
- Every buffer has a length that travels with it.
- No heap allocation in a hot loop or a CUDA kernel.
- No use after free, double free, or dangling reference.
- Every borrowed pointer says who owns it.
- Prefer `std::span` over pointer plus length.

## 5. CUDA rules

- Check every CUDA call and every kernel launch.
- No dynamic allocation inside a kernel.
- No host memory access from device code.
- Shared memory is sized at compile time and checked.
- Every stream is joined or recorded before its memory is freed.
- Kernels are deterministic for a fixed input and seed.
- A kernel never writes outside its grid bounds.

## 6. The C ABI boundary

- The Go to C++ boundary uses fixed-width structs and plain C types.
- No C++ exception may cross the boundary.
- No C++ object with a destructor crosses the boundary by value.
- Every pointer is valid for the whole call and is documented.
- The ABI has a version number and a size check.
- A bad input returns an error code, never a crash.

## 7. NASA Power of Ten checks

- Restrict control flow to simple loops and conditionals.
- Give every loop a fixed upper bound.
- Do not allocate after initialization.
- Keep functions at 60 lines or fewer.
- Put at least two assertions in every function that can fail.
- Keep data scope as small as possible.
- Check every return value and every parameter.
- Limit the preprocessor to includes and simple macros.
- Restrict pointers to a single level of dereference.
- Compile with all warnings as errors and run static analysis.

## 8. DO-178C-aligned evidence

Every C++ change carries:

- A requirement ID from the owning spec.
- A trace from requirement to function to test.
- A configuration record: source hash and build flags.
- A static analysis result: `clang-tidy` and the custom checks.
- A dynamic result: ASan, UBSan, TSan, and compute-sanitizer.
- A fuzz result for any parser or external-data reader.
- MC/DC coverage on safety-critical decisions.
- An independent review verdict.

## 9. No Go fallback

- Go must not contain a slower version of a hot-path algorithm.
- If the engine is missing, the job fails with a typed error and a
  Repair action.
- Tests for hot paths run against the C++ engine, not a Go mock.
- A performance regression blocks the change.

## 10. What blocks

A change blocks on any undefined behavior, unchecked CUDA call,
unbounded loop, narrowing conversion, exception crossing the ABI, a Go
implementation of a hot path, or missing DO-178C evidence.

## 11. Output

Report each finding as: file, line, rule, fix. End with one line:
`PASS` or `FAIL`.
