---
name: candidate-evolution
description: Use for any coding task where several valid designs exist. Generates candidate solutions in a scratch area, scores them with the full gates, and keeps only the winner. Replaces the old external evolution tool with our own Go and Rust loop.
---

# Candidate evolution

This is the idea behind evolutionary search, rebuilt in our own stack.
We try a few honest candidates and let the gates pick the winner.

## Hard rules

- The change must already have an approved spec. Never evolve an
  unapproved idea.
- Run candidates in a scratch folder outside Git.
- Never commit in the middle of a run.
- A candidate that fails any gate is discarded. Gates never move.
- Prompts and inputs contain only repository data, never private data.
- The winner is applied to `main` as one normal, reviewed commit.

## How a run works

1. Write the baseline result and its score.
2. Generate three to five candidate designs.
3. For each candidate: build, test, lint, benchmark, and review.
4. Record the score for each candidate.
5. Keep the best candidate that passes every gate.
6. If no candidate beats the baseline, keep the baseline and stop.

## What to vary

- Data layout and algorithm choice.
- Cache and batch sizes inside their limits.
- Prompt wording for an LLM step.
- Query shape and index use.
- UI flow, not just colours.

## What never varies

- Requirements and acceptance tests.
- Safety, privacy, and license rules.
- Memory, VRAM, disk, and cache caps.
- The public contract.

## Evidence record

Write `docs/evolution/<run-id>.md` with:

- Run ID, date, and target files.
- Baseline score and the gate results.
- Each candidate and its score.
- The winner and why it won.
- Proof that all gates passed on the winner.

## What blocks

A run blocks when the spec is unapproved, when a gate is skipped, when
a candidate edit touches gate tooling, or when the evidence is missing.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
