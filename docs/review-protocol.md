# Review protocol

Owner decision, 2026-12-11. Spec 00 §3.2 owns the rule. This file is the
shared checklist every author and reviewer follows.

## The canary wave

Six reviewers start first, all at once, each in its own read-only
session, on one frozen tree:

1. `spec-compliance-review`
2. `code-review`
3. `jit-tests-review`
4. `lessons-review`
5. `documentation-review`
6. `adversarial-review`

If any canary fails: fix every blocking finding in one batch, re-stage,
re-pin, rerun Tier 1 and Tier 2, and restart the canary wave; the other
32 reviewers do not run.

If all six pass: check `needed-skills.txt` in the review pack (`lm-gate
needed`) and start only the needed subset of the other 32 reviewers at
once on the same tree (or all 32 for releases and fail-closed trees).
Gate A1A7 wakes a reviewer only when a changed path is in its own
domain, and `needed-paths.txt` (`lm-gate needed --paths`) lists each
reviewer's own paths: give each reviewer only its lines, so it reviews
only what is in its domain. A `*` means the whole change (the canaries,
and every reviewer of a release or fail-closed sweep). Example: for a
change to `internal/gate/objects.go` and `docs/user-manual.md`, the
security reviewer reads the Go file, the documentation reviewer reads
the manual and the Go file's doc comments, and no UI, API, or database
reviewer starts.
Use the strong model for `spec-compliance-review`, `code-review`,
`adversarial-review`, `security-review`, and `misra-safety-rules/review`;
use the fast model (`flash` / Haiku / `deepseek-chat`) for routine
checklist reviewers. No edit between the canary and the follow-on wave.
Reuse the six PASS records in the receipt.

Any edit after the canary or the follow-on wave invalidates every PASS.
Restart at the canary.

The canary list is fixed. Changing it needs an owner decision and a spec
change.

## Finding format

Findings use only these lines:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

The `misra-safety-rules` reviewer uses this same format, whether it runs
as a builder skill or as the `misra-safety-rules/review` reviewer.

`BLOCK` means one of three things:

1. A written rule in the skill or the owning spec is broken.
2. A real failure can happen, with the path named.
3. A required test or edge case is unproven.

Everything else is `NOTE` and does not block.

The PASS report also names the checks done and the Tier 1 and Tier 2
evidence, beyond the lines above. A bare `VERDICT: PASS` is refused
(Tier 0).

More than 20 `BLOCK` findings means the change is too big. The review
returns `FAIL` with one finding: split the change. Do not fix 20 things
in one review.

## The findings table

The author keeps one table per review round, at
`.cache/review-findings-<tree8>.md`, where `tree8` is the first 8
characters of the Git tree hash:

```text
| ID | Root cause | Files | Reviewer(s) | Status | Notes |
```

- Deduplicate by root cause. Five reviewers naming one bug is one row
  and one fix.
- Status is exactly one of `open`, `fixed`, or `verified`. Details go
  in a notes column, never in the Status cell.
- A fixed finding is not re-reported without new evidence on the new
  tree.
- Every fix gets a regression test where behavior can be tested. A
  finding with no possible test says why in the table.
- Later reviewers get the table with statuses. They do not get another
  reviewer's verdict or prose.

## Three failed rounds

Three failed canary rounds on the same area is the limit. On the third
failure of that area, stop:

- re-spec the behavior, or split the change; and
- tell the owner in plain English.

There is no fourth round. A fourth round hides a design problem. A
written, time-limited owner waiver in `docs/waivers/` is the only
exception, and it expires on the date it names (AGENTS.md 11.5,
spec 00 3.10).

## The review pack

`scripts/review-pack.sh TIER1_FILE TIER2_FILE` writes
`.cache/review-pack-<tree8>/`, where `tree8` is the first 8 characters
of the Git tree hash, with:

- `tree.txt`: the Git tree hash;
- `review-tree.txt`: the receipt tree hash from `lm-gate tree`, the
  tree the receipt signs, written when `cmd/lm-gate` exists; it
  normally differs from `tree.txt`, because `lm-gate tree` hashes
  every mode, path, and blob itself (spec 00 3.3);
- `needed-skills.txt`: the ordered list of skills required for this
  staged tree (`skill | wave | tier | reason`), written by
  `lm-gate needed` when `cmd/lm-gate` exists;
- `needed-paths.txt`: one `skill<TAB>path` line per reviewer and
  changed path in its domain (`*` = the whole change), written by
  `lm-gate needed --paths` (spec 00 REQ-00-133);
- `files/`: a read-only export of the staged tree;
- `diff.patch`: the staged diff;
- `index.txt`: the staged paths, modes, and blob hashes that bind
  `files/`;
- `tier1.txt` and `tier2.txt`: the machine evidence;
- `findings.md`: `.cache/review-findings-<tree8>.md`, when it exists.

The script refuses an unstaged change, an untracked file outside
`.gitignore`, or an existing pack. Reviewers read the pack, never the
live repository or the live Git index. The pack is built from the
staged tree, so an edit after the build cannot change what they see.

## Independence

- Each reviewer has its own session. Every reviewer session ID is
  distinct from the author session and from every other reviewer
  session; the receipt enforces this.
- A reviewer sees the pack, its own skill, the tree hash, and the
  findings table. It never sees another reviewer's verdict or prose.
- Reviewers are strictly read-only: they use `read_file` only on the
  review pack and MUST NOT run shell commands (`run_command`), tests, or
  builds. Tier 1 already runs mechanical checks (`400/60/80` limits),
  so skipping shell commands avoids shell-quoting stalls like issue `#19`.
- A reviewer that returns no result within the watchdog time is nudged,
  killed, logged, and respawned (`docs/agent-watchdog.md`). There is no
  silent pass.

## Watchdog timeline

The coordinator arms a live timer (`schedule`, `180s`,
`TimerCondition: "any"`) when launching Wave 1 (canary) and Wave 2
(follow-on), as well as every parallel coding wave:

1. **3 minutes (`180s`) silent:** check subagent states, send one status
   nudge via `send_message` to every still-running or waiting agent, and
   re-arm the `180s` timer.
2. **6 minutes (`360s`) silent:** kill the stalled subagent, log it in
   review notes and a GitHub issue labelled `stalled`
   (`[WATCH] <run> <skill> stalled`), and respawn a fresh session on the
   same frozen pack with a fresh `180s` timer.
3. **10 minutes (`600s`) wave cap:** if a replacement also stalls, stop
   and escalate to the owner.

## Author sequence

1. Freeze the tree: the working tree equals the index.
2. Run Tier 1 and Tier 2. Fix any failure and start again. Tier 2 runs
   the tests as parallel shards and, on a pass, writes a signed stamp,
   so the pre-push hook does not run the same suite again on the same
   tree (spec 00 §3.1.1).
3. Build the review pack.
4. Start the 6 canary reviewers (Wave 1) through a workflow (the
   Workflow tool or another scripted orchestration, never one by one by
   hand; spec 00 REQ-00-002) and arm the `180s` watchdog timer.
5. If any fails: fix in one batch, re-stage, re-pin, rerun Tier 1 and
   Tier 2, rebuild the pack, restart at step 4.
6. If all pass: start the needed subset of the other 32 listed in
   `needed-skills.txt` on the same tree (Wave 2, or all 32 on a
   release) through the same workflow and arm the `180s` watchdog timer.
7. Sign the receipt with every needed skill record (up to all 44 skills:
   38 reviewer PASS records and 6 pin-attested builder records; 45 and 39
   with `misra-safety-rules/review`). Stop on any FAIL.
8. Any edit after step 6 invalidates every PASS. Start again at step 1.
