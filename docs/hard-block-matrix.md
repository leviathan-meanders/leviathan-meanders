# Hard-block matrix

This page lists the rules that hard-block in both source repositories,
Meanders and Leviathan. A rule that blocks in only one repo is marked
with its source and is not part of the intersection.

Status: `gate` means the local gate enforces it today. `push` means
Tier 2 at push. `nightly` means the full Tier 3 heavy GitHub job,
which runs nightly (`schedule`) and on demand/release (`workflow_dispatch`,
ADR-0020). `ci` means a GitHub Actions workflow.
`later` means the rule is specified and the
code does not exist yet. `policy` means an owner or remote branch
protection rule, not a local machine check. `hook` means a local Git
hook. `n/a` means the rule does not apply to this repository.

| Rule | Meanders | Leviathan | Ours | Status |
|---|---|---|---|---|
| 100% tests pass | yes | yes | yes (incl. Tier 2 parallel `internal/gate` tests, `scripts/tier2.sh` index-mode hidden-flag/`write-tree` guard (frozen export ignoring unrelated worktree edits), + SHA-256 bare-remote hook E2E `hook_bare_e2e_test.go`) | push |
| Flaky-test hunt (shuffle and count) | yes | yes | `scripts/heavy-go.sh flaky` (`heavy.yml`) | nightly |
| Bare-remote hook E2E (SHA-256) | no | yes | `hook_bare_e2e_test.go` | push |
| No skipped or disabled tests | yes | yes | yes | gate |
| Coverage at least 95% | yes | yes | yes | push |
| Mutation at least 95% | 90% | 95% | 95% | nightly |
| Zero warnings | yes | yes | `go vet` | push |
| Zero suppressions | yes | yes | yes | gate |
| No secrets or private domains | yes | yes | yes | gate |
| Apache-2.0 license and headers | yes | yes | yes | gate |
| Dependency license whitelist | yes | yes | Go allowed-licence check in `scripts/heavy-scan.sh sbom` (`heavy-scans.yml`); Rust/TypeScript licences and full release-gate blocking planned | nightly (Rust/TS, release gate: later) |
| SBOM | yes | yes | Go CycloneDX SBOM via `scripts/heavy-scan.sh sbom` (`heavy-scans.yml`); Rust/TypeScript SBOM and full release-gate blocking planned | nightly (Rust/TS, release gate: later) |
| Known-vulnerability scan | yes | yes | `govulncheck` (`security.yml`) and `osv-scanner` over lockfiles via `scripts/heavy-scan.sh vulns` (`heavy-scans.yml`) | ci, nightly |
| Code security scan | yes | yes | CodeQL | ci |
| Benchmarks on hot paths | yes | yes | matcher only | nightly (10% guard in full nightly/release runs) |
| One branch, no force-push | yes | yes | yes | policy |
| No hook bypass | yes | yes | yes (Lefthook runs the 4 hooks from `lefthook.yml` with `no_auto_install: true` and `LM_HOOK_ARG*` handoff, ADR-0005; strict reader, `skip`/`only`, second/local configs tracked or on disk, `.githooks/`, `LEFTHOOK*` switches, and `core.hooksPath` writes outside `scripts/hooks/install.sh` are refused at gate; fail-closed hook stubs check env + SHA-256; `--no-verify` by policy) | gate, hook / policy |
| Deterministic builds | yes | yes | `scripts/heavy-repro.sh` (`heavy.yml`) | nightly |
| Rust safety evidence (clippy, deny, audit, fuzz, mutants, Miri, Kani) | no | no | planned: fast checks at commit, heavy checks nightly and at release (ADR-0018, ADR-0020) | later |
| MISRA C++:2023 (rule-mapped clang-tidy profile plus the misra-safety-rules review) | no | yes | planned: every commit that changes CUDA code, a changed link or submodule, a doubtful path, or an unknown change (ADR-0018) | later |
| Lean 4 proofs build with no gaps | no | no | planned: commit and release (ADR-0018) | later |
| Official release needs every test, skill, and proof green | no | no | planned: `lm-gate release` before GoReleaser (4b), after a full nightly or hand-started run on the exact commit; packaging after spec 28 (ADR-0018) | later |
| CUDA compute-sanitizer and MC/DC | no | yes | planned, local GPU | later |
| WSL banned; children run with `"$BASH"` | not covered | not covered | gate.sh, tier2.sh, ci-check.sh refuse WSL (ADR-0010) | gate (token scan: later) |
| One cache root, 4 GB, 7-day prune | no cap found | 2 GB | 4,000,000,000 bytes | gate |
| Build and test outputs inside the cache budget; whole-unit prune; 80% warning | not covered | not covered | ADR-0003 items 9 to 16 (Tier 1 checks incl. stray `target`/`dist`/`engine_rust/target`/`ui/dist` + `TMPDIR`/`GOTMPDIR` + home-write unit audit; Tier 3 CI audit and installed cache later) | gate (Tier 3 CI audit: later) |
| No shipped crate with hidden C, C++, or assembly | not covered | not covered | ADR-0011, `cargo deny` bans | later (engine) |
| Pinned build tools (spec 00 §3.4 Build pins row) | no | no | yes (Buck2/lefthook/GoReleaser pins, unpinned download, local-only, hook-bypass, and GoReleaser packaging-only checks incl. explicit `release.disable: true`; Lefthook binary SHA-256 checked on install and every hook run with read-only `chmod 0555` unit survival) | gate, hook (Lefthook) |
| Reproducible release | yes | yes | planned | later |
| Open P0/P1 issues block | yes | no | no | n/a |
| Heavy-run failure blocks all | yes | no | freezes every commit except its fix until `main` is green (latest nightly/manual heavy run passed + no blocking issue), and blocks releases (ADR-0020); built in 4b as the commit-msg and pre-push hooks | hook (release gate: later) |
| Java/Gradle toolchain | no | yes | no | n/a |
| Dagger or container pipeline | yes | no | no (ADR-0007) | n/a |

## Notes

- Mutation: Meanders uses 90%, Leviathan 95%. The stricter 95% wins for
  the intersection. `gremlins` enforces it for Go; `cargo-mutants`
  for Rust (ADR-0001); `@stryker-mutator/core` (Stryker) for
  TypeScript once `ui/` exists (ADR-0020). CUDA uses compute-sanitizer,
  kernel tests, and MC/DC because no mutation tool instruments device
  code. There is no C++ CPU code to mutate.
- The open-issue block is Meanders-only, so it is not in the
  intersection. The heavy-run block was Meanders-only too, but the owner
  adopted it on 2026-12-10 as the red-`main` freeze (ADR-0009), then
  narrowed it the same day to a release block (ADR-0018), and
  restored the freeze on 2026-12-11 (ADR-0019), and updated on
  2026-12-13 (ADR-0020) to run all Tier 3 heavy tests nightly and at
  release while keeping the freeze on the latest heavy run on `main`.
  GitHub issues are still our review ledger.
- Deterministic builds of `cmd/lm-gate` are enforced nightly and at
  release by `scripts/heavy-repro.sh` in `heavy.yml`. Go CycloneDX SBOM
  generation and allowed-licence checking (`scripts/heavy-scan.sh sbom`)
  and `osv-scanner` lockfile vulnerability scans
  (`scripts/heavy-scan.sh vulns`) run nightly in `heavy-scans.yml`.
  Rust and TypeScript SBOM and licence checks, full reproducible
  release packaging, and full release-gate blocking (`lm-gate release`)
  remain planned and become hard blocks when those components and the
  release pipeline land. They are listed here so they are not forgotten.
- The cache cap was 2 GB in Leviathan. The owner raised it to 4 GB with
  one root for every tool (ADR-0003). It is a decision, not a lowered
  gate: the old 2 GB covered one tool, the new 4 GB covers all of them.
- A rule is not lowered to match the weaker source. The stricter value
  wins when both repos hard-block the same rule.
