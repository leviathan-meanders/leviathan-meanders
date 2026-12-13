---
name: xenforo-connector-review
description: Use when a change touches xenforo-addon/, contracts/plugin-suggestion.v1.json, or XenForo reader/connector code. Enforces read-only REST sync, PHP 8.3+ safety, CSRF checks, escaping, prepared SQL, Ed25519 verification, BBCode safe-zone placement, and human-only link approval.
---

# XenForo connector review

We read XenForo forum content read-only in `mod_telemetry` and never publish
articles. In `xenforo-addon/`, only humans approve or revert suggested
internal links.

## Checklist

- `mod_telemetry` XenForo sync uses `GET` requests only (`POST`, `PUT`, `PATCH`,
  or `DELETE` is a blocking finding) with bounded cursor pagination, rate-limit
  delays, explicit timeouts, retry caps, and an honest User-Agent.
- Vault API keys are never logged, and 401, 403, 429, and 500 responses fail
  with clear messages; sync supports pause, resume, repair, `site_id` and
  source URL storage, and deduplicating deleted or edited threads.
- `xenforo-addon/` targets PHP 8.3 or newer and keeps the Apache-2.0 license.
- Every admin action checks XenForo admin permissions and verifies a CSRF token
  before changing stored suggestions or post content.
- Inputs are sanitized on entry, SQL queries use prepared statements (no raw
  interpolation), and every rendered string is escaped to prevent XSS.
- Signed suggestion batches match `contracts/plugin-suggestion.v1.json` and
  verify the Ed25519 signature before accepting or displaying suggestions.
- BBCode is parsed as text with bounded input size and nesting depth; accepted
  links are placed only in BBCode safe zones, are human-approved, keep a
  reversible edit record, and never auto-publish posts or threads.

## What blocks

A change blocks on any write verb in `mod_telemetry`, missing timeout, retry
cap, or pagination cap, vault credential logging, unverified Ed25519 batch,
missing CSRF or permission check, unescaped output or raw SQL interpolation,
unsafe BBCode placement without a reversible edit record, or auto-publishing
behavior.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
