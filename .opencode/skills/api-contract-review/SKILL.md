---
name: api-contract-review
description: Use when a change touches HTTP endpoints, event schemas, MCP tools, or contracts. Checks OpenAPI and JSON Schema, error shape, versioning, and backward compatibility.
---

# API and event contract review

A contract is a promise. Breaking it breaks the promise.

## Checklist

- Every HTTP endpoint has an OpenAPI entry in `contracts/`.
- Request and response bodies have a JSON Schema.
- Errors use one shape: `application/problem+json` with `type`,
  `title`, `status`, `detail`, and `instance`.
- Every endpoint is under `/api/v1` until a version bump is approved.
- Unknown fields are ignored by consumers.
- NATS event schemas live in `contracts/events/`.
- Events carry `event_id`, `site_id`, `occurred_at`, and `version`.
- New event fields are optional. Removed fields get a version bump.
- MCP tools declare input schema, output schema, and permission tier.
- MCP tools cannot exceed their tier, even when asked.
- No endpoint returns a secret or a full row of personal data.
- Pagination is cursor or bounded offset, never unbounded.

## What blocks

A change blocks on a breaking change without a version bump, an
untyped error, a missing schema, or an MCP tool without a tier.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
