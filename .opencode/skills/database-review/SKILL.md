---
name: database-review
description: Use when a change touches PostgreSQL schemas, migrations, queries, indexes, RLS, Apache AGE, or pgvector. Checks schema ownership, safety, and query cost.
---

# Database review

The database is the long-term memory. Treat it with care.

## Checklist

- Every table belongs to exactly one module's schema.
- Every table has a primary key.
- Per-site tables have `site_id` and an index on it.
- Row-level security binds `site_id` on every query.
- Migrations are forward only and safe to re-run on a fresh database.
- A migration takes a backup before it changes data.
- No `DROP` or column rename without a written migration plan.
- Every foreign key has an index.
- Every query is parameterized. No string-built SQL.
- Every query is bounded. No unbounded `SELECT`.
- No N+1 query. No query inside a loop over rows.
- `EXPLAIN` was checked for any new query over 10k rows.
- Vector columns are `halfvec(1024)` with the right index type.
- Apache AGE queries are bounded and parameterized.
- No cross-schema joins. Compose in Go through ports.

## What blocks

A change blocks on a destructive migration, a cross-schema join, an
unbounded query, or a missing `site_id` guard.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
