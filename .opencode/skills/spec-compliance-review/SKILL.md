---
name: spec-compliance-review
description: Use before committing code, hooks, or skills. Checks that every behavior maps 1:1 to an approved spec with requirement IDs, test cases, and edge cases.
---

# Specification compliance review

No spec, no code. This review is the proof.

## Checklist

- Every behavior in the diff maps to an approved spec section.
- The commit names its requirement IDs (`Spec: REQ-...`).
- Every listed test case for those requirements exists.
- Every listed edge case for those requirements is handled.
- The spec section has no open questions, overlaps, or duplicates.
- No behavior was added that the spec does not describe.
- No spec behavior was silently dropped.
- Setting names and limits come from the owning spec, not copied.
- Hook, skill, and gate edits carry the owner's written approval.
- Docs and traceability rows are updated in the same commit.

## What blocks

A change blocks when code exists without a spec, when a test or edge
case is missing, or when the spec still has an open question.

## Output

Report each finding as: file, line, problem, fix. End with one line:
`PASS` or `FAIL`.
