# Roadmap

One small step at a time. A step is done only when every gate passes
and the work is on GitHub.

## How to use this file

- `[ ]` means not started, or started but not finished.
- `[x]` means done, committed, and pushed to GitHub.
- We work on one step per session.
- Reply `NEXT` when you are ready to move on.

## [x] Baby Step 1 - Foundation and auto-sync

Goal: a safe, empty shell that pushes itself to GitHub.

- [x] Link the folder to `leviathan-meanders` on branch `main`.
- [x] Pull the existing `LICENSE` commit cleanly.
- [x] Add `.gitattributes` so every text file uses LF.
- [x] Add `.editorconfig` with UTF-8, LF, and 80 character lines.
- [x] Add `.gitignore` for caches, builds, `.env`, and `*.ps1`.
- [x] Create `.cache/go-build`, `.cache/go-mod`, `.cache/npm`.
- [x] Add Bash `.githooks/post-commit` that pushes `main` and tags.
- [x] Clone both source repos into `../_merge_sources/`, read only.
- [x] Write one `AGENTS.md`, copied to `CLAUDE.md` and `GEMINI.md`.
- [x] Commit, auto-push, and confirm the same SHA on GitHub.

Done when: a commit appears on GitHub with no manual push.
Status: DONE on 2026-12-09. Commit `9fe1258`.

## [x] Baby Step 2 - Merge the agent skills

Goal: one skill folder with no duplicates and no dead tech.

- [x] List every skill in `leviathan/.opencode/skills/` (18).
- [x] List every skill in `meanders/.claude/skills/` (31).
- [x] Write a plain-English table: keep, merge, or rewrite.
- [x] Remove every Java, Gradle, container, and PowerShell lesson.
- [x] Write the merged skills into `.opencode/skills/` (40 skills).
- [x] Check that every skill is plain Markdown with no banned tech.
- [x] Record the merge in `docs/skills-merge.md`.
- [x] Commit and confirm the GitHub auto-sync.

Done when: one skill folder covers both products with no repeats.
Status: DONE on 2026-12-09. 40 skills, 9 pairs merged.

## [ ] Baby Step 3 - Hard-blocking quality gates

Goal: a robot guard that refuses bad commits.

- [ ] Add `.githooks/pre-commit` in Bash.
- [ ] Add `scripts/gate.sh` as the one gate entry point.
- [ ] Reject any `*.ps1` file and any `pwsh` or `powershell` call.
- [ ] Reject any code file over 400 lines.
- [ ] Reject any function over 60 lines.
- [ ] Reject any code line over 80 characters.
- [ ] Allow Markdown docs to be as long and detailed as needed.
- [ ] Reject a `.cache/` folder that is 2 GB or larger.
- [ ] Reject secrets, private names, and large binary files.
- [ ] Run the linters for Go, C++, and Angular.
- [ ] Commit and confirm the GitHub auto-sync.

Done when: a bad file cannot be committed, even on purpose.

## [ ] Baby Step 4 - Merge specs and decisions

Goal: one clean `specs/` folder that describes the combined product.

- [ ] Merge `leviathan/specs/` (14 files).
- [ ] Merge `meanders/docs/spec/` (36 files).
- [ ] Merge `meanders/docs/adr/` (112 files) into `docs/adr/`.
- [ ] Merge `meanders/contracts/` (7 files) into `contracts/`.
- [ ] Remove duplicates and resolve every conflict in writing.
- [ ] Rewrite Java, Gradle, and container parts to our stack.
- [ ] Give every module exactly one spec and one owner.
- [ ] Cite requirement IDs on every acceptance test.
- [ ] Commit and confirm the GitHub auto-sync.

Done when: no module has two specs, no spec has two homes.

## [ ] Baby Step 5 - Build the product in thin slices

Goal: a working app, built one small slice at a time.

- [ ] Build the Go + Gin shell, API, and MCP server.
- [ ] Build the seven modules behind small Go interfaces.
- [ ] Build the C++23 and CUDA engine skeleton.
- [ ] Connect `xgboost.dll` with `tree_method="hist"`.
- [ ] Add NATS JetStream and on-demand Temporal.
- [ ] Add PostgreSQL 19 with AGE and pgvector (`halfvec(1024)`).
- [ ] Build the single Angular 22 app in `ui/`.
- [ ] Ship each slice only when all gates pass.

Done when: each slice works, passes gates, and is pushed.

## [ ] Baby Step 6 - Full audit, then cleanup

Goal: prove a fresh clone works before deleting anything.

- [ ] Build from a clean clone with no outside help.
- [ ] Run the full test suite and record the result.
- [ ] Audit `./.cache/` and prove it stays under 2 GB.
- [ ] Prove the 7-day prune runs on start.
- [ ] Check memory use against the 8 GB cap.
- [ ] Confirm GitHub has every commit and tag.
- [ ] Only then delete `../_merge_sources/` and the old repos.

Done when: a fresh clone builds, passes, and the old repos are safe.

## Current status

- Done: Baby Steps 1 and 2.
- Next: Baby Step 3.
- Waiting for: your `NEXT`.
- Repo: https://github.com/thulaen/leviathan-meanders
- Branch: `main`
- License: Apache-2.0

## The laws in one line each

1. Plain English, with a short everyday example.
2. Bash only. No PowerShell, no `.ps1`, no `pwsh`.
3. Max 400 lines per file, 60 per function, 80 chars per line,
   for code, scripts, and configs only. Markdown docs are unlimited.
4. 16 GB RAM, 8 GB app cap, 6 GB VRAM, 45 GB free disk.
5. Cache under 2 GB in `./.cache/`, pruned after 7 days.
6. Apache-2.0. Go + Gin, C++23 + CUDA, XGBoost, NATS,
   Temporal, PostgreSQL 19 + AGE + pgvector, Angular 22.
7. Human copy-paste publishing only. Never write to a remote site.
