---
name: tdd-review
description: Use before every commit to check that behavior changes start from a test and a spec, that tests prove behavior, and that fixtures are hermetic and redacted.
---

# Test-driven development review

Write the test first. Then make it pass. Then keep it passing.

## Checklist

- A behavior change has a test or a spec change first.
- The test failed before the code and passes after.
- Tests assert behavior, not internal calls.
- A test can fail for the right reason.
- Branch coverage on changed code is 100%.
- Mutation score on changed code is at least 95%.
- Fixtures are self-contained and do not depend on the host.
- Fixtures are deterministic. No real clock, no real random.
- Fixtures are realistic and schema-aligned.
- Fixtures are redacted. No real names or data.
- Contract, integration, and end-to-end tests exist where needed.
- A flaky test is fixed or removed, never retried until green.
- Acceptance criteria in the spec are testable.

## What blocks

A change blocks when code comes before its test, when a test cannot
fail, when a fixture is flaky or leaks real data, or when coverage
drops.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
