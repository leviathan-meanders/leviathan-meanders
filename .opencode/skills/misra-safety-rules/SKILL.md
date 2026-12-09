---
name: misra-safety-rules
description: Apply when writing or reviewing C++23 and CUDA in engine_cpp/. Enforces deterministic control flow, fixed-width types, checked arithmetic, bounded loops, and safe memory at the C ABI boundary.
---

# Skill: MISRA C++ safety rules

MISRA is a set of safety rules from the car and medical world. We use
it for `engine_cpp/` because a crash in a native kernel takes the whole
app down.

## 1. Deterministic control flow

- No `goto`, `setjmp`, `longjmp`, or recursion without a hard depth cap.
- Every loop has a visible bound or a clear stop condition.
- No `switch` without a `default`, even when all cases are covered.
- No floating-point equality without an epsilon.
- No signed overflow. Use unsigned or checked math.
- Every function has one exit style, not five scattered returns.

Example: a `while (true)` loop is a car with no brakes. We require a
brake pedal and a distance limit.

## 2. Types and arithmetic

- Fixed-width types only: `int32_t`, `uint64_t`, `size_t`.
- No implicit narrowing. Use `absl::checked_cast` or a checked helper.
- No mixing signed and unsigned in a comparison.
- Division and modulo check for zero first.
- Array indexes are `size_t` and checked against the size.
- Money and counts use integers. No `float` for exact values.

## 3. Memory safety

- No raw `new` or `delete`. Use `std::unique_ptr` and containers.
- Every buffer has a length that travels with it.
- No heap allocation in a hot loop or a CUDA kernel.
- No use after free, double free, or dangling reference.
- Every borrowed pointer says who owns it.
- Prefer `std::span` over pointer plus length.

## 4. CUDA rules

- Check every CUDA call and every kernel launch.
- No dynamic allocation inside a kernel.
- No host memory access from device code.
- Shared memory is sized at compile time and checked.
- Every stream is joined or recorded before its memory is freed.
- Kernels are deterministic for a fixed input and seed.
- A kernel never writes outside its grid bounds.

## 5. The C ABI boundary

- The Go to C++ boundary uses fixed-width structs and plain C types.
- No C++ exception may cross the boundary.
- No C++ object with a destructor crosses the boundary by value.
- Every pointer is valid for the whole call and is documented.
- The ABI has a version number and a size check.
- A bad input returns an error code, never a crash.

## 6. What blocks

A change blocks on any undefined behavior, unchecked CUDA call,
unbounded loop, narrowing conversion, or exception crossing the ABI.

## 7. Output

Report each finding as: file, line, rule, fix. End with one line:
`PASS` or `FAIL`.
