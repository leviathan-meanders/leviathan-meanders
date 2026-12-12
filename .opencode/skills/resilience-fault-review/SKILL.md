---
name: resilience-fault-review
description: Use when a change touches network calls, queues, workflows, shutdown, checkpoints, or recovery. Checks timeouts, retries, dead letters, idempotency, restart, and the 99.9% availability target. Merges the Leviathan availability juror and the Meanders resilience review.
---

# Resilience and fault review

Plan for the bad day: the disk fills, the network drops, the app is
closed in the middle of a job.

## Checklist

- Every network call has a connect timeout and a read timeout.
- Every retry has a cap, a backoff, and jitter.
- No retry storm. No unbounded queue.
- Failed messages go to a dead-letter path with a reason.
- Temporal workflows are deterministic.
- Temporal activities are idempotent and safe to retry.
- Every long job writes a checkpoint it can resume from.
- A crash mid-job leaves no half-written row or file.
- Restart resumes from the last checkpoint, not from zero.
- The app drains work and stops cleanly on close.
- The Job Object kills every child on close.
- A full disk pauses safely and tells the user what to do.
- The 99.9% target is measured, not assumed.
- Pause, Resume, and Repair work after a forced close.

## What blocks

A change blocks when a failure can lose data, loop forever, retry
without a cap, or leave a child process running after the window closes.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
