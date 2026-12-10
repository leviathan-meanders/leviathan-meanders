# Hard-block matrix

This page lists the rules that hard-block in both source repositories,
Meanders and Leviathan. A rule that blocks in only one repo is marked
with its source and is not part of the intersection.

Status: `gate` means the local gate enforces it today. `push` means
Tier 2 at push. `nightly` means the heavy GitHub job. `ci` means a
GitHub Actions workflow. `later` means the rule is specified and the
code does not exist yet. `policy` means an owner or remote branch
protection rule, not a local machine check. `hook` means a local Git
hook. `n/a` means the rule does not apply to this repository.

| Rule | Meanders | Leviathan | Ours | Status |
|---|---|---|---|---|
| 100% tests pass | yes | yes | yes | push |
| No skipped or disabled tests | yes | yes | yes | gate |
| Coverage at least 95% | yes | yes | yes | push |
| Mutation at least 95% | 90% | 95% | 95% | nightly |
| Zero warnings | yes | yes | `go vet` | push |
| Zero suppressions | yes | yes | yes | gate |
| No secrets or private domains | yes | yes | yes | gate |
| Apache-2.0 license and headers | yes | yes | yes | gate |
| Dependency license whitelist | yes | yes | planned | later |
| SBOM | yes | yes | planned | later |
| Known-vulnerability scan | yes | yes | `govulncheck` | ci |
| Code security scan | yes | yes | CodeQL | ci |
| Benchmarks on hot paths | yes | yes | matcher only | nightly |
| One branch, no force-push | yes | yes | yes | policy |
| No hook bypass | yes | yes | yes | policy |
| Deterministic builds | yes | yes | planned | later |
| Rust safety evidence (clippy, deny, audit, fuzz, mutants, Miri) | no | no | planned | later |
| CUDA compute-sanitizer and MC/DC | no | yes | planned, local GPU | later |
| WSL banned; children run with `"$BASH"` | not covered | not covered | gate.sh, tier2.sh, ci-check.sh refuse WSL (ADR-0010) | gate (token scan: later) |
| One cache root, 4 GB, 7-day prune | no cap found | 2 GB | 4,000,000,000 bytes | gate (one-root check: later) |
| Build and test outputs inside the cache budget; whole-unit prune; 80% warning | not covered | not covered | ADR-0003 items 9 to 16 | later (4b) |
| No shipped crate with hidden C, C++, or assembly | not covered | not covered | ADR-0011, `cargo deny` bans | later (engine) |
| Pinned build tools (Buck2, lefthook, GoReleaser) | no | no | planned | later |
| Reproducible release | yes | yes | planned | later |
| Open P0/P1 issues block | yes | no | no | n/a |
| Heavy-run failure blocks all | yes | no | yes (red-`main` freeze, ADR-0009) | later |
| Java/Gradle toolchain | no | yes | no | n/a |
| Dagger or container pipeline | yes | no | no (ADR-0007) | n/a |

## Notes

- Mutation: Meanders uses 90%, Leviathan 95%. The stricter 95% wins for
  the intersection. Gremlins enforces it for Go; cargo-mutants for Rust
  (ADR-0001). CUDA uses compute-sanitizer, kernel tests, and MC/DC
  because no mutation tool instruments device code. There is no C++
  CPU code to mutate.
- The open-issue block is Meanders-only, so it is not in the
  intersection. The heavy-run block was Meanders-only too, but the owner
  adopted it on 2026-12-10 as the red-`main` freeze (ADR-0009). GitHub
  issues are still our review ledger.
- Deterministic builds, SBOM, and the dependency whitelist become hard
  blocks when the release pipeline lands. They are listed here so they
  are not forgotten.
- The cache cap was 2 GB in Leviathan. The owner raised it to 4 GB with
  one root for every tool (ADR-0003). It is a decision, not a lowered
  gate: the old 2 GB covered one tool, the new 4 GB covers all of them.
- A rule is not lowered to match the weaker source. The stricter value
  wins when both repos hard-block the same rule.
