---
name: consistency-review
description: Use before every commit, push, and release. Hard-blocks the same fact stated differently in two places (counts, numbers, limits, names, spec numbers, owner decisions) and a value owned by two specs.
---

# Consistency review

Two clocks that show different times are worse than one clock. A
reader cannot tell which is right, and a builder may pick the wrong
one.

This skill is a mandatory, hard-blocking, read-only canary reviewer
(owner, 2026-12-16). It wakes on EVERY commit, push, and release,
whatever the change, and uses the strong model. It reads the whole
review pack, including every file under `specs/`, the rulebook
(`CLAUDE.md`), the ADRs, and the docs in the pack.

## Checklist

For every fact the change adds, edits, or depends on:

- **One value everywhere.** A count, number, limit, path, name, or
  date is the same in every file that states it. Examples: the skill
  count in `CLAUDE.md`, `specs/00-gates.md`, `README.md`, and
  `docs/review-protocol.md`; the subagent cap; the cache cap; a spec's
  number after a renumber; a knob's default.
- **One owner per value.** Each value has exactly one owning spec.
  Other specs cite its requirement ID and never restate the number
  (CLAUDE.md §10.2). A restated number blocks even when it matches
  today, because it will drift.
- **Copies stay identical.** `CLAUDE.md`, `AGENTS.md`, and `GEMINI.md`
  are byte-identical. A skill's text agrees with the gate code that
  lists it.
- **Renames and renumbers are complete.** After a spec, skill, file,
  or requirement is renamed or renumbered, no live file uses the old
  name. Historical records (a dated changelog line, an old receipt
  rule, a waiver) may keep old values only when they say they are
  history.
- **Decisions agree.** No file contradicts an owner decision recorded
  in `CLAUDE.md`, an ADR, or spec 00. A newer owner decision must
  replace the older text everywhere, not sit beside it.
- **Code agrees with text.** A constant, list, or limit in code
  matches the spec requirement that owns it, and the test that guards
  it.

## What blocks

Any live mismatch blocks. Example: `CLAUDE.md` says "52-skill gate"
while `docs/user-manual.md` says "49 skills" blocks, naming both files
and lines. Example: spec 09 restates spec 04's RAM budget number
blocks even if the number matches.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `BLOCK` or `NOTE` per finding, with every file and line that states
the fact, the rule, the evidence, and the fix (which file is the owner,
and the value the others must take). End with `VERDICT: PASS` or
`VERDICT: FAIL`. A `PASS` names the facts checked and the files read.
