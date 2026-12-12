---
name: regression-review
description: Use when a change touches migrations, saved data, contracts, ranking results, or upgrade paths. Checks zero data loss, resume safety, and before-and-after parity.
---

# Regression review

The old data must still work after the new code arrives.

## Checklist

- Every migration is forward only and safe to re-run.
- A migration takes a backup before it changes data.
- Old rows still load after the change.
- Old API clients still work, or the version is bumped.
- Old event shapes are still understood, or upcasted.
- Ranking results do not drop below the recorded baseline.
- The golden fixture still produces the same output, or the change is
  explained and approved.
- A resumed job produces the same result as an uninterrupted one.
- Dual WordPress and XenForo output keeps equal treatment.
- A rollback path exists and is written down.
- The test suite includes a before-and-after comparison.

## Evidence required

- The NDCG@10 baseline is recorded and compared.
- The migration ran on a copy of a real-shaped database.
- The resume test killed the job at least twice.

## What blocks

A change blocks on data loss, a broken old client, a lower ranking
score without a written reason, or a migration that cannot be re-run.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
