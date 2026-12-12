---
name: defect-hunting-review
description: Use before every commit to hunt memory, pointer, numeric, and error-path defects in Go, Rust, CUDA C++23, and CUDA. Requires sanitizer, race, and fuzz evidence where the change touches native code.
---

# Defect hunting review

This review looks for the bugs that tests often miss.

## Checklist

- Nil or null dereference on a path that can happen.
- Off-by-one on a slice, array, or loop bound.
- Integer overflow, underflow, or a bad signed cast.
- Division or modulo by zero.
- Use after free, double free, or a dangling reference.
- Buffer overrun or a length that does not match the buffer.
- Uninitialized value used before it is set.
- Data race on shared memory.
- CUDA out-of-bounds write, missing sync, or stream hazard.
- Error value ignored, overwritten, or returned without context.
- Panic or exception used for a normal failure.
- Leaked file, connection, lock, or temp file.
- Wrong result on an empty or single-item input.

## Evidence required

- Go: `go test -race ./...` is clean.
- Rust: clippy is clean, Miri is clean where `unsafe` is used, and no
  panic path exists on a hot path.
- CUDA: compute-sanitizer is clean on the touched kernels.
- CUDA: compute-sanitizer is clean on the touched kernels.
- Parsers: the fuzz target ran for at least 60 seconds with no crash.
- Every fixed defect gets a regression test that fails before the fix.

## What blocks

A change blocks on any undefined behavior, race, leak, unchecked error,
or a fix without a regression test.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
