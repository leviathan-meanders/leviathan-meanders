# ADR-0020: Nightly and release Tier 3, TypeScript mutation, parallel disjoint workers, and v1 GitHub Issues

Status: Accepted
Date: 2026-12-13
Amended: 2026-12-15, 2026-12-16 (see Amendments)
Decided by: Owner
Replaces: `ADR-0019` push trigger for `.github/workflows/heavy.yml` and the requirement that `lm-gate freeze` match the exact `HEAD` commit on every routine push. Keeps the red-`main` freeze, `held-for-owner`, `Fixes #N` close rules, and release gate from `ADR-0018` and `ADR-0019`.

## Context

Running all Tier 3 heavy tests on every push to `main` (including 30-to-60-minute Go `gremlins` mutation runs and Windows `-race` tests inside push CI) regularly caused 10m to 60m timeouts on routine commits (`#17`, `#18`, and `67f668c` CI Windows at 600.1s). Meanwhile, the project also needs:

- mutation testing across Go, Rust, and TypeScript (plus local RTX 3050 MC/DC coverage and `compute-sanitizer` for C++23 CUDA),
- fast parallel progress by coding agents on `main` without violating the no-worktrees rule, and
- a granular GitHub Issues backlog for every version-1 build step once Specs `00` to `28` (old `00` to `10`) are approved.

## Decision

1. **Tier 3 heavy tests run on nightly (`schedule`) and release (`workflow_dispatch`) only:**
   - Remove the `push:` trigger from `.github/workflows/heavy.yml`. Every push to `main` runs Tier 1 checks locally, Tier 2 checks (unit tests + 95% coverage) locally and in `.github/workflows/ci.yml` (without `-race` in push CI), plus `.github/workflows/security.yml` and `scorecard.yml`.
   - All Tier 3 heavy tests (Go/Rust/TypeScript mutation, race, fuzz, integration, E2E, benchmarks, Kani/Miri, plus imported heavy gates in Baby Step 4d) run nightly (`schedule`) and on manual/release runs (`workflow_dispatch`). CUDA kernel tests, `compute-sanitizer`, MC/DC, and kernel benchmarks still run locally on the developer RTX 3050 before release.
2. **Red-`main` freeze stays active against the latest heavy run on `main`:**
   - `lm-gate freeze` checks open blocking `ci-failure` issues and the latest `heavy.yml` run on `main` (highest run ID, even when `main` has newer fast commits since last night's run).
   - If the latest nightly or manual heavy run failed or any blocking `ci-failure` issue is open, `main` freezes: only a commit fixing the failure (with `Fixes #N` when a blocking issue is open, and a regression test for non-doc fixes) is allowed, followed by a manual `workflow_dispatch` or nightly run to turn `main` green again.
   - `lm-gate release` (planned, Baby Step 4b) still requires a full passing nightly or hand-started heavy run on the exact release commit.
3. **Mutation coverage covers Go, Rust, and TypeScript (`>= 95%`):**
   - Go uses `gremlins`; Rust (`engine_rust/`) uses `cargo-mutants`; TypeScript (`ui/`) uses `@stryker-mutator/core` (Stryker, once `ui/` exists). C++23 CUDA uses DO-178C-aligned MC/DC coverage locally on the RTX 3050.
4. **Mandatory max-6 parallel disjoint coding workers (superseded: 16 from 2026-12-15, then a 32 target from 2026-12-16, now the harness active subagent cap of 8 today, 32 when supported; see Amendment 3):**
   - Independent coding or file-editing tasks **MUST** run in parallel with up to 6 workers at once on `main`, with **no Git worktrees and no extra upstream branches**; only single-file or tightly coupled changes run sequentially.
   - Every parallel worker receives strictly disjoint file or folder leases (no two workers may touch the same file or shared rulebooks/specs/`go.mod`). Only the single commit coordinator runs `git add`, `scripts/pin-gate.sh`, Tier 1/Tier 2, review packs, signing, and `git commit` one frozen tree at a time. Every parallel wave is guarded by the live `180s` (`3m`/`6m`/`10m`) coordinator watchdog (`docs/agent-watchdog.md`).
5. **Baby Step 5b (decompose v1 build into GitHub Issues):**
   - After Baby Step 5 (`specs/01` through `28`, old `01` through `10`, approved) and before Baby Step 6 builds version 1, break every v1 build baby step from start to finish into ordered, dependency-linked GitHub Issues labelled `v1-build` (never `ci-failure`, so they do not trigger the freeze). Old source repos (`../_merge_sources/`) are deleted only in Baby Step 7 after v1 is verified end to end.

## Example

Every push to `main` works like an airport metal detector (Tier 1 + Tier 2 + Security, fast in minutes). Every night and before every release, the full Tier 3 heavy inspection runs across the whole repo; if a nightly mutation test catches a bug, it opens a `ci-failure` issue and locks `main` first thing in the morning until an agent ships the fix. Up to 6 carpenters (superseded: 16 from 2026-12-15, then a 32 target from 2026-12-16, now the harness active cap of 8 today, 32 when supported) can work in separate rooms at once, while one foreman locks the door to inspect and ship each finished crate.

## Amendment (2026-12-15)

Decided by: Owner, in chat on 2026-12-15. Decision 4 above stays as
history; this note changes it from that date on.

- **Up to 16 agents, sharing the cores** (raised to a 32 target on
  2026-12-16, then lowered to the harness active cap of 8 today, 32
  when supported; see Amendment 3). Independent coding or file-editing
  tasks MUST run
  in parallel with up to 16 agents at once (it was 6), still on
  strictly disjoint files or folders, with no
  worktrees, under one commit coordinator. The agents' test runs share
  the machine's cores by a hand rule: only the commit coordinator runs
  a full test script (`scripts/tier2.sh`, `scripts/go-shards.sh`,
  which size themselves to every core), one at a time, and any other
  agent caps its test threads at its share (cores divided by the
  agents running tests, at least 1) with `GOMAXPROCS` and `go test -p`
  and `-parallel`. No script enforces this yet; a machine check is a
  follow-up (lesson L-053).
- **Workflows are mandatory.** Multi-agent work (review waves, parallel
  coding waves, and drafting with an adversarial check) MUST run
  through a workflow (the Workflow tool or another scripted
  orchestration), never through agents launched one by one by hand.
- **The watchdog covers every background task.** The `180s`
  (`3m`/`6m`/`10m`) watchdog now covers shell commands, workflow runs,
  and CI watches too, not only subagents. Long shell commands start
  through `scripts/watch-run.sh` with a hard limit and an idle limit
  (spec 00 REQ-00-134, E-143).
- **Never cancel a heavy run.** An agent lets an obsolete heavy run
  finish; a cancel opens `ci-failure` issues with no repository cause
  (spec 00 §3.9.1, lesson L-053).

Example: the workshop may now hold 16 carpenters, but they share the
same 8 power sockets, and the foreman hands out the jobs from one
written list instead of shouting them one at a time.

## Amendment 2 (2026-12-15): agents commit their own work

Decided by: Owner, in chat on 2026-12-15 ("Other agents commit
themselves"). It replaces the single commit coordinator of
decision 4 and of the first amendment.

- Agents of several tools (Claude Code, OpenCode, Gemini, Codex, a
  DeepSeek harness) share one local board, `lm-coord` (spec 00
  §3.14, REQ-00-137 to REQ-00-140). Each claims its paths before it
  edits and commits its own work under the same gate.
- Each outside agent works in its own clone
  (`leviathan-meanders-<agent>`, made by `scripts/coord-clone.sh`),
  because agents sharing one working tree block each other's gate
  runs (review finding). A clone is not a worktree or a branch; its
  `.cache` links to the main checkout's, so there is one cache root.
- A commit lock lets one agent at a time rebase, gate, commit, and
  push; `lm-coord verify-staged` refuses staged paths outside its
  claims, any stray change, and a clone behind the remote `main`.
- A test lock lets one full test script run at a time. Agents take
  it themselves; the scripts do not check it yet, so the L-053
  machine check stays open. Other test runs use the core share the
  board reports.
- The owner may start each outside agent by hand in its own clone;
  the board then fixes its work, so it plays the part of the workflow
  script of the first amendment for outside agents.
- No command line for the owner (owner request, 2026-12-15): the
  board starts itself from an agent's MCP front, stops after 2 idle
  hours, and the coordinator role passes in the order Claude,
  OpenCode, Codex, Gemini, DeepSeek to the first agent seen in the
  last 20 minutes, and back when Claude returns (REQ-00-140).

Example: each carpenter now has their own bench and carries their
own crate to the loading bay, but the bay has one door with one key
on a hook.

## Amendment 3 (2026-12-16): harness active subagent cap (8 today, 32 when supported)

Decided by: Owner, in chat on 2026-12-16 ("make the 12 subagents and
16 max a repo wide rule all agents should follow and use when doing
any task whatever it may be", replaced the same day by "change the
repo rule that 32 subagents are supposed to be used for every task",
then lowered the same day to the harness's active subagent cap after
the harness cap was found).

- **Every task uses the harness's active subagent cap: 8 active
  subagents at once today, and 32 when the harness supports 32**
  (owner, 2026-12-16); never more than 32. The harness currently caps
  active children at 8, so today's rule is 8 active subagents at once.
  Any agent of any tool, on any task, runs up to that cap. Writers
  still work on
  strictly disjoint files or folders, one writer per file. When a task
  cannot split into that many writers (a single-file or tightly coupled
  change), it has one writer and the other subagents research, review,
  or check read-only.
- **History:** the owner's 2026-12-16 target was 32 subagents at once,
  on top of the 16 of 2026-12-15 (which replaced 6). It was lowered the
  same day to the harness's active cap of 8, because the harness caps
  active children at 8; the 32 target applies only when the harness
  supports 32.
- **Why:** the owner wants every task worked as wide as the machine
  and the rules allow.
- **Unchanged:** the core-share test rule, the commit and test locks,
  and the ceiling is 32 when the harness supports it (the cap of 8
  today replaces Amendment 1's 16 and the earlier 12-to-16 note of the
  same day).

Example: one cook fixes the single sauce, while up to seven others
taste, check the recipe, and look up better methods at the same time
today (up to thirty-one when the kitchen has room for 32).
