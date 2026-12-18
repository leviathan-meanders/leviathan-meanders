# ADR-0018: Move fast, release hard

Status: Accepted; item 3 (heavy tests nightly only) and the
never-stops-work part of item 4 were replaced by ADR-0019 (2026-12-11),
then superseded by ADR-0020 (2026-12-13) which runs all Tier 3 heavy
tests on nightly and release while keeping the red-`main` freeze on
the latest heavy run on `main`, and adds `@stryker-mutator/core` for
TypeScript mutation testing; item 4's `Fixes #N` close, reopen on
repeat, and the no-repository-cause re-run stay (amended 2026-12-15:
an agent closes no-repository-cause issues on the owner's behalf after
a passing heavy run on `main`; see `CLAUDE.md` §14 and
`specs/00-gates.md` E-97), as does every other item; item 9 is amended
(2026-12-13, L-039; gate A1A9, 2026-12-16): commits
and pushes use the Medium path-scoped profile across 52 skills (46
reviewers: 14 canaries + needed subset of the other 32; the four
canaries added 2026-12-15, `spec-depth-review` added 2026-12-16, and `consistency-review`,
`worked-example-review`, and `unfinished-work-review` added later that
day),
while releases
and fail-closed changes require all 52 skills (spec 00 §3.2,
REQ-00-112); item 8 now names 46 reviewers; item 5 needs a full nightly
or hand-started run on the exact commit, and a push run does not count.

Date: 2026-12-10
Decided by: Owner
Numbering: ADR numbers 0012 to 0017 are reserved for planned
decisions; they are not missing files.
Replaces: parts of ADR-0009 (the heavy run on every push and the
red-`main` freeze on commits and pushes, and the green-run condition
for closing an issue in its decision 4), and it adds one exception to
decision 4's only-with-a-commit close: an issue whose failures since
it last opened all have no repository cause, as spec 00 §3.9.1
defines it, is closed only by the owner (E-97). The draft build-host
ADR (a second test machine) was never accepted and is dropped.

## Owner decision

The owner wrote, in chat on 2026-12-10:

> remove gcp tests, remove dell tests, we wanna break things and move
> fast. can we just have full nightly tests on gh and if they fails
> agents fix issues and then continue working without waiting for
> slow github, rinse repeat. but on official releases everything
> should hard block, everything until all tests, every single test
> pass, but meanwhile all skills or reviews should always pass since
> they mandatory

The owner then agreed to four details ("yes, all four"): unit tests
and coverage may run on the developer PC; open nightly issues are
fixed first but block only releases; the Dell and GCP test machines
are removed; reviewers read only and run no tests. The owner also
asked that Lean 4, Kani, MISRA, and every skill hard-block ("Yes,
write it").

## Context

Waiting for a remote test machine, or for the heavy GitHub run after
every push, stalled every change. A Dell build host and a rented GCP
spot machine were both tried on 2026-12-10 and both removed the same
day. The tests themselves take seconds; the waiting took the time.

Example: a restaurant tastes every dish before it leaves the kitchen,
deep-cleans every night, and only opens a new branch after a full
health inspection. It does not deep-clean between every plate.

## Decision

1. **Every commit: fast checks, hard block.** Tier 1 (the mechanical
   gate) and every required skill. Once their folders exist, also
   Rust fmt, clippy, deny, and audit (against a local advisory copy
   refreshed when stale); MISRA C++:2023 on
   changed CUDA files, through a pinned `clang-tidy` profile whose
   checks are mapped to MISRA rule numbers, with the
   `misra-safety-rules` skill, run as an independent reviewer,
   reviewing the rules no tool checks
   (upstream `clang-tidy` has no MISRA rule set); and the Lean 4
   proof check.
2. **Every push: unit tests and coverage, hard block.** Tier 2 runs on
   the developer PC. It is light: today it takes seconds; its budget
   is the spec 00 §3.1 Tier 2 row.
3. **Nightly on GitHub: everything heavy.** Race, mutation, fuzzing,
   benchmarks, integration, E2E, the Windows run, Miri, Kani, and the
   full Lean build. Not on every push.
4. **A failed nightly run never stops work.** It opens or reopens a
   `ci-failure` issue. Agents fix open issues first at the start of
   each session, with `Fixes #N` and a regression test when the change
   is more than documentation (ADR-0019), then carry on.
   Pushing the fix closes the issue; the next nightly run reopens it
   if the job fails again (since Brick E2a, spec 00 E-88, only a run
   whose commit contains the fix reopens it). A failure with no
   repository cause, as spec 00 §3.9.1 defines it, gets one re-run of
   that job and an owner alert; an issue holding only such failures
   since it last opened is closed only by the owner, and the release
   gate keeps releases safe (spec 00 §3.9.1, E-97; amended 2026-12-15
   in `CLAUDE.md` §14 and `specs/00-gates.md` E-97 so an agent closes
   no-repository-cause issues on the owner's behalf after a passing
   heavy run on `main`). An issue that
   opens mid-step is fixed right after that step is pushed.
5. **An official release is a hard block on everything.** Every skill,
   every tier, every Tier 3 job, and every CI and Security workflow
   job pass on the exact commit, the signed local CUDA evidence
   included, no `ci-failure` issue is open, and a full nightly or
   hand-started Tier 3 run on the exact commit has passed; and the
   latest heavy run on the newest commit of `main` has passed. A push
   run does not count. A skipped, cancelled, or missing check job is a
   failure (the failure-report job, which runs only on failure, is not
   one).
   Unreadable GitHub state blocks the release, and the gate exits
   rather than waits. The release gate is a Go check (`lm-gate
   release`) that runs before GoReleaser packages anything, so ADR-0006
   is unchanged.
6. **Heavy runs never run on the developer PC.** The one exception is
   CUDA (GPU tests, compute-sanitizer runs, and kernel benchmarks),
   which needs the local GPU; an agent alerts the owner before and
   after each CUDA run and does not wait for a yes.
7. **No second test machine.** No Dell, no rented VM, no self-hosted
   runner.
8. **Reviewers only read.** They run no tests or builds. The 14
   canaries start first; the needed subset of the other 32 starts only
   after all fourteen pass (`lm-gate needed`).
   The author gives them the fast-check
   results for the frozen tree; heavy evidence is checked at release.
   Untrusted code (a fork pull request, or a new or updated
   third-party dependency in a dependency file: `go.mod`/`go.sum`,
   `Cargo.lock`, the UI lockfile, or `proofs/lake-manifest.json`) is
   refused until Baby Step 4b builds a safe review procedure for it.
   Pinned tool binaries (spec 00 REQ-00-088) follow their own SHA-256
   pin rules.
9. **Every skill hard-blocks,** including each domain skill whose area
   a change touches. Amended 2026-12-13 by the owner (L-039) and
   2026-12-16 (gate A1A9, `spec-depth-review` added as the 11th canary,
   and the three quality canaries `consistency-review`,
   `worked-example-review`, and `unfinished-work-review` added later
   that day): commits and pushes use path-scoped Medium triggers across
   the 52 skills (14 fixed canaries plus needed area reviewers, routing
   routine checks to fast models); releases and fail-closed trees still
   require all 52 skills (spec 00 §3.2, REQ-00-112).
10. **Lean 4 joins the languages, for proofs only,** in `proofs/`.
    Lean proves an algorithm's math; Kani checks that the Rust code
    cannot panic, overflow, or read out of bounds, for the FFI entry
    points, parsers, and every hot-path function Kani can analyse
    (spec 01 lists the owner-approved exclusions). Every tool of the
    spec 00 §3.4 Build pins row (REQ-00-088), Lean, Kani, and the
    clang tools included, is pinned by version and SHA-256.
11. **A release packages exactly what passed.** `lm-gate release` checks
    that the tag, HEAD, and the clean working tree match, and records
    the approved commit. Packaging builds that commit, never the
    working tree, and `lm-gate release --after` checks the result
    against the record and the tag. A failure leaves nothing in the
    release folder. Spec 28 (old 10) owns the packaging steps;
    packaging and `lm-gate release --after` are built only after
    spec 28 (old 10) is approved. Before the first release, commits
    older than the receipt baselines are exempt from what they could
    not carry and are named.

Spec 00 owns the exact rules (§3.1, §3.2, §3.3, §3.4, §3.5, §3.9.1,
§3.9.2).

## Cost

- A bug can live on `main` until the next nightly run, up to a day.
  That is the trade the owner chose: speed now, certainty at release.
- A release can wait a night for a full green run on its exact commit.
- Lean proofs take real effort to write. Only the scoring and graph
  math that matters most gets a theorem.

## Alternatives considered

- **Heavy tests on every push (ADR-0009).** Rejected: too slow.
- **A Dell or GCP test machine.** Tried and removed: setup, upkeep,
  and waiting cost more than they saved.
- **No unit tests at push.** Rejected: the push check is seconds and
  catches most breaks before they reach `main`.

## Consequences

- ADR-0009's push trigger, commit-and-push freeze, and green-run close
  condition are withdrawn. Its other issue rules (one issue per failed
  job, reopen on repeat) stay. An issue now closes when its `Fixes #N`
  commit with a regression test (or a documentation-only fix) is
  pushed. A later failing run reopens
  it; since Brick E2a (spec 00 E-88), only a run whose
  commit contains the fix does. An issue whose failures since it last
  opened all have no repository cause, as spec 00 §3.9.1 defines it,
  is closed only by the owner (E-97; amended 2026-12-15 in `CLAUDE.md`
  §14 and `specs/00-gates.md` E-97: an agent closes such issues on the
  owner's behalf after a passing heavy run on `main`).
- `docs/hard-block-matrix.md`: "Heavy-run failure blocks all" becomes
  "blocks the release".
- The heavy scripts gain a refusal on the developer PC (Baby Step 4b).
- The release gate, `lm-gate release`, is planned for Baby Step 4b and
  runs before GoReleaser (ADR-0006 unchanged).

## Rollback

Write a new ADR. Restore the heavy run on every push and the freeze
check from ADR-0009.
