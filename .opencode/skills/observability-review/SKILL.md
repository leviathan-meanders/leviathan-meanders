---
name: observability-review
description: Use before every commit to check logs, metrics, traces, audit events, alerts, and long-job progress. Ensures failures are visible and secrets are not.
---

# Observability review

If it fails in the dark, nobody can fix it.

## Checklist

- Critical paths emit a structured log line with a request or job ID.
- Errors are logged once, with context, and never swallowed.
- Metrics exist for request count, error count, and duration.
- Traces cover the browser call, the Go handler, and the engine call.
- Audit events exist for every setting change and every connector run.
- No secrets, tokens, emails, names, or IPs in logs.
- Log levels are used correctly: error, warn, info, debug.
- Alerts are actionable and have a clear owner.
- No alert fires on a normal condition.
- Long jobs show progress, ETA, and a cancel path.
- Every job can be paused, resumed, and repaired.
- The Error Center shows a plain-English message and copyable details.
- Logs rotate and stay under the disk budget.

## What blocks

A change blocks when a failure path is invisible, when a log leaks
private data, or when a long job gives no progress.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
