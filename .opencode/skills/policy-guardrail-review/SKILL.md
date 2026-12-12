---
name: policy-guardrail-review
description: Use when a change touches scoring weights, rule methods, feature flags, or decision policy. Checks bounded weights, veto power, and that flags cannot unlock unbuilt work.
---

# Policy and guardrail review

Every score has a floor and a ceiling. Every veto has an owner.

## Checklist

- Every scoring method has `0 < floor < start < ceiling <= share cap`.
- The sum of shares cannot exceed 100%.
- Rule methods have weight `none`. Their settings cannot pretend to be
  weights.
- A method cannot score outside its declared range.
- A veto cannot be bypassed by an agent, an MCP call, or a setting.
- Policy values come from the settings registry, not from code.
- Changing a weight needs a written reason and a before-and-after
  evaluation.
- Feature flags default to off.
- A flag only hides unbuilt work. It never unlocks unfinished code.
- Removing a flag is part of finishing the feature.
- Meta layers have a clear order of authority.
- A blocked action explains which rule blocked it.

## What blocks

A change blocks when a weight is unbounded, when a veto can be
bypassed, when a flag unlocks unfinished code, or when a policy value
is hardcoded.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
