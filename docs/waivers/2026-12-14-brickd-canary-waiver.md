# Waiver: final canary round for Brick D (Baby Step 4b part 1), 2026-12-14

A written, time-limited owner waiver under `AGENTS.md` §11.5 and
`specs/00-gates.md` §3.10. It covers one rule only. No other gate
rule is waived.

## Requirement

The rule "Three failed rounds" in `docs/review-protocol.md` says there
is no fourth canary round on one area. Spec 00 `REQ-00-119` and
`TC-180` carry the same limit: after three failed canary rounds on one
area, stop and re-specify or split the change, unless `{OWNER}` grants
a written, time-limited waiver. This waiver covers the final canary
round(s) for Brick D (one-cache-root checks, Buck2/lefthook/GoReleaser
checks, plugin pin list, README-only slug check, and Tier 2 tree hash)
until all 6 canaries pass and Wave 2 completes.

## Reason

Round 5 passed all 4 technical canaries (`adversarial-review`,
`code-review`, `spec-compliance-review`, `jit-tests-review`) with
`BLOCK: NONE`, `96.2%` coverage, and `0` skipped tests. Only
documentation sync edits (`docs/adr/0007-dagger-stays-banned.md`,
`docs/lessons.md` `L-042`, plus this waiver) remained. Stopping over a
documentation sync on already-verified code would add churn without
improving safety.

Example: updating a maintenance sticker after passing the mechanical
safety inspection, rather than rebuilding the engine.

## Expiry

This waiver expires on `2026-12-15` (one-day waiver). Reviewers enforce
the expiry until the Tier 3 waiver check exists. No agent may extend
it.

## Compensating control

- Tier 1 and Tier 2 rerun cleanly (`0` skipped tests, `>= 95%`
  coverage).
- All 6 core canaries return `VERDICT: PASS` with zero `BLOCK` findings
  before Wave 2 starts.
- All follow-on reviewers required in `needed-skills.txt` (from the
  44-skill / 38-reviewer / 32-follow-on gate) return `VERDICT: PASS`.
- The `adversarial-review` session differs from the author session.
- The signed receipt carries every required record for the frozen tree.
- This waiver sits inside the frozen review pack so every reviewer can
  read and verify it.

## Owner

`{OWNER}` granted this waiver in writing to the agent in this session on
`2026-12-14` (`01:01 UTC`).

## Grant recorded

In this session on `2026-12-14` at `01:01 UTC`, `{OWNER}` granted in
writing via `ask_question`:
`'(Recommended) Yes, grant a 1-day waiver for Brick D (expires 2026-12-15) so we fix ADR-0007 and L-042 and finish Round 6 now'`.

That grant covers this waiver exactly as written: one rule
(`REQ-00-119` / `TC-180`), one-day expiry (`2026-12-15`), and all
compensating controls above.
