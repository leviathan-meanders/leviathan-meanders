---
name: tech-debt-review
description: Use before every commit to catch tech debt (spaghetti code, hallucinated APIs or claims, undefined behavior, AI slop, and dead or garbage code).
---

# Tech debt review

Debt is a loan. Every shortcut today costs more to fix tomorrow.

This skill is both an author guide and a hard-blocking, read-only
canary reviewer. It wakes on every change.

## Checklist

- No spaghetti: no tangled jumps, no deep nesting, no hidden state
  shared across far-apart functions.
- No hard-to-read code: a reader can follow each function in one
  pass.
- No hallucinated APIs: every function, method, crate, package,
  flag, option, and config key exists in the pinned version.
- No hallucinated files: every path the change names exists, or the
  change creates it.
- No hallucinated claims: every number, limit, spec ID, ADR, issue,
  and command in code or docs is real and checked at the source.
- No undefined behavior: no overflow, out-of-bounds access, data
  race, uninitialized read, or use after free.
- No AI slop: no filler words, vague text, padded comments, or
  restated headings.
- No needless abstraction: no interface, wrapper, factory, or layer
  with only one use and no spec reason.
- No dead code: no unused function, variable, import, parameter,
  branch, flag, or file.
- No garbage: no debug prints, stray scratch files, leftover TODOs
  without an issue number, or duplicated blocks.
- No copy-paste blocks that should be one shared helper.
- Docs: every new term is defined once, in its owning spec.

## What blocks

A change blocks when it calls an API, flag, or file that does not
exist, states a claim that is not true, has undefined behavior, adds
dead or garbage code, adds slop, or adds an abstraction with no use.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
