# Leviathan Meanders

[![Push checks](https://github.com/thulaen/leviathan-meanders/actions/workflows/push-checks.yml/badge.svg?branch=main)](https://github.com/thulaen/leviathan-meanders/actions/workflows/push-checks.yml)
[![Heavy tests](https://github.com/thulaen/leviathan-meanders/actions/workflows/heavy.yml/badge.svg?branch=main)](https://github.com/thulaen/leviathan-meanders/actions/workflows/heavy.yml)
[![Open CI failures](https://img.shields.io/github/issues/thulaen/leviathan-meanders/ci-failure?label=ci%20failures)](https://github.com/thulaen/leviathan-meanders/issues?q=is%3Aissue+is%3Aopen+label%3Aci-failure)
[![Latest release](https://img.shields.io/github/v/release/thulaen/leviathan-meanders?include_prereleases&sort=semver)](https://github.com/thulaen/leviathan-meanders/releases)
[![Last commit](https://img.shields.io/github/last-commit/thulaen/leviathan-meanders/main)](https://github.com/thulaen/leviathan-meanders/commits/main)
[![Go version](https://img.shields.io/github/go-mod/go-version/thulaen/leviathan-meanders)](https://github.com/thulaen/leviathan-meanders/blob/main/go.mod)
[![License](https://img.shields.io/github/license/thulaen/leviathan-meanders)](https://github.com/thulaen/leviathan-meanders/blob/main/LICENSE)
![Coverage gate](https://img.shields.io/badge/coverage%20gate-95%25-blue)
![Mutation gate](https://img.shields.io/badge/mutation%20gate-95%25-blue)

**A local, read-only SEO and content-intelligence engine for WordPress
and XenForo.** It finds content opportunities, duplicates,
cannibalization, and safe internal links, and turns them into a
plain-English blueprint. Claude writes the article. A human publishes
it. The engine never writes and never publishes.

Everything runs on your own computer and opens in your browser. No
content goes to a cloud service. Connectors are read only.

> Example: the engine is the map-maker and scorekeeper. Claude is the
> driver who writes the guidebook. You decide what gets published.

## Status

**Early: foundation and specifications.** There is no installer and no
engine code yet. What exists today:

- The commit gate (`cmd/lm-gate`, `internal/gate`): a Go program that
  checks every commit and refuses anything that breaks the rules.
- The gate specification, [`specs/00-gates.md`](specs/00-gates.md).
- The decision records in [`docs/adr/`](docs/adr/).

The badges above update on their own. "CI failures" counts open
`ci-failure` issues; no official release is made until it is zero.
`main` is red while the latest heavy run on `main` has not passed,
or while a `ci-failure` issue is open (apart from one held for the
owner and labelled `held-for-owner`, spec 00 §3.9.1). While it is red,
agents commit nothing but the fix ([ADR-0020](docs/adr/0020-nightly-heavy-ts-mutation-parallel-workers-and-v1-issues.md)).

## How it works

1. Connect a WordPress site and a XenForo forum, read only.
2. The engine reads content, topics, links, and search data.
3. It finds gaps, duplicates, cannibalization, and link ideas.
4. It builds a blueprint for Claude.
5. Claude writes the draft in the
   [Claude writer plugin](docs/adr/0004-claude-writer-plugin-cockpit.md)
   and runs its check skills.
6. A human approves and publishes. The WordPress plugin or XenForo
   add-on places only human-approved links, with an undo record.
7. The engine measures the real search result and learns from it.

## Technology

| Part | Choice |
|---|---|
| Host, API, MCP | Go, Gin, on `127.0.0.1:7777` |
| CPU hot paths | Rust ([ADR-0001](docs/adr/0001-rust-cpu-hot-paths-and-cuda-only-cpp.md)) |
| GPU kernels | C++23 CUDA only |
| Build graph | Buck2, pinned, local only ([ADR-0002](docs/adr/0002-buck2-top-level-build-graph.md)) |
| Git hooks | `lefthook.yml` and `scripts/hooks/`, run by the pinned lefthook ([ADR-0005](docs/adr/0005-lefthook-replaces-githooks.md)) |
| Release packaging | GoReleaser, under Buck2 ([ADR-0006](docs/adr/0006-goreleaser-packages-releases-under-buck2.md)) |
| Database | PostgreSQL 19 with Apache AGE and pgvector |
| Messages and workflows | NATS JetStream, Temporal |
| Search | Tantivy, our own Rust BM25F, pgvector |
| Graphs | rustworkx-core, petgraph, our own CSR PageRank |
| Model inference | Candle on the CPU; our CUDA kernels on the GPU ([ADR-0011](docs/adr/0011-rust-engine-stack.md)) |
| Ranking model | XGBoost, trained offline; served by a Rust evaluator and Rust TreeSHAP |
| UI | Angular 22, Apache ECharts |
| Platforms | Windows 11 x64, Ubuntu 24.04 and Debian 12 x64 |

Not used, by rule: Python, Java, Gradle, Bazel, Dagger, containers, WSL,
PowerShell.

## Build from source

You need Go 1.27.5, Git, Bash, GNU coreutils (`timeout`), and GitHub
CLI (`gh`, signed in for commits and pushes). Type
the commands in a **Git Bash** window on Windows, or a normal shell on
Linux. Do not use cmd, PowerShell, or WSL: there a bare `bash` can
start WSL, which is banned
([ADR-0010](docs/adr/0010-wsl-is-banned.md)).

Clone the repository from its GitHub page, change into
`leviathan-meanders`, put the pinned Lefthook binary
([ADR-0005](docs/adr/0005-lefthook-replaces-githooks.md)) under
`.cache/tools/lefthook-2.3.2/` (`lefthook_2.3.2_Windows_x86_64.exe` on
Windows or `lefthook_2.3.2_Linux_x86_64` on Linux), then:

```bash
"$BASH" scripts/hooks/install.sh
./scripts/tier2.sh
./scripts/gate.sh
```

`tier2.sh` runs vet, the tests, and the 95% coverage check, and keeps
every Go cache inside `./.cache/`. The `install.sh` line checks the
Lefthook SHA-256 pin, makes the binary read-only so the 7-day prune
keeps it, resets any old hook-folder setting, and installs the four
fail-closed hooks once per clone. The hooks need `gh auth login` once,
because the red-`main` freeze check reads GitHub before each commit and
push.

To commit, stage everything with `git add -A`, then run a plain
`git commit -s`. The gate refuses `git commit -a`, `git commit -o`,
and commits that name paths, because it must check exactly the index
it signs (spec 00, TC-112).

The full gate needs the vault folder beside the checkout. The vault
holds the signing key, the pins, and the private deny-list. It is never
in Git. Without it, the gate fails closed, on purpose. Contributors can
run the public checks with `./scripts/ci-check.sh`.

All build caches go to one folder, `./.cache/`, capped at
4,000,000,000 bytes and pruned after 7 days
([ADR-0003](docs/adr/0003-one-cache-root-4gb-7-day-prune.md)).

## Quality gates

Every commit runs the local gate: the raw Git index, UTF-8 and LF,
file types, file and line sizes, paths, secrets, the private
deny-list (with one encoded layer decoded), spec headings, drive
paths, test sleeps, docs style (pinned rumdl and Vale), spec trace,
the commit message format, the red-`main` freeze check, and a signed
review receipt with a PASS from every required skill (path-scoped on
commits and pushes, and all 52 skills on releases or fail-closed paths),
plus `misra-safety-rules/review` for CUDA code, a changed link or
submodule, a doubtful path, or an unknown change
([spec 00 §3.2](specs/00-gates.md)). On GitHub:

| Workflow | When | What |
|---|---|---|
| `push-checks.yml` | Every push to `main` and weekly | Runs `ci.yml` and `security.yml`; a failed job opens a `ci-failure` issue and freezes work until fixed (REQ-00-158) |
| `ci.yml` | Called by `push-checks.yml`, and every pull request | Build, format, vet, tests on Ubuntu and Windows |
| `heavy.yml` | Nightly and on demand (required for release) | Full Tier 3 suite: Go/Rust/TypeScript (`@stryker-mutator/core`) mutation, race tests, coverage, fuzzing, integration, benchmarks, E2E once the UI exists, and the `scans` job from `heavy-scans.yml` (gitleaks, osv-scanner, SBOM and licences, lychee links, hook mutation, base diff); each failed job opens an issue and freezes work until fixed (unless held under E-97) |
| `heavy-scans.yml` | Called by `heavy.yml` as its `scans` job | Pinned scans: secrets, vulnerabilities, SBOM and licences, links, hook mutation, base diff (REQ-00-149 to REQ-00-153) |
| `security.yml` | Called by `push-checks.yml`, and every pull request | CodeQL and `govulncheck` |
| `scorecard.yml` | Schedule, push to `main`, and branch-protection changes | OpenSSF Scorecard (target about 8.3, an aim not a gate; ADR-0022) |

Coverage must be at least 95%. Mutation score must be at least 95%. A
failed heavy job or push check opens a `ci-failure` issue
automatically. The tests
count only from the pinned official run: `go test -json` is read by
`lm-gate gotest`, and any skipped test fails the run by name.

The owner pins every file an official run executes or reads. A new or
changed script under `scripts/`, file under `.github/` (including
workflows, actions, and `.github/dependabot.yml`), Git hook config
(`lefthook.yml`), `.sh` or `.bash` file, docs checker config
(`.rumdl.toml`, `.vale.ini`, and files under `.vale/`), Rust tool
config (such as `rust-toolchain.toml`, `.cargo/config.toml`,
`clippy.toml`, or `deny.toml`), `build.rs`, or executable file is
refused until it is reviewed and re-pinned with `scripts/pin-gate.sh`.
Every re-pin is written to a journal in the vault, so the owner can
audit each approval.

## Clean-room implementation

Every method in the engine is a clean-room implementation. We read
the published idea in a paper or a patent, describe it in our own
words, and write our own code. We never copy code, formulas, tables,
claim text, or sentences from a paper, a patent, or another project.

- Each method cites its primary source: the paper, or the patent
  number, owner, status, and expiry date.
- Each method has a written clean-room note: what we took (the idea),
  what we did not copy, and why.
- A method is "modelled on" a source. We never claim that Google or
  any search engine uses a patent.
- Clean-room protects against copying, not against a patent. For an
  active patent, a written design-around names each claim step we do
  not do, and the owner decides before the method is built.
- The `clean-room-ip-review` skill checks all of this when engine,
  proof, or dependency files change (and on every release), as one of
  the 46 reviewer skills.

Example: we may cook a dish we read about, using our own recipe. We
may not photocopy the cookbook, and we may not use a patented oven
without a way around it.

## Contributing

`main` is the only branch. Pull requests are advisory, and fork pull
requests are paused until Baby Step 4b builds a safe way to review
untrusted code. Then: open one from
your fork, and a maintainer reviews it, re-runs the full gate locally,
and commits the result to `main`. If the change adds or edits a
pinned file (a file under `scripts/` or `.github/`, `lefthook.yml`,
a `.sh` or `.bash` file, a docs checker config such as `.rumdl.toml`,
`.vale.ini`, or `.vale/`, a Rust tool config, `build.rs`, or an
executable file), the maintainer re-pins it with `scripts/pin-gate.sh`
after the review. The merge button is off. Read
[AGENTS.md](AGENTS.md) first; it is the rulebook for people and AI
agents alike.

## Documents

- The rules: [AGENTS.md](AGENTS.md)
- The gate: [specs/00-gates.md](specs/00-gates.md)
- The decisions: [docs/adr/](docs/adr/)
- The plan: [ROADMAP.md](ROADMAP.md)
- The user manual: [docs/user-manual.md](docs/user-manual.md)
- The hard blocks: [docs/hard-block-matrix.md](docs/hard-block-matrix.md)
- The performance notes: [docs/performance.md](docs/performance.md)
- The spec order: [docs/spec-rewrite-plan.md](docs/spec-rewrite-plan.md)
- Security reports: [SECURITY.md](SECURITY.md)

## License

Apache-2.0. See [LICENSE](LICENSE).
