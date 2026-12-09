# Roadmap

One small step at a time. A step is done only when every gate passes
and the work is on GitHub. Each step ends with a short receipt: what was
done, the outcome, and the definition of done.

## How to use this file

- `[ ]` means not started, or started but not finished.
- `[x]` means done, committed, and pushed.
- We work on one step per session.
- Reply `NEXT` when you are ready to move on.

## [x] Baby Step 1 - Foundation and auto-sync

Goal: a safe shell that pushes itself to GitHub.

- [x] Link the folder to `leviathan-meanders` on branch `main`.
- [x] Pull the existing `LICENSE` commit.
- [x] Add `.gitattributes`, `.editorconfig`, and `.gitignore`.
- [x] Create `.cache/go-build`, `.cache/go-mod`, and `.cache/npm`.
- [x] Add the Bash `.githooks/post-commit` auto-push.
- [x] Clone both source repos into `../_merge_sources/`, read only.
- [x] Write one `AGENTS.md`, copied to `CLAUDE.md` and `GEMINI.md`.

Done when: a commit appears on GitHub with no manual push.

## [x] Baby Step 2 - Merge the agent skills

Goal: one skill folder with no duplicates and no dead tech.

- [x] Read all 18 Leviathan skills and all 31 Meanders skills.
- [x] Merge 9 true duplicates and rewrite 16 dead-tech skills.
- [x] Keep 40 skills in `.opencode/skills/`.
- [x] Record the mapping in `docs/skills-merge.md`.
- [x] Commit and push.

Done when: one skill folder covers both products with no repeats.

## [x] Baby Step 3 - Lock the laws and license

Goal: one rulebook that matches the product we are building.

- [x] Set the license to Apache-2.0.
- [x] Remove Java, Python, Gradle, containers, and CoreNLP.
- [x] Add the C++ hot-path law: MISRA C++:2023, NASA Power of Ten,
      Google C++ Style, and DO-178C-aligned verification.
- [x] Add the no-Go-fallback rule for hot paths.
- [x] Add the three plugins: Claude, WordPress, XenForo.
- [x] Add the Claude connectors: Windsor and DataForSEO.
- [x] Add the nine modules and the installed web app on Windows/Linux.
- [x] Add the 18-skill gate and the advisory PR policy.
- [x] Add the spec template: test cases, edge cases, BDD, clean room.
- [x] Copy `AGENTS.md` to `CLAUDE.md` and `GEMINI.md`.
- [x] Commit and push.

Done when: the rulebook, roadmap, license, and skills agree, and the
commit is on GitHub.

## [ ] Baby Step 4 - Gates first

Goal: a working gate that can check every later step.

- [x] Write `specs/00-gates.md` with test cases, edge cases, BDD, and
      clean-room notes.
- [x] Build `.githooks/pre-commit` in Bash.
- [x] Build `scripts/gate.sh` as the one gate entry point.
- [x] Add 17 fixture tests for the commit gate.
- [x] Enforce the fast mechanical rules: no `.ps1`, no Java/Python/
      Gradle, UTF-8/LF, 400 lines, 80 characters, cache under 2 GB, no
      secrets, Apache header, and spec sections.
- [x] Add shell and Go function-length checks.
- [ ] Add C++ and TypeScript function-length checks.
- [ ] Enforce the 18-skill gate and the signed receipt.
- [ ] Enforce the C++ safety profile: clang-tidy, sanitizers, fuzzing,
      MC/DC, and no Go fallback.
- [ ] Run the core reviews and one independent adversarial reviewer.
- [x] Commit and push.

Done when: a bad file cannot be committed, and a good file is checked
by the gate.

## [ ] Baby Step 5 - Specs, one at a time

Goal: one clean spec set, written in order, one spec per step.

- [ ] `specs/01-architecture.md`
- [ ] `specs/02-data-and-connectors.md`
- [ ] `specs/03-corpus-and-index.md`
- [ ] `specs/04-discovery-and-gates.md`
- [ ] `specs/05-ledger-and-brief.md`
- [ ] `specs/06-learning-and-ranking.md`
- [ ] `specs/07-plugins.md`
- [ ] `specs/08-ui-and-api.md`
- [ ] `specs/09-operations.md`
- [ ] `specs/10-install-and-lifecycle.md`
- [ ] Contracts, ADRs, and traceability after the specs.

Every spec has test cases, edge cases, BDD scenarios, clean-room
notes, requirement IDs, and no open questions. One spec per step.

Done when: all 11 specs exist, with no duplicates, overlaps,
contradictions, or open questions.

## [ ] Baby Step 6 - Build the installed web app

Goal: a working product, one vertical slice at a time.

- [ ] Build the Windows installer and the Linux packages.
- [ ] Build the Go host, Gin API, and MCP server.
- [ ] Build the nine modules behind small Go interfaces.
- [ ] Build the C++23/CUDA hot paths with the full safety profile.
- [ ] Connect `xgboost.dll` or `.so` with `tree_method="hist"`.
- [ ] Add NATS JetStream and on-demand Temporal.
- [ ] Add PostgreSQL 19 with AGE and pgvector.
- [ ] Build the one Angular 22 console.
- [ ] Build the Claude plugin: blueprint, master prompt, check skills.
- [ ] Build the WordPress plugin and pass Plugin Check.
- [ ] Build the XenForo add-on.
- [ ] Ship each slice only when all gates pass.

Done when: install, start, stop, update, uninstall, and the full
workflow work on Windows and Linux.

## [ ] Baby Step 7 - Full audit and cleanup

Goal: prove a fresh install works before deleting anything.

- [ ] Fresh install on Windows and Linux.
- [ ] Start, stop, update, and uninstall preserve the vault.
- [ ] Full test suite and 18-skill gate pass.
- [ ] Cache audit proves under 2 GB and the 7-day prune works.
- [ ] Memory and VRAM stay inside the 8 GB and 3.8 GB caps.
- [ ] GitHub has every commit and tag.
- [ ] Only then delete `../_merge_sources/` and the old repos.

Done when: a fresh install works on both systems and the old repos are
safe to delete.

## Current status

- Done: Baby Steps 1, 2, and 3.
- Next: Baby Step 4, gates first.
- Waiting for: your `NEXT`.
- License: Apache-2.0.
- Platforms: Windows 11 x64 and Ubuntu 24.04/Debian 12 x64.
- Product shape: local web app with installer, tray, start, stop.
- Modules: nine.
- Plugins: Claude, WordPress, XenForo.

## The laws in one line each

1. Plain English, with a short everyday example.
2. Bash only. No PowerShell, no `.ps1`, no `pwsh`.
3. Code 400/60/80. Markdown docs are unlimited.
4. Apache-2.0 everywhere.
5. C++ for every hot path, no Go fallback. MISRA, NASA, Google, and
   DO-178C-aligned.
6. No Python, no Java, no Gradle, no containers. PHP only in the two
   CMS plugins.
7. One `main` branch, trunk-based, advisory PRs only.
8. 16 GB RAM, 8 GB app cap, 6 GB VRAM, 45 GB disk.
9. Cache under 2 GB, 7-day prune, vault outside Git.
10. Go host + Gin + MCP, C++23/CUDA, XGBoost, NATS, Temporal,
    PostgreSQL 19 + AGE + pgvector, Angular 22, ECharts.
11. Three plugins: Claude, WordPress, XenForo.
12. Human publishes. The engine only places human-approved links.
