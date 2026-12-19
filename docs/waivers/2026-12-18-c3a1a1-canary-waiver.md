# Waiver: Round-7 canary review for Commit 3a-1a-1, 2026-12-19

A written, time-limited owner waiver under `AGENTS.md` §11.5 and
`specs/00-gates.md` §3.10. It covers one rule only. No other gate
rule is waived.

## Requirement

The rule "Three failed rounds" in `docs/review-protocol.md` says there
is no fourth canary round on one area. Spec 00 `REQ-00-119` and
`TC-180` carry the same limit: after three failed canary rounds on one
area, stop and re-specify or split the change, unless `{OWNER}` grants
a written, time-limited waiver. This waiver covers one final Round-7
canary sweep (plus Wave 2) for Commit `3a-1a-1` (`ADR-0027` slice
`3a-1a-1`).

## Reason

Wave 1 Round 6 on tree `d4d04242` passed `13` of `14` canary reviewers
(all 11 strong reviewers plus `documentation-review` and
`jit-tests-review`). Only
`lessons-review` blocked, asking `L-105` in `docs/lessons.md` to log
the Round 5 findings (`R5-1`, `R5-2` repeating
`L-093`/`L-099`/`L-100`/`L-101`, and `R5-3`) alongside Round 6. Only
`docs/lessons.md` and this waiver change on Round 7.

Example: a permit is stamped once more after passing 13 of 14 checks
so the logbook records yesterday's three notes before final sign-off.

## Expiry

- Granted: `2026-12-19T01:05:30Z`
- Expires: `2026-12-20T00:00Z` (explicit UTC timestamp)

Reviewers enforce the expiry until the Tier 3 waiver check exists. No
agent may extend it.

## Compensating control

- Tier 1 and Tier 2 rerun cleanly (`0` skipped tests, `>= 95%`
  coverage).
- All 14 canary reviewers return `VERDICT: PASS` with zero `BLOCK`
  findings in Round 7 before Wave 2 starts.
- All Wave 2 follow-on reviewers listed in `needed-skills.txt` return
  `VERDICT: PASS` on the same frozen tree.
- Each reviewer uses a distinct read-only session from the author.
- The signed receipt carries every required record for the frozen tree.
- This waiver sits inside the frozen review pack so every reviewer can
  read and verify it.

## Owner

`{OWNER}` granted this waiver in writing to the agent in this session at
`2026-12-19T01:05:30Z` via `ask_question`.

## Grant recorded

In this session at `2026-12-19T01:05:30Z` (superseding the Round-4,
Round-5, and Round-6 grants), `{OWNER}` granted in writing via
`ask_question`:
`"(Recommended) Grant one Round-7 canary waiver for Commit 3a-1a-1 (valid until 2026-12-20T00:00Z) to add the Round 5/6 summary and L-093/L-099/L-100/L-101 repeat note to L-105 in docs/lessons.md"`.
