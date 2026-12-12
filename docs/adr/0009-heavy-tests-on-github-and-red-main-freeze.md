# ADR-0009: Heavy tests run on GitHub; a red `main` freezes work

Status: Accepted; amended by ADR-0018 (2026-12-10): the heavy run is nightly, not on every push, and a red `main` blocks releases, not commits or pushes; and decision 4's green-run close condition is withdrawn: a pushed `Fixes #N` commit with a regression test closes the issue, and a later failing run whose commit contains the fix reopens it; and decision 4's only-with-a-commit close gains one exception: an issue whose failures since it last opened all have no repository cause, as spec 00 §3.9.1 defines it, is closed only by the owner (E-97); and ADR-0019 (2026-12-11) restores decision 1 (the heavy run on every push) and decision 5 (the freeze), makes every push wait for its own heavy run, and replaces decision 6 (an unreadable GitHub state means no commit, because every commit auto-pushes); ADR-0019's 2026-12-11 amendment makes a push scoped to the changed packages and their importers, and titles each job issue `[CI] Heavy job failed: JOB`
Date: 2026-12-10
Decided by: Owner
Replaces: the nightly-only heavy job with one combined failure issue
in `.github/workflows/heavy.yml`, and the Meanders-only "heavy-run
failure blocks all" rule, which `docs/hard-block-matrix.md` marked
`n/a`.

## Owner decision

The owner wrote, in chat on 2026-12-10:

> make all heavy tests run on github and all failed heavy tests should
> become auto issues on github, agents should fix those failed tests,
> and when main is red nothing should be done until it's fixed

## Context

Today the heavy job (race tests, coverage, Gremlins mutation, fuzzing,
integration, E2E, and a Windows run) runs nightly on GitHub. When any
job fails, it opens or comments on one issue titled "Nightly tests
failed". It does not run on each push. It does not split failures by
job. Before Baby Step 4a it commented on a closed issue without
reopening it, so nobody saw it; 4a added the reopen for the combined
issue. Nothing stops new work while `main` is red.

Example: when the smoke alarm goes off, the whole kitchen stops
cooking and someone fixes the fire. Nobody starts a new dish.

## Decision

1. **Every heavy test runs on GitHub.** The heavy workflow runs on
   every push to `main`, nightly, and on manual dispatch. A push runs
   the scope in spec 00 §3.9.3 over the changed packages and their
   importers; nightly and on-demand runs cover everything, and a
   release uses a full nightly or hand-started run.
   It covers every heavy check that GitHub-hosted runners can run: race tests,
   coverage, mutation (Gremlins for Go, cargo-mutants for Rust),
   fuzzing (Go fuzz and cargo-fuzz), integration, E2E, benchmarks with
   the regression guard, Rust fmt, clippy, deny, and audit, the Buck2
   build, and the Windows run.
2. **One exception, by necessity: CUDA.** GitHub has no hosted GPU
   runner, and a self-hosted runner is banned. CUDA kernel tests,
   compute-sanitizer, and GPU benchmarks run locally on the RTX 3050.
   Their failures will be filed by the local gate as issues with the
   same labels (planned, with the `engine_cuda/` evidence runner). If GitHub later offers a hosted GPU runner, CUDA moves to
   GitHub too.
3. **Every failed heavy job becomes its own issue.** The issue title
   names the job: `[CI] Heavy job failed: fuzz`. Labels:
   `ci-failure`, `heavy`, and `severity:high`. The body names the
   commit, the run link, the scope, the changed files when known, and
   each mutation report. A repeat
   failure comments on the open issue. If the issue was closed, it is
   reopened. A passing run never closes an issue by itself.
4. **Agents fix them first.** Before any other work, an agent reads
   the open `ci-failure` issues (already required by `AGENTS.md`
   section 14), fixes the cause with a commit and a regression test,
   and closes the issue only with that commit and a green run of the
   failed job. No skip, no waiver, no lowered threshold.
5. **A red `main` freezes work.** `main` is red when the latest
   required run on `main` failed or any `ci-failure` issue is open.
   While `main` is red, the gate accepts only a commit that fixes a
   `ci-failure` issue: its message names the issue with `Fixes #N`,
   and it touches no unrelated spec. Every other commit and push is
   blocked with a plain-English reason that names the open issues.
6. **The freeze fails closed.** If the gate cannot read the GitHub
   state (offline, no `gh`, or an error), a commit is still allowed,
   but the push is blocked until the state can be read. The gate never
   needs the vault key for this check, and CI never holds the key.

The workflow change and the freeze check are gate code. They are built
in Baby Step 4b with tests. Until then, agents apply rules 4 and 5 by
hand and no machine pass is claimed.

## Cost

- GitHub Actions minutes: the heavy job will run on every push to
  `main` (Baby Step 4b), not only nightly. On a public repository, hosted minutes
  are free; the cost is wall-clock wait.
- A red `main` stops all feature and spec work until it is green. That
  is the intended trade: a slower day instead of a broken base.
- The freeze check needs network access at push. Offline pushes wait.
- The report job needs `issues: write` on the trusted `main` run only.
  Pull-request runs never get a write scope; the gate already rejects
  that.

## Alternatives considered

- **Keep nightly only.** Rejected. A failure could sit for a day while
  new work piles on top.
- **One combined issue.** Rejected. One issue for five failures hides
  which job broke and who fixed what.
- **Block commits too when offline.** Rejected. Local work would stop
  on a train. Blocking the push is enough, because nothing reaches
  `main` without a push.
- **Self-hosted GPU runner for CUDA.** Banned by ADR-0002 and the
  rulebook.

## Consequences

- `docs/hard-block-matrix.md` changes "Heavy-run failure blocks all"
  from `n/a` to a planned hard block.
- Issues #1 to #13 are review issues, not `ci-failure` issues, so they
  do not trigger the freeze. They are still closed only with a commit
  and a passing test.

## Rollback

Write a new ADR, return the heavy workflow to nightly only, and remove
the freeze check. The issue history stays on GitHub.
