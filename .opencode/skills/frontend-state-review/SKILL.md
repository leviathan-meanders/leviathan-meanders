---
name: frontend-state-review
description: Use when a change touches Angular components, signals, services, routing, or styles. Checks strict types, all UI states, leaks, and bundle budgets.
---

# Frontend state review

Every screen has more states than "it works".

## Checklist

- TypeScript strict mode passes with zero `any`.
- No `@ts-ignore` or non-null assertion without a written reason.
- Components are standalone and use `OnPush`.
- State uses signals. Derived state is `computed`, not duplicated.
- Services are injected with `inject()`.
- Every async view handles all six states: loading, empty, error,
  partial, offline, and success.
- No dangling subscription, timer, observer, or SSE connection.
- Cleanup uses `takeUntilDestroyed` or an effect cleanup.
- No logic in templates beyond a simple binding.
- Every list has a stable track key.
- Routes lazy-load heavy screens.
- Bundle budget passes. Report the size.
- No layout shift when data arrives.
- Errors show in the Error Center with copyable details.

## What blocks

A change blocks on an unhandled state, a memory leak, a strict-type
escape, or a bundle over budget.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
