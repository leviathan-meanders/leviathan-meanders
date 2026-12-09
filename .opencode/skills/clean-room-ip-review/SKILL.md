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
- Active patents have a written design-around note.
- Unverified methods are marked `proposed` and are not counted as done.
- The dependency and license are compatible with Apache-2.0.
- No GPL, AGPL, or unknown-license code is copied in.
- The method's inputs, outputs, limits, and failure modes are written.

## What blocks

A change blocks on copied text or code, a missing source, a missing
clean-room note, a GPL or unknown license, or a patent claim we cannot
show we avoided.

## Output

Report each finding as: file, line, problem, fix. End with one line:
`PASS` or `FAIL`.
