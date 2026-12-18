# ADR-0008: README badges may name the public repository

Status: Accepted
Date: 2026-12-10
Amended: 2026-12-15 (see Amendment)
Decided by: Owner
Replaces: nothing. It is a narrow exception to `AGENTS.md` hard law 6
and section 12 (no account IDs in Git).

## Owner decision

The owner wrote, in chat on 2026-12-10:

> also add proper readme to the repo and update repo description plus
> readme status badges that are professional and update themselves in
> realtime

Asked whether the public GitHub owner name may appear in badge URLs,
the owner chose: "Yes, README only" — allow the public GitHub
owner/repo slug in `README.md` URLs only, recorded as a narrow
exception. Everywhere else stays `{OWNER}`.

## Context

Live status badges (CI, security scan, Scorecard, release, licence)
are images served by GitHub or shields.io. Their URLs must name the
real `owner/repo`. With a `{OWNER}` placeholder the images do not load,
so the README showed broken badges.

Example: a shop sign must show the shop's real street address, or the
delivery van cannot find it. We still never write the owner's home
address anywhere else.

## Decision

1. `README.md` may contain the public GitHub `owner/repository` slug,
   only inside badge image URLs and their links.
2. Every other file keeps `{OWNER}`.
3. Badges must be live: each one reads current state from GitHub
   Actions, GitHub releases, or OpenSSF Scorecard. Static badges are
   used only for fixed policy values (the coverage and mutation gates).
4. The private deny-list is not changed to allow anything. A name on
   the deny-list still blocks the README.

## Cost

The public repository slug becomes searchable in the README. It is
already public on GitHub, so this reveals nothing new.

## Alternatives considered

- **Keep `{OWNER}`.** Offered and not chosen. The badges would never
  render.
- **Static badges only.** They would not update and could lie.

## Consequences

- The badges show the real, current status.
- The Tier 1 `Badge slug` gate check (`CheckBadgeSlug`, `REQ-00-094`,
  `TC-100`) enforces this rule automatically: the public `owner/repo`
  slug is allowed only inside badge and link URLs in `README.md`, and
  blocked everywhere else.

## Rollback

Replace the slug with `{OWNER}` in `README.md`. The badges stop
rendering; nothing else changes.

## Amendment (2026-12-15): the OpenSSF Scorecard badge is removed

Decided by: Owner, in chat on 2026-12-15; recorded in ADR-0022.

The OpenSSF Scorecard badge is removed from `README.md` (the badge line
that links the Scorecard result). No bestpractices.dev badge is added.
The CI, Heavy tests, Security, Open CI failures, Latest release, Last
commit, Go version, License, Coverage gate, and Mutation gate badges
stay. (Note: `push-checks.yml` (`REQ-00-158`) later combined the `CI`
and `Security` badges in `README.md` into `Push checks`.) Everything
else in this ADR is unchanged: the public
`owner/repository` slug is allowed only inside badge image URLs and
their links in `README.md`, every other file keeps `{OWNER}`, and the
Tier 1 `Badge slug` check (`CheckBadgeSlug`, `REQ-00-094`, `TC-100`)
still enforces it (owner decision, 2026-12-15; ADR-0022).

Example: the shop keeps its opening-hours sign and its licence, and
takes down the scoreboard sign it does not trust.
