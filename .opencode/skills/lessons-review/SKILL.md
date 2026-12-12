---
name: lessons-review
description: Use before work and before every commit. Checks the lesson log for past mistakes, proves none are repeated, and records any new failure with its fix and lesson.
---

# Lessons review

A mistake is only useful if we write it down and never repeat it.

## Checklist

- The lesson log at `docs/lessons.md` was read before work started.
- The change does not repeat a recorded mistake.
- Any new failure found during the task is written to the log.
- Each log entry has: date, symptom, cause, fix, lesson, and a test.
- The fix has a regression test that would catch it again.
- The log has no private names, domains, tokens, or user data.
- The log is short. One page per lesson, not a diary.
- A repeated mistake is marked as repeated and escalated.

## What blocks

A change blocks when it repeats a recorded mistake, when a new failure
is not logged, or when the log leaks private data.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
