# Review protocol

Owner decision, 2026-12-11; `spec-depth-review` and the three quality
canaries added 2026-12-16.
Spec 00 §3.2 owns the rule. This file is the shared checklist every
author and reviewer follows.

## The canary wave

Fourteen reviewers start first, all at once, each in its own read-only
session, on one frozen tree:

1. `spec-compliance-review`
2. `code-review`
3. `jit-tests-review`
4. `lessons-review`
5. `documentation-review`
6. `adversarial-review`
7. `best-practices-review`
8. `tech-debt-review`
9. `stability-review`
10. `reuse-before-build`
11. `spec-depth-review`
12. `consistency-review`
13. `worked-example-review`
14. `unfinished-work-review`

The last eight are the mandatory canary skills (four added 2026-12-15;
`spec-depth-review` and the three quality canaries added 2026-12-16).
They run on every change and hard-block like the first six. The quality
canaries catch the same fact stated two ways (`consistency-review`), a
worked example that is wrong when recomputed by hand
(`worked-example-review`), and half-done work or a claim with no
evidence (`unfinished-work-review`). `spec-depth-review` runs on every commit,
push, and release; it reads every file in `specs/` in full, changed or
not. A thin or cut-short committed spec hard-blocks. When a requirement
(REQ) is added or deepened, the same change updates the code, tests, and
contracts, or `docs/build-plan.md` names the build step. A draft enters
`specs/` only through a commit that passes.

If any canary fails: fix every blocking finding in one batch, re-stage,
re-pin, rerun Tier 1 and Tier 2, and restart the canary wave; the other
32 reviewers do not run.

If all fourteen pass: check `needed-skills.txt` in the review pack (`lm-gate
needed`) and start only the needed subset of the other 32 reviewers at
once on the same tree (or all 32 for releases and fail-closed trees).
Gate A1A9 wakes a reviewer only when a changed path is in its own
domain, and `needed-paths.txt` (`lm-gate needed --paths`) lists each
reviewer's own paths: give each reviewer only its lines, so it reviews
only what is in its domain. A `*` means the whole change (every other
canary, and every reviewer of a release or fail-closed sweep).
`spec-depth-review` is the exception: it always wakes, and its
`needed-paths.txt` lines list every tracked `specs/` file plus every
changed path, never `*` for a known change (`*` only when the change
list is unknown). Example: for a
change to `internal/gate/objects.go` and `docs/user-manual.md`, the
security reviewer reads the Go file, the documentation reviewer reads
the manual and the Go file's doc comments, and no UI, API, or database
reviewer starts.
Use the strong model for `spec-compliance-review`, `code-review`,
`adversarial-review`, `security-review`, `best-practices-review`,
`tech-debt-review`, `stability-review`, `reuse-before-build`,
`spec-depth-review`, `consistency-review`, `worked-example-review`,
`unfinished-work-review`, and `misra-safety-rules/review`;
use the fast model (`flash` / Haiku / `deepseek-chat`) for routine
checklist reviewers. No edit between the canary and the follow-on wave.
Reuse the fourteen PASS records in the receipt.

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

`scripts/review-pack.sh [--full] TIER1_FILE TIER2_FILE` writes
`.cache/review-pack-<tree8>/`, where `tree8` is the first 8 characters
of the Git tree hash (`--full` passes `--full` to both `lm-gate needed`
and `lm-gate needed --paths`), with:

- `tree.txt`: the Git tree hash;
- `review-tree.txt`: the receipt tree hash from `lm-gate tree`, the
  tree the receipt signs, written when `cmd/lm-gate` exists; it
  normally differs from `tree.txt`, because `lm-gate tree` hashes
  every mode, path, and blob itself (spec 00 3.3);
- `needed-skills.txt`: the ordered list of skills required for this
  staged tree (`skill | wave | tier | reason`), written by
  `lm-gate needed` when `cmd/lm-gate` exists;
- `needed-paths.txt`: one `skill<TAB>path` line per reviewer and
  changed path in its domain (`*` = the whole change), except
  `spec-depth-review`, whose lines list every tracked `specs/` file
  plus every changed path, never `*` for a known change (`*` only when
  the change list is unknown), written by `lm-gate needed --paths`
  (spec 00 REQ-00-133);
- `files/`: a read-only export of the whole staged tree; it always
  holds every `specs/` file in full, changed or not;
- `specs-files.txt`: a manifest of every tracked spec, each verified
  present in `files/`, written by the pack;
- `diff.patch`: the staged diff;
- `index.txt`: the staged paths, modes, and blob hashes that bind
  `files/`;
- `tier1.txt` and `tier2.txt`: the machine evidence;
- `findings.md`: `.cache/review-findings-<tree8>.md`, when it exists.

The script exports the staged index tree (`git write-tree`), ignores
unrelated dirty or untracked worktree files, runs `lm-gate` from
`$stage/files`, and refuses hidden index flags (`assume-unchanged` or
`skip-worktree`), an existing pack, a symlink, or a mid-build index
change. Reviewers read the pack, never the live repository or the live
Git index. The pack is built from the staged tree, so an edit after the
build cannot change what they see.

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

1. Freeze the target tree: keep the staged index unchanged with no hidden
   index flags (`assume-unchanged` or `skip-worktree`); unrelated dirty
   or untracked worktree files are ignored.
2. Run Tier 1 and Tier 2. Fix any failure and start again. Tier 2 runs
   the tests as parallel shards and, on a pass, attempts to write a
   signed stamp (a failed write prints `TIER2 NOTE` and exits `0` so the
   push runs Tier 2 again), so the pre-push hook does not run the same
   suite again on the same tree (spec 00 §3.1.1). For a scoped docs-only
   diff, `scripts/tier2.sh` skips Go tests and writes no stamp, but only
   for a single-parent diff (staged index against `HEAD`, or `--ref REF`)
   with regular `100644` allowed doc paths, a plain missing `TREE` stamp
   (`FORCE_FULL=0`), and a parent tree that already has a valid signed
   `>= 95.0%` Tier 2 stamp in the current context; it excludes specs,
   rulebooks, non-doc files, non-`100644` modes, and the 11 docs read by
   Go tests (`README.md`, `ROADMAP.md`, and the 9 `docs/` files listed
   in spec 00 §3.1.1). Passing `--full` always runs the full suite and
   attempts to write a signed stamp.
3. Build the review pack.
4. Start the 14 canary reviewers (Wave 1) through a workflow (the
   Workflow tool or another scripted orchestration, never one by one by
   hand; spec 00 REQ-00-002) and arm the `180s` watchdog timer.
5. If any fails: fix in one batch, re-stage, re-pin, rerun Tier 1 and
   Tier 2, rebuild the pack, restart at step 4.
6. If all pass: start the needed subset of the other 32 listed in
   `needed-skills.txt` on the same tree (Wave 2, or all 32 on a
   release) through the same workflow and arm the `180s` watchdog timer.
7. Sign the receipt with every needed skill record (up to all 52 skills:
   46 reviewer PASS records and 6 pin-attested builder records; 53 and 47
   with `misra-safety-rules/review`). Stop on any FAIL.
8. Any edit after step 6 invalidates every PASS. Start again at step 1.
