# ADR-0027: Scoped workflow, Windows shard caps, and clone ban

Status: Accepted
Date: 2026-12-18
Amended: 2026-12-19 (slice `3a-1a-2` built; see Amendment below)
Decided by: Owner
Replaces: Parts of ADR-0003 (clone `.cache` links) and ADR-0020 Amendment 2 (outside agent clones) once slice `3a-1b` lands.

## Owner decision

On 2026-12-18, the owner answered two approval questions in chat with these exact words:

> "Split Step 3a-1a into 3 small commits (go-shards cap, scoped hooks/gate.sh --head, tier2/review-pack) and record my 2026-12-18 written approval"
>
> "Yes, I approve the 2026-12-18 scoped commits, pushes, Tier 2, review-pack, Windows shard cap, and clone-ban rulebook/hook/gate edits"

## Context

On 12-core Windows machines, default Go test shards (`5` gate shards with `2` threads and `-parallel=4`) spawned too many concurrent `git` and `bash` child processes at once. In addition, sibling agent clones (`leviathan-meanders-<agent>`) created drift, needed a Windows `.cache` junction workaround, and caused repeated full-tree blocks when unrelated files sat dirty or untracked.

Example: think of two carpenters sharing one workshop. Instead of building a second shed across the street, each packs their own toolbox and checks only what goes into their own crate.

## Decision

Roll out the approved changes in four small commits in dependency order (2026-12-18 `3a-1a-1` snapshot; superseded for `3a-1a-2` by the 2026-12-19 Amendment below). Only slice `3a-1a-1` was built in the initial commit; slices `3a-1a-2`, `3a-1a-3`, and `3a-1b` were planned at that time.

| Slice | Content | State (2026-12-18 snapshot) |
|---|---|---|
| `3a-1a-1` | Windows `scripts/go-shards.sh` cap: default gate shards capped at `3` when `$4` is omitted or empty (`$4` overrides up to `max(1, cores - extra)`), `-parallel=$threads` unconditionally on Windows (`2 × $threads` on non-Windows), and fail closed if `uname -s` fails or returns empty. | Built (2026-12-18) |
| `3a-1a-2` | Scoped `scripts/tier2.sh` (`--full`, `--ref REF`, parent-stamped docs-only fast path writing no stamp, fail-closed `check_hidden`) and `scripts/review-pack.sh` (`--full`, `check_hidden`, `lm-gate` inside `$stage/files`), plus `internal/coord/verify.go` rationale (`"to keep this checkout clean of stray files"`), both scripts ignoring unrelated dirty or untracked worktree files. | Built (2026-12-19 Amendment) |
| `3a-1a-3` | Planned: `scripts/gate.sh --head`, scoped `scripts/hooks/pre-commit.sh` (`git add <paths>` hint), `scripts/hooks/pre-push.sh` (annotated tag peeling, `ZERO_SHA` skipped only for Tier 2/freeze selection while `verify-push` still refuses deletions, `v*` tags on `--full`, max `2` unique target commit SHAs, fail-closed `--show-object-format`), and `scripts/hooks/post-commit.sh` timeout `7720 s` (`verify-push` `300 + 10 = 310 s` + `freeze` `70 + 10 = 80 s` = `390 s`, plus `2` unique SHAs × `2` Tier 2 attempts × `(1800 + 10 = 1810 s)` = `2 × 3620 = 7240 s`, total `7630 s` + `90 s` margin = `7720 s`). | Planned |
| `3a-1b` | Planned: retire and ban sibling clones (`leviathan-meanders-<agent>`), `scripts/coord-clone.sh`, and `.cache` symlinks or junctions inside the single main checkout (`leviathan-meanders`). | Planned |

## Cost

- `3a-1a-1` (built 2026-12-18): caps default Windows shards and `-parallel` to reduce concurrent child-process contention while keeping the exact same test set and coverage floor; wall-time improvement is unmeasured in this pack.
- `3a-1a-2` (built 2026-12-19 Amendment) through `3a-1b` (planned): more edge-case tests and script logic to keep pinned and reviewed, offset by fewer clone-drift errors and zero `.cache` junction failures.
- No extra disk, RAM, VRAM, or third-party dependencies are added.

## Alternatives considered

- **Keep Windows at `5` default shards and `-parallel=2 × threads`:** rejected because spawning up to 20 concurrent gate tests (`5 × 2 × 2`) on 12-core Windows risks heavy contention.
- **Land all four slices (`3a-1a-1` through `3a-1b`) in one commit:** rejected because the combined change grew too large and hit the 3-round canary limit (`TC-180`), and `3a-1b` needed the main checkout's real `.cache` folder.
- **Keep sibling clones and linked `.cache` junctions permanently:** rejected by the owner because clones drift and break Go path resolution through Windows junctions.

## Consequences

- On the 2026-12-18 commit, `REQ-00-131` and `scripts/go-shards.sh` reflected the Windows shard cap and unconditional `-parallel=$threads`.
- As of the 2026-12-18 snapshot (superseded for `3a-1a-2` by the 2026-12-19 Amendment below), `scripts/tier2.sh`, `scripts/review-pack.sh`, `scripts/gate.sh`, the hooks, `scripts/coord-clone.sh`, the rulebooks (`AGENTS.md`, `CLAUDE.md`, `GEMINI.md`), and requirements `REQ-00-002`, `REQ-00-013`, `REQ-00-114`, `REQ-00-132`, `REQ-00-133`, and `REQ-00-139` stayed on their existing rules until planned slices `3a-1a-2`, `3a-1a-3`, and `3a-1b` landed.

## Rollback

- To undo `3a-1a-1`, revert the `3a-1a-1` commit on `main`, re-pin `gate-pins.txt` with `scripts/pin-gate.sh`, and run Tier 1 (`scripts/gate.sh`) and Tier 2 (`scripts/tier2.sh`). No vault data or schema changes are involved.
- Each remaining slice (`3a-1a-2` built 2026-12-19, planned `3a-1a-3` and `3a-1b`) can be reverted in reverse order the same way.

## Amendment (2026-12-19): slice `3a-1a-2` built

- Slice `3a-1a-2` is now built in this commit: scoped `scripts/tier2.sh` (`--full`, `--ref REF`, index-mode fail-closed `check_hidden()`, graft/shallow/commit-graph guards, `--raw` `100644` docs-only fast path with no stamp write, `FORCE_FULL=1` on any non-missing `TREE` stamp failure, and `recheck_tree()`), scoped `scripts/review-pack.sh` (`--full` forwarded to `needed` and `needed --paths`, `check_hidden()`, `lm-gate` in `$stage/files`), `internal/coord/verify.go` rationale (`"to keep this checkout clean of stray files"`), rulebooks (`AGENTS.md`, `CLAUDE.md`, `GEMINI.md`), docs, and `specs/00-gates.md` (`REQ-00-114`, `REQ-00-132`, `REQ-00-133`).
- Only slices `3a-1a-3` and `3a-1b` remain planned.
- To roll back `3a-1a-2`, revert its commit on `main`, re-pin with `scripts/pin-gate.sh`, and run Tier 1 (`scripts/gate.sh`) and Tier 2 (`scripts/tier2.sh`).
