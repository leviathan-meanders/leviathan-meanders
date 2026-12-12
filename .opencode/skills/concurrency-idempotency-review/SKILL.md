---
name: concurrency-idempotency-review
description: Use when a change touches goroutines, jobs, retries, queues, transactions, or sync handlers. Checks bounded concurrency, idempotency keys, and safe duplicate delivery.
---

# Concurrency and idempotency review

The same request may arrive twice. The same job may retry. That must be
safe.

## Checklist

- Every goroutine is bounded and has a stop path.
- `errgroup` or a worker pool is used, not one goroutine per row.
- `context.Context` flows through every I/O call.
- A cancelled request stops its work and frees its resources.
- Every write has an idempotency key or a natural key.
- Duplicate events are dropped by `event_id`.
- Retries are safe. A second run does not double-count or double-write.
- Database writes are in one transaction, with no partial state.
- Job leases use fencing tokens so an old worker cannot write.
- Time comes from an injected clock, not `time.Now` in a test.
- Randomness comes from a seeded source in a test.
- Queue consumers acknowledge only after the work is durable.

## Evidence required

- A duplicate-delivery test sends the same event twice.
- A cancellation test stops a job mid-run and checks cleanup.
- `go test -race ./...` is clean.

## What blocks

A change blocks when a retry can double-write, when a goroutine can
leak, or when a cancel leaves a lock or file open.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
