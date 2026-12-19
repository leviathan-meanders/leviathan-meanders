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
      Google C++ Style, and DO-178C-aligned verification. (Superseded
      on 2026-12-10 by ADR-0001: Rust on the CPU, C++23 for CUDA only.)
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
- [x] Build `.githooks/pre-commit` with a GNU `timeout` guard.
- [x] Build `scripts/gate.sh` as the one gate entry point.
- [x] Build the Go gate: raw index, modes, file types, sizes, cache,
      secrets, deny-list, spec headings, and one-spec rule.
- [x] Add Go tests for every gate check.
- [x] Enforce the 18-skill gate and the signed receipt (slice A2).

### [x] Baby Step 4a - Record the owner reversal

- [x] ADR-0001: Rust owns CPU hot paths; C++23 owns CUDA only.
- [x] ADR-0002: Buck2 is the top-level build graph (owner reversal).
- [x] ADR-0003: one cache root, 4 GB, 7-day prune.
- [x] ADR-0004: the Claude writer plugin is the writer cockpit.
- [x] ADR-0005: lefthook replaces `.githooks/`.
- [x] ADR-0006: GoReleaser packages releases under Buck2.
- [x] ADR-0007: Dagger stays banned.
- [x] ADR-0008: README badges may name the public repository
      (amended 2026-12-15: Scorecard badge removed; ADR-0022).
- [x] ADR-0009: heavy tests on GitHub; a red `main` freezes work
  (amended by ADR-0018; the freeze is restored by ADR-0019).
- [x] ADR-0010: WSL is banned; scripts run children with `"$BASH"`.
- [x] ADR-0011: the Rust engine stack (Tantivy, Candle, Tract safety
  net, XGBoost served in Rust).
- [x] ADR-0018: move fast, release hard (amends ADR-0009).
- [x] Update the rulebooks, `specs/00-gates.md`, the skills, and docs.
- [x] Set the gate cache cap to 4,000,000,000 bytes.
- [x] Record the plugin workflow: the app ships the plugin; Windsor
  and DataForSEO stay Claude connectors; the app has its own Go
  connectors for Search Console, GA4, and Bing (specs 02, 23, 25, 28).
- [x] Run the review, sign, commit, and push.

### [ ] Baby Step 4b - Finish the gate under the new rules

- [x] Fix the nightly mutation run that hung (issue #16).
- [x] OpenSSF Scorecard decisions (ADR-0022, owner 2026-12-15): keep
      direct push; basic branch protection on main (block force-push
      and deletion only); Dependabot pull requests as untrusted input;
      SECURITY.md; Go fuzz targets; remove only the Scorecard badge;
      target about 8.3.
- [x] Reviewers start in two waves (14 canaries since 2026-12-16: the 6
      core canaries plus the eight added canaries: four on 2026-12-15, then
      `spec-depth-review` and the three quality canaries
      (`consistency-review`, `worked-example-review`,
      `unfinished-work-review`) on 2026-12-16; then the needed subset of the
      other 32; 46 reviewers in all across 52 skills, with strong
      vs fast model routing); reviewers only read and run no tests.
- [x] Record ADR-0018 (move fast, release hard) in the rulebooks,
      spec 00, and the docs; the checks it adds are the open items
      below.
- [x] Record ADR-0019 (heavy tests on every push; a red `main`
      freezes work again) and switch on the push trigger of
      `heavy.yml`.
- [x] The freeze check in the commit check, repeated in the push
      check: read the GitHub state before each commit and push, refuse
      a commit on top of an unpushed one, and refuse every commit except a
      fix while `main` is red (spec 00 §3.9.1, TC-102, TC-162 to
      TC-164). Built as the `commit-msg` and `pre-push` hooks around
      `lm-gate freeze`.
- [x] One-cache-root check, home-write unit audit (`TestCacheAuditNoHomeWrites`), and prune tests (the automated Tier 3 CI cache audit remains planned per spec 00 §3.4 and `docs/adr/0003-one-cache-root-4gb-7-day-prune.md`).
- [x] Buck2, lefthook, and GoReleaser pin checks; local-only checks.
- [x] Move `.githooks/` to `lefthook.yml` and `scripts/hooks/` (Brick E1,
      ADR-0005: four hooks `pre-commit`, `commit-msg`, `post-commit`,
      and `pre-push`; `LM_HOOK_ARG*` env handoff; `no_auto_install: true`;
      fail-closed `stubs.sh`; `core.hooksPath` ban outside
      `scripts/hooks/install.sh`; read-only `.cache/tools/` unit survival).
- [x] Claude plugin pin list; plugin hooks blocked unless pinned.
- [x] README-only slug check.
- [x] Move Go Tier 3 heavy checks (`gremlins` mutation, race, fuzz,
      integration, benchmarks) and Playwright E2E to nightly and
      demand/release runs (`heavy.yml`), codify Rust `cargo-mutants`
      and TypeScript `@stryker-mutator/core` (95%) for when
      `engine_rust/` and `ui/` exist, fix `ci.yml` Windows 600s timeout
      (race moved to `heavy.yml`), update `lm-gate freeze` to check the
      latest heavy run on `main`, and adopt the harness's active subagent
      cap (8 active at once today, 32 when supported; never more than 32)
      for parallel disjoint workers (only single-file or tightly coupled
      changes run sequentially) plus `Baby Step 5b` v1 GitHub Issues
      (ADR-0020).
- [x] Heavy runs test the whole repo nightly and on demand/release;
      one issue per failed heavy job, reopened on repeat (spec 00
      §3.9.3, ADR-0020).
- [ ] The release gate reads a nightly or hand-started heavy run on
      the release commit, never a push run (spec 00 §3.9.2, E-109;
      with `lm-gate release`).
- [x] Reopen a heavy issue only from a run whose commit contains the
      fix (spec 00 E-88).
- The untrusted-input review procedure (spec 00 §3.2.1, ADR-0021,
  `docs/runbooks/untrusted-input.md`), in three slices:
  - [x] Slice 1: `lm-gate check --no-compile` reads a candidate from
        Git objects in a bare scratch repository and runs only the
        mechanical, pin, deny-list, and untrusted checks; a fork may
        never change a gate-pinned path; `security-review` and
        `adversarial-review` gain the untrusted-pack brief (Brick E2b,
        L-046).
  - [x] Fast gate (owner request 2026-12-14): test shards, the signed
        Tier 2 stamp, and domain-scoped reviewers with per-reviewer
        paths (gate A1A7, spec 00 §3.1.1 and §3.2, L-052).
  - [ ] Slice 2: the fork pull request steps (`fetch-pr`,
        `ci-evidence`, `pack`, `adopt`, `close-note`, `clean`). Until
        it lands, fork pull requests are closed with a note.
  - [ ] Slice 3: the dependency path (`fetch-dep`, the hand-started
        GitHub `dep-probe` job, `CheckDeps`, and the vault
        `policy/dep-pins.txt`); Lean dependencies are pinned by hand.
        Until it lands, new third-party dependencies are refused.
- [ ] The release gate, `lm-gate release`, before GoReleaser: every
      check green on the exact commit, no open `ci-failure` issue,
      a passing latest heavy run on `main` (and a full nightly or
      hand-started run on the exact commit, spec 00 §3.9.2).
- [x] Commits and pushes use the Medium path-scoped profile (gate A1A9)
      across 52 skills (`6` builders and `46` reviewers in all: `14`
      canaries plus the needed subset of the other `32`; the canaries are
      the `6` core canaries, the four added 2026-12-15, and
      `spec-depth-review` and the three quality canaries added
      2026-12-16; the 24 domain reviewers
      include `wordpress-connector-review`); releases
      and fail-closed paths require a PASS from all 52 skills (44 before
      the four canaries added 2026-12-15; 48 before `spec-depth-review`
      and 49 before the three quality canaries, both added 2026-12-16), plus `misra-safety-rules/review` for CUDA code,
      a changed link or submodule, a doubtful path, or an unknown change
      (owner, 2026-12-13; spec 00 §3.2). The receipt carries a signed
      record for each, and a receipt-format baseline keeps older receipts
      valid (§3.3). The release check itself is still planned with
      `lm-gate release`.
- [x] The Tier 2 script (`scripts/tier2.sh`) exports and labels the
      frozen `TREE`, supports `--full` and `--ref REF`, takes a
      docs-only fast path without `--full` and without writing a stamp,
      refuses hidden index flags (index mode only) and mid-run `TREE` changes, and ignores
      unrelated dirty or untracked worktree files (spec 00 §3.1.1,
      §3.2, TC-140).
- [x] Heavy scripts refuse to start on the developer PC (CUDA
      excepted): `heavy-go.sh`, `heavy-report.sh`, `heavy-bench.sh`,
      `heavy-fuzz.sh`, `heavy-repro.sh`, `heavy-mutate.sh`,
      `heavy-scan.sh`, `heavy-diff.sh`, and `heavy-hookmut.sh` refuse
      now; a new heavy script must do the same.
- [x] Tier 2 parallelization in `internal/gate` (`t.Parallel()` +
      per-root `sync.Map` `vaultOverrides` in `internal/gate/text.go`
      and `sync.Once` fixture template caching in
      `internal/gate/tpl_cache_test.go`) to keep push CI fast on Windows
      and Linux.
- [x] Live `3m`/`6m`/`10m` subagent watchdog (`schedule`, `180s`
      timer, 3m nudge, 6m kill+respawn+`stalled` issue, 10m owner
      escalation; `docs/agent-watchdog.md`), `read_file`-only reviewer
      rule (no `run_command`, avoiding issue `#19` shell-quoting stalls),
      and the harness's active-subagent-cap multi-agent workflow (8 active
      today, 32 when supported; never more than 32; `AGENTS.md`,
      `ADR-0020`, `specs/00-gates.md` `REQ-00-002`).
- [x] Owner orders of 2026-12-15 (L-053): up to 16 parallel agents
      (raised to a 32 target on 2026-12-16, then lowered to the
      harness's active subagent cap of 8 active today; 32 when the
      harness supports 32; owner, 2026-12-16) whose test runs share the
      cores
      (a hand rule for now); multi-agent
      work runs through a workflow; the `3m`/`6m`/`10m` watchdog covers
      every background task; agents never cancel a heavy run;
      `scripts/watch-run.sh` (hard and idle limits, whole-tree stop,
      spec 00 REQ-00-134, E-143, TC-229); ADR-0020 amendment; executed
      test stand-ins in `internal/gate/` switched to `#!/bin/bash`.
- [x] Wire `scripts/watch-run.sh` into `scripts/hooks/pre-push.sh`
      (completed under ADR-0024 C4, L-053).
- [ ] Wire `scripts/watch-run.sh` into the long workflow steps (L-053).
- [ ] A machine check that shares the cores between the agents' test
      runs: the `lm-coord` test lock and core share exist (spec 00
      §3.14, TC-236), but agents take the lock themselves; the full
      test scripts should refuse to run without it (L-053, L-060).
- [x] `lm-coord`, the local agent board (A2A 1.0 and MCP, loopback
      only, bearer token in the vault): OpenCode, Gemini, Codex, a
      DeepSeek harness, and Claude share claims; each outside agent
      works in its own clone (`scripts/coord-clone.sh`) and commits
      its own work under the commit and test locks (owner
      decision 2026-12-15; spec 00 §3.14, REQ-00-137 to REQ-00-140;
      ADR-0020 amendment 2; L-060).
- [x] Lean proof-honesty rule (spec 00 §3.5.4 Claims row, REQ-00-135,
      TC-231 by review) and the ideas list in `docs/ideas/` (L-055,
      L-056).
- [ ] Lean axiom-list machine check (TC-230, REQ-00-135), added with
      `proofs/` (L-055).
- [x] Gate Git calls stopped by their time limit fail closed with a
      named message, never read as an answer; limit 60 s per call and
      100 s for a batch read (spec 00 §3.11, REQ-00-136, E-145,
      TC-232, issue #23, L-058).
- [x] Hardened path/segment skill scoping (`internal/gate/skill_scope.go`)
      and XenForo PHP 8.3+ review rules (`xenforo-connector-review`).
- [x] Flaky-test hunt (`scripts/heavy-go.sh flaky`, `-shuffle=on
      -count=3`) and reproducible build check (`scripts/heavy-repro.sh`
      in `.github/workflows/heavy.yml`).
- [x] SHA-256 bare-remote hook end-to-end tests
      (`internal/gate/hook_bare_e2e_test.go`) running in Tier 2 / CI.
- [ ] Rust training step: write ADR-0012 (planned; the 4 GB VRAM cap
      and Python ban are in the rulebooks, while `docs/adr/0012-*.md`
      is not yet committed) as automatic training in
      Rust (Candle, linfa, the XGBoost C API, a Rust TPE tuner), with a
      dated exception that lets training only use Candle's CUDA
      features, and raise the VRAM soft cap from 3.8 GB to 4 GB in the
      three rulebooks. Owner, 2026-12-15: "all rust + candle cuda for
      training, also change the 3.8 vram to 4 gb vram, ban python".
      This replaces the 2026-12-10 Python worker plan; the vault
      draft's non-Python decisions carry over.
- [ ] Rust fast evidence, MISRA, and Lean checks, fail closed when
      `engine_rust/`, `engine_cuda/`, or `proofs/` first appears.
- [ ] Rust, CUDA, and TypeScript function-length checks.
- [ ] Close issues #1 to #13 with commits and passing tests.
- [ ] Windows hard stops end native child processes too (a Job
      Object supervisor), before `engine_rust/`, `engine_cuda/`, or
      `proofs/` first appears (spec 00 §3.1).
- [x] Owner: align the `adversarial-review` skill's input line with
      spec 00 §3.2 (the fast-check results and tree hash are machine
      evidence it also gets); the owner approved the skill edit on
      2026-12-11, so the skill now reads the review pack, never the
      live Git index.
- [ ] Measure benchmark noise across heavy runs before the guard
      can block a release; compare with the last green heavy-run
      commit, not only the parent.
- [ ] Pin pnpm and Playwright, and verify browser downloads, before
      the e2e job runs.
- [ ] Skills step: add the `build-cache-budget` skill (ADR-0003 item
      17) and update AGENTS 11.1, spec 00 3.2, REQ-00-024..026, the
      receipt skill list, and the reviewer list together.

### [ ] Baby Step 4c - Source inventories

Goal: account for every old file, not copy it.

The old repos hold far more than the 29 new specs. Leviathan has 14
spec files and 18 skills. Meanders has 341 Markdown files under `docs/`
(112 ADRs and 36+ files under `docs/spec/`, plus reference docs) and 31
skills. The new spec set is a replacement set, not a copy set. Every old
file gets exactly one disposition here: mapped to one new owner,
superseded, or rejected with the reason. The old repos stay read-only
data.

- [ ] `docs/merge-inventory.md`: every old spec, ADR, method doc,
      test, fixture, contract, and skill mapped or superseded. Each row names
      the new owner (a spec or an ADR), or says "superseded" or
      "rejected" and why. No old text is copied word for word. The
      inventory also names every old gate and heavy check, so 4d can
      import each one.
- [ ] `docs/plugin-inventory.md`: every writer zip file mapped or
      rejected.

Done when: every old file and old gate has one disposition, a bad file
cannot be committed, and a good file is checked by the gate.

### [ ] Baby Step 4d - Import the old gates and heavy checks

Goal: every old gate and heavy check that still applies becomes a hard
block at its tier (commit, push, heavy, or release). No imported gate
is advisory.

The old gate rules are spread across Leviathan
`specs/11-enterprise-verification-infer-jittest-and-gates.md` and
`specs/12-enterprise-verification-infer-jittest-and-gates.md`,
Meanders `docs/spec/15-quality-gates.md`, and the gate ADRs (for
example 0049, 0069, 0085, 0098, 0100, and 0104). The next step starts
here. The old repos are read data only; no text is copied word for
word. Every new tool is pinned by version and SHA-256. A new
third-party Go dependency waits for slice 3 of the untrusted-input
procedure (spec 00 §3.2.1).

- [x] Write the spec 00 rows first: one requirement ID, test case, and
      edge case per imported gate; name the tier that runs it and what
      it blocks. Built in 4d as REQ-00-142 to REQ-00-158 with TC-244
      to TC-258 and E-158 to E-169.
- [ ] Classify every old gate: still applies, superseded, or rejected
      (dead tech or replaced by a new rule). Nothing is silently
      dropped. Planned for 4d in `docs/gate-import-register.md` (not
      yet committed to the repo tree; target disposition counts: 23
      built, 2 built plus planned, 4 planned, 10 superseded, 11
      rejected).
- [x] Bring the old heavy checks that apply now (built parts):
      a coverage floor; mutation diff mode and a Bash hook-mutation
      harness (`scripts/heavy-hookmut.sh`, `scripts/hookmut.map`,
      `heavy-scans.yml` `hookmut`); security scans (gitleaks,
      govulncheck, osv-scanner, CodeQL); SBOM, licences, and
      a reproducible build (`scripts/heavy-repro.sh` for the gate,
      full release packaging planned); a flaky-test hunt (shuffle and
      count); differential base-vs-candidate runs
      (`scripts/heavy-diff.sh`); and hook end-to-end tests with a bare
      remote. Still planned: Rust `proptest` and TypeScript
      `fast-check` property tests (Go uses stdlib `testing.F` with no
      new module, matching `specs/00-gates.md`), `benchstat` compare
      (needs a tool pin), PHP tests and Infection, synthetic corpus
      check, and the row 4 cross-spec trace parts.
- [ ] Give every imported gate one tier, and write it in the
      inventory and in spec 00 (spec 00 rows landed; inventory file
      planned for 4c/4d):
      - Tier 0: a review-process rule the gate cannot observe; the
      signed receipt records it.
      - Tier 1: the commit check, fast, on this PC (minutes).
      - Tier 2: the push check, tests and coverage (seconds today).
      - Tier 3: the heavy GitHub jobs (mutation, fuzz, race,
      benchmarks, security scans; tens of minutes).
      - Release: every tier green on the exact commit, no open
      `ci-failure` issue, and a full nightly or hand-started heavy
      run on that commit; a push run does not count.
      Each gate names its tier, its time limit, and the machine it runs
      on. Fast gates stay at commit; slow evidence runs at Tier 3 and
      is checked again at release. No gate is moved to a cheaper tier
      to make it pass.
- [x] Implement each live gate as a hard block at its named tier. A
      failed, missing, skipped, or cancelled check fails closed.
      Built in 4d: commit checks, push checks, heavy scans, and the
      release settings check.
- [x] Every imported gate has a regression test that fails when the
      gate is removed, and a receipt record where a review rule
      applies. Built in 4d; planned rows name the test to add.
- [x] Update spec 00, the rulebooks, the manual, and ROADMAP in the
      same step, so no file claims a gate is planned once it blocks.
      Built in 4d for the rows above; planned rows stay marked planned.

Owner decisions on 2026-12-15 and 2026-12-16 that change this plan:

- OS key store skipped: the vault key stays in the vault with an
  owner-only file check (ADR-0021). No OS store work remains.
- Basic branch protection on `main` is ON to block force-push and
  deletion (checked by `lm-gate github-settings`), and private
  vulnerability reporting is enabled by the owner on GitHub
  (ADR-0022; row 30 of planned `docs/gate-import-register.md`).
- Auto release upload: after `lm-gate release` passes on the exact
  commit, boxed files upload to GitHub Releases with `gh release`
  (ADR-0006 amendment). Spec 28 owns the step.
- CUDA embedding kernel in v1: our own `engine_cuda` embedding kernel
  ships, never Candle CUDA (owner 2026-12-15). Specs 01, 05, and 08
  own it.
- Build every deduped arXiv and register idea: specs 01 to 28 build
  the families in `docs/ideas/arxiv/` (planned) and the rows in
  `docs/idea-register.md` (planned) that are not rejected or banned.

Done when: every old gate has a disposition and a tier, every live
gate hard-blocks at its tier (commit, push, heavy, or release), and a
test proves each block.

## [ ] Baby Step 5 - Specs, one at a time

Goal: one clean spec set that replaces the old one, written in order,
one spec per step.

The 29 new specs replace the hundreds of old files; they do not copy
them. Each value has one owning spec. Old files are cited through
`docs/merge-inventory.md`, never restated.

- [ ] `specs/01-architecture.md`, including the items spec 00
      delegates to it (see `docs/spec-rewrite-plan.md` row 01). Before
      `engine_rust/`, `engine_cuda/`, or `proofs/` first appears: pin
      every tool of the spec 00 §3.4 Build pins row (REQ-00-088) that
      has no pin yet, and decide how the nightly toolchain that Miri
      needs is pinned.
- [ ] `specs/02-data-and-connectors.md`
- [ ] `specs/03-clean-room-and-patents.md`
- [ ] `specs/04-performance-and-memory.md`
- [ ] `specs/05-gpu-and-cuda.md`, including the item spec 00 delegates
      to it (see `docs/spec-rewrite-plan.md` row 05). Before
      `engine_cuda/` first appears: give the local CUDA run its hard
      stop (spec 00 E-93).
- [ ] `specs/06-jobs-and-resource-guard.md`
- [ ] `specs/07-corpus-ingest.md`
- [ ] `specs/08-nlp-and-embeddings.md`
- [ ] `specs/09-search-and-retrieval.md`
- [ ] `specs/10-link-graph-and-pagerank.md`
- [ ] `specs/11-graph-structure-analytics.md`
- [ ] `specs/12-topics-and-clustering.md`
- [ ] `specs/13-telemetry-statistics.md`
- [ ] `specs/14-spam-and-quality.md`
- [ ] `specs/15-duplicates-and-cannibalization.md`
- [ ] `specs/16-discovery-and-opportunities.md`
- [ ] `specs/17-link-recommendation-and-placement.md`
- [ ] `specs/18-ledger-and-brief.md`
- [ ] `specs/19-features-and-labels.md`
- [ ] `specs/20-learned-models-and-ranking.md`
- [ ] `specs/21-evaluation-and-autotuner.md`
- [ ] `specs/22-outcome-experiments.md`
- [ ] `specs/23-api-mcp-cli.md`
- [ ] `specs/24-ui-console.md`
- [ ] `specs/25-claude-plugin.md`
- [ ] `specs/26-cms-plugins.md`
- [ ] `specs/27-operations.md`
- [ ] `specs/28-install-and-lifecycle.md`, including the release
      packaging steps; packaging and `lm-gate release --after` are built
      after it is approved (spec 00 §3.9.2)
- [ ] Contracts, ADRs, and traceability after the specs.

Every spec has test cases, edge cases, BDD scenarios, clean-room
notes, requirement IDs, and no open questions. One spec per step.

Done when: all 29 specs exist, with no duplicates, overlaps,
contradictions, or open questions.

## [ ] Baby Step 5b - Decompose v1 build into GitHub Issues

Goal: turn every version-1 build baby step from start to finish into an
ordered, dependency-linked GitHub Issues backlog before writing v1 code.

- [ ] Break Specs `01` through `28` (all nine Go modules, Rust CPU hot
      paths, CUDA C++23 kernels, Lean proofs, Angular UI, Windows/Linux
      installer, Claude plugin, WordPress plugin, XenForo add-on) into
      small, single-slice GitHub Issues labelled `v1-build` (never
      `ci-failure`, so they do not trigger the freeze; ADR-0020).
- [ ] Give each issue its `REQ-*` IDs, disjoint file/folder lease (so
      up to the harness's active subagent cap can build in parallel:
      8 active agents today, 32 when the harness supports 32; owner,
      2026-12-16), test
      cases, and definition of done.
- [ ] Land each completed issue in order with `Fixes #N` and tests.

Done when: every v1 build step exists as a traced `v1-build` GitHub
Issue ready for parallel disjoint execution in Baby Step 6.

## [ ] Baby Step 6 - Build the installed web app

Goal: a working product, one vertical slice at a time.

- [ ] Build the Windows installer and the Linux packages.
- [ ] Build the Go host, Gin API, and MCP server.
- [ ] Build the nine modules behind small Go interfaces.
- [ ] Build the Rust hot paths and the C++23 CUDA kernels with their
      safety profiles, under the Buck2 graph.
- [ ] Build the engine stack from ADR-0011: Tantivy with a Rust BM25F,
      rustworkx-core graphs, Candle inference, the Tract safety net,
      and a Rust XGBoost evaluator with Rust TreeSHAP.
- [ ] Train XGBoost offline with `tree_method="hist"` (ADR-0011 E3).
- [ ] Add NATS JetStream and on-demand Temporal.
- [ ] Add PostgreSQL 19 with AGE and pgvector.
- [ ] Build the one Angular 22 console.
- [ ] Build the Claude plugin: blueprint, master prompt, check skills.
- [ ] Build the WordPress plugin and pass Plugin Check.
- [ ] Build the XenForo add-on.
- [ ] Rust training step 2: build the Rust training job (Candle,
      linfa, the XGBoost C API, a Rust TPE tuner) with no network and
      property tests; add the training review and model-promotion
      review skills. This replaces the old Python step 2 (owner,
      2026-12-15: Python stays banned).
- [ ] Ship each slice only when all gates pass.

Done when: install, start, stop, update, uninstall, and the full
workflow work on Windows and Linux.

## [ ] Baby Step 7 - Full audit and cleanup

Goal: prove a fresh install works before deleting anything.

- [ ] Fresh install on Windows and Linux.
- [ ] Start, stop, update, and uninstall preserve the vault.
- [ ] Full test suite and the skill gate (all 52 skills) pass.
- [ ] Cache audit proves one root under 4,000,000,000 bytes and the
      7-day prune works.
- [ ] Memory and VRAM stay inside the 8 GB and 4 GB caps.
- [ ] GitHub has every commit and tag.
- [ ] Only then delete `../_merge_sources/` and the old repos.

Done when: a fresh install works on both systems and the old repos are
safe to delete.

## Current status

- Done: Baby Steps 1, 2, 3, and 4a.
- Now: Baby Step 4b (gate), then 4c (inventories), then 4d (import and
  tier the old gates), then specs 01 to 28 (5), then 5b (v1 GitHub
  Issues), then build v1 (6) before deleting old repos (7).
- Old repos: read-only. Every old spec, ADR, test, and skill is mapped
  in Baby Step 4c; the 29 new specs replace that set, not copy it.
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
5. Rust for every CPU hot path, C++23 for CUDA only, no fallback.
   Rust: clippy, deny, audit, fuzz, mutants, Miri, Kani. Lean 4
   proofs. CUDA: MISRA, NASA, Google, and DO-178C-aligned.
6. No Python, no Java, no Gradle, no Bazel, no Dagger, no containers.
   PHP only in the two CMS plugins.
7. One `main` branch, trunk-based, advisory PRs only.
8. 16 GB RAM, 8 GB app cap, 6 GB VRAM, 45 GB disk.
9. One cache root, 4 GB, 7-day prune, vault outside Git.
   All Tier 3 heavy checks run nightly and at release (ADR-0020);
   a red `main` freezes work until the latest heavy run passes and no
   blocking `ci-failure` issue is open.
10. Go host + Gin + MCP, Rust engine, CUDA C++23, Buck2, lefthook,
    GoReleaser, XGBoost, NATS, Temporal, PostgreSQL 19 + AGE +
    pgvector, Angular 22, ECharts.
11. Three plugins: Claude, WordPress, XenForo.
12. Human publishes. The engine only places human-approved links.
