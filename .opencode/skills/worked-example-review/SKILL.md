---
name: worked-example-review
description: Use before every commit, push, and release. Hard-blocks any worked example, BDD scenario value, formula, or test expectation that is wrong when recomputed by hand.
---

# Worked example review

A recipe that says "two cups make one litre" teaches the cook a
mistake. A wrong worked example in a spec teaches the builder a wrong
rule, and a test written from it locks the mistake in.

This skill is a mandatory, hard-blocking, read-only canary reviewer
(owner, 2026-12-16). It wakes on EVERY commit, push, and release,
whatever the change, and uses the strong model.

## Checklist

For every worked example, BDD scenario, formula, table of expected
values, and test expectation in the review pack (specs first, then
tests and docs):

- **Recompute it.** Work it out by hand, step by step, from the
  formula and inputs the text gives. Write the steps in the finding.
  Example: PageRank on the chain A to B to C with C dangling, damping
  0.85, and dangling mass spread evenly gives C above B above A; a
  spec that says B ranks highest is wrong.
- **Units and scale.** Bytes versus MiB versus MB, seconds versus
  milliseconds, ratios versus percent, rounding, and integer overflow
  limits are stated and right.
- **Formula matches words.** The symbols, their meaning, and the
  prose say the same thing. A sum that the prose calls a mean, or a
  sign error, blocks.
- **Edges hold.** The example still holds at zero, one, the maximum,
  and the floor and ceiling of each knob it uses.
- **Tests agree.** A test's expected value equals the hand result.
  A test that asserts a wrong value blocks with the right value.
- **Claims are bounded.** A theorem, bound, or complexity claim
  states its assumptions and does not claim more than the example or
  the cited source shows.

When a value cannot be recomputed because an input is missing, that
is a `BLOCK` too: the example must give every input it uses.

## What blocks

Any wrong or non-recomputable value blocks. Example: for the chain
A to B to C above, the hand result is A 0.184, B 0.341, C 0.474 (sum
1); a BDD that expects B 0.47 and C 0.20 blocks, with the working
shown.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `BLOCK` or `NOTE` per finding, with file and line, the rule, the
hand working, the wrong value, and the right value. End with
`VERDICT: PASS` or `VERDICT: FAIL`. A `PASS` lists the examples
recomputed.
