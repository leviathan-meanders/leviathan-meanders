---
name: race-conditions-review
description: Use when a change touches threads, goroutines, locks, atomics, channels, CUDA streams, or shared state. Checks ordering, lock hierarchy, leaks, and fencing.
---

# Race conditions review

A race is a bug that hides until the worst moment.

## Checklist

- Shared mutable state is either locked or not shared.
- Lock order is written down and never reversed.
- No lock held across I/O, a database call, or a GPU wait.
- Atomics use the right memory order, not always the strongest.
- No check-then-act window without a lock or a compare-and-swap.
- Every goroutine has a stop path and a join point.
- No goroutine leak when a request is cancelled.
- Channels are closed once, by the sender.
- No send on a closed channel.
- Wait groups are added before the goroutine starts.
- CUDA streams are ordered or explicitly synchronized.
- Database transactions use the right isolation level.
- Job leases use fencing tokens so an old worker cannot write.
- Shutdown waits for in-flight work, with a timeout.

## Evidence required

- Go: `go test -race ./...` is clean.
- Rust: shared state is `Send`/`Sync` by design, with no `unsafe impl`
  without a `// SAFETY:` comment; loom or stress tests cover custom
  synchronization.
- CUDA: every stream is joined before its memory is freed.
- CUDA: compute-sanitizer reports no race or sync error.

## What blocks

A change blocks on any data race, lock-order inversion, goroutine leak,
or a shared write without a clear owner.

## Output

Report each finding as: file, line, race, fix. End with one line:
`PASS` or `FAIL`.
