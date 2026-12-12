---
name: qa-review
description: Use before every commit to check failure states, edge cases, accessibility, operability, and handoff. Covers what the happy path hides.
---

# Quality assurance review

Ask "what happens when this goes wrong?" before a user does.

## Checklist

- Loading, empty, error, retry, offline, and unsaved states are handled.
- A crash path shows a plain message, not a stack trace.
- Time zones, daylight saving, Unicode, and locale are handled.
- Large inputs are capped and tested.
- Partial failure leaves a clear, recoverable state.
- Idempotency: a repeated action does not double-run.
- Rollback and restore are possible and documented.
- Migrations are tested on old-shaped data.
- Accessibility and localization pass.
- The operator knows what to do when a job fails.
- Support can copy diagnostics from one place.
- A beginner can follow the runbook.
- Docs match the real behavior.

## What blocks

A change blocks on an unhandled failure state, a data-loss path, an
unrecoverable job, or a step a beginner cannot complete.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
