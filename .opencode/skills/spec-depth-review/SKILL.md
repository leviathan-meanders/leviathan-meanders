---
name: spec-depth-review
description: Use before every commit, push, and release that touches a spec, a spec draft, a contract, or the build plan. Hard-blocks thin, truncated, or one-line requirements so every requirement can be built without guessing.
---

# Spec depth review

A spec is a recipe. "Make a cake" is not a recipe. A recipe names every
ingredient, the amount, the oven heat, the time, what goes wrong, and
how to tell it is done.

This skill is both an author guide and a hard-blocking, read-only
canary reviewer (owner, 2026-12-16). It wakes on EVERY commit, push,
and release, whatever the change, and uses the strong model.

## Scope: every spec, committed or not

- It reads every file in `specs/` in full on every run, not only the
  changed lines. A spec that was committed thin blocks every commit,
  push, and release until it is rewritten to full depth. Being
  committed earlier is no excuse (owner, 2026-12-16).
- Spec drafts written by any agent (Claude, OpenCode, Codex, DeepSeek,
  Orca, OpenChamber, or another) get no pass for being drafts. A draft
  enters `specs/` only through a commit, and that commit blocks unless
  the draft passes this checklist in full.
- **Code follows the spec.** When a requirement is added or deepened,
  the same change updates the code, tests, and contracts that build
  it, or the change blocks. A requirement with code that no longer
  matches it blocks. When no code exists yet for it, the build plan
  must name the build step that will write it.

## Checklist

For every requirement (`REQ-NN-###`) in every spec:

- **Design block.** It has its own design text in §3, not only a line
  in the §8 table. The text states:
  - the inputs, with their source and data shape (fields, types,
    units, size limits);
  - the outputs, with their schema and where they are stored;
  - the method in our own words, with the maths written out in full
    (every symbol defined) when there is maths;
  - the limits: sizes, counts, time, RAM, VRAM, with the owning spec
    cited when another spec owns the number;
  - every failure mode, each with its exact Repair message;
  - its knob rows.
- **Knob table.** Every tunable has a row with a default, a floor above
  zero, and a ceiling short of the extreme. Nothing ships off except a
  rulebook safety ban. The autotuner can never leave the range.
- **Tests.** At least one test case (`TC-`) that would fail if the rule
  were broken, with concrete input and expected output.
- **Edge cases.** The empty, maximum, malformed, and missing-signal
  cases, each with the expected result.
- **BDD.** At least one Given/When/Then scenario for each main
  behaviour. Every expected value in it is correct when worked by hand.
- **Trace.** The §8 row states the rule itself, not a topic label, and
  names its tests and edge cases.
- **Coverage.** Every register row that `row-map.tsv` gives this spec
  is a requirement. No row is dropped, merged away silently, or
  restated from another spec.
- **No truncation.** No `TBD`, `TODO`, "to be decided", "etc.", "and so
  on", "see later", "similar to above", ellipsis for omitted content,
  or an unnamed "stated tolerance" or "the threshold". Every number a
  rule needs is stated or cited by REQ ID.
- **No contradiction.** No two sections give different behaviour for
  the same case.
- **Standing rules.** No length or word-count signal (IR-747). Clean
  room: own words only. CUDA plus the Rust CPU path, no silent
  fallback.
- **Real sources (REQ-00-166).** Every requirement has at least one
  `SRC-` row in §7. For every new or changed source row, confirm it is
  real and fits; never assume:
  - `patent` and `paper` (arXiv ID or DOI): the number or ID appears in
    the research record (`{VAULT}/research/patents/`,
    `{VAULT}/research/arxiv/`, or `docs/ideas/`) while it exists, and
    its subject matches what the row says was used. After the record is
    deleted, the spec's own clean-room notes must carry the title and
    year, and those must match the ID.
  - `doc`: the address is an official documentation page of the named
    tool, library, or standard, and it covers the behaviour the row
    names. A blog, forum, or vendor marketing page is not a `doc`.
  - `decision`: the ADR or `CLAUDE.md` really states the rule. A
    `decision` alone is allowed only for an owner policy; an algorithm,
    method, formula, research threshold, or tool behaviour also needs a
    `patent`, `paper`, or `doc` source.
  - The row's words are our own and match what the requirement takes.
  A source you cannot confirm is a `BLOCK`, never a guess. A
  requirement whose method appears in no cited source (a made-up
  method) is a `BLOCK`.
- **Code has a spec (REQ-00-165).** Every code file in the pack is
  named by exactly one `CODE-` row, and the row's requirements really
  describe what the file does. A row that maps a file to an unrelated
  requirement, to dodge the gate, is a `BLOCK`.

Depth model: `specs/00-gates.md`. A requirement thinner than a spec 00
requirement of the same kind is a block.

## What blocks

Any requirement that misses one item of the checklist blocks the
change. Example: "REQ-10-013 Betweenness approximation" with no
sampling scheme, sample-count knob, or error bound blocks.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the requirements checked and the Tier 1 and
Tier 2 evidence in the report. Never run tests or builds.
