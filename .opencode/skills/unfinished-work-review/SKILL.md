---
name: unfinished-work-review
description: Use before every commit, push, and release. Hard-blocks half-done work - a stopped fix round, a cut-off file or section, a claim of done or passing with no evidence, and progress notes that do not match the files.
---

# Unfinished work review

A painter who stops halfway and says "done" leaves a half-painted wall
that everyone walks past. Half-done work in a commit looks finished
until someone builds on it.

This skill is a mandatory, hard-blocking, read-only canary reviewer
(owner, 2026-12-16). It wakes on EVERY commit, push, and release,
whatever the change, and uses the strong model. It reads the review
pack and the Tier 1 and Tier 2 results the author gives every
reviewer.

## Checklist

- **Nothing cut off.** No file, section, table, list, or code block
  ends mid-sentence, mid-row, or mid-function. No section is a stub
  ("to follow", "fill in", a heading with no body). The machine check
  catches empty and badly ended files (spec 00 REQ-00-168); this
  review catches the rest by reading.
- **Every finding closed.** Each finding a reviewer, a checker, or a
  fix round raised on these files is fixed in this change or is
  shown as fixed in the findings table. A fix round that stopped part
  way blocks.
- **Claims have evidence.** "Tests pass", "verified", "checked",
  "done", or "all N covered" in a commit message, doc, note, or spec
  is backed by the Tier 1 and Tier 2 results or by a file in the pack.
  A claim with no evidence blocks.
- **Notes match files.** A progress note, handoff, changelog, or
  board report describes what the files really contain. A note that
  says work landed when it did not blocks.
- **All parts present.** A change that adds a requirement, a
  function, a skill, or a check also adds every part the rules ask
  for: its test, its spec rows, its code-map row, its source row, its
  docs, and its pins. A part left for later with no build-plan step
  blocks.
- **No leftovers.** No temporary file, debug print, commented-out
  block, stray scratch note, or unused new helper is left in the
  change.

## What blocks

Any unfinished part blocks. Example: a spec draft whose section 5
ends at "E-08-041 | A page with" blocks. Example: a commit message
that says "full suite passes" when the Tier 2 result shows a failed
package blocks.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `BLOCK` or `NOTE` per finding, with file and line, the rule, the
evidence, and what must be finished. End with `VERDICT: PASS` or
`VERDICT: FAIL`. A `PASS` names what was checked and the evidence read.
