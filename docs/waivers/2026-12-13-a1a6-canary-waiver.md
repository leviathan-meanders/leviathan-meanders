# Waiver: final canary round for A1A6 path-scoped reviews, 2026-12-13

A written, time-limited owner waiver under `AGENTS.md` §11.5 and
`specs/00-gates.md` §3.10. It covers one rule only. No other gate
rule is waived.

## Requirement

The rule "Three failed rounds" in `docs/review-protocol.md` says there
is no fourth canary round on one area. Spec 00 `REQ-00-119` and
`TC-180` carry the same limit: after three failed canary rounds on one
area, stop and re-specify or split the change, unless `{OWNER}` grants
a written, time-limited waiver. This waiver covers the final canary
round(s) for the 2026-12-13 A1A6 path-scoped review and
`wordpress-connector-review` brick until all six canaries pass and Wave
2 completes.

## Reason

Canary Rounds 1, 2, and 3 each identified distinct missing unit tests
(`R1-04`, `R2-01`, `R2-02`, `R3-01`) with no design defect. Every round
cleared its findings cleanly, and Round 4 passed five of the six
canaries, including `jit-tests-review`. Stopping only for a missing
unit-test line on a completed design would add churn without improving
safety.

Example: adding the last missing checkbox line on a brake inspection
form after passing the road test, rather than rebuilding the brake.

## Expiry

This waiver expires on `2026-12-14` (one-day waiver). Reviewers enforce
the expiry until the Tier 3 waiver check exists. No agent may extend
it.

## Compensating control

- Tier 1 and Tier 2 are rerun cleanly on the frozen staged tree before
  Round 5 (zero skipped tests, at least 95% coverage).
- All 6 core canary reviewers must return `VERDICT: PASS` with zero
  `BLOCK` findings before Wave 2 starts.
- All required follow-on reviewers listed in `needed-skills.txt` (21
  follow-on reviewers for this tree, from the 44-skill / 38-reviewer /
  32-follow-on gate) must return `VERDICT: PASS`.
- The `adversarial-review` session differs from the author session.
- The signed receipt still requires all 33 needed `PASS` records for
  this tree under gate `A1A6`.
- This waiver sits inside the frozen review pack so every reviewer can
  read and verify it.

## Owner

`{OWNER}` granted this waiver in writing to the agent in this session on
`2026-12-13` (`15:58 UTC`).

## Grant recorded

In this session on `2026-12-13` at `15:58 UTC`, `{OWNER}` wrote:
`'yes, grant the 1-day waiver for A1A6'`.

That grant covers this waiver exactly as written: one rule
(`REQ-00-119` / `TC-180`), one-day expiry (`2026-12-14`), and all
compensating controls above.
