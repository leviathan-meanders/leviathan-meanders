---
name: best-practices-review
description: Use before every commit to check that code and docs follow good practice (idiomatic code, clear names, small functions, and current docs).
---

# Best practices review

Good code reads like a clear recipe. Anyone can follow it next year.

This skill is both an author guide and a hard-blocking, read-only
canary reviewer. It wakes on every change.

## Checklist

- Code is idiomatic for its language, per the repo's own standards:
  Go (`google-standards`), Rust (section 4.1 of `AGENTS.md`),
  TypeScript (strict, `OnPush`, Signals), and Bash (`set -euo
  pipefail`, quoted variables, `"$BASH"` for child scripts).
- Names say what a thing is or does. No `tmp`, `data2`, or `doIt`.
- One name means one thing across the change.
- Functions are small and do one job. Within the size laws.
- Control flow is plain: early returns, no deep nesting.
- Comments say why, not what. No comment that repeats the code.
- No commented-out code left behind.
- Public items have a doc comment that matches the behavior.
- Magic numbers have a named constant and an owning spec ID.
- Error messages are plain English and say what to do next.
- Logs carry context and never print secrets or personal data.
- Docs, specs, runbooks, and the user manual match the change.
- Every doc claim is current and accurate: paths, commands, flags,
  and numbers exist as written.
- Examples in docs run as written, or are marked as examples.
- Plain English in docs: point first, short sentences, one everyday
  example (section 1 of `AGENTS.md`).

## What blocks

A change blocks when code is not idiomatic for its language, a name
misleads, a function does several jobs, a comment or doc is wrong or
stale, or a change in behavior has no matching doc update.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
