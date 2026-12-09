---
name: jit-tests-review
description: Use before every commit to check that the change has targeted tests for every new invariant, boundary, and failure path, with mutation gaps closed.
---

# Just-in-time tests review

A test is proof. If there is no proof, there is no change.

## Checklist

- Every new or changed branch has a test.
- Every new invariant has a test that would fail if it broke.
- Boundary inputs are tested: empty, zero, one, exact limit, limit
  plus one, maximum.
- Failure paths are tested: error exit, rejected input, timeout,
  cancelled job.
- Fail-closed behavior is tested, not just the happy path.
- Tests assert behavior, not implementation details.
- No tautological test that always passes.
- No mocked database or mocked queue when a real one can run.
- No `sleep` to wait for async work. Use a signal or a fake clock.
- Tests are deterministic and do not depend on the host.
- Fixtures are self-contained, realistic, and redacted.
- A surviving mutant in the changed code is a finding.
- Docs: new limits and failure modes are stated.

## What blocks

A change blocks when a new branch has no test, when a test cannot fail,
or when a mutation in the changed code survives.

## Output

Report each finding as: file, line, missing test, fix. End with one
line: `PASS` or `FAIL`.
