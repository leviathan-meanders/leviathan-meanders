---
name: documentation
description: Use for every change. Forces the agent to document the behaviour, update the user manual, README, specs, ADRs, runbooks, contracts, and tooltips, and leave no undocumented change.
---

# Documentation

A change is not done until the person who uses it and the person who
maintains it can understand it without reading the diff.

## Every change updates

- `docs/user-manual.md` when a screen, setting, button, error, or
  workflow changes.
- `README.md` when install, start, stop, update, or the top-level
  description changes.
- The owning `specs/NN-*.md` when behaviour, a requirement, a test case,
  an edge case, a BDD scenario, or a contract changes.
- `docs/adr/` when a decision is hard to reverse, surprising, or has a
  real alternative.
- `docs/runbooks/` when an operator action, failure, alert, or recovery
  step changes.
- `contracts/` when a request, response, event, or plugin message
  changes. Bump the version and add a migration note.
- `ROADMAP.md` when a baby step is finished or reordered.
- Tooltips and inline help when a control is added or changed. Every
  control has a plain-English tooltip.

## Rules

- Write for a beginner. Short sentences. One idea each. Explain a hard
  word the first time. Add an everyday example.
- Say what a feature does, why it exists, what it does not do, and what
  happens on failure.
- Keep commands copy-paste correct. Use the real flag names.
- Use placeholders for domains, accounts, and paths: `{SITE_DOMAIN}`,
  `{FORUM_ROOT}`, `{VAULT}`. Never a real value.
- Update links. A broken link is a failed doc.
- Comments in code explain why, not what. The code says what.
- Delete stale docs. A wrong doc is worse than no doc.
- Do not add screenshots or binary files. Use text and code blocks.

## User manual sections

The manual must cover: what the app is, install, start and stop, connect
a site, connect a forum, the dashboard, opportunities, duplicates,
cannibalization, internal links, approvals, the Claude blueprint,
rankings, outcomes, settings, backups, updates, uninstall, and
troubleshooting.

## What blocks

A change blocks when it adds or changes behaviour with no matching spec
update, no user-manual update, no contract note, no tooltip, or a broken
link. A code change with a stale README also blocks.

## Receipt

Record the docs you changed and the docs you checked in the review. The
gate receipt lists the 18 gate skills, not the two process skills. The
reviewer reports PASS or FAIL with the file names.
