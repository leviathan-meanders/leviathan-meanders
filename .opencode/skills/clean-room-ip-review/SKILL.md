---
name: clean-room-ip-review
description: Use when a change adds or edits an algorithm, method, or code inspired by a paper or patent. Checks primary sources, clean-room notes, labels, and license compatibility.
---

# Clean-room and IP review

We may use a published idea. We may not copy the paper's code, wording,
or a patent claim.

## Checklist

- Every method cites its primary source: paper, patent number, or book.
- The source is verified, not a blog summary of a source.
- There is a clean-room note that explains the idea in our own words.
- Zero copied code, formulas, tables, or sentences.
- The method is labeled "inspired by", never "used by Google" or a
  claim about how a search engine works.
- Every method with patent background has a written design-around
  note: how our method avoids every element of the claim.
- Patent status never removes an idea. An active, pending, or expired
  patent, an arXiv source, or an old-repo origin never takes an idea
  out of the register or the build plan (owner, 2026-12-16). A
  patented method is built by its design-around, never dropped.
- Unverified methods are marked `proposed` and are not counted as done.
- The dependency and license are compatible with Apache-2.0.
- No GPL, AGPL, or unknown-license code is copied in.
- The method's inputs, outputs, limits, and failure modes are written.

## What blocks

A change blocks on copied text or code, a missing source, a missing
clean-room note, a missing design-around note, or a GPL or unknown
license. Each of these blocks only until it is fixed: the fix is to
write the missing note or replace the copied part, never to drop the
idea. A finding that says "remove this idea because a patent exists"
is itself wrong and must not be raised.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
