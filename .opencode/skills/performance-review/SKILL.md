---
name: performance-review
description: Use before every commit to check speed, memory, VRAM, cache size, query cost, and the 8 GB app cap. Merges the Leviathan performance juror and the Meanders performance review.
---

# Performance review

A change is not done when it works. It is done when it works inside the
budget.

## Checklist

- App RAM stays under 8 GB, with about 3 GB nominal.
- VRAM stays under 6 GB, with 3.8 GB per slice.
- 1.5 GB VRAM and 2 CPU threads stay free for OBS and a DAW.
- Hot paths have a benchmark and a recorded p50 and p95.
- Any hot path more than 10% slower blocks the change.
- Any hot path more than 10% more allocations blocks the change.
- No N+1 query. No missing index on a filtered or joined column.
- Every query is bounded and paginated.
- No unbounded queue, buffer, or goroutine growth.
- No allocation inside a hot loop.
- Caches have a size limit, a TTL, and a `site_id` in the key.
- The one cache root stays at or under 4,000,000,000 bytes.
- Long jobs show progress with an ETA.

## What blocks

A change blocks when it breaks a budget, adds an unbounded path, or
lacks a benchmark for a new hot path.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
