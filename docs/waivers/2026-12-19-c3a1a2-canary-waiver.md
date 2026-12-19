# Waiver: Round-9 canary review for Commit 3a-1a-2, 2026-12-19

A written, time-limited owner waiver under `AGENTS.md` §11.5 and
`specs/00-gates.md` §3.10. It covers one rule only. No other gate
rule is waived.

## Requirement

The rule "Three failed rounds" in `docs/review-protocol.md` says there
is no fourth canary round on one area. Spec 00 `REQ-00-119` and
`TC-180` carry the same limit: after three failed canary rounds on one
area, stop and re-specify or split the change, unless `{OWNER}` grants
a written, time-limited waiver. This waiver covers one Round-9 canary
sweep (plus Wave 2) for Commit `3a-1a-2` (`ADR-0027` slice `3a-1a-2`).

## Reason

Wave 1 Round 8 on tree `61e38384` passed `10` of `14` canary reviewers
(`code-review`, `documentation-review`, `jit-tests-review`,
`lessons-review`, `reuse-before-build`, `spec-compliance-review`,
`spec-depth-review`, `stability-review`, `tech-debt-review`, and
`worked-example-review`). Zero code, script, or spec blocks remained;
only two test-assertion items remained:

1. `TestSafeEnvNoProcSubAndCompgenFail` (`review_pack_full_test.go`)
   checked `err == nil` instead of exact exit code `1`, stubbed `die()`
   instead of running `scripts/tier2.sh`'s real `die()`, used `set -u`
   instead of `set -euo pipefail` for `review-pack.sh`, and omitted the
   `compgen` return-`1` empty-env boundary.
2. `TestTier2ScopedMixedDiffRunsFull`,
   `TestTier2ScopedMoveCodeDocRunsFull`, and
   `TestTier2ScopedUnstampedParentRunsFull` (`tier2_scoped_test.go`)
   omitted `STAMP_OUT`/`STAMP_TREE` and exact decline-reason assertions.

Only those two test files, `docs/lessons.md` (`L-111`/`L-112`), and
this waiver change on Round 9; zero production code, script, or spec
files change.

Example: after every rule passes on the machine itself, the owner signs
one dated permit so two tightened test assertions are re-checked before
final sign-off.

## Expiry

- Granted: `2026-12-19T07:21:19Z`
- Expires: `2026-12-20T00:00Z` (explicit UTC timestamp)

Reviewers enforce the expiry until the Tier 3 waiver check exists. No
agent may extend it.

## Compensating control

- Tier 1 and Tier 2 rerun cleanly (`0` skipped tests, `>= 95%`
  coverage).
- All 14 canary reviewers return `VERDICT: PASS` with zero `BLOCK`
  findings in Round 9 before Wave 2 starts.
- All Wave 2 follow-on reviewers listed in `needed-skills.txt` return
  `VERDICT: PASS` on the same frozen tree.
- Each reviewer uses a distinct read-only session from the author.
- The signed receipt carries every required record for the frozen tree.
- This waiver sits inside the frozen review pack so every reviewer can
  read and verify it.

## Owner

`{OWNER}` granted this waiver in writing to the agent in this session at
`2026-12-19T07:21:19Z` via `ask_question`.

## Grant recorded

In this session at `2026-12-19T07:21:19Z` (superseding the earlier
Round-4 through Round-8 grants for Commit `3a-1a-2`), `{OWNER}` granted
in writing via `ask_question`:
`"(Recommended) Grant one Round-9 canary waiver for Commit 3a-1a-2 (valid until 2026-12-20T00:00Z) to tighten TestSafeEnvNoProcSubAndCompgenFail (exact exit 1, real die(), compgen return 1 boundary) and pass STAMP_OUT/STAMP_TREE + decline assertions in 3 tests in tier2_scoped_test.go (zero code/script/spec changes)"`.
