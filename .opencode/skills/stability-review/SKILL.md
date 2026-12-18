---
name: stability-review
description: Use before every commit to check that the change cannot crash, spike, or break a caller (blast radius, defensive code, and every error handled).
---

# Stability review

A stable app is a sturdy bridge. One loose bolt must not drop the
whole road.

This skill is both an author guide and a hard-blocking, read-only
canary reviewer. It wakes on every change and uses the strong model.

## Checklist

### Runtime

- No new runtime error path: nil or null access, divide by zero,
  index out of range, or a closed channel.
- No latency spike: no unbounded loop, no allocation in a hot loop,
  no blocking call on a request path.
- Tail latency is kept in mind: p95 and worst case, not only p50.

### Blast-Radius Check

- List every caller of each changed function.
- List every downstream consumer of each changed output, file,
  event, or table.
- List every public interface the change touches.
- Each listed item still works, or is updated in the same commit.

### Defensive implementation

- Null and empty inputs are handled: nil, empty string, empty list,
  zero, and missing field.
- Network calls have a timeout and a clear error when it expires.
- Partial failures are handled: half a batch, half a write, a lost
  connection mid-sync.
- Races are ruled out: shared state is locked or owned by one task.
- Keep the file's existing error-handling pattern and logging
  context. Do not invent a new style.
- Never swallow an error. Every error is returned, logged with
  context, or turned into a named error.
- Minimal diff: change only what the task needs. No unrelated
  refactor in the same commit.

### Errors

- Handle every error. Never ignore a returned error, an empty value,
  or a failed promise.
- No `_ =` on an error in Go. No `let _ =` on a `Result` in Rust. No
  floating promise in TypeScript. No unchecked exit code in Bash.
- Never assume the network, database, file system, or input will
  succeed.
- Validate at the boundary: every external input is checked once,
  where it enters, before it is used.

### Crash triggers (banned)

- `panic` in Go outside `main` start-up, and on any hot path.
- `unwrap()`, `expect()`, and `panic!` in Rust non-test code.
- Unchecked casts: `as` narrowing in Rust, unchecked type
  assertions in Go, `as` casts in TypeScript without a guard.
- Raw `any` in TypeScript.

### Failure behavior (owner choice)

- On failure: a clean, named error and a Repair action. The job
  stops. The app keeps running.
- Never a silent fallback to a slower or different path
  (section 4 of `AGENTS.md`).

### Signatures (owner choice)

- Public surfaces never break unless the owner asks: public API, MCP
  tools, CLI output, plugin contracts, JSON schemas, and DB schemas.
  When asked, the change stays backward compatible.
- An internal function signature may change only to fix a bug. Every
  caller is updated in the same commit and listed in the review.

### Docs

- New error names, Repair actions, and limits are stated in the
  owning spec.

## What blocks

A change blocks when it can crash, ignores an error, swallows an
error, adds a silent fallback, breaks a public surface, changes an
internal signature without updating and listing every caller, skips
boundary validation, or adds an unrelated refactor.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done, the blast-radius list,
and the Tier 1 and Tier 2 evidence in the report. Never run tests or
builds.
