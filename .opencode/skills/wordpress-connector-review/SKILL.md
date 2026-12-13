---
name: wordpress-connector-review
description: Use when a change touches wp-plugin/, contracts/plugin-suggestion.v1.json, or WordPress reader/connector code. Enforces read-only REST sync, PHP 8.2+ safety, nonces, capability checks, escaping, prepared SQL, Ed25519 verification, and human-only link placement.
---

# WordPress connector review

We read WordPress content read-only and never publish articles. In `wp-plugin/`,
only humans approve or revert suggested internal links.

## Checklist

- `mod_telemetry` WordPress sync uses `GET` requests only with bounded
  pagination, explicit timeouts, retry caps, and no vault credential logging.
- `wp-plugin/` targets PHP 8.2 or newer, keeps the Apache-2.0 license for
  private distribution, and adheres to WordPress Plugin Check with zero errors.
- Every admin action checks `current_user_can` capability and verifies a
  WordPress nonce before changing stored suggestions or post content.
- Inputs are sanitized on entry (`sanitize_*`), dynamic SQL uses
  `$wpdb->prepare`, and every rendered string is escaped (`esc_html`,
  `esc_attr`, `esc_url`).
- Signed suggestion batches match `contracts/plugin-suggestion.v1.json` and
  verify the Ed25519 signature before accepting or displaying suggestions.
- Accepted links are human-approved, keep a reversible edit record, and never
  auto-publish new posts or pages.

## What blocks

A change blocks on any write verb in `mod_telemetry`, missing timeout or
pagination cap, missing nonce or capability check, unescaped output or raw SQL
interpolation, unverified suggestion batch, or auto-publishing behavior.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
