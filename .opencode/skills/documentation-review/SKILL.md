---
name: documentation-review
description: Use before every commit that touches docs, specs, ADRs, README, or tooltips. Checks Google developer documentation style, accuracy, links, and beginner clarity.
---

# Documentation review

Docs are part of the product. A wrong doc is a bug.

## Checklist

- US English, sentence-case headings, active voice, present tense.
- Second person: "you", not "the user".
- One idea per paragraph. One sentence per line in Markdown.
- No marketing words, no filler, no em dash used as a pause.
- Link text says where the link goes.
- Every code block names its language.
- Every command can be copied and run as written.
- Facts match the code and the accepted ADRs.
- The doc says what changed and how to undo it where that matters.
- Every setting has a plain-English tooltip.
- A beginner can follow the steps once, without guessing.
- No private names, domains, tokens, or machine paths.
- The doc is not stale after this change.

## Style example

Good: "Click Save. The app keeps your settings."
Bad: "Utilize the persistence affordance to commit configuration."

## What blocks

A change blocks on a false statement, a broken link, a missing ADR for
a real decision, or a step a beginner cannot follow.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
