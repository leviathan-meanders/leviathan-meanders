---
name: reuse-before-build
description: Use before every commit to stop reinventing the wheel. Reuse the standard library, approved libraries, repo helpers, and planned imports before writing new code.
---

# Reuse before build

Do not carve a new wheel when one is already in the shed.

This skill is both an author guide and a hard-blocking, read-only
canary reviewer. It wakes on every change.

## Checklist

### Look first, in this order

1. The language's standard library.
2. The approved libraries in the stack (section 4.3 of `AGENTS.md`).
3. Mathlib for Lean proofs in `proofs/`.
4. The repo's own helpers, packages, crates, and scripts.
5. Features planned for import from the old repos:
   `../_merge_sources/INVENTORY.md` when present, and `docs/ideas/`.

### Duplicate check

- No new function that does what an existing helper already does.
- No overlapping helper: two helpers that do almost the same job are
  merged into one.
- No naming conflict: a new name does not clash with, or shadow, an
  existing name in the same module, package, or crate.
- No second copy of a constant, schema, or type that already has an
  owner.

### New dependencies

- A new dependency needs the owner's written yes first.
- It also needs the untrusted-input procedure (spec 00 §3.2).
- Until both exist, the agent stops before staging it and tells the
  owner. No new dependency without them.

### Written reason

- New code that re-implements something already available needs a
  written reason in the commit or the spec: for example, a hot path
  must be Rust, a licence does not fit, or the library is banned.

### Docs

- A new shared helper is named in the owning spec, so the next
  author finds it.

## What blocks

A change blocks when it re-implements something already available
with no written reason, adds an overlapping helper, adds a naming
conflict, or adds a dependency without the owner's yes and the
untrusted-input procedure.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done, where it looked for
existing code, and the Tier 1 and Tier 2 evidence in the report.
Never run tests or builds.
