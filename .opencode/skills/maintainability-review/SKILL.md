---
name: maintainability-review
description: Use before every commit to check readability, small functions, explicit contracts, easy rollback, dead code, and plain-English operator clarity.
---

# Maintainability review

We write code for the person who reads it next, and that person is
often you in six months.

## Checklist

- The change is easy to read once.
- One function does one job and fits on a screen.
- Names say what the thing is. No `data`, `temp`, `mgr`, or `util`.
- Contracts are explicit. Inputs, outputs, and errors are clear.
- No hidden coupling through globals or time-based side effects.
- A new setting or module can be added without editing many files.
- The change is easy to roll back: one switch or one migration.
- No dead code, no commented-out code, no unused exports.
- Errors explain what failed and what to do next.
- Every user-facing control has a plain-English tooltip.
- Long jobs have Pause, Resume, and Repair.
- Docs are updated and a beginner can follow them.

## The clean-code questions

1. Does it do one thing?
2. Is the name honest?
3. Is the flow easy to follow?
4. Are the edges handled?
5. Can it be tested without a trick?
6. Can it be changed in one place?
7. Does it explain why, not just what?

## What blocks

A change blocks when a beginner cannot follow it, when rollback needs a
manual step nobody wrote down, or when dead code hides the real path.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
