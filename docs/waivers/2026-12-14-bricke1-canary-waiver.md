# Waiver: final review round for Brick E1 (Baby Step 4b Lefthook move), 2026-12-14

A written, time-limited owner waiver under `AGENTS.md` §11.5 and
`specs/00-gates.md` §3.10. It covers one rule only. No other gate
rule is waived.

## Requirement

The rule "Three failed rounds" in `docs/review-protocol.md` says there
is no fourth canary round on one area. Spec 00 `REQ-00-119` and
`TC-180` carry the same limit: after three failed canary rounds on one
area, stop and re-specify or split the change, unless `{OWNER}` grants
a written, time-limited waiver. This waiver covers the post-re-spec
review rounds for Brick E1 (moving `.githooks/` to `lefthook.yml` and
`scripts/hooks/`, and enforcing `core.hooksPath` in
`internal/gate/hookspath.go`) until all 6 canaries and Wave 2 complete.

## Reason

Canary Round 3 (`8fec568d`) passed all 6 canaries (`spec-compliance-review`,
`code-review`, `adversarial-review`, `documentation-review`,
`jit-tests-review`, `lessons-review`), `96.5%` coverage, and `0`
skipped tests. Wave 2 `security-review` (`E1-W2-01`) and Round 4
findings showed the root cause was guessing bare `git config
core.hooksPath` reads via `hpNoValue` and `hpEmptyArg`. Re-specifying
`CheckHooksPath` (`specs/00-gates.md` §3.6.1, `TC-198`, `TC-199`,
`internal/gate/hookspath.go`) to require explicit `--get`/`get`/
`--unset`/`unset`/`--list`/`-l`/`list` flags eliminates the entire class
of empty-quote, blank-quote, trailing-comma, and line-wrap bypasses,
alongside removing a duplicate `cd leviathan-meanders` line in
`README.md`.

Example: replacing a guesswork lock that tries to distinguish an empty
key from no key with one simple rule: require an explicit key badge
every time.

## Expiry

This waiver expires on `2026-12-15` (one-day waiver). Reviewers enforce
the expiry until the Tier 3 waiver check exists. No agent may extend
it.

## Compensating control

- Tier 1 and Tier 2 rerun cleanly (`0` skipped tests, `>= 95%`
  coverage).
- All 6 core canaries return `VERDICT: PASS` with zero `BLOCK` findings
  before Wave 2 starts.
- All 21 follow-on reviewers required in `needed-skills.txt` (from the
  33-skill scoped gate: 6 canaries + 21 Wave 2 + 6 pin-attested
  builders) return `VERDICT: PASS`.
- Each reviewer uses a distinct read-only session from the author.
- The signed receipt carries every required record for the frozen tree.
- This waiver sits inside the frozen review pack so every reviewer can
  read and verify it.

## Owner

`{OWNER}` granted this waiver in writing to the agent in this session on
`2026-12-14` via `ask_question`.

## Grant recorded

In this session on `2026-12-14`, `{OWNER}` granted in writing via
`ask_question`:
`'(Recommended) Yes, grant a 1-day REQ-00-119 waiver for Brick E1 (expires 2026-12-15) and re-spec CheckHooksPath to require explicit --get/--unset/--list flags so we finish Brick E1 now'`.
