---
name: accessibility-i18n-review
description: Use when a change touches Angular UI, text, dates, numbers, or Unicode. Checks WCAG 2.2 AA, keyboard use, reduced motion, translation, and locale safety.
---

# Accessibility and i18n review

If a person cannot use it with a keyboard or a screen reader, it is not
done.

## Checklist

- WCAG 2.2 AA: contrast, focus, labels, target size.
- Every control works with the keyboard alone.
- Focus order follows the visual order.
- Focus is visible and never trapped without a way out.
- Every input has a real label, not just a placeholder.
- Every icon button has an accessible name.
- Every control has a plain-English tooltip.
- `prefers-reduced-motion` is respected.
- No colour is the only signal. Add text or an icon.
- Headings go in order. No skipped levels.
- Live regions announce progress and errors.
- No hardcoded user-facing text. All text uses Angular i18n.
- Dates, numbers, money, and plurals use `Intl` and the locale.
- Time zones and daylight saving are handled by a real library.
- Unicode names are normalized and stored safely.
- Right-to-left layout still works if the locale needs it.

## What blocks

A change blocks when a control cannot be used by keyboard, when text is
hardcoded, or when a date or number is formatted by string maths.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
