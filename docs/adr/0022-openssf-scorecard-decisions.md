# ADR-0022: OpenSSF Scorecard decisions: direct push, target about 8.3, and security reporting

Status: Accepted
Date: 2026-12-15
Decided by: Owner
Replaces: nothing.
Amends: ADR-0008 (the OpenSSF Scorecard badge is removed; the rest of
ADR-0008 stays).

## Owner decision

The owner decided on 2026-12-15, as recorded by the session coordinator:

1. Keep direct push to `main`: the owner and agents push directly,
   with no pull-request approval flow. OpenSSF Scorecard's Code-Review
   check only counts GitHub pull-request approvals by a second
   account, agent reviews cannot count, and faking review tags was
   refused.
2. Turn on basic branch protection on `main`: block force-push and
   deletion only.
3. Treat Dependabot pull requests as untrusted input under the ADR-0021
   procedure.
4. Add `SECURITY.md`.
5. Add Go fuzz targets.
6. Remove only the OpenSSF Scorecard badge from `README.md` and add no
   bestpractices.dev badge. The CI, Heavy tests, Security, Coverage,
   and Mutation badges stay.
7. The expected Scorecard ceiling is about 8.3. The owner chose this
   over the PR flow, so never propose the PR flow again.

No private value appears in these decisions.

## Context

OpenSSF Scorecard grades a repository's public security practices. Its
run in `.github/workflows/scorecard.yml` (weekly, on push to `main`,
and on branch-protection changes) publishes a score, and `README.md`
linked that score with a badge. Several Scorecard checks
assume a team working on GitHub pull requests: Code-Review wants an
approval by a second account, and Branch-Protection wants required
reviews and checks. This project has one owner and direct pushes to
`main`, because the owner and agents commit and push through the local
gate (ADR-0020). Agent reviews are not GitHub approvals; a second
account or faked review tags would deceive the score and were refused.
So the score has a ceiling, and the owner sets the target at about 8.3.

Everyday example: a one-person shop does not need a second keyholder
to sign for each delivery. A strong lock and a camera (the local gate
and the signed review receipt) do the real work.

The remaining honest gaps are cheap to close:

- Basic branch protection stops a mistaken force-push or branch delete
  without adding a pull-request step.
- Dependabot raises dependency and pinned-Action update pull requests.
  A bot branch still holds outside code, so it is untrusted input like
  a fork pull request (ADR-0021, spec 00 §3.2.1). The GitHub merge
  button stays off.
- `SECURITY.md` gives a private way to report a vulnerability through
  GitHub private vulnerability reporting; GitHub's Security-Policy
  check looks for that file.
- Go native fuzz targets (`testing.F`) give fuzzing evidence for the Go
  gate parsers; Scorecard's Fuzzing check looks for fuzz targets.
- The OpenSSF Scorecard badge shows a capped score and links to an
  outside viewer. The owner wants it removed. A bestpractices.dev
  badge would add a second outside score, which the owner does not
  want.

## Decision

1. **Direct push stays.** `main` is the one branch. The owner and
   agents push directly through the local hooks and gate; there is no
   pull-request approval flow. Contributors' advisory pull requests
   (spec 00 §3.9 and the rulebook) are unchanged. Never propose a
   maintainer PR flow again (owner, 2026-12-15; spec 00 §3.9).
2. **Basic branch protection on `main`:** block force-push and deletion
   only. Required pull-request reviews and required status checks stay
   off. This is a GitHub setting, changed by the owner or coordinator;
   the local gate still runs every check.
3. **Dependabot pull requests are untrusted input.** They follow the
   ADR-0021 untrusted-input procedure (spec 00 §3.2.1), exactly like a
   fork pull request and a dependency change. A bot pull request gets
   no shortcut: nothing on it runs on the developer PC before the full
   review and the owner's written yes, and it is never merged with the
   GitHub button. Until the slice its kind needs is built, it stays
   refused, as spec 00 §3.2.1 says. Spec 00 owns the exact steps and
   the Dependabot edge case (E-14).
4. **`SECURITY.md` at the repository root** is the one place to report
   a security problem: GitHub private vulnerability reporting from the
   repository's Security tab. It names no person and no email address,
   and contains no private value. The supported version is `main` only. It
   asks for the affected file or commit, the impact, and plain steps to
   reproduce, and tells the reporter not to open a public issue for a
   security problem.
5. **Go fuzz targets** are native `testing.F` targets in the Go test
   tree; the heavy `fuzz` job (`scripts/heavy-fuzz.sh`) runs every
   `Fuzz*` target in each changed package. Every new Go parser or
   external-data reader gets one, as the Rust safety profile already
   requires for Rust (spec 00 §3.5.1). The gate owner adds them; they
   never run on the developer PC.
6. **README badges:** remove only the OpenSSF Scorecard badge. Add no
   bestpractices.dev badge. The CI, Heavy tests, Security, Open CI
   failures, Latest release, Last commit, Go version, License, Coverage
   gate, and Mutation gate badges stay, so ADR-0008, REQ-00-094,
   TC-100, `CheckBadgeSlug`, and the rulebook section 12 exception stay
   unchanged. ADR-0008 records the removal as a dated amendment. (Note:
   `push-checks.yml` (`REQ-00-158`) later combined the `CI` and
   `Security` badges in `README.md` into `Push checks`.)
7. **The Scorecard target is about 8.3.** It is an aim, not a gate: no
   commit, push, or release is blocked by the score. The `README.md`
   `scorecard.yml` row and `ROADMAP.md` record the target, in the same
   change that removes the badge.

## Cost

- The score stays below a team repository's, by design: Code-Review
  and the review part of Branch-Protection stay low. The target is
  about 8.3.
- Basic branch protection blocks a deliberate force-push or branch
  deletion; lifting it for a planned history rewrite needs the owner
  in GitHub.
- Every Dependabot update takes the slow untrusted-input path: full
  review and a written owner yes, with no local build or test before
  that.
- Private vulnerability reporting depends on the GitHub feature being
  on for the repository; the owner checks it is on.
- Each Go fuzz target adds a little test code and up to 60 seconds in
  the heavy fuzz job.
- Removing the OpenSSF Scorecard badge loses a live status sign. The
  Scorecard workflow still runs and its results stay on GitHub.

## Alternatives considered

- **Require pull-request approval by a second account** to raise
  Code-Review. Rejected by the owner: there is no second human
  account, agent reviews cannot count as GitHub approvals, faking
  review tags was refused, and a PR flow blocks direct push.
- **Keep the OpenSSF Scorecard badge.** Rejected: it shows a capped
  score and links outside; the owner wants it gone, while the other
  badges stay.
- **Add a bestpractices.dev badge.** Rejected: another outside score
  the owner did not ask for.
- **Hard-block commits on a Scorecard score.** Rejected: a solo
  direct-push repository cannot pass the checks that need a second
  reviewer, so a block would freeze every commit.
- **Leave `main` without branch protection.** Rejected: one mistaken
  force-push or branch delete could erase pushed history. Blocking only
  those two actions costs nothing in daily work.
- **Trust Dependabot and merge its updates directly.** Rejected: an
  update is still code from outside; ADR-0021's rule is that nothing
  from an untrusted candidate runs on the PC before review and owner
  yes.
- **No `SECURITY.md`; report through public issues.** Rejected: a
  public issue can expose a vulnerability before a fix. GitHub private
  vulnerability reporting is the private path.
- **No Go fuzz targets; rely on Rust fuzz and ordinary tests.**
  Rejected: the Scorecard Fuzzing check looks for fuzz targets, Go
  native fuzzing is already available, and the gate already runs a
  fuzz job.

## Consequences

- Easier: direct push stays; the owner works alone; the expected score
  is written down; a reporter has a private path; dependency updates
  arrive as reviewable pull requests.
- Harder: Dependabot pull requests need the untrusted-input steps and
  the owner's written yes; Scorecard's Code-Review and review parts stay
  unmet by design.
- Revisit: when ADR-0021 slices 2 and 3 land, Dependabot pull requests
  can use the built steps; if private vulnerability reporting is off,
  the owner turns it on; if a second maintainer joins, the owner
  decides, and agents still never propose the PR flow.

## Rollback

Restore the OpenSSF Scorecard badge line in `README.md`, remove the
target note, and supersede this ADR. Turning branch protection off,
removing the Dependabot config, deleting `SECURITY.md`, or removing Go
fuzz targets each needs only the owning file's ordinary change and the
gate. Changing the direct-push decision needs a new ADR from the
owner. No data, key, or history is touched.
