---
name: caching-consistency-review
description: Use when a change touches in-memory caches, pgvector indexes, graph data, or model swaps. Checks size limits, TTL, keys, staleness, and rebuild safety.
---

# Caching and consistency review

A cache is a copy. The copy must never become the truth.

## Checklist

- Every cache has a maximum size and a TTL or TTI.
- Every cache key includes `site_id` and the permission scope.
- PostgreSQL is the system of record. Caches and vectors are derived.
- A cache miss rebuilds from the database, not from another cache.
- A model swap changes the vector version and re-indexes in the
  background.
- Old vectors are not mixed with new vectors in one search.
- Staleness has a limit in settings and a visible warning.
- Eviction does not delete source data.
- A rebuild can pause, resume, and repair.
- Cache memory counts toward the 8 GB cap.
- The one cache root, `{CACHE_ROOT}`, stays at or under
  4,000,000,000 bytes and is pruned after 7 days. No tool caches
  anywhere else.
- A cold start still answers, even if slower.

## What blocks

A change blocks when the cache can serve stale data as truth, when a
model swap mixes vector versions, or when a cache has no size limit.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
