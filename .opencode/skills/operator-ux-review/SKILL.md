---
name: operator-ux-review
description: Use when a change touches screens, settings, tooltips, progress, or errors. Checks Material 3 Expressive with GOV.UK and BBC GEL clarity and Kraken colours.
---

# Operator UX and design review

A beginner should finish the job without a manual.

## Checklist

- Material Design 3 Expressive components are used, not custom copies.
- GOV.UK clarity: one main action per screen, plain words, no jargon.
- BBC GEL: strong headings, clear hierarchy, readable at a glance.
- Kraken colours: deep navy, purple accent, green for success, red for
  danger, with contrast checked.
- Every control has a plain-English tooltip that says what it does and
  what happens next.
- Every setting shows its default and its safe range.
- Long jobs show a real progress bar, an ETA, and a cancel button.
- Jobs offer Pause, Resume, and Repair.
- Errors appear in one place with a plain message and a copy button.
- Empty states say what to do next, not just "no data".
- A beginner can go from first launch to a useful result in five
  minutes.
- Keyboard and screen-reader use is covered by the accessibility skill.
- No dark patterns, no hidden destructive action, no surprise.

## What blocks

A change blocks when a control has no tooltip, when a destructive
action has no confirm step, or when a beginner cannot tell what to do.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
