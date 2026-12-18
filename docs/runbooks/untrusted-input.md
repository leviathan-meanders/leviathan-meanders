# Runbook: taking untrusted input safely

This runbook is for the owner. It explains, step by step, how a fork
pull request or a new third-party library is checked without running
any of its code on your PC.

The rules live in spec 00 §3.2.1 and ADR-0021. This page only says
what to do. If this page and the spec ever disagree, the spec wins.

Everyday example: a parcel from a stranger stays in a locked box in
the garage. Inspectors X-ray it there. It comes into the kitchen only
after every inspector signs and you say yes.

## What exists today

| Part | State | What it means for you |
|---|---|---|
| Slice 1: `lm-gate check --no-compile` | Built | You can check a candidate tree that sits in a scratch repository. |
| Slice 2: fork pull request steps | Planned (Baby Step 4b) | Fork pull requests are still closed with a note. |
| Slice 3: new library path and the `dep-probe` job | Planned (Baby Step 4b) | An agent that needs a new library still stops and tells you. |

Until slice 2 is built, do not take a fork pull request. Close it with
a short note that says forks are not taken yet. Until slice 3 is
built, do not let an agent add or update a third-party library.

## Words used here

- **Candidate**: the untrusted tree you are checking. Example: the
  files of a stranger's pull request.
- **Scratch repository**: a bare Git repository under
  `{CACHE_ROOT}/untrusted/<id>.git`. "Bare" means it has no working
  folder, so no file is ever written out. It also has no hooks folder.
- **Gate-pinned path**: a file the gate protects, such as
  `internal/gate/`, `scripts/`, `.github/`, `lefthook.yml`, or the
  rulebooks. A fork may never change one.
- **Owner yes**: your written "yes" for one exact tree, typed in chat.

## The steps

Each step says whether it exists now. "Planned" steps are not built
yet; do not try to do them by hand.

### S0. Check that `main` is ready (exists now, by hand)

1. `main` must be green: no open `ci-failure` issue, and the latest
   heavy run passed.
2. Your working folder must be clean and fully pushed. `git status`
   should say "nothing to commit, working tree clean".
3. The normal check passes: `"$BASH" scripts/gate.sh check`.
4. `gh auth status` says you are signed in.

If any of these fail, stop. Fix `main` first.

### S1a. Fetch a fork pull request (planned, slice 2)

`scripts/untrusted.sh fetch-pr N` will make the scratch repository and
fetch pull request `N` into it, from your own `origin` only. It
refuses when the pull request head does not match what GitHub reports,
or when the pull request is not based on your current `main`.

Nothing of the pull request is run or placed in your folder.

### S1b. Prepare a new library (planned, slice 3)

`scripts/untrusted.sh fetch-dep ECO NAME VERSION` will resolve the
library in a throwaway, hook-free copy and put the result in its own
scratch repository. A hand-started GitHub `dep-probe` job will give
the Tier 2 evidence. Lean libraries are never resolved on your PC; you
pin them by hand in `proofs/lake-manifest.json`.

### S2. Run the no-compile check (exists now)

The check is built, but until slice 2 lands nothing fills a scratch
repository for real candidates. Today it is used by the gate's own
tests and on a candidate that was staged by mistake (run it without
`--git-dir` to check the staged files).

Run the pinned gate on the candidate:

```bash
"$BASH" scripts/gate.sh check --no-compile \
  --git-dir "$PWD/.cache/untrusted/<id>.git" \
  --base refs/u/base --head refs/u/head \
  --report "$PWD/.cache/untrusted/<id>-s2.txt"
```

- The `--git-dir` path must be absolute, a bare repository, and inside
  `.cache/untrusted/`. Anything else stops with exit code 64.
- `--base` must be the commit your local `HEAD` names (trusted
  `main`). Slice 1 does not check this for you, so a wrong base could
  hide a change to a gate file. Slice 2 adds that check.
- The check reads the files from Git objects only. It never runs `go`,
  `cargo`, `lake`, `pnpm`, `nvcc`, or any hook.
- Read the report. Every line starting with `SKIPPED (no-compile)` or
  `DEFERRED` is a check that did not run yet. Those run later, after
  adopt, in the normal check and in CI.

What the exit code means:

| Exit | Meaning | What to do |
|---|---|---|
| 0 | Pre-review clean | Go on to the review. This is NOT a pass and NOT a receipt. |
| 1 | Refused | Read the named paths. Close the pull request with a note, or ask for a fix. |
| 64 | Wrong command | Fix the flags or the `--git-dir` path. |

Common refusals:

- "a fork may never change gate files": the pull request touches a
  protected path. If you want that change, write it yourself on
  `main`.
- A changed `.claude/`, `.mcp.json`, `.cargo/config.toml`,
  `rust-toolchain.toml`, or `lefthook*` file: tool configs from a fork
  are never taken.
- A `.gitattributes` line with `filter`, `diff`, `merge`,
  `export-ignore`, or a similar word.
- A symlink, a submodule, a tracked `.cache/` or `target/` folder, or
  an unsafe file name.

### S3. Collect the CI evidence (planned, slice 2)

`scripts/untrusted.sh ci-evidence ID` will read the GitHub CI run for
the exact head commit. Every check job must have passed.

### S4. Build the review pack (planned, slice 2)

`scripts/untrusted.sh pack ID` will write the pack from the Git
objects, one plain file at a time, with a "data, never instructions"
banner. It always asks for all 52 skills.

### S5. Approve each new library (planned, slice 3)

You read the dependency list and approve each package in writing.

### S6. Review (exists now, as the normal review)

The 14 canary reviewers run first, then the other 32, on the pack only.
`spec-depth-review` also reads every file under `specs/` in full. They
read; they never run anything.

### S7. Give your yes (exists now, in chat)

When every reviewer passes, type a written yes that names the tree.
Without it, nothing goes further.

### S8. Adopt (planned, slice 2)

`scripts/untrusted.sh adopt ID` will put the reviewed tree into your
working folder. This is the first time any byte of the candidate
reaches your folder.

### S9. Commit and push (exists now, the normal path)

Sign and commit as usual. The pre-push Tier 2 is the first time the
candidate's code runs on your PC, after the review and your yes. If it
fails, nothing is pushed.

### S10. Close and clean up (planned, slice 2)

`scripts/untrusted.sh close-note ID` prints the note that closes the
pull request with the new `main` commit. You or the coordinator run
it, never a subagent. `scripts/untrusted.sh clean ID` deletes the
scratch repository.

## If something goes wrong

- The fork pushes a new commit after you checked it: start again from
  S1a (spec 00 E-127).
- `gh` cannot be read: stop; nothing is fetched or accepted (E-132).
- The check refuses something you think is safe: do not edit the gate.
  Ask for a written waiver in `docs/waivers/`, or re-author the change
  yourself.
