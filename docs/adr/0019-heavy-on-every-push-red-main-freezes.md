# ADR-0019: Heavy tests on every push; a red `main` freezes work

Status: Superseded in part by ADR-0020 (2026-12-13): Tier 3 heavy tests
no longer run on every push (they run nightly and at release), while the
red-`main` freeze and `held-for-owner` rules remain enforced against the
latest heavy run on `main` and open blocking `ci-failure` issues;
amended 2026-12-15 (owner decision): an agent closes
no-repository-cause issues on the owner's behalf after a passing heavy
run on `main` (see `CLAUDE.md` §14 and `specs/00-gates.md` E-97).
Originally accepted 2026-12-11 and amended 2026-12-11 and 2026-12-12.
Date: 2026-12-11
Decided by: Owner
Replaces: ADR-0018 item 3 (heavy tests nightly only) and the
never-stops-work part of item 4, with the ADR-0018 Context, Cost,
Alternatives, and Consequences lines that rest on them. It restores
ADR-0009 decision 1 (the heavy run on every push) and decision 5 (the
red-`main` freeze), with the changes below. Every other ADR-0018 item
stays: fast checks on the developer PC, no second test machine,
reviewers only read, every skill and Lean 4, Kani, and MISRA
hard-block, and the hard release gate.

## Owner decision

The owner wrote, in chat on 2026-12-11:

> undo the move fast. that will produce slop, but keep dell, gcp
> removed, tell me you understand

The owner then agreed to the terms ("Yes, go ahead"): heavy tests on
every push, on GitHub only; a failed heavy run stops all other work
until it is fixed and green; every push waits for its own heavy run;
unit tests and coverage stay allowed on the developer PC.

## Context

Under ADR-0018 new work could land on top of a broken `main` for up
to a day before the nightly run found the break. The owner judged
that this lets low-quality work pile up. The Dell build host and the
GCP test machine stay removed, so GitHub is the only place for heavy
runs. A heavy run takes about 30 minutes today.

Example: no new dish leaves the kitchen until the last one has passed
the taste test, even though service is slower.

## Decision

1. **The heavy run happens on every push to `main`,** nightly, and on
   manual dispatch, on GitHub. The push trigger is switched on in
   `.github/workflows/heavy.yml` with this ADR. A newer run never
   cancels one in progress; GitHub keeps only the newest waiting run.
2. **`main` is green only when the latest heavy run on its newest
   commit has finished and passed and no blocking `ci-failure` issue
   is open.**
   A run still queued or in progress counts as not passed. Spec 00
   §3.9.1 owns the exact rule, including the one issue that blocks
   only releases: an issue held for the owner under E-97, labelled
   `held-for-owner`, once a heavy run on the newest commit has passed.
3. **A red `main` freezes work.** While `main` is red, the only
   commit an agent makes is a fix for the failure: it names a blocking
   open issue (not one held for the owner) with `Fixes #N` when there
   is one, carries a regression test when it changes more than
   documentation (and a test path with no closing keyword when no
   blocking issue is open), and changes nothing else.
   Every other commit waits, so each push waits for its own heavy run,
   and no commit is stacked on a local commit that is not yet pushed.
   If such a commit cannot be pushed (refused, or `main` turned red
   and it is not the fix), the agent keeps the work, makes no commit,
   and tells the owner, who decides.
   While it waits, an agent may read and plan, but makes no commit.
4. **The freeze fails closed.** Every commit auto-pushes, so an agent
   that cannot read the GitHub state does not commit; it tells the
   owner. (This replaces ADR-0009 decision 6, which allowed the commit
   and blocked only the push.)
5. **The freeze check is gate code.** It was built in Baby Step 4b
   with tests, in the commit-msg hook (before the commit is made) and
   again in the push check. Until then agents applied decisions 2 to 4
   by hand; the hooks now refuse a commit or push that the rules
   forbid.

Spec 00 owns the exact rules (§3.1, §3.9.1).

## Cost

- A full heavy run takes about 30 minutes; a scoped or docs push is
  faster. Work still waits for its own run before the next commit, so
  `main` is never built on an unchecked base.
- A failure with no repository cause (a lost runner) also stops work
  until a re-run on the newest commit passes.
- GitHub-hosted minutes are free for this public repository; the cost
  is wall-clock wait.

## Alternatives considered

- **Keep ADR-0018 (nightly only).** Rejected by the owner: it lets
  slop pile up.
- **Freeze only after a failure, not while a run is pending
  (ADR-0009 as written).** Rejected: commits could still stack on a
  commit that no heavy run has checked yet.
- **Bring back the Dell or GCP machine.** Rejected by the owner.

## Consequences

- Before 2026-12-11, the combined failure issue was titled
  "[CI] Heavy tests failed". A closed issue
  with the old title is not reopened; a new failure opens a new issue.
  Amended 2026-12-11 (owner): each failed job now opens its own issue,
  titled "[CI] Heavy job failed: JOB", and a push tests the changed
  packages and their importers (spec 00 §3.9.3).
- ADR-0009's status line and ADR-0018's status line name this ADR.
- `docs/hard-block-matrix.md`: "Heavy-run failure blocks all" is a
  hard block again, built in the commit-msg and pre-push hooks.
- ADR-0018 item 4's `Fixes #N` close, reopen on repeat, and the
  no-repository-cause re-run and owner close (E-97) stay; the freeze
  now adds the wait for a green run.

## Rollback

Write a new ADR, return the heavy workflow to nightly only, and remove
the freeze.
