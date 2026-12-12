---
name: code-review
description: Use before every commit to review the staged change for correctness, clarity, error handling, resource leaks, and the code size limits. Merges the Leviathan code-quality juror and the Meanders code review.
---

# Code review

Read the whole staged diff first, from `diff.patch` in the review pack
(`diff.patch`, `review-tree.txt`, `findings.md`), with the Tier 1 and
Tier 2 results and the tree hash. Never read the live Git index. Judge
only what the diff contains and what the spec says. Do not edit files
during a review.

## Checklist

- Does the change do what the commit message says, and nothing else?
- Logic errors, wrong branches, off-by-one, bad defaults.
- Nil, null, empty, and missing-field paths.
- Division by zero, overflow, bad casts, wrong units.
- Swallowed errors, ignored return values, empty error branches.
- Resource leaks: files, connections, locks, temp files, goroutines.
- Missing timeouts or cancellation on I/O.
- Code file over 400 lines, function over 60 lines, line over 80.
- Hardcoded values that belong in the settings registry.
- Dead code, duplication, misleading names, stale comments.
- Docs: wrong facts, broken links, contradiction with an ADR.

## What blocks

A finding blocks when it is a real bug, a crash path, a broken rule, or
a contradiction with the spec or an accepted ADR.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
