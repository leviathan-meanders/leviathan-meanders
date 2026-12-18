# ADR-0021: The untrusted-input procedure and `lm-gate check --no-compile`

Status: Accepted
Date: 2026-12-14
Amended: 2026-12-16 (52-skill gate: 6 builders and 46 reviewers, 14
canaries). The count was 44 when accepted on 2026-12-14, rose to 48 on
2026-12-15 (four canaries), to 49 on 2026-12-16 (`spec-depth-review`), and to 52 later that day
(three quality canaries).
Decided by: Owner
Replaces: nothing.
Amends: ADR-0018 item 8. Item 8 refuses untrusted code
"until Baby Step 4b builds a safe review procedure for it". This ADR
is that procedure. Fork pull requests and dependency changes stay
refused until the slice for their kind is built.

## Owner decision

The owner made four decisions on 2026-12-14, as recorded by the
session coordinator for Brick E2b:

1. "Fork PRs may NEVER change gate-pinned paths."
2. "New third-party libraries get Tier 2 evidence from a hand-started
   GitHub 'dep-probe' job on a no-secret runner (built in slice 3)."
3. "Lean deps are hand-pinned in proofs/lake-manifest.json and lake
   never resolves on the PC."
4. "Skills security-review and adversarial-review get an
   untrusted-pack brief."

No private value appears in these decisions.

## Context

Two kinds of change are untrusted (spec 00 §3.2): a fork pull request,
and a change that adds or updates a third-party dependency. Building
or testing either one runs code the project did not write: a
`build.rs`, a procedural macro, a Go `init` function, an Angular
builder, or a Lean macro. A fork can also carry a Git hook, a
`lefthook.yml`, an agent config such as `.claude/settings.json`, or a
`.gitattributes` filter that runs a program when Git writes a file.

The developer PC holds the vault and the receipt key. So the rule is
simple: nothing from an untrusted candidate may run on the PC before
every reviewer has read it and the owner has said yes.

Everyday example: a parcel from a stranger is X-rayed in a locked box
in the garage. It is opened in the kitchen only after every inspector
signs and the owner agrees.

## Decision

The procedure is owned by spec 00 §3.2.1 (steps S0 to S10). In short:

- The candidate exists only as Git objects in a bare scratch
  repository, `{CACHE_ROOT}/untrusted/<id>.git`, with no hooks folder.
  It is never checked out, archived, built, tested, or resolved on the
  PC before the 52-skill PASS and the owner's written yes
  (REQ-00-126, REQ-00-127).
- `lm-gate check --no-compile` reads the candidate from those objects
  and runs only the mechanical, pin, and deny-list checks plus
  `CheckUntrusted`. Its only subprocesses are Git plumbing. Its exit 0
  means "pre-review clean", never a receipt pass (REQ-00-130).
- A fork may never change a gate-pinned path (decision 1). The owner
  re-authors any wanted gate change by hand. So a fork never triggers a
  gate re-pin.
- Tier 2 evidence for a fork comes from GitHub CI for the exact head
  commit. For a dependency it comes from the hand-started `dep-probe`
  job (decision 2). Both run on runners that hold no secret.
- Lean dependencies are pinned by hand; `lake` never resolves on the
  PC (decision 3, spec 00 E-130).
- The `security-review` and `adversarial-review` skills get a brief
  that treats the pack as hostile data (decision 4). The brief is
  built with slice 1.
- The first local run of candidate code is the pre-push Tier 2, after
  the review, the owner yes, and adopt.

It is built in Baby Step 4b in three slices:

| Slice | Content | State |
|---|---|---|
| 1 | `lm-gate check --no-compile`, the object reader, the scratch-repo guard, `CheckUntrusted`, the untrusted-pack brief | Built (2026-12-14) |
| 2 | Fork pull request steps: `fetch-pr`, `ci-evidence`, `pack`, `adopt`, `close-note`, `clean` | Planned |
| 3 | Dependency path: `fetch-dep`, the `dep-probe` job, `CheckDeps`, `policy/dep-pins.txt` | Planned |

## Cost

- New Go code in `internal/gate/` and `cmd/lm-gate/`, each file under
  400 lines, plus one Bash script for slices 2 and 3.
- A few hundred MB of disk per scratch repository while it exists,
  inside the 4 GB cache cap; `clean` deletes it.
- The owner reviews every untrusted change with all 52 skills, which
  takes longer than a path-scoped review.
- GitHub minutes for the `dep-probe` job.
- Risk left open: once adopted, reviewed code runs with full user
  rights at the pre-push Tier 2 and could read the vault key. The
  review and the owner yes are the guard. Moving the key into the
  operating system's secret store was weighed and rejected (owner,
  2026-12-15): Windows Credential Manager and the Linux secret service
  hand the key to any program that runs as the same user, so they do
  not close this risk; they only stop a copied file from leaking, and
  the strict owner-only ACL check on the key file already covers that.
  Reading the store from Go would also need the `unsafe` package in
  the gate. Do not re-plan it without a new threat it would stop.

## Alternatives considered

- **Fetch the fork into the main `.git` and review a `git archive`.**
  Rejected: the candidate's `.gitattributes` can hide files from the
  archive (`export-ignore`) or change them (`export-subst`).
- **Let a fork change gate files, then re-pin after review.** Rejected
  by the owner (decision 1): it gives a hostile tree a path to replace
  the gate itself.
- **Run Tier 2 on the PC before the full review, with only a few
  reviewers first.** Rejected: spec 00 §3.2 needs all 52 skills before
  anything of the candidate runs.
- **Keep an owner fork so CI tests dependency candidates.** Rejected by
  the owner in favour of the `dep-probe` job (decision 2).
- **Run `lake` to resolve Lean dependencies.** Rejected: `lake` runs the
  dependency's `lakefile.lean` (decision 3).
- **Run pnpm with `--ignore-scripts`.** Rejected: pnpm has no SHA-256
  pin yet, so a UI lockfile change stays refused.

## Consequences

- Easier: the owner can take a fork pull request or a new library
  without ever running its code before the review.
- Harder: every untrusted change needs the full 52-skill review, CI or
  `dep-probe` evidence, and a written owner yes.
- Until slice 2 lands, fork pull requests are still closed with a
  note. Until slice 3 lands, dependency changes are still refused.
- Revisit when slice 3 lands (the `dep-pins.txt` format), when pnpm
  gets a pin, and if the vault key moves to an operating-system store.

## Rollback

Delete the `--no-compile` mode and go back to refusing every untrusted
change, as `ADR-0018` item 8 did before. Cost: fork pull requests and
new dependencies can never be taken, so `engine_rust/`, `engine_cuda/`,
`proofs/`, and `ui/` cannot gain a third-party library.
