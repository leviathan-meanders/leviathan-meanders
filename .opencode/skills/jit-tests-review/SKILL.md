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

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
