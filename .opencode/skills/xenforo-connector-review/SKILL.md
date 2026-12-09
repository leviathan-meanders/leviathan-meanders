---
name: xenforo-connector-review
description: Use when a change touches the XenForo reader, forum sync, BBCode parsing, or link suggestions. Enforces read-only access, pagination, rate limits, and safe parsing.
---

# XenForo connector review

We read the forum. We never write to it.

## Checklist

- Only `GET` requests are sent to XenForo.
- Any `POST`, `PUT`, `PATCH`, or `DELETE` is a blocking finding.
- The API key is read from the vault and never logged.
- Every request has a timeout and a retry with a cap.
- Pagination is bounded and resumes from a cursor.
- Rate limits are respected with a small delay between pages.
- The connector handles 401, 403, 429, and 500 with a clear message.
- BBCode is parsed as text, never executed.
- Parser input size and nesting depth are capped.
- Links are suggested for a human to paste. Nothing is posted.
- Forum content is stored with `site_id` and a source URL.
- Deleted or edited threads are handled without duplicate rows.
- The UA string is honest and identifies the tool.
- A sync can pause, resume, and repair.

## What blocks

A change blocks on any write verb, any unbounded pagination, any
missing timeout, or any parser without a cap.

## Output

Report each finding as: file, line, problem, fix. End with one line:
`PASS` or `FAIL`.
