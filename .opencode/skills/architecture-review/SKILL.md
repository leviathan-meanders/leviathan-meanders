---
name: architecture-review
description: Use before every commit to check module walls, one schema per module, dependency direction, event and workflow boundaries, and consistency with accepted ADRs.
---

# Architecture review

Read the staged diff and the owning spec. Draw the module edges the
change adds or moves.

## Checklist

- Does the change stay inside one of the nine modules?
- Does it touch another module only through a port?
- Any SQL join across module schemas? Any direct read of another
  module's tables?
- Any dependency cycle between modules or packages?
- Any shared mutable global state?
- Are events sent through NATS JetStream with `event_id`, `site_id`,
  `occurred_at`, and `version`?
- Are long workflows in Temporal, with deterministic workflow code and
  idempotent activities?
- Are `engine_rust/` and `engine_cuda/` stateless between calls, with
  no C++ CPU hot path? The one allowed state is the read-only cache of
  loaded model weights, owned by the `mod_shell` model manager and
  released on `lm stop` (ADR-0011).
- Does the Angular app reach past `mod_shell`?
- Does the change match every accepted ADR in `docs/adr/`?
- Is a contract change versioned, with a migration note?

## What blocks

A change blocks when it crosses a schema, adds a cycle, leaks state
across a wall, or contradicts an accepted ADR without a new ADR.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
