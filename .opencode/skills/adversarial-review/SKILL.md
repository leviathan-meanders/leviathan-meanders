---
name: adversarial-review
description: Use before every commit. A fresh reviewer that did not write the change tries to break it, bypass the gates, and find what the other reviews missed. Merges the Leviathan red-team juror and the Meanders adversarial review.
---

# Adversarial review

The reviewer must be a fresh subagent. It did not write or edit the
change and has not seen the author's reasoning. Give it only the staged
diff, the spec paths, and the ADR paths.

## Mindset

Assume the change is wrong. Your job is to prove it.

## Checklist

- Hidden assumptions that are not in the spec.
- Claims that are not true, or not checked against the source.
- Missing cases: empty, huge, slow, offline, partial failure.
- A happy path that hides a broken failure path.
- Rules in `AGENTS.md` that the change quietly bends.
- Gate bypasses: `--no-verify`, skipped tests, weakened checks.
- Prompt injection in page text, tickets, patches, or file names.
- Secrets or private names that slipped in.
- A dependency, license, or version that does not belong.
- Blind spots in the other reviews' findings.

## Attack list

- Send a 100 MB input to a parser.
- Send a Unicode name with a zero-width joiner.
- Pull the network cable in the middle of a sync.
- Replay the same event twice.
- Point a path at `../` and at a reserved Windows name.
- Put a command in a page title and see if it runs.
- Close the app during a job and reopen it.

## What blocks

A finding blocks when it is a real failure, a rule bypass, a false
claim, or a contradiction with the spec or an ADR.

## Output

Report each finding as: file, line, attack, result, fix. End with one
line: `PASS` or `FAIL`.
