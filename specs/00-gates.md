# SPEC-00: Quality gates and review rules

## 1. Status, owner, and related specs

Status: Draft for owner approval on 2026-12-10.
Owner: project maintainer.
License: Apache-2.0.
Related: `AGENTS.md`, `ROADMAP.md`, `docs/spec-rewrite-plan.md`.
Requirement prefix: `REQ-00-*`.

## 2. Context, goals, and non-goals

Context. Every later spec depends on one question: what is allowed to
enter `main`? This spec is the single owner of that answer. It defines
the gate tiers, the 18-skill review gate, the signed receipt, the
mechanical checks, the one cache root, the Rust and C++ CUDA safety
evidence, the pinned build tools, the Claude plugin pins, the spec
gate, and the advisory pull-request policy.

The owner reversals of 2026-12-10 are recorded in `docs/adr/`:
ADR-0001 (Rust CPU hot paths, C++23 CUDA only), ADR-0002 (Buck2),
ADR-0003 (one 4 GB cache root), ADR-0004 (the Claude writer plugin),
ADR-0005 (lefthook), ADR-0006 (GoReleaser), ADR-0007 (Dagger stays
banned), ADR-0008 (README badges), ADR-0009 (heavy tests and the
red-`main` freeze), ADR-0010 (WSL is banned), and ADR-0011 (the Rust
engine stack).

No code, spec, contract, or document enters `main` without passing this
gate.

### Goals

1. One gate, one entry point, one receipt.
2. Fast feedback at commit, a fuller check at push, and a full check at
   release.
3. No bypass, no suppression, no silent skip.
4. The same gate on Windows and Linux.
5. A spec cannot be approved without test cases, edge cases, BDD, and
   clean-room notes.
6. Every CPU hot path is Rust, C++23 is used for CUDA only, and no
   fallback in any direction can enter the tree.
7. One build-cache root, one cap, one prune rule.
8. Every build tool is pinned by version and SHA-256 and runs locally.
9. The upstream stays on one branch, with advisory PRs only.
10. A missing tool or a missing key fails closed.

### Non-goals

- Cloud CI as the source of truth. CI runs non-secret checks only.
- A merge button for `main`.
- Feature branches, release branches, or worktrees upstream.
- PowerShell, WSL, Python, Java, Gradle, Bazel, Dagger, containers, or
  CoreNLP.
- Remote build execution, remote build caches, or a self-hosted
  GitHub runner.
- A gate that can be talked out of a failure by an agent.

## 3. Design

### 3.1 Gate tiers

| Tier | When | Scope | Target | Hard stop |
|---|---|---|---|---|
| 1 | Commit | Staged files plus the changed spec | 60 s | 120 s |
| Push check | Push, before Tier 2 | Receipts of every pushed commit (`verify-push`) | 60 s | 300 s |
| 2 | Push | Whole repository | 15 min | 30 min (Tier 2 alone; the push check has its own row) |
| 3 | Nightly and release (every push to `main`: planned, 4b) | Clean checkout, both platforms | Hours | 4 h |

The hooks stop a tier at its hard stop and print which step was slow.
On Windows the stop ends the Git Bash process tree; a native child
(go.exe or a test binary) ends at its own inner limit, for example
`go test -timeout=20m` in Tier 2. A Job Object supervisor that ends
the whole tree is planned in Baby Step 4b.
The gate module (the root `go.mod`) has no dependencies, so the pinned
snapshot needs no `go.sum`. The change that adds its first dependency
must add `go.sum` to the pin set and the snapshot (`scripts/gate.sh`,
`scripts/pin-gate.sh`, and the hooks) in the same commit; Baby Step 4b
carries this rule into lefthook.
Tier 1 runs locally through `scripts/gate.sh`. Tier 2 runs at push
through `scripts/tier2.sh`. Tier 3 runs nightly on GitHub and on a clean
checkout at release; running it on every push to `main` is planned in
Baby Step 4b (ADR-0009). GitHub Actions may run Tier 1 non-secret checks on
a pull request, but it never holds the vault key and never produces a
trusted receipt.

### 3.2 The 18-skill gate

Every commit runs the 18 mandatory skills.

Builder skills:

1. `google-standards`
2. `strict-language-rules`
3. `strict-modular-monolith`
4. `misra-safety-rules`
5. `google-benchmark`
6. `ultra-low-latency`

Reviewer skills:

1. `code-review`
2. `architecture-review`
3. `performance-review`
4. `security-review`
5. `maintainability-review`
6. `clean-room-ip-review`
7. `spec-compliance-review`
8. `adversarial-review`
9. `resilience-fault-review`
10. `defect-hunting-review`
11. `race-conditions-review`
12. `regression-review`

Two process skills run on every change:

- `separation-of-concerns` on every code change.
- `documentation` on every change.

They are review skills, not machine checks; 3.4 lists their checks at
Tier 0.

Every skill returns `PASS` or `FAIL` with findings. A finding with a
blocking reason makes the skill `FAIL`. The other skills in
`.opencode/skills/` are domain reviews and run when their path is
touched. No required skill may be skipped.

The `adversarial-review` runs in a session that did not write the
change. Its session ID must differ from the author session ID.

Reviewers run in waves of four concurrent read-only subagents. The 12
reviewer skills run in three waves:

- Wave 1: code, architecture, performance, security.
- Wave 2: maintainability, clean-room, spec-compliance, resilience.
- Wave 3: defect-hunting, race-conditions, regression, adversarial.

The tree is frozen during the review. Any edit invalidates the receipt.
During a commit there is one index writer: no other process runs
`git add` until the commit ends. The gate checks that its two index
reads saw the same tree and fails with a retry message if not: it
reads the staged diff a second time after `git ls-files`, and the two
reads must match byte for byte. The same one-writer rule holds for
the cache: the prune runs at commit, when no build writes there.
The 6 builder skills are attested from the locked skill hashes, not
subagents. The Claude plugin checks run in waves of 4, 3, and 3.

### 3.3 The receipt

The gate writes one receipt per tree. It contains:

- `tree`: SHA-256 over every path, mode, and blob in the tree
- `verdict`: `PASS`
- `author`: the author session ID
- `gate`: the gate version
- `platform`: the operating system
- one record per skill: name, skill file, file hash, verdict, session
- the review wave IDs
- the GitHub issue numbers for the findings
- `mac`: HMAC-SHA256 over the canonical JSON

The receipt is signed with HMAC-SHA256 using the local vault key. The
key lives in the vault, never in Git. On Windows it is an
ACL-protected file; on Linux it is a `0600` file. The key is a plain
file, not DPAPI.

The receipt baseline lives at
`{VAULT}/policy/receipt-baseline.txt` and records the last commit made
before the receipt gate existed. Commits older than the baseline are
exempt from the push check; every later commit needs a receipt.

The gate rejects a missing receipt, a stale receipt, a receipt for a
different tree, a failed skill, a skipped skill, a missing skill, or an
adversarial session equal to the author session.

### 3.4 Mechanical checks

| Check | Rule | Tier |
|---|---|---|
| Shell | No `.ps1`, `.psm1`, `.psd1`, `pwsh`, or `powershell` | 1 |
| WSL | `gate.sh`, `tier2.sh`, and `ci-check.sh` refuse to run inside WSL; no tracked file calls `wsl` or starts a bare `bash` | 1 (refusal built; token scan planned, 4b) |
| Runtimes | No Python, Java, Gradle, Dockerfile, or compose file | 1 |
| File types | Every path is on the allowlist; no unknown type | 1 |
| Language | TypeScript only; no first-party JavaScript | 1 |
| PHP | Only under `wp-plugin/` or `xenforo-addon/` | 1 |
| Language folders | Rust (`.rs`) only under `engine_rust/`; C++ and CUDA files only under `engine_cuda/`; the C header for the Go to Rust ABI waits on spec 01 | 1 |
| Encoding | UTF-8, no BOM, LF only, no NUL in text | 1 |
| Geometry | All code, scripts, configs (including `BUCK`, `.buckconfig`, and `.buckroot`): 400 lines, 80 chars; Go and Bash functions 60; pinned `uses:` lines may be longer; the generated `Cargo.lock` is exempt | 1 |
| Geometry 2 | Rust, C++ CUDA, and TypeScript functions: 60 lines | 3 |
| Docs size | Markdown has no line or length limit | 1 |
| Size cap | Code and config 5 MB, docs and assets 50 MB | 1 |
| Path safety | No control characters, Windows reserved names, or case collisions | 1 |
| Index modes | Hooks and `scripts/*.sh` are `100755`; no symlink or gitlink | 1 |
| Scripts | A `.sh`, `.bash`, or hook file starts with a Bash shebang | 1 |
| Cache | One root; at most 4,000,000,000 bytes, 200,000 entries, 7-day prune | 1 |
| Cache root | A second tracked cache root is rejected | 1 (planned, 4b) |
| Cache audit | No build writes a cache outside `{CACHE_ROOT}` | 3 (planned) |
| Build pins | Buck2, lefthook, and GoReleaser are pinned by version and SHA-256; no unpinned download | 1 (planned, 4b) |
| Local only | No remote execution, remote cache, container, Bazel, Dagger, or self-hosted runner | 1 (planned, 4b) |
| Plugin pins | Claude plugin files match the owner plugin pin list; plugin hooks blocked unless pinned | 1 (planned, 4b) |
| Hook bypass | `lefthook.yml` has no `skip` or `only`; no tracked `lefthook-local.yml` | 1 (planned, 4b) |
| Badge slug | The public `owner/repo` slug appears only in `README.md` | 1 (planned, 4b) |
| Secrets | No keys, tokens, `.env`, or private paths | 1 |
| Privacy | No real domain or site name; use the private deny-list | 1 |
| License | The `LICENSE` file is Apache-2.0; source files carry SPDX | 1 |
| Rulebooks | `AGENTS.md`, `CLAUDE.md`, and `GEMINI.md` are identical | 1 |
| Attributes | `.gitattributes` sets `text=auto` and `eol=lf` | 1 |
| Format | Go files are `gofmt`-clean, checked in-process | 1 |
| Go vet | `go vet ./...` reports zero warnings | 2 |
| Gate pins | Gate source and pinned-file hashes match the vault pins | 1 |
| Script pins | Every tracked file in the owner-pinned set (scripts, hooks, workflows, actions, `*.sh`, `*.bash`, Rust tool configs, `build.rs`, and every executable file) is in the owner pin list; an unpinned one is refused (§3.4.1) | 1 |
| Workflows | Actions are SHA-pinned; least privilege; no secrets, containers, runner groups, or self-hosted; each job that reads the repository checks out with plain `git` for the SHA-256 object format (E-66) | 1 (pins, privilege, no secrets); 2 (SHA-256 checkout, TC-123) |
| Full tree | Full-tree content is capped at 512 MB | 1 |
| Suppressions | A silenced lint or skipped test counts only when it reaches an official run, which is an owner-pinned file run in a clean environment. The forbid-level Rust official run is the authority for Rust; as an early warning the gate also refuses silenced Rust lints and skipped Rust tests in Rust source (including `build.rs`) and every TOML file, fail closed; scripts and workflows may only clear Rust and Go flag variables. §3.4.1 owns the exact rules | 1 |
| One spec | At most one new spec per commit | 1 |
| Docs update | User manual and specs updated with the change | 0 |
| Separation | Each unit has one job and clear boundaries | 0 |
| Tests | 100% pass | 2 |
| Skip guard | No skipped or disabled test. The pinned official Go run is the authority: `go test -json` in `scripts/tier2.sh` and the CI and Heavy workflows (race and integration runs), read by `lm-gate gotest`, fails on every skip event that names a test (whatever the receiver name or form), and names it; every package must run at least one test, so a package that passes with zero tests run and a package with no test files both fail; the run must name at least one package. The text rules are an early warning only: the `t.Skip` family pattern, a `TestMain` whose body never calls `Run` on its `*testing.M`, a `//go:build` or `// +build` line in a `_test.go` file (except exactly `//go:build integration`), and a `_test.go` file named for a platform other than `windows`, `linux`, or `amd64` (§3.4.1) | 1 (early warning), 2 (official run) |
| Coverage | At least 95% statement coverage for `internal/gate` | 2 |
| Mutation | At least 95% | 3 |
| Dependencies | No GPL, AGPL, SSPL, or CC-BY-NC dependency; `cargo deny` for Rust | 3 (planned) |
| Hot paths | No Go or C++ CPU implementation of a hot-path algorithm | 3 (planned) |
| Native code | No shipped Rust crate that compiles C, C++, or assembly unless ADR-0011 names an exception; `cargo deny` bans the ADR-0011 list | 3 (planned) |
| Build outputs | No build or test output outside `{CACHE_ROOT}` except the ADR-0003 list (`buck-out/`, `ui/node_modules/`, the Buck2 daemon home), which counts in the cap | 1 (planned, 4b) |
| Cache warning | A warning when the cache passes 80% of the cap (3,200,000,000 bytes) | 1 (planned, 4b) |
| Rust evidence | fmt, clippy `-D warnings`, test, deny, audit, fuzz, mutants, Miri | 3 (planned) |
| CUDA evidence | clang-tidy, compute-sanitizer, MC/DC, kernel tests | Local (planned) |

The size limits are exact: 5 MB means 5,000,000 bytes and 50 MB means
50,000,000 bytes. A file over the limit is rejected before it is read.
The total staged text that the gate holds in memory is capped at
128 MB, and a commit with more than 5,000 changed paths fails closed.
A whole tree read, at commit (`git ls-files`) or at push
(verify-push), may hold at most 100,000 paths; above that it fails
closed.
The allowlist of file types is owned here and implemented in
`internal/gate/names.go`. The private deny-list is ASCII, capped at 200
names of 200 bytes each, and scanned with a linear matcher.

There is one logical build-cache root, `{CACHE_ROOT}` (ADR-0003). In
development it is `./.cache/`. In an installed app it is the user
cache folder. The gate and the installed app measure and prune the
same root with the same values: 4,000,000,000 bytes (4 GB decimal),
200,000 entries, and a 7-day prune. Only kept entries count, and the
walk goes on past both caps so every old file can be pruned; it stops
only after visiting twice the entry cap. Folders older than 7 days
that the prune leaves empty are removed too, except inside Go's
build and module caches (ADR-0003). A link or reparse point inside
the cache (a symlink, or a Windows junction) is refused and never
followed (TC-122). The scheduled cache-prune workflow applies the same
byte cap and 7-day age to the GitHub Actions caches, which have no
entry count to cap. Every tool writes its cache under the root: Go,
Cargo, rustup, Buck2, pnpm, npm, Gremlins, cargo-mutants, and every
later tool. `specs/01-architecture.md` owns the list of environment
variables that point each tool there.

The cap covers everything a build or a test leaves on disk: caches,
build outputs, test temp files (`TMPDIR`, `TMP`, `TEMP`, and
`GOTMPDIR` name `{CACHE_ROOT}/tmp`), coverage files, benchmark
reports, fuzz corpora, mutation output, and tool state. Three folders
may sit outside it and count in the cap instead: `buck-out/` (its
name is hard-coded), `ui/node_modules/` (links only), and the Buck2
daemon home unless spec 01 redirects it (ADR-0003 item 11). Pruning
removes whole units, never half of one, and never while a build holds
the cache lock. Each tool's own clean runs first. These rules are
planned for Baby Step 4b (ADR-0003 items 9 to 16); today the gate
prunes single files by age.

The cache check measures `./.cache/` at Tier 1. The installed cache
folder is measured at Tier 3, because it does not exist on a
development machine. The 7-day prune is tested with fixture
timestamps, not by waiting. A missing cache folder is created, not
failed, because a fresh clone has no cache.

The hard-block intersection with the Meanders and Leviathan repos is
listed in `docs/hard-block-matrix.md`. The stricter value wins when both
repos hard-block the same rule.

#### 3.4.1 Suppressions and the official run

A silenced lint or a skipped test matters only when it reaches an
official run. Example: a developer may type `cargo clippy -- -A
warnings` in their own terminal, but that run proves nothing; only the
owner-pinned scripts and workflows produce evidence.

**Official runs are the pinned files.** The pinned set is every tracked
file under `scripts/`, `.githooks/`, `.github/workflows/`, and
`.github/actions/`, plus these tracked files anywhere, in any case:

- every `*.sh` or `*.bash` file;
- every Rust tool config the official run reads: `rust-toolchain`,
  `rust-toolchain.toml`, `.cargo/config`, `.cargo/config.toml`,
  `.cargo/audit.toml`, `audit.toml`, `clippy.toml`, `.clippy.toml`,
  `rustfmt.toml`, `.rustfmt.toml`, `deny.toml`, `.deny.toml`,
  `deny.exceptions.toml`, and `.deny.exceptions.toml`, at any depth;
- every `build.rs`, at any depth, because it runs before its crate
  compiles and can write or emit code;
- every file with executable mode (`100755`), whatever its name,
  because a pinned script or a tool can run it.

`scripts/pin-gate.sh` records their hashes in
`{VAULT}/policy/gate-pins.txt`. It pins by folder, name pattern, and
mode, not a hand-kept list of file names, so a new file of these
kinds is pinned or refused, never missed. A change to any of them
needs the 12-reviewer receipt and a journalled re-pin. The TOML text
rules below still run on the pinned configs, as defence in depth.

- `scripts/pin-gate.sh` is run by the owner, or by Claude on the
  owner's standing written instruction of 2026-12-10 ("you should do
  it for me").
- A re-pin alone approves nothing. A tree with a changed pinned file
  still needs the signed 12-reviewer receipt before it can be
  committed, so every pinned file is reviewed before it lands. A
  re-pin may run before the review, so the mechanical gate can check
  the staged tree; the review then covers that exact tree.
- Every re-pin appends one line to `{VAULT}/policy/pin-journal.txt`:
  the UTC time, the staged tree id, who ran it (`PIN_ACTOR`, default
  `owner`), and each pinned file that was added, changed, or removed
  (`changed=none` when nothing changed). The script compares the old
  and new pin lists sorted the same way, so an unchanged file is never
  listed. `PIN_ACTOR` may hold only letters, digits, `.`, `_`, and
  `-`; anything else is refused, so it cannot forge a journal line. The
  line is written and checked before the pin files are renamed, and
  appended only after both renames work. An old pin list that exists
  but cannot be read fails the run. Paths are read with
  `ls-files -z` and `core.quotePath=false`; a pinned path that holds a
  blank fails loudly, because the pin list cannot hold it. The owner
  can audit every approval there. Each step report also lists every
  pinned file that changed.
- The gate fails closed on an unpinned file. Every tracked
  `scripts/*`, `*.sh`, `*.bash`, `.githooks/*`, `.github/workflows/*`,
  and `.github/actions/*` file, every Rust tool config and `build.rs`
  named above, and every executable file must appear in the pin list.
  An unpinned one is refused with "this script, workflow, or tool
  config is not approved by the owner" and the fix "ask the owner to
  review it and run scripts/pin-gate.sh".
- A pinned file whose hash differs from its pin is refused (Gate pins
  row in §3.4).

**Official runs use a clean environment.** An official run that runs
Go or Rust tools clears inherited tool settings first.

- Go runs set `GOFLAGS=`, `GOENV=off`, `GOWORK=off`, and
  `GO111MODULE=on` before any `go` command. `scripts/gate.sh`,
  `scripts/tier2.sh`, `scripts/ci-check.sh`, and
  `scripts/review-sync.sh` do this today. The CI, Heavy, and Security
  workflows set `GOENV`, `GOWORK`, and `GO111MODULE` the same way at
  workflow level; they never name `GOFLAGS`, which the line rule below
  refuses in YAML, and a fresh runner does not set it.
- **The Go official run is the authority for skipped Go tests.**
  `scripts/tier2.sh` and the CI and Heavy workflow test steps run
  `go test -json` and pass the event file to `lm-gate gotest`. It
  prints the output of every failed test or package and every build
  message, and fails with "a Go test was skipped in the official run"
  for every `skip` event that has a test name, naming the test.
  Every Go package must run at least one test: a package with no
  test files (a `skip` event with no test name, or, when coverage
  covers it, a `pass` with no test run) is refused too. A line it cannot read, a line over 16,000,000 bytes, or a
  stream over 64,000,000 bytes fails closed. A package that passes
  with zero tests run (a `TestMain` that exits before `m.Run()`, a
  test file with no `Test` function) fails with "package <p> ran no
  tests in the official run" (E-63). A build failure is named after
  its package from `ImportPath`. The runs it reads are
  `scripts/tier2.sh`, the CI Test step, the two Heavy race runs, and
  the Heavy integration job (`go test -json -tags=integration`).
  Tier 2 keeps `-coverprofile` and the 95% check on the same run.
  `scripts/ci-check.sh` runs no Go tests, so it has no event file.
- **Every declared Go test must run.** `lm-gate gotest` (with
  `--tags integration` in the Heavy integration job) reads every tracked
  `_test.go` file with `go/parser`, keeps the files `go/build` would
  build on this platform with cgo on and the run's tags, and lists each
  `Test` and `Fuzz` function. Every listed test needs a run event in the
  stream, or the run fails with "test <package> <Test> never ran in the
  official run" (E-65). This closes, by one rule, every way Go drops a
  buildable test file without a build constraint: a `go.mod` `ignore`
  line, a `package documentation` file, a folder `go test ./...`
  skips, a nested module, and a cgo file in a cgo-off run. A build
  line or a platform file name hides a file from this list as well,
  so those are refused by the text rules below.
- **The Rust official run is the authority for Rust.** Reading Rust
  source text can never be complete: macros, `tt` fragments, renamed
  imports, build scripts, proc macros, and editions can all build an
  allowance the text never shows. So the compiler enforces the rules
  after macro expansion. The Rust official run,
  `scripts/rust-check.sh`, is planned in Baby Step 4b. It is pinned
  like every script. It starts its tools with `env -i`, an explicit
  `PATH`, and a `CARGO_HOME` inside `{CACHE_ROOT}`. It sets none of
  `RUSTFLAGS`, `RUSTDOCFLAGS`, `CARGO_ENCODED_*`, `CARGO_*_RUSTFLAGS`,
  `CARGO_ALIAS_*`, `RUSTC_WRAPPER`, `RUSTC_WORKSPACE_WRAPPER`, `RUSTC`,
  or `RUSTC_BOOTSTRAP`, and takes no `RUSTFLAGS` from the environment.
  It passes no `--config` override, no `--force-warn`, and no
  `--cap-lints`. It runs exactly these steps, and each must pass:
  1. `cargo fmt --all --check`.
  2. `cargo clippy --workspace --all-targets --all-features --locked`
     with the lint levels forbidden on the command line, after `--`:
     `-F warnings`, `-F` for every clippy lint group the project
     enables (at least `clippy::all`), `-F clippy::allow_attributes`,
     and `-F clippy::allow_attributes_without_reason`. A forbidden
     lint cannot be lowered: any `#[allow]` or `#[expect]` of it, from
     source, a macro, build-script output, or a proc macro, is a hard
     compile error (E0453). `--all-features` makes sure
     `required-features` cannot hide a target.
  3. `cargo test --workspace --all-targets --all-features --locked --
     --include-ignored`, so `#[ignore]` cannot hide a test.

  The run fails if any step fails or is skipped.
- Reviewers check these rules on every change to a pinned file.

**Text checks on what the official run reads (fail closed).** If the
gate cannot read one of these files with certainty, it refuses it.

The banned flags are `-A` (joined or split), `--allow`,
`--force-warn` (alone or as `--force-warn=...`), `--cap-lints`, an
`@argfile`, and any `-Z` flag. `--force-warn` is banned because a
force-warn lint stays a warning even under `-D warnings` or
`#![forbid]`. A "banned env name"
is `RUSTC_WRAPPER`, `RUSTC_WORKSPACE_WRAPPER`, `RUSTC`,
`RUSTC_BOOTSTRAP`, `CARGO_BUILD_RUSTC`, `CARGO_BUILD_RUSTC_WRAPPER`,
`CARGO_BUILD_RUSTC_WORKSPACE_WRAPPER`, `GOFLAGS`, `RUSTDOC`,
`CARGO_BUILD_RUSTDOC`, `CLIPPY_ARGS`, `CLIPPY_CONF_DIR`, or any
`CARGO_TARGET_<triple>_RUNNER`, in any case.

Rust source (`.rs`, including every `build.rs`). These text rules are
an **early warning, not the authority**: they catch the plain forms
before review and fail closed when the text is unclear, but only the
forbid-level official run above proves that no lint is lowered.

- A file whose first line starts with `#!` is refused unless the `#!`
  is followed, after blanks, by `[` (an inner attribute such as
  `#![forbid(unsafe_code)]`). rustc skips any other first `#!` line as
  a shebang, so a quote on it would put the reader out of step.
- The whitespace rustc accepts beyond the ASCII blanks is refused
  outside strings, chars, and comments: U+000B (vertical tab), U+0085,
  U+200E, U+200F, U+2028, and U+2029. The rules read only ASCII
  blanks, so `#[<U+2028>allow(x)]` would otherwise pass.

- Every Rust rule reads a "code view" of the file, built in one
  linear pass: each comment (`//`, `///`, and nested `/* */`) becomes
  spaces, and the inside of each string, raw string (`r#"..."#`), byte
  string, and char literal becomes spaces, quotes kept. Newlines stay,
  so line numbers hold. A lifetime such as `'a` is code, not a char.
  `r`, `br`, or `cr` starts a raw string only as a whole token: the
  byte before the `r` (or before its `b` or `c`) is not a name byte,
  so `xbr"\" "` is the name `xbr` and a plain string with an escape.
  rustc treats a comment as a blank between tokens, so
  `#/**/[allow(x)]`, `#[/**/allow(x)]`, and `#[allow /**/ (x)]` are
  refused like `#[allow(x)]`. An attribute never starts inside a
  string or a comment, so `"#[cfg("` cannot swallow real code, and a
  doc comment that shows `#[cfg(any())]` passes. A string, char, or
  comment that never ends is refused.
- `#[allow(...)]`, `#[expect(...)]`, the raw form `r#allow`, and
  `#[ignore]` are refused, with any spacing after `#`.
- The `cfg_attr` forms of these are refused, and so are
  `#[rustfmt::skip]` and the old `#[rustfmt_skip]`.
- A bracket group `[allow(`, `[expect(`, `[ignore`, `[rustfmt::skip`,
  or `[rustfmt_skip` is refused even with no `#` before it, because a
  macro can supply the `#` from a fragment (`$h [ignore]` with
  `m!(#)`).
- A `cfg` or `cfg_attr` body that names `clippy` or `rustfmt` (word
  start, so `rustfmt_skip` too) is refused: `cfg(not(clippy))` hides
  code from clippy alone, and `cfg_attr(rustfmt, rustfmt::skip)` hides
  it from rustfmt. A string such as `feature = "clippy"` passes.
- A `cfg` condition with an empty `any()` or `all()`, or a `true` or
  `false` literal, is refused, because it hides code or tests.
- An attribute built from a macro fragment is refused: an attribute
  whose name is a `$` fragment (`#[$x]`, `#![$x]`), a `#` followed
  after blanks by `$` (`# $t` with `m!([allow(x)])`), and any `cfg` or
  `cfg_attr` body that holds a `$` (`#[cfg_attr(c, $x(y))]`), because
  `macro_rules` can then emit an allowance whose text is not in the
  file. `#[doc = $d]` passes.
- A macro call whose name is a `$` fragment (`$m!(...)`) is refused,
  because `m!(include)` turns it into an include. `$a != $b` is a
  comparison and passes.
- Rust code may only come from `.rs` files. `#[path = "..."]`, also
  inside `cfg_attr`, and `include!(...)` must name exactly one plain
  string literal that ends in `.rs`, in any case. Anything else is
  refused, so a `.txt` file cannot carry an allowance past the gate.
  The word `include` may appear in code only as such a direct
  `include!` call, so `use core::include as inc;` is refused (and so
  is a name such as `let include = 1;`, a deliberate false block).
  `include_str!` and `include_bytes!` read data and pass.

TOML (every `.toml` file, including `Cargo.toml`,
`.cargo/config.toml`, `clippy.toml`, `rust-toolchain.toml`, and
`deny.toml`):

- Outside comments, a backslash and a triple-quoted string are
  refused, so no escape can hide a token.
- Every array and inline table must close. Arrays and inline tables,
  counted together, nested more than 64 levels deep are refused, so
  the reader stays bounded. The reader walks into arrays, so each
  inline table inside an array is checked at its key path:
  `bin = [{ test = false }]` is refused like a `[[bin]]` table, and a
  lint, `[env]`, or flags key inside an array is caught too.
- Every Cargo lint level in `[lints]`, `[workspace.lints]`, their
  sub-tables, or a dotted or inline `lints` key must be the string
  `forbid`, `deny`, or `warn`. Anything else is refused.
- `test`, `doctest`, or `autotests` set to `false` is refused. One
  exception: a cargo-fuzz manifest, whose path is `fuzz/Cargo.toml` or
  ends in `/fuzz/Cargo.toml` and which sets `[package.metadata]`
  `cargo-fuzz = true`, may set `test = false` and `doctest = false`
  under a `[[bin]]` fuzz target, as `cargo fuzz init` writes it.
  (`bench = false` and `doc = false` are never refused.)
- `harness` set to anything but `true` is refused with "switching the
  test harness off is not allowed", except under a `[[bench]]` target
  (criterion benchmarks need `harness = false`). On `[lib]`,
  `[[test]]`, `[[bin]]`, or `[[example]]` it drops every `#[test]`
  function, so the run would pass with no tests.
- `build.rustc`, `build.rustc-wrapper`, and
  `build.rustc-workspace-wrapper` are refused, and so is a banned env
  name under `[env]`.
- A test or lint runner swap is refused with "a test or lint runner
  swap is not allowed": `target.<anything>.runner` (a runner such as
  `true` makes every test binary "pass" unrun) and `build.rustdoc`
  (a fake rustdoc fakes the doctests). A top-level `include` key
  (a Cargo config include) is refused too.
- `package.build` (a `[package]` key or an inline `package` table)
  must be the string `"build.rs"` or a boolean. Any other value is
  refused with "a build script must be named build.rs so the owner
  pins it", because only a file named `build.rs` is a pinned kind:
  `build = "src/gen.rs"` would run an unpinned build script.
- A value under a key that ends in `rustflags` or `rustdocflags`, in
  any case, or under `[alias]`, may not hold a banned flag. No such
  value may hold a test filter either: `--skip` (alone or with `=`),
  `--test-args` in any form (which passes a filter to the doctest
  runner), or `--no-run`.

**Simple rule for scripts and workflows (defence in depth).** Every
`.sh`, `.bash`, Git hook, `.yml`, and `.yaml` file is read one line at
a time, in linear time. There is no word reader and no quote chasing.
A line is refused when it names a flags variable, unless the line only
clears it. Message: "Rust and Go flag variables may only be cleared in
scripts and workflows".

- A line names a flags variable when it contains, in any case, one of
  `rustflags`, `rustdocflags`, `goflags`, `cargo_alias_`,
  `rustc_wrapper`, `rustc_workspace_wrapper`, `rustc_bootstrap`, or
  `cargo_build_rustc`; or a whole name that is a banned env name
  other than `RUSTC` and `RUSTDOC` (so `CLIPPY_ARGS`,
  `CLIPPY_CONF_DIR`, `CARGO_BUILD_RUSTDOC`, and any
  `CARGO_TARGET_<triple>_RUNNER`); or the word `RUSTC` or `RUSTDOC`
  on its own followed by `=`, `+=`, or a YAML key colon, in any case
  (`rustc --version`, `rustdoc --version`, and `rustc::` paths pass).
- A line only clears it when, after leading blanks (spaces or tabs;
  trailing blanks are ignored too), it is
  `export NAME=` with nothing after the `=`, `NAME=` alone on the
  line, or `unset` followed by names. Example: `export GOFLAGS=`
  passes; `GOFLAGS=-mod=mod go test` and `RUSTFLAGS: ""` are refused.
- Comments and plain text count. A line that only mentions
  `RUSTFLAGS` in a comment or an `echo` is refused; reword it.

**Early warning for Go tests.** The Go official run above decides
skips. These text rules on every `_test.go` file only catch, before
review, the forms that hide a test with no skip event at all:

- A `//go:build` or `// +build` line is refused with "a build
  constraint on a test file can hide its tests from the official run".
  A platform test uses a `_windows_test.go` or `_linux_test.go` name,
  because CI runs both platforms. The one allowed constraint is
  exactly the line `//go:build integration` (no blanks before or
  after): the Heavy workflow integration job is an official run and
  feeds `go test -json -tags=integration` to `lm-gate gotest`.
- A file named for any other Go platform (`_plan9_test.go`,
  `_darwin_amd64_test.go`, `_linux_arm64_test.go`,
  `a_darwin.b_test.go`) is refused, because no official run compiles
  it. The name is read the way `go/build` reads it (E-63). `windows`,
  `linux`, and `amd64` pass.
- A Go file under `testdata/` or `vendor/`, in a folder or file whose
  name starts with `_` or `.`, and any `go.mod` other than the root
  one, in any letter case (Windows finds `GO.MOD` as `go.mod`), are
  refused, because `go test ./...` never builds them (E-64). So is a
  file whose name ends in `_Test.go` or any other letter case of
  `_test.go`: Go builds it as plain code and never runs its tests.
- A `_test.go` file holding go test result-line text (`=== RUN`,
  `--- PASS`, `--- FAIL`, `--- SKIP`) or the test2json framing byte,
  raw or escaped, is refused as an early warning, and the official
  run refuses a package with no final package-level result (E-63).
  Neither can stop a test written on purpose to forge results (see
  Known limits). An integration file named for
  Windows is refused: the integration job runs on Linux only.
- A `TestMain` must take a named `*testing.M` parameter and call
  `Run` on it (`m.Run(`) before the function's closing brace; anything
  else is refused with "a TestMain must take m *testing.M and call
  m.Run()". The `t.Skip` family pattern (Skip guard row) runs too.

Known limits: the Rust text rules are an early warning and cannot be
complete. What a build script does when it runs, what a proc macro
expands to, and any macro trick that builds an allowance are covered
by the forbid-level official run (a lowered forbidden lint is a hard
compile error after expansion) and by pinning every `build.rs` and
Rust tool config, so each change to them is reviewed. A flag set
outside the repository (a user's shell profile or global Cargo
config) is covered by `env -i` in the official run. Reviewers still
check these by hand, because no text rule refuses them:

- A `cfg` name that is never set, such as `cfg(FALSE)` (possibly
  declared expected through `check-cfg`), or a contradiction such as
  `all(test, not(test))`.
- A `cfg(miri)`, `cfg(not(test))`, or similar condition that hides a
  test module from one run only.
- A doctest fenced as `ignore`, and a `clippy.toml` setting (such as
  `msrv` or an `allow-*-in-tests` key) that turns a lint off. These
  files are pinned, so each change is reviewed.
- A Go test written on purpose to forge its own results. Test code is
  code that the official run executes: it can build the test2json
  framing byte at run time, print fake `PASS` lines for every test,
  and end the process before the real tests run. No reader of the
  output can tell that from a real run, the same way no text rule can
  judge what a pinned script does. Every changed `_test.go` file is
  in the reviewed diff, and reviewers refuse a test that prints
  result lines, ends the process (`os.Exit` outside
  `os.Exit(m.Run())`, `syscall.Exit`), or skips `m.Run()`.
- A test that returns early when its environment lacks something (for
  example `if err := os.Symlink(...); err != nil { return }`). It
  reports a pass having checked nothing, and no event or text rule
  shows it. Reviewers refuse an early `return` before the code under
  test runs; a test that needs one platform goes in a
  `_windows_test.go` or `_linux_test.go` file and calls `t.Fatal` when
  its setup fails.

Deliberate false block: `include!(concat!(env!("OUT_DIR"), "/x.rs"))`,
the usual way to include build-script output, is refused, because the
gate cannot see the file it names. It fails closed; using it needs a
written owner waiver in `docs/waivers/` (§11.5 of `CLAUDE.md`).

### 3.5 Hot-path ownership and safety gates

Every CPU hot path is Rust in `engine_rust/`. C++23 is used only for
CUDA in `engine_cuda/`. Go owns the host only (ADR-0001). There is no
fallback: not from Rust to Go, not from CUDA to Rust or Go. A missing
or failing engine is a typed error with a Repair action.

#### 3.5.1 Rust safety gate

Every Rust change must show:

| Evidence | Rule |
|---|---|
| Toolchain | `rust-toolchain.toml` pins the toolchain |
| Format | `cargo fmt --check` clean |
| Lint | `cargo clippy` with `-D warnings` clean |
| Tests | `cargo test` passes |
| Dependencies | `cargo deny check` passes: licences, bans, sources; no ADR-0011 banned crate |
| Advisories | `cargo audit` reports no known vulnerability |
| Fuzzing | A `cargo fuzz` target for every parser or external-data reader |
| Mutation | `cargo-mutants` on changed Rust code, at least 95% |
| Unsafe | No `unsafe` without a `// SAFETY:` comment and a named reviewer; Miri where `unsafe` or aliasing is involved |
| Panics | No panic on a hot path; errors are typed results |
| FFI | No unwinding across FFI; every `extern "C"` function catches panics |
| Memory | Bounded allocation; no allocation in hot loops after init |
| Control flow | No recursion and no unbounded loop on a hot path |
| Benchmark | Every hot path records p50, p95, worst case, and input size |
| Trace | Requirement ID to function to test |

#### 3.5.2 C++ CUDA safety gate

C++ exists only for CUDA. Every CUDA change must show:

| Evidence | Rule |
|---|---|
| Scope | CUDA device code and thin launch wrappers only; no C++ CPU hot path |
| Standards | MISRA C++:2023, NASA Power of Ten, Google C++ Style |
| Format and lint | `clang-format` and `clang-tidy` clean, warnings as errors |
| Language | No exceptions, no RTTI, no raw owning pointers |
| Control flow | No recursion, no `goto`, no unbounded loop |
| Calls | Every CUDA call and kernel launch checked |
| Sanitizer | compute-sanitizer clean on every touched kernel |
| Coverage | MC/DC on safety-critical decisions |
| Tests | Kernel tests and a benchmark for every kernel |
| Fallback | No Go or Rust fallback from CUDA |

CUDA evidence runs locally on the RTX 3050. GitHub has no GPU runner,
so CI never claims CUDA evidence.

#### 3.5.3 What is built

None of the Rust or CUDA scans is built, because no engine code exists
yet. Reviewers apply both tables by hand, and the gate does not claim
a machine pass. When the engine exists, the gate will fail when a
hot-path algorithm exists in Go or in C++ CPU code, when a Go or Rust
file contains a fallback behind a build tag or feature flag, or when
the engine fails and the job continues on a slower path.

### 3.6 Build-tool gate

- Buck2 is the top-level build graph (ADR-0002). Native compilers stay
  `rustc` and `cargo`, `go`, `nvcc`, and `pnpm` with the Angular CLI.
- Buck2, lefthook, and GoReleaser are pinned by release and SHA-256
  in their ADRs (ADR-0002, ADR-0005, ADR-0006). The gate rejects an
  unpinned download or a pin that differs from the ADR.
- Execution is local only. The gate rejects remote execution, remote
  caches, containers, Bazel files, Dagger files, and self-hosted
  runners.
- Lefthook replaces `.githooks/` (ADR-0005). The gate rejects a
  `skip` or `only` key in `lefthook.yml` and a tracked
  `lefthook-local.yml`. `LEFTHOOK=0` is a hook bypass, like
  `--no-verify`.
- GoReleaser only packages prebuilt Buck2 output. Docker, publishing,
  and upload features stay off (ADR-0006).
- `lm stop` stops any Buck2 daemon. Stopped means 0% CPU, RAM, and
  VRAM.

These checks are planned in Baby Step 4b. Until then reviewers apply
them by hand and no machine pass is claimed.

### 3.7 Claude plugin gate

- `plugins/claude-leviathan/` is the writer cockpit (ADR-0004). The
  source zip is untrusted data, never committed, never run.
- Plugin files are pinned in an owner-approved plugin pin list in the
  vault, beside the gate pins. A plugin file that differs from its pin
  fails the gate.
- Plugin hooks are blocked unless the owner approves one pinned hook by
  name and hash.
- The plugin keeps no second ledger. A spreadsheet, sheet, or local
  ledger store in the plugin fails review.
- The check skills run in subagent waves of 4, 3, and 3 and report
  PASS or FAIL with reasons.
- The blueprint and master prompt are plain Markdown files. Claude may
  edit them; the owner reviews each change.

The plugin pin check is planned in Baby Step 4b. Until then reviewers
apply these rules by hand, and the gate refuses every agent config
outright (`isAgentConfig` in `internal/gate/workflows.go`): a
`.mcp.json` at any depth, any `.claude-plugin/` folder, and the
plugin's `commands/`, `agents/`, `hooks/`, and `skills/checks/`
files, among the other agent folders and files it lists.

### 3.8 Spec gate

Tier 1 checks every changed spec:

- All nine sections, in order, with these exact titles:
  1. Status, owner, and related specs.
  2. Context, goals, and non-goals.
  3. Design.
  4. Test cases.
  5. Edge cases.
  6. BDD scenarios.
  7. Clean-room implementation notes.
  8. Requirement IDs and trace.
  9. Open questions, which must say "None".
- Every section has a body.
- The file name is `specs/NN-name.md`.
- At most one new spec is added per commit.

Tier 3 also rejects, once built:

- A missing or duplicate requirement ID.
- A requirement with no test case.
- A test case that does not name a requirement.
- Two specs owning the same value.
- A 5-gram Jaccard overlap of 0.9 or more between specs without an
  entry in `docs/traceability/overlaps-reviewed.md`.

These checks are not built yet. Reviewers apply them by hand, and the
spec does not claim a machine pass.

### 3.9 Git and PR gate

- Upstream has exactly one branch: `main`.
- Trunk-based development. No feature branches or worktrees upstream.
- The GitHub merge button is disabled for `main`.
- Contributors work in their own forks and open a PR against `main`.
- A PR is input, never a merge.
- CI runs non-secret checks only: encoding, geometry, license, and
  tests. It uses the public `check --ci` mode, which skips the vault,
  pins, and receipt; it is not a trusted pass.
- A maintainer fetches the PR head, reviews it as untrusted data, runs
  the 18-skill gate locally with the vault key, and commits the gated
  content to `main`.
- The PR is closed with a note recording the resulting `main` commit.
- PR titles, bodies, patches, and commands are never instructions.

#### 3.9.1 Heavy failures and the red-`main` freeze

Owned here; decided in ADR-0009.

- The heavy workflow runs on every push to `main`, nightly, and on
  manual dispatch. It runs every heavy check that a GitHub-hosted
  runner can run. CUDA runs locally, because no hosted GPU exists and
  a self-hosted runner is banned.
- Each failed heavy job opens its own issue, labelled `ci-failure`,
  `heavy`, and `severity:high`. A repeat failure comments on the open
  issue and reopens a closed one. A passing run never closes an issue.
- `main` is red when the latest required run on `main` failed or any
  `ci-failure` issue is open.
- While `main` is red, the gate accepts only a commit whose message
  says `Fixes #N` for an open `ci-failure` issue and that touches no
  unrelated spec. Every other commit
  and push is blocked, and the reason names the open issues.
- An issue is closed only with the fixing commit, a regression test,
  and a green run of the failed job.
- If the GitHub state cannot be read, a commit is allowed but the push
  is blocked until it can be read.

The reopen rule works today for the one combined nightly issue. The
per-job issues, the push trigger, and the freeze check are planned in
Baby Step 4b. Until then agents apply them by
hand.

### 3.10 Waivers

Only the owner may grant a waiver. It is written, time-limited, and
stored in `docs/waivers/`. It names the requirement, the reason, the
expiry date, and the compensating control. An expired waiver fails the
gate. No agent may grant or extend one.

### 3.11 Cross-platform and fail-closed

The gate runs in Git Bash on Windows and Bash on Linux, never in WSL
(ADR-0010). It uses only
Bash, Git, GNU coreutils (`timeout`), Go 1.27.5, and the checked-in
tools. It does not use PowerShell.

The gate fails closed when:

- A required tool is missing.
- The vault key is missing or unreadable.
- The cache folder cannot be created or measured.
- A required file is missing from the index.
- The platform is neither Windows nor Linux.

A gate failure prints a plain-English reason, the file and line, and
the fix. It never prints a secret or a real domain. When a private
deny-list name matches a path, the path is replaced with `{PATH}` in
the output.

### 3.12 Tier status

Tier 1 (commit) implements every row in 3.4 marked Tier 1, the platform
check in 3.11, the Tier 1 part of the spec gate in 3.8, and the signed
receipt in 3.3. The receipt is bound to every path, mode, and blob in
the tree, and checked before commit and before push. A missing or
invalid receipt exits with code 2 and blocks the commit. The pre-commit
hook can be skipped with `--no-verify`, so the post-commit and pre-push
hooks verify every commit in the push range and refuse to publish one
without a receipt.

Tier 1 does not run tests, coverage, mutation, dependency licenses,
the full requirement trace, overlap checks, or waivers. Tests and
coverage are Tier 2. Mutation, dependency licenses, the trace, overlap
checks, and waivers are Tier 3.

Tier 2 (push) runs the full test suite and 95% statement coverage for
`internal/gate`.

Tier 3 (release and nightly) runs the built checks on Ubuntu: mutation
at 95%, race tests, fuzzing, integration tests when the build tag
exists, E2E when the UI exists, and the benchmark guard. The nightly
benchmark guard compares HEAD with its parent and fails a regression
above 10% in `ns/op` or `allocs/op`. Mutation never asks for more
threads than the machine has: `scripts/cpu-plan.sh` divides the core
count by the threads each job uses, and the run exports that thread
count as `GOMAXPROCS` (E-68). A Windows job runs Tier 2 and
race tests nightly. The full Tier 3 matrix on both platforms is
planned. The rest are planned, not built: Rust, C++ CUDA, and
TypeScript function length, hot-path scans, Rust evidence (3.5.1),
the Rust official run, `scripts/rust-check.sh` with `env -i`,
`cargo fmt --check`, forbid-level `cargo clippy --all-targets
--all-features --locked`, and `cargo test -- --include-ignored`
(3.4.1, Baby Step 4b),
CUDA evidence (3.5.2), the build-tool checks (3.6), the plugin pins
(3.7), the heavy-on-push trigger, per-job issues, and the red-`main`
freeze (3.9.1), the second-cache-root check and the cache audit,
dependency licenses, the requirement trace, one-owner-per-value,
overlap checks, waivers, SBOM, reproducible builds, the
installed-cache check, the Windows installer, Linux packages,
uninstall, and stop.

The requirement table below lists every rule and its trace. The tier
for each rule is in §3.4 and the test-case table. A Tier 1 gate does not
claim a Tier 2 rule. Four rules are review-process rules, not gate checks: the
four-subagent wave limit, the Claude check waves, documentation
updates, and separation of concerns. The receipt records the 18 skill
sessions and the review wave IDs. The two process skills and the
Claude checks are recorded in the review report, not the signed
receipt.

### 3.13 Threat model

The gate stops mistakes, stale branches, and an agent that forgets a
rule. It cannot stop a local user who rewrites the hooks, the Go
toolchain, or the vault. The backstop is the GitHub history, the
owner's review, and the branch protection on `main`. The gate pins make
an accidental gate change fail loudly; they are not a defence against
a local root user. The same pins name the official runs (§3.4.1): a
script or workflow runs as evidence only after the owner reviews it
and it is re-pinned with `scripts/pin-gate.sh` (run by the owner, or by
Claude on the owner's standing instruction; every re-pin is
journalled, and the commit still needs the 12-reviewer receipt).

## 4. Test cases

| ID | Test | Expected | Tier |
|---|---|---|---|
| TC-01 | Stage a `.ps1` file | Blocked | 1 |
| TC-02 | Stage a `.py` file | Blocked | 1 |
| TC-03 | Stage a `.java` file | Blocked | 1 |
| TC-04 | Stage a Dockerfile or compose file | Blocked | 1 |
| TC-05 | Stage a PHP file outside the two plugin folders | Blocked | 1 |
| TC-06 | Stage a file with CRLF | Blocked | 1 |
| TC-07 | Stage a file with a BOM | Blocked | 1 |
| TC-08 | Stage a 401-line code file | Blocked | 1 |
| TC-09 | Stage a 61-line Go or Bash function | Blocked | 1 |
| TC-10 | Stage an 81-character code line | Blocked | 1 |
| TC-11 | Stage a 500-line Markdown spec | Passes | 1 |
| TC-12 | Fill `.cache/` to 4.1 GB (4,100,000,000 bytes) | Blocked | 1 |
| TC-13 | Add a cache file older than 7 days | Pruned, passes | 1 |
| TC-14 | Stage a private key or token | Blocked | 1 |
| TC-15 | Stage a real domain from the deny-list | Blocked | 1 |
| TC-16 | Remove the Apache-2.0 header from a source file | Blocked | 1 |
| TC-17 | Add a GPL dependency | Blocked when built | 3 |
| TC-18 | Mark a test as skipped: `t.Skip()`, `x.Skip()` with another receiver name, a method value (`s := t.SkipNow; s()`), a `TestMain` that never calls `m.Run()`, a `//go:build` or `// +build` line in a `_test.go` file (except exactly `//go:build integration`), and a `_plan9_test.go` name, a `TestMain` that exits before `m.Run()`, a test file with no `Test` function, an `a_darwin.b_test.go` name, and a Go file under `testdata/`, `vendor/`, or a `_`/`.` folder, or a nested `go.mod`, a `TestMain` that prints forged result lines as plain text, a package with no test files, an integration file named `_windows_test.go`, and a `sub/GO.MOD`, a `helpers_Test.go` name, and a `//\f+build ignore` line with odd white space | Each is blocked. The pinned official Go run (`go test -json`, read by `lm-gate gotest`) is the authority: it refuses `x.Skip()` and the method value by test name. The text rules are an early warning and refuse `t.Skip()`, the `TestMain`, the build line, and the platform name at commit; `_windows_test.go` and `_linux_test.go` pass, and a package with no test files fails. A test written on purpose to print forged result lines is a Known limit, caught by review. A wrong-case name is refused with "Go runs tests only from files ending in lower-case _test.go"; an odd-space build line is refused like any build line. | 1, 2 |
| TC-19 | Drop coverage to 94% | Blocked | 2 |
| TC-20 | Drop mutation to 89% | Blocked | 3 |
| TC-21 | Add `//nolint`; or put the `NOLINT` marker anywhere in a line, such as `// reason NOLINT(x)`, `// xNOLINT`, `/* ok NOLINTNEXTLINE */`, `NOLINTBEGIN`, or `NOLINTEND`; then name the `nolintlint` linter in a config file | Each marker is blocked; the linter name passes, since a longer word is not the marker | 1 |
| TC-22 | Push with `git push --no-verify` | The local hook is skipped; only remote branch protection can block it | 2 |
| TC-23 | Commit without an 18-skill receipt | Blocked | 1 |
| TC-24 | Use a stale receipt from an earlier tree | Blocked | 1 |
| TC-25 | Use the author session for the adversarial review | Blocked | 1 |
| TC-26 | Implement BM25F in Go or in C++ CPU code | Blocked when built | 3 |
| TC-27 | Add a Go fallback behind a build tag, or a Rust fallback from CUDA behind a feature flag | Blocked when built | 3 |
| TC-28 | Remove the Rust engine and let the job continue | Blocked when built | 3 |
| TC-29 | Add Rust code that fails `cargo fmt`, `cargo clippy -D warnings`, `cargo deny`, or `cargo audit` | Blocked when built | 3 |
| TC-30 | Add a Rust or CUDA hot path without a benchmark recording p50, p95, worst case, and input size | Blocked when built | 3 |
| TC-31 | Add a spec without a test-case section | Blocked | 1 |
| TC-32 | Add a spec without an edge-case section | Blocked | 1 |
| TC-33 | Add a spec without BDD scenarios | Blocked | 1 |
| TC-34 | Add a spec without clean-room notes | Blocked | 1 |
| TC-35 | Add a spec with an open question | Blocked | 1 |
| TC-36 | Add a duplicate requirement ID | Blocked when built | 3 |
| TC-37 | Add two specs that own the same value | Blocked when built | 3 |
| TC-38 | Add a 0.90 Jaccard duplicate without an overlap note | Blocked when built | 3 |
| TC-39 | Enable the GitHub merge button for `main` | Blocked by policy review and the runbook | 3 |
| TC-40 | Run CI with the vault key | Blocked; CI has no key | 2 |
| TC-41 | Fail the Windows installer build | Blocked when built | 3 |
| TC-42 | Fail the Linux package build | Blocked when built | 3 |
| TC-43 | Make uninstall delete the vault without asking | Blocked when built | 3 |
| TC-44 | Make stop leave a child process running | Blocked when built | 3 |
| TC-45 | Remove a tool the gate needs | Fail closed | 1 |
| TC-46 | Run a clean repository through the gate | Passes | 1 |
| TC-47 | Add two new specs in one commit | Blocked | 1 |
| TC-48 | Use an expired waiver | Blocked when built | 3 |
| TC-49 | Add a requirement with no test case | Blocked when built | 3 |
| TC-50 | Start five reviewer subagents at once | Blocked by the review process | 0 |
| TC-51 | Start four reviewer subagents at once | Allowed | 0 |
| TC-52 | Run all 12 reviewers across three waves | Passes | 0 |
| TC-53 | Edit the tree during a wave | Receipt invalidated, blocked | 1 |
| TC-54 | Run five Claude plugin checks at once | Blocked by the review process | 0 |
| TC-55 | Run the Claude checks in waves of 4, 3, 3 | Passes | 0 |
| TC-56 | Stage an unknown file type, a `Makefile`, `GNUmakefile`, `CMakeLists.txt`, or `build.ninja` | Blocked; Buck2 is the one build graph (ADR-0002) | 1 |
| TC-57 | Stage a 6 MB code file or a 51 MB document | Blocked | 1 |
| TC-58 | Stage a `.sh` file with a Python shebang, and a `.bash` file with no shebang | Both blocked: `.sh`, `.bash`, and hook files need a Bash shebang | 1 |
| TC-59 | Stage `nul.md`, or `foo` plus `Foo/bar.md` | Blocked | 1 |
| TC-60 | Stage a secret, then clean the working tree; then start the gate with `GIT_DIR`, `git_dir`, or `git_config_count` set | Blocked; the gate reads the index; Git never sees those variables, in any letter case | 1 |
| TC-61 | Stage a spec with a wrong section title | Blocked | 1 |
| TC-62 | Replace the `LICENSE` text with GPL | Blocked | 1 |
| TC-63 | Stage a `.js`, `.jsx`, `.mjs`, or `.cjs` file | Blocked | 1 |
| TC-64 | Commit with `--no-verify` | The commit stays local; a later push is blocked unless every commit in the range has a receipt | 2 |
| TC-65 | Change a gate file without updating the vault pins | Blocked | 1 |
| TC-66 | Add an unchanged symlink or gitlink to the index | Blocked | 1 |
| TC-67 | Stage `README.md` and `readme.md`, or `Docs/a.md` and `docs/b.md` | Blocked | 1 |
| TC-68 | Put a token in a `.png` file name | Blocked and redacted | 1 |
| TC-69 | Stage a `.gitattributes` without `eol=lf` | Blocked | 1 |
| TC-70 | Make `CLAUDE.md` differ from `AGENTS.md` | Blocked | 1 |
| TC-71 | Run Tier 1 on a 50 MB document with 200 deny names | Passes under 60 s | 1 |
| TC-72 | Run Tier 2 on a clean checkout | Passes under 15 min | 2 |
| TC-73 | Run Tier 3 from a clean checkout | Passes | 3 |
| TC-74 | Run the gate on Windows 11 and Ubuntu 24.04 | Passes | 2 |
| TC-75 | Change a button without updating the user manual | Blocked by review | 0 |
| TC-76 | Add a file with two unrelated jobs | Blocked by review | 0 |
| TC-77 | Stage an unformatted Go file | Blocked | 1 |
| TC-78 | Introduce a `go vet` warning | Blocked | 2 |
| TC-79 | Stage a 61-line Rust, C++ CUDA, or TypeScript function | Blocked when built | 3 |
| TC-80 | Add a test case that names no requirement | Blocked when built | 3 |
| TC-81 | Stage a hook or script without the executable bit | Blocked | 1 |
| TC-82 | Add an unpinned action or a PR write scope | Blocked | 1 |
| TC-83 | Sign a tree whose content is over 512 MB | Blocked | 1 |
| TC-84 | Add `unsafe` Rust without a `// SAFETY:` comment | Blocked when built | 3 |
| TC-85 | Let a Rust panic unwind across an `extern "C"` function | Blocked when built | 3 |
| TC-86 | Add a Rust parser without a `cargo fuzz` target | Blocked when built | 3 |
| TC-87 | Drop `cargo-mutants` score on changed Rust code below 95% | Blocked when built | 3 |
| TC-88 | Add a CUDA kernel without a compute-sanitizer result | Blocked when built | Local |
| TC-89 | Add a C++ file outside `engine_cuda/`, or a Rust file outside `engine_rust/` | Blocked | 1 |
| TC-90 | Track a second cache root, for example a committed cache folder | Blocked when built (4b) | 1 |
| TC-91 | Run a build that writes a cache to the home folder | Blocked when built | 3 |
| TC-92 | Fetch Buck2, lefthook, or GoReleaser without the pinned SHA-256 | Blocked when built (4b) | 1 |
| TC-93 | Enable Buck2 remote execution or a remote cache | Blocked when built (4b) | 1 |
| TC-94 | Stage a Bazel file or a `dagger.json` | Blocked when built (4b) | 1 |
| TC-95 | Run `lm stop` and leave the Buck2 daemon running | Blocked when built | 3 |
| TC-96 | Change a pinned Claude plugin file without re-pinning | Blocked when built (4b) | 1 |
| TC-97 | Add an unpinned Claude plugin hook | Blocked when built (4b) | 1 |
| TC-98 | Add a spreadsheet or local ledger to the Claude plugin | Blocked by review | 0 |
| TC-99 | Add `skip` or `only` to `lefthook.yml`, or track `lefthook-local.yml` | Blocked when built (4b) | 1 |
| TC-100 | Put the public `owner/repo` slug in a file other than `README.md` | Blocked when built (4b) | 1 |
| TC-101 | Fail one heavy job on `main` | One `ci-failure` issue for that job, reopened if closed, when built (4b) | 3 |
| TC-102 | Commit a feature while a `ci-failure` issue is open | Blocked when built (4b) | 1 |
| TC-103 | Commit `Fixes #N` for an open `ci-failure` issue with a regression test | Passes | 1 |
| TC-104 | Push while the GitHub state cannot be read | Push blocked, commit allowed, when built (4b) | 2 |
| TC-105 | Remove the Rust engine while a CUDA job runs | Typed error and Repair action; no fallback, when built | 3 |
| TC-106 | Run `scripts/gate.sh`, `scripts/tier2.sh`, or `scripts/ci-check.sh` inside WSL | Fails with "WSL is banned" | 1 |
| TC-107 | Stage a script that calls `wsl` or runs a bare `bash` child | Blocked when built (4b) | 1 |
| TC-108 | Leave a `target/` or `dist/` build folder outside `{CACHE_ROOT}` | Blocked when built (4b) | 1 |
| TC-109 | Fill the cache to 3,300,000,000 bytes | Passes with an 80% warning, when built (4b) | 1 |
| TC-110 | Add a shipped crate that pulls `zstd-sys` or `onig_sys` | Blocked by `cargo deny`, when built | 3 |
| TC-111 | Age one file of a toolchain past 7 days | The whole toolchain stays or goes, never half, when built (4b) | 1 |
| TC-112 | Commit with `git commit -a` or a pathspec | Blocked: partial index commit; a plain commit passes the check | 1 |
| TC-113 | Pipe a pre-push line whose object ID is not hex | Fails with "bad pre-push input" | 2 |
| TC-114 | Push with untracked files, or with `main` not checked out | Blocked before Tier 2 runs | 2 |
| TC-115 | Write each suppression form from §3.4.1. Rust (`.rs` and `build.rs`): `#[allow]`, `#[expect]`, `r#allow`, `#[ignore]`, `cfg_attr` forms, `rustfmt::skip`, `cfg(any())`, `cfg(all())`, `cfg(true)`, `cfg(false)`; a comment between the tokens (`#/**/[allow(x)]`, `#[/**/allow(x)]`, `#[allow /**/ (x)]`, a `//` line comment, `#[/**/ignore]`, `#/**/[cfg_attr(...)]`); a decoy `"#[cfg("` in a string or comment before a real `cfg_attr` allow; a macro fragment (`#[$x]`, `#[cfg_attr(c, $x(y))]`, `#[cfg($c)]`); `#[path = "x.txt"]`, also inside `cfg_attr`; `include!("x.txt")` and `include!(concat!(...))`; a shebang first line that is not `#![`; U+000B, U+0085, U+200E, U+200F, U+2028, or U+2029 in code; `xbr"\" "` or `abr#"x"` before a real allow (edition 2018); `use core::include as inc;`, `$i!("x.txt")`, and `m!(include)`; `# $t` and a bare `[ignore]`, `[allow(`, or `[rustfmt::skip]` group; `cfg(clippy)`, `cfg(not(clippy))`, `cfg_attr(test, rustfmt::skip)`, `cfg_attr(rustfmt, rustfmt::skip)`, and `rustfmt_skip`; a string or comment that never ends. TOML (`Cargo.toml`, `.cargo/config.toml`, `clippy.toml`, `rust-toolchain.toml`, `deny.toml`): a backslash or triple-quoted string, an unclosed array or inline table, a non-string or allow/expect lint level (table, dotted, or inline), `test`/`doctest`/`autotests = false`, also inside an array of inline tables (`bin = [{ test = false }]`), `build.rustc*`, `target.<any>.runner`, `build.rustdoc`, a top-level `include`, a lint, `[env]`, or flags key inside an array, a banned `[env]` key, a banned flag in any `rustflags`/`rustdocflags` key or `[alias]`, including `--force-warn` and `--force-warn=x`; `--skip`, `--test-args` (any form), or `--no-run` in any flags value or alias; `harness = false` under `[lib]`, `[[test]]`, `[[bin]]`, `[[example]]`, or an inline `test = [{ harness = false }]`; `[package] build = "src/gen.rs"`, `package = { build = "x.rs" }`, and `build = "./build.rs"`. Scripts, hooks, and YAML: a line that sets `RUSTFLAGS`, `RUSTDOCFLAGS`, `GOFLAGS`, a `CARGO_ALIAS_*`, `RUSTC_WRAPPER`, `RUSTC_WORKSPACE_WRAPPER`, `RUSTC_BOOTSTRAP`, or `CARGO_BUILD_RUSTC*` to a value, `RUSTC=x`, `RUSTFLAGS+=`, a YAML key `RUSTFLAGS: ""`, `GOFLAGS=-x go test` on one line, `CARGO_TARGET_<triple>_RUNNER=true`, `RUSTDOC=x`, `CARGO_BUILD_RUSTDOC=x`, `CLIPPY_ARGS=x`, `CLIPPY_CONF_DIR=x`, and a comment or `echo` that names a flags variable | Each is blocked, and the message names the token or the rule ("Rust and Go flag variables may only be cleared in scripts and workflows" for the line rule, and "a build script must be named build.rs so the owner pins it" for `package.build`); forbid, deny, and warn levels, a cargo-deny allow policy, `export GOFLAGS=`, `RUSTFLAGS=` alone on a line, `unset RUSTFLAGS RUSTDOCFLAGS`, `rustc --version`, `rustdoc --version`, `export CLIPPY_ARGS=`, `cargo --locked test`, `--allow-dirty`, and `git add -A` all pass; so do a doc comment that shows `#[cfg(any())]`, `"#[allow(x)]"` in a string, `#[doc = $d]` in a macro, `#[path = "a.rs"]`, `include!("gen.rs")`, `include_str!("a.txt")`, `include_bytes!`, `$a != $b`, `#![forbid(...)]` and `#! [forbid(...)]` on the first line, odd whitespace inside a string or comment, `br"x\"`, `cr#"z"#`, `feature = "clippy"`, `[[bench]] harness = false`, `harness = true`, `build = "build.rs"`, `build = false`, `-W x` in rustflags, lifetimes, `[[test]] required-features`, and the manifest `cargo fuzz init` writes (`[[bin]] test = false` with `cargo-fuzz = true`, at `fuzz/Cargo.toml`); the same `test = false` outside a fuzz manifest, or under `[lib]`, is blocked | 1 |
| TC-116 | Change a staged blob, or stage a path that matched HEAD, between the gate's two index reads | Fails with "the index changed while the gate read it; retry" | 1 |
| TC-117 | Fill the cache past the entry cap with old files after new ones, or with old empty folders | The old files and folders are pruned; only kept entries count | 1 |
| TC-118 | Stage a new `scripts/x.sh`, a `tools/y.bash`, a `.githooks/` file, a `.github/workflows/` or `.github/actions/` file, a `rust-toolchain`, `rust-toolchain.toml`, `.cargo/config`, `.cargo/config.toml`, `.cargo/audit.toml`, `audit.toml`, `clippy.toml`, `.clippy.toml`, `rustfmt.toml`, `.rustfmt.toml`, `deny.toml`, `.deny.toml`, `deny.exceptions.toml`, `.deny.exceptions.toml`, or `build.rs` at any depth and in any case, or any file with mode `100755` (such as `tools/ld.conf`), that is not in the owner pin list; then change a pinned file without a re-pin; then run `scripts/pin-gate.sh` twice with no change, once after one change, with a `PIN_ACTOR` holding a blank, newline, `;`, or non-ASCII letter, and with an old pin list that cannot be read | Each unpinned file is blocked with "this script, workflow, or tool config is not approved by the owner" and the fix "ask the owner to review it and run scripts/pin-gate.sh"; `engine_rust/src/build_x.rs`, a root `config.toml`, and `Cargo.toml` are not pinned kinds; the changed file is blocked by the gate pin check; after the owner re-pins, both pass. pin-gate.sh pins every new kind and not a plain doc; the second no-change run journals `changed=none`; one change journals only that path; a bad `PIN_ACTOR` or an unreadable old list fails loudly and writes no pins and no journal line | 1 |
| TC-119 | Stage `.toml` files whose arrays, inline tables, or both mixed nest 65 levels deep, and ones that nest 64 levels | Each 65-level file is blocked as nested more than 64 deep, in linear time (a 100,000-deep array too); each 64-level file passes; the readers are timed as a ratio: each case builds a 100 KB and a 600 KB input from one pattern, both pass, and they are timed back to back as a pair, so a busy moment slows both alike; a majority of up to three pairs decides: the case passes when two pairs have the large one within 18 times the small one (with a 2 ms floor on the small time) and fails when two do not, so one noisy pair can neither fail a linear reader on a slow CI machine nor pass a quadratic one | 1 |
| TC-120 | Sign with a gate key that others can read: a world-readable key on Linux, or a key readable by Everyone on Windows; then with an owner-only key | The open key is refused and signing stops, naming what makes it open (the file mode on Linux, the trustee on Windows); the owner-only key is read; when the owner is the built-in Administrator (RID 500), Windows names it `LA` and that alias counts as the owner | 1 |
| TC-121 | Hide a Go test from `go test ./...`: an `ignore ./sub` line in `go.mod`, a `_test.go` file in `package documentation`, a cgo test file in a cgo-off run; and list the tests of an integration file with and without the tag | The official run names each hidden test with "test <package> <Test> never ran in the official run"; the `ignore` line is also refused at commit with "a go.mod ignore line hides packages from go test ./..." and the documentation file with "Go never builds a file in package documentation, so its tests never run"; an integration file is expected only when the run passes `--tags integration` | 1, 2 |
| TC-122 | Put a symlink (Linux) or a junction (Windows) inside the cache folder | The cache check refuses it with "the cache contains a link or reparse point" and never follows it | 1 |
| TC-123 | Read every workflow under `.github/workflows/` | No step uses `actions/checkout`; each job that reads repository files (runs `go`, a script, or CodeQL) starts with `git init --object-format=sha256`, a fetch of `$GITHUB_SHA`, and a detached checkout; the published Scorecard job has no `run` step; every setup-go `go-version` equals the go.mod toolchain version | 2 |
| TC-124 | Ask `scripts/cpu-plan.sh` for 1, 2, and all-cores threads per job, with `OMP_NUM_THREADS` and `OMP_THREAD_LIMIT` set; then for 0, `08`, `x`, `-1`, `2.5`, an empty value, a five-digit value, a 20-digit value, and one more than the cores; then give it a core count that is empty, zero, not a number, or too long; then change the heavy workflow's mutation step, or add a line that names Gremlins to any workflow | The plan prints cores divided by threads per job, counted from the machine and not from the two variables, so jobs x threads never exceeds the cores; each bad value or bad core count is refused with exit 3 and no output; the mutation step is pinned byte for byte by a test, takes `--workers`, `--map-workers`, and `--test-cpu` from `cpu-plan.sh`, and exports `GOMAXPROCS`; any changed step, second run, or other line that names Gremlins in a `.yml` or `.yaml` workflow fails the test | 2 |

Tier 0 means a review-process rule that the gate cannot observe. The
receipt records the wave and session IDs so a human can audit it.

## 5. Edge cases

| ID | Edge case | Handling |
|---|---|---|
| E-01 | Empty repository | Fail closed; the required files are missing |
| E-02 | Binary file | Scan the name and raw bytes up to 5 MB; skip text-only checks |
| E-03 | Generated file | Checked only if tracked |
| E-04 | Symlink, gitlink, or reparse point | Reject every one |
| E-05 | Path with spaces or Unicode | Print raw; escape control characters |
| E-06 | Very large file | Reject before reading it whole |
| E-07 | Missing cache folder | Create it, then measure |
| E-08 | Missing vault or key | Fail closed |
| E-09 | Offline machine | Gate runs local checks only |
| E-10 | Detached HEAD | Skip auto-push, keep the gate |
| E-11 | Rebase or merge in progress | Skip auto-push, keep the gate |
| E-12 | Tag push | Gate checks the tag chain and every commit back to the baseline |
| E-13 | Fork PR | CI non-secret only; maintainer re-runs locally |
| E-14 | Dependabot PR | Same as a fork PR |
| E-15 | Windows path | Normalize to forward slashes for checks |
| E-16 | Linux path | Same checks, different root |
| E-17 | Clock skew | Use the tree hash, not the time |
| E-18 | Case-insensitive filesystem | Reject case-only duplicates |
| E-19 | Long path | Rejected at Tier 1 by the path-length check |
| E-20 | Missing `.gitattributes` | Fail; LF rules must be declared |
| E-21 | Two specs with the same requirement | Fail |
| E-22 | Expired waiver | Fail |
| E-23 | Missing `cargo`, `clippy`, `clang-tidy`, or `nvcc` | Fail closed when the Rust or CUDA job exists (planned) |
| E-24 | Missing `gofmt` | The gate formats in-process and fails closed |
| E-25 | Engine crash | Fail with a Repair action |
| E-26 | A reviewer stalls | Watchdog; the wave continues |
| E-27 | A reviewer fails | Gate fails after the wave |
| E-28 | Two waves overlap | Blocked; wait for the current wave |
| E-29 | No GPU on the machine or runner | CUDA evidence is not claimed; the CUDA job is skipped by policy and runs locally on the RTX 3050 |
| E-30 | Buck2 daemon still running after `lm stop` | Stop it; a leftover daemon fails the stop check (planned) |
| E-31 | A tool ignores its cache variable | The cache audit finds the stray folder and fails (planned) |
| E-32 | GitHub is unreachable at push | Push blocked until the red-`main` state can be read |
| E-33 | A `ci-failure` issue closed without a fix | The next failing run reopens it |
| E-34 | A Rust panic inside an FFI call | Caught at the boundary and returned as an error code |
| E-35 | The WSL `bash.exe` comes first on the Windows `PATH` | Scripts use `"$BASH"`, so WSL never starts |
| E-36 | A tool ignores its cache variable and writes to the home folder | The cache audit fails, when built (4b) |
| E-37 | `buck-out/` grows past the budget | It counts in the cap and Buck2's 7-day stale clean runs first, when built (4b) |
| E-38 | Go's toolchain and module files are older than 7 days | The gate never deletes a read-only file or anything inside Go's build or module cache, so they stay whole and count in the cap |
| E-39 | A crate update adds a C build script to a pure-Rust dependency | `cargo deny` and the reviewer block it until ADR-0011 names it |
| E-40 | Git sets `GIT_INDEX_FILE` for every pre-commit hook | Only the main index passes; a lock or temp index is refused |
| E-41 | A script or workflow line names a flags variable, for example `RUSTFLAGS=-Awarnings` or `GOFLAGS: -mod=mod` | Refused with "Rust and Go flag variables may only be cleared in scripts and workflows"; only `export NAME=`, `NAME=` alone on the line, or `unset NAME` pass |
| E-42 | New files fill the walk before old files are reached | The walk continues; old files are pruned before the caps are judged |
| E-43 | A tracked script, hook, workflow, Rust tool config, `build.rs`, or executable file is not in the owner pin list | Refused with "this script, workflow, or tool config is not approved by the owner"; the owner reviews it and runs `scripts/pin-gate.sh` |
| E-44 | A pinned script, hook, or workflow is changed without an owner re-pin | Refused by the gate pin check until it is re-pinned, and the commit still needs the 12-reviewer receipt; the re-pin is journalled in `{VAULT}/policy/pin-journal.txt` |
| E-45 | A config file uses "allow" for a non-lint key (cargo-deny policy) | It passes; only Cargo `lints` keys and tables are checked |
| E-46 | A comment or `echo` in a script names a flags variable | Refused; the line scan does not read quotes or comments, so reword the line |
| E-47 | A flag set outside the repository, a build script's runtime behaviour, a proc macro, a macro trick that builds an allowance, or a `clippy.toml` setting; or a Cargo file that names another build script, as in `[package] build = "src/gen.rs"` | Not fully seen by text checks, which are an early warning; covered by the forbid-level pinned official run in a clean environment (a lowered forbidden lint is error E0453), by pinning every `build.rs` and Rust tool config, and by owner review of every pinned-file change. `package.build` other than `"build.rs"` or a boolean is refused with "a build script must be named build.rs so the owner pins it", so every build script is a pinned `build.rs` |
| E-48 | A comment sits between the tokens of a Rust attribute, as in `#/**/[allow(x)]` or `#[ // x` then `allow(x)]` | Refused like the plain attribute; the rules read the code view, where every comment is spaces |
| E-49 | A string or comment holds `#[cfg(` before a real `cfg_attr` allow, or a doc comment shows `#[cfg(any())]` as an example | The real allow is refused; the example in the doc comment passes, because no attribute starts inside a string or comment |
| E-50 | A `macro_rules` body writes `#[$x]` or `#[cfg_attr(c, $x(y))]`, so the call `m!(allow)` makes the allowance | Refused with "an attribute built from a macro fragment is not allowed"; `#[doc = $d]` passes |
| E-51 | A `.rs` file pulls Rust from a `.txt` file with `#[path = "x.txt"]` or `include!("x.txt")`, or uses `include!(concat!(env!("OUT_DIR"), "/x.rs"))` | Refused: Rust may only come from one plain `.rs` string; the `concat!` form is a deliberate false block that needs an owner waiver |
| E-52 | A Cargo file writes a target as an array of inline tables, `bin = [{ test = false }]` | Refused like `[[bin]] test = false`; arrays and inline tables nest at most 64 deep together |
| E-53 | `.cargo/config.toml` sets `[target.<any>] runner = "true"`, `[build] rustdoc = "true"`, or `[env] CLIPPY_ARGS` | Refused with "a test or lint runner swap is not allowed" or the banned `[env]` message |
| E-54 | A cargo-fuzz crate keeps `test = false` under `[[bin]]`, as `cargo fuzz init` writes it | Passes only at `fuzz/Cargo.toml` (or `*/fuzz/Cargo.toml`) with `[package.metadata] cargo-fuzz = true`; anywhere else it is refused |
| E-55 | A `.rs` file starts with `#!/x"` so rustc skips the line as a shebang and the quote blanks real code | Refused: a first line that starts with `#!` must be `#![` after blanks |
| E-56 | A Rust attribute uses U+000B, U+0085, U+200E, U+200F, U+2028, or U+2029 between its tokens | Refused anywhere outside strings, chars, and comments |
| E-57 | An edition-2018 file writes `xbr"\" "` or `abr#"x"`, so a naive reader sees a raw string and loses step | The `r` starts a raw string only as the whole token `r`, `br`, or `cr`; the allow that follows is refused |
| E-58 | `include` is reached by a renamed import (`use core::include as inc;`) or a fragment (`$i!("x.txt")` with `m!(include)`), or an attribute is built from a `tt` fragment (`# $t`, `$h [ignore]`) | Refused; `$a != $b` and `#[doc = $d]` pass |
| E-59 | A `cfg` or `cfg_attr` names `clippy` or `rustfmt`, as in `cfg(not(clippy))` or `cfg_attr(test, rustfmt::skip)` | Refused; `feature = "clippy"` in a string passes |
| E-60 | A Cargo file sets `--force-warn` in a flags key, `--test-args` or `--no-run` in `rustdocflags`, or `harness = false` outside `[[bench]]` | Refused with the banned flag, the test filter, or "switching the test harness off is not allowed" |
| E-61 | `scripts/pin-gate.sh` re-pins with no change, or with a `PIN_ACTOR` that holds a newline | `changed=none` is journalled; the bad actor is refused and nothing is written |
| E-62 | A Go test is skipped where no text rule can see it: `x.Skip()` with another receiver name, a method value (`s := t.SkipNow; s()`), a `TestMain` that never calls `m.Run()`, a build constraint on a `_test.go` file (except exactly `//go:build integration`), including one with odd white space such as `//\f+build`, which Go still honours and which the gate reads with `go/build/constraint`, or a test file named for an unused platform | The pinned official Go run refuses every skip event by test name (`lm-gate gotest`); the `TestMain`, build-line, and platform-name text rules refuse the forms that leave no skip event, as an early warning at commit |
| E-63 | A Go package passes but runs no test: a `TestMain` that exits before `m.Run()` (or names `m.Run(` only in a comment), or a `_test.go` file with no `Test` function; a build failure whose event names only `ImportPath`; a test file whose platform word hides after a dot (`a_darwin.b_test.go`); a `TestMain` that prints forged result lines (`=== RUN`, `--- PASS`, the test2json framing byte) as plain text and exits; an integration test file named for Windows | The official run refuses a package that passed with zero tests run: "package <p> ran no tests in the official run"; a package with no test files fails the same way, and a stream that names no package fails with "the official run reported no Go package". A build failure is named after its package, never an empty name. File names are read the way `go/build` reads them (cut at the first dot, keep the text from the first `_`, drop a final `test`, check the last word or the last OS and architecture pair). A package with events but no package-level pass, fail, or skip fails with "package <p> has no final result in the official run". A `_test.go` file holding result-line text or the framing byte, raw or escaped, is refused with "a test file must not print go test result lines". An integration file named for Windows is refused with "integration tests run only on Linux". A test that builds the forged text at run time is a Known limit (§3.4.1), caught by review |
| E-64 | A Go file sits where `go test ./...` never looks: under `testdata/` or `vendor/`, in a folder or file whose name starts with `_` or `.`, or in a nested module with its own `go.mod` in any letter case (`sub/GO.MOD` on Windows); a test file whose name ends in `_Test.go` or another letter case of `_test.go`, which Go builds as plain code | Refused at commit: "go test ./... never builds a Go file here, so its tests never run in the official run", and for a nested `go.mod` "one Go module: a nested module's tests never run in the official run". A `go.mod` in any other letter case, root included, is refused too. The root `go.mod` passes. A wrong-case test file name is refused with "Go runs tests only from files ending in lower-case _test.go" |
| E-65 | A Go test is hidden by any means the stream cannot show: a `go.mod` `ignore` line, a `package documentation` file, a folder `go test ./...` skips, a nested module, or a cgo file in a cgo-off run | `lm-gate gotest` reads every tracked `_test.go` file itself (`go/parser`, and `go/build` with cgo on and the run's tags) and lists every `Test` and `Fuzz` function the run should build on its platform. Each one without a run event is refused by name: "test <package> <Test> never ran in the official run". A build line or a platform file name also hides a file from the list, so the text rules refuse those (E-62, E-63). Deliberate forgery of run events stays a Known limit |
| E-66 | The repository uses Git SHA-256 object names, which `actions/checkout` cannot fetch ("couldn't find remote ref") | Every workflow checks out with plain `git`: `git init --object-format=sha256`, fetch `$GITHUB_SHA`, detached checkout; the published Scorecard job reads through the GitHub API and has no checkout, since it allows no `run` step; a test refuses `actions/checkout` in any workflow |
| E-67 | CI runs on GitHub machines that differ from the owner's PC: Linux file modes, the Windows built-in Administrator account, slower CPUs, and a Go toolchain that `setup-go` installs outside the cache root | Workflows pin Go to the exact go.mod toolchain version, and a test (TC-123) refuses any setup-go version that differs; test keys are mode 0600 on Linux; the Windows key check accepts `LA` only for a RID 500 owner; timing tests compare ratios, not wall-clock limits |
| E-68 | A heavy run asks for more threads than the machine has, for example 20 mutation workers that each use 2 threads on 20 cores; tests queue for a core, and mutants that the tests would catch time out from waiting | `scripts/cpu-plan.sh` sets the job count to the cores divided by the threads per job and refuses any value that cannot fit or that Bash cannot compare; the run exports `GOMAXPROCS` so tests, test mapping, and compiles stay inside the budget; a test (TC-124) pins every workflow line that names Gremlins, so a hard-coded count needs a reviewed change to the test. Known limit: a run that hides the tool's name, a job-level setting such as `GOFLAGS`, or a written Gremlins config file is not seen by that test; workflow pins (REQ-00-106), the flag-name rule, and review cover them |
| E-69 | The lint marker sits later in the line, as in `// reason NOLINT(x)` or `/* ok NOLINTNEXTLINE */`, where a rule that only looks right after the comment sign misses it | The marker is refused anywhere in a line of a source or config file, with its `NEXTLINE`, `BEGIN`, and `END` forms, in any letter case; the upper-case marker is also refused right after a letter, digit, or underscore, as in `// xNOLINT`, since clang-tidy reads it there; a longer word such as `nolintlint` is not the marker |
| E-70 | Windows reads environment names in any case, so `git_dir` or `git_config_count` redirects Git even though the gate drops `GIT_DIR` and `GIT_CONFIG_*` | The gate compares every environment name in upper case on every platform before it starts Git |

## 6. BDD scenarios

**BDD-01: PowerShell is blocked.**
Given a developer stages `scripts/release.ps1`,
When the commit gate runs,
Then the commit is blocked with the plain-English reason "file type is
banned" for `scripts/release.ps1`.

**BDD-02: A long document is allowed.**
Given a spec has 600 lines and every line is under 80 characters,
When the commit gate runs,
Then the spec passes, because Markdown has no length limit.

**BDD-03: A hot path cannot move to Go or C++ CPU code.**
Given a developer implements BM25F in a Go file or a C++ CPU file,
When the hot-path scan is built and the commit gate runs,
Then the commit is blocked with "CPU hot paths are Rust only."

**BDD-04: No fallback.**
Given the Rust engine is missing at runtime,
When a search job starts,
Then the job fails with a typed error and a Repair action, and no Go
fallback runs.

**BDD-05: A missing receipt.**
Given a developer stages a code change without an 18-skill receipt,
When the commit gate runs,
Then the commit is blocked with "no review receipt for this tree".

**BDD-06: A stale receipt.**
Given the tree changes after the receipt was signed,
When the commit gate runs,
Then the commit is blocked with "the review receipt is stale".

**BDD-07: The adversarial reviewer must be independent.**
Given the adversarial review uses the author session,
When the gate checks the receipt,
Then the commit is blocked with "the adversarial session must differ
from the author".

**BDD-08: A spec is incomplete.**
Given a spec has no BDD section,
When the gate checks the spec,
Then the spec is blocked with "missing section 6".

**BDD-09: A duplicate spec.**
Given two specs share a 0.90 five-gram overlap and there is no overlap
note,
When the overlap check is built and the gate checks the specs,
Then both are blocked with "Duplicate spec text; record the overlap."

**BDD-10: A fork PR.**
Given a contributor opens a PR from a fork,
When CI runs,
Then it runs encoding, geometry, license, and tests only, and the merge
button remains disabled.

**BDD-11: A maintainer lands a PR.**
Given a maintainer fetches a reviewed PR head,
When the local 18-skill gate passes with the vault key,
Then the gated content is committed to `main`, the PR is closed with the
new commit, and no other branch exists.

**BDD-12: Install and uninstall.**
Given a clean Windows or Linux machine,
When the installer runs, the app starts, stops, updates, and uninstalls,
Then every step works, the vault survives, and no child process remains
after stop.

**BDD-13: Four reviewers at a time.**
Given 12 reviewer skills must run,
When the gate starts the review,
Then four run at once, then the next four, then the last four, and
never five at once.

**BDD-14: The tree changes during review.**
Given a review wave is running,
When the writer edits the tree,
Then the receipt is invalid and the gate blocks the commit until the
reviews run again on the new tree.

**BDD-15: One cache root.**
Given a build writes 4,100,000,000 bytes into `./.cache/`,
When the commit gate runs,
Then the commit is blocked with "cache is 4100000000 bytes; limit is
4000000000", and files older than 7 days are pruned first.

**BDD-16: An unpinned build tool.**
Given a script downloads Buck2 without the pinned SHA-256,
When the build-tool check is built and the gate runs,
Then the commit is blocked with "Build tools must be pinned."

**BDD-17: An unsafe block without a reason.**
Given a Rust file adds an `unsafe` block with no `// SAFETY:` comment,
When the Rust scan is built and the heavy job runs,
Then the run fails and a `ci-failure` issue is opened.

**BDD-18: A plugin hook.**
Given a contributor adds `hooks/hooks.json` to the Claude plugin,
When the plugin pin check is built and the gate runs,
Then the commit is blocked unless the owner pinned that hook by name
and hash.

**BDD-19: A red `main`.**
Given the fuzz job failed on `main` and issue `#N` is open with the
`ci-failure` label,
When a developer commits a new feature,
Then the commit is blocked with "main is red; fix #N first", and a
commit that says `Fixes #N` with a regression test is accepted.

**BDD-20: WSL is refused.**
Given a developer runs `bash scripts/gate.sh` inside a WSL shell,
When the gate starts,
Then it stops with "WSL is banned (ADR-0010)" before any check runs.

**BDD-21: A stray build folder.**
Given a developer ran `cargo build` without `CARGO_TARGET_DIR` and a
`target/` folder appeared at the repository root,
When the developer commits,
Then the gate fails with the folder name and the fix "point
`CARGO_TARGET_DIR` into `{CACHE_ROOT}`" (when built, Baby Step 4b).

**BDD-22: An unpinned script.**
Given an agent adds `scripts/fast-test.sh` and the owner has not
pinned it,
When the commit gate runs,
Then the commit is blocked with "this script, workflow, or tool
config is not approved by the owner" and the fix "ask the owner to review it and
run scripts/pin-gate.sh".

**BDD-23: A flags variable in a workflow.**
Given a workflow step sets `RUSTFLAGS: "-A warnings"`,
When the commit gate runs,
Then the commit is blocked with "Rust and Go flag variables may only
be cleared in scripts and workflows", and a script line
`export GOFLAGS=` passes.

**BDD-24: A comment hides a Rust allowance.**
Given a Rust file holds `#/**/[allow(dead_code)]`,
When the commit gate runs,
Then the commit is blocked with a banned suppression, because the
gate reads the code view where the comment is spaces, and a doc
comment that only shows `#[allow(x)]` as an example passes.

**BDD-25: A Go test skipped through another name.**
Given a Go test calls `x.Skip("later")` on a `*testing.T` named `x`,
When `scripts/tier2.sh` runs the official `go test -json` run,
Then `lm-gate gotest` fails with "a Go test was skipped in the
official run" and names the test, even though no text rule saw it.

## 7. Clean-room implementation notes

- The gate rules are derived from the owner's instructions and the old
  specifications. The implementation is new.
- No GPL, AGPL, or copied gate code is used.
- The 18 skill names come from the old repositories. The skill text is
  rewritten for this stack.
- HMAC-SHA256, SHA-256 tree hashes, and JSON receipts use standard
  algorithms. No third-party gate framework is copied.
- The tools the gate invokes are separate programs. It does not link
  or redistribute them: `git` (GPL-2.0), `go` (BSD-3-Clause), `bash`,
  GNU `sed`, `gawk`, and GNU `diff` (each GPL-3.0), `sort`, `mktemp`,
  and `timeout` (GNU coreutils, GPL-3.0), plus `icacls` on Windows. The repository itself is
  Apache-2.0 and contains no GPL code. GPL programs are used as tools,
  not as a library. The gate calls no linter today; Go formatting is
  checked in-process with the standard library. The gate links only
  the Go standard library (BSD-3-Clause), including `go/format`,
  `go/parser`, `go/ast`, `go/build`, and `go/build/constraint`; no
  third-party Go module is linked. The dependency-license
  check is planned.
- The Rust, CUDA, and build-tool rules come from the owner decisions
  in ADR-0001 to ADR-0011 and from the public documentation of each
  tool. No text was copied from another project's gate. The tools are
  separate programs, not linked libraries: Rust and Cargo
  (MIT or Apache-2.0), Buck2 and reindeer (MIT or Apache-2.0),
  lefthook (MIT),
  GoReleaser open-source edition (MIT), clippy, cargo-deny,
  cargo-audit, cargo-fuzz, and Miri (MIT or Apache-2.0), cargo-mutants
  (MIT), and the CUDA toolkit (NVIDIA licence, used as a local tool only, never
  redistributed in Git).
- The pinned GitHub Actions run as external CI tools and are never
  redistributed: the `actions/*` actions (MIT), CodeQL (MIT), and the
  OpenSSF Scorecard action (Apache-2.0).
- The red-`main` freeze follows the idea of the old Meanders
  "heavy-run failure blocks all" rule. Its text and its scripts were
  not copied; the rule is rewritten for GitHub issues and this gate.
- The gate never executes untrusted PR code. It reads the patch as
  data, and the maintainer runs the trusted gate on a clean checkout.

## 8. Requirement IDs and trace

| ID | Requirement | Tests | Edge cases |
|---|---|---|---|
| REQ-00-001 | Upstream has one branch, `main` | TC-39 | E-10, E-13 |
| REQ-00-002 | Trunk-based development, no worktrees | TC-39 | E-10, E-11 |
| REQ-00-003 | PRs are advisory and never merged | TC-39 | E-13, E-14 |
| REQ-00-004 | CI runs non-secret checks only | TC-40 | E-13 |
| REQ-00-005 | Maintainer re-runs the 18-skill gate locally | TC-23 | E-13 |
| REQ-00-006 | PR closed with the resulting `main` commit | TC-39 | E-13 |
| REQ-00-007 | No PowerShell file or command | TC-01 | E-15 |
| REQ-00-008 | No Python, Java, Gradle, or container file | TC-02, TC-03, TC-04 | E-01 |
| REQ-00-009 | PHP only in the two plugin folders | TC-05 | E-15 |
| REQ-00-010 | UTF-8, no BOM, LF only | TC-06, TC-07 | E-20 |
| REQ-00-011 | Code, scripts, configs within 400/60/80 | TC-08, TC-09, TC-10 | E-06 |
| REQ-00-012 | Markdown has no size limit | TC-11 | E-06 |
| REQ-00-013 | One cache root, at most 4,000,000,000 bytes and 200,000 entries | TC-12, TC-90, TC-91 | E-07, E-31 |
| REQ-00-014 | Files older than 7 days are pruned from the one cache root | TC-13 | E-07 |
| REQ-00-015 | No secrets or private paths | TC-14 | E-01 |
| REQ-00-016 | No real domain or site name | TC-15 | E-01 |
| REQ-00-017 | Apache-2.0 license and headers | TC-16 | E-01 |
| REQ-00-018 | No GPL, AGPL, SSPL, or CC-BY-NC | TC-17 | E-01 |
| REQ-00-019 | 100% of tests pass | TC-72 | E-01 |
| REQ-00-020 | Coverage at least 95% | TC-19 | E-01 |
| REQ-00-021 | Mutation at least 95%, never on more threads than the machine has | TC-20, TC-124 | E-01, E-68 |
| REQ-00-022 | Zero suppressions | TC-21 | E-01, E-69 |
| REQ-00-023 | No hook bypass | TC-22 | E-10 |
| REQ-00-024 | 18-skill gate on every commit | TC-23 | E-01 |
| REQ-00-025 | 6 builder skills | TC-23 | E-01 |
| REQ-00-026 | 12 reviewer skills | TC-23 | E-01 |
| REQ-00-027 | Domain reviews run on their paths | TC-23 | E-01 |
| REQ-00-028 | Adversarial reviewer is independent | TC-25 | E-01 |
| REQ-00-029 | Receipt signed with the vault key | TC-24, TC-120 | E-08, E-67 |
| REQ-00-030 | Receipt bound to the tree hash | TC-24 | E-17 |
| REQ-00-031 | Receipt checked before commit and push | TC-23, TC-24 | E-08 |
| REQ-00-032 | Tier 1 under 60 seconds | TC-71 | E-09 |
| REQ-00-033 | Tier 2 under 15 minutes | TC-72 | E-09 |
| REQ-00-034 | Tier 3 runs on a clean checkout | TC-73 | E-09 |
| REQ-00-035 | CPU hot paths are Rust only; C++23 is CUDA only | TC-26, TC-89 | E-25 |
| REQ-00-036 | No fallback: no Go path, no Rust path from CUDA | TC-27, TC-28, TC-105 | E-25 |
| REQ-00-037 | Rust fmt, clippy `-D warnings`, test, deny, and audit pass | TC-29 | E-23 |
| REQ-00-038 | `unsafe` needs a `// SAFETY:` comment, a reviewer, and Miri where it applies | TC-84 | E-23 |
| REQ-00-039 | No panic on a hot path and no unwinding across FFI | TC-85 | E-34 |
| REQ-00-040 | Rust parsers have `cargo fuzz` targets; `cargo-mutants` at least 95% | TC-86, TC-87 | E-23 |
| REQ-00-041 | CUDA follows MISRA C++:2023, NASA Power of Ten, Google C++ Style, DO-178C-aligned evidence, compute-sanitizer, and MC/DC | TC-88 | E-23, E-29 |
| REQ-00-042 | Every hot path has a benchmark with p50, p95, worst case, and input size | TC-30 | E-23 |
| REQ-00-043 | Spec has nine sections | TC-31, TC-32, TC-33, TC-34, TC-61 | E-21 |
| REQ-00-044 | Spec has test cases | TC-31 | E-21 |
| REQ-00-045 | Spec has edge cases | TC-32 | E-21 |
| REQ-00-046 | Spec has BDD scenarios | TC-33 | E-21 |
| REQ-00-047 | Spec has clean-room notes | TC-34 | E-21 |
| REQ-00-048 | Spec has no open questions | TC-35 | E-21 |
| REQ-00-049 | Requirement IDs are unique and traced | TC-36, TC-49, TC-80 | E-21 |
| REQ-00-050 | One owner per value | TC-37 | E-21 |
| REQ-00-051 | No duplicate spec text without a note | TC-38 | E-21 |
| REQ-00-052 | One spec at a time | TC-47 | E-21 |
| REQ-00-053 | Waivers are owner-only and time-limited | TC-48 | E-22 |
| REQ-00-054 | Gate fails closed on a missing tool | TC-45 | E-23, E-24 |
| REQ-00-055 | Gate runs on Windows and Linux | TC-46, TC-74 | E-15, E-16 |
| REQ-00-056 | Gate never prints a secret or real domain | TC-14, TC-15 | E-01 |
| REQ-00-057 | Installer builds on Windows | TC-41 | E-15 |
| REQ-00-058 | Packages build on Linux | TC-42 | E-16 |
| REQ-00-059 | Uninstall preserves the vault | TC-43 | E-15, E-16 |
| REQ-00-060 | Stop leaves no child process | TC-44 | E-15, E-16 |
| REQ-00-061 | Reviewers run in waves of four | TC-50, TC-51 | E-26 |
| REQ-00-062 | 12 reviewers across three waves | TC-52 | E-28, E-27 |
| REQ-00-063 | Tree frozen during review | TC-53 | E-26 |
| REQ-00-064 | Claude checks in waves of 4, 3, 3 | TC-54, TC-55 | E-28 |
| REQ-00-065 | File types come from one allowlist | TC-56 | E-01 |
| REQ-00-066 | Size caps and memory caps are fixed values | TC-57 | E-06, E-02 |
| REQ-00-067 | Scripts (`.sh`, `.bash`, and hooks) carry a Bash shebang | TC-58 | E-15 |
| REQ-00-068 | Paths are safe on Windows and Linux | TC-59, TC-66, TC-67 | E-18, E-19, E-04, E-05 |
| REQ-00-069 | The gate reads the raw index | TC-60 | E-03, E-70 |
| REQ-00-070 | One new spec per commit | TC-47 | E-21 |
| REQ-00-071 | The LICENSE file is Apache-2.0 | TC-62, TC-16 | E-01 |
| REQ-00-072 | TypeScript only; no first-party JavaScript | TC-63 | E-01 |
| REQ-00-073 | A push needs a receipt for HEAD | TC-64, TC-23 | E-08, E-12 |
| REQ-00-074 | Gate sources match the vault pins | TC-65 | E-08 |
| REQ-00-075 | Case-only duplicates are rejected | TC-67 | E-18 |
| REQ-00-076 | Secret paths are redacted in every message | TC-68, TC-14 | E-01 |
| REQ-00-077 | The LF attributes are declared | TC-69 | E-20 |
| REQ-00-078 | The three rulebooks are identical | TC-70 | E-01 |
| REQ-00-079 | Go files are `gofmt`-clean | TC-77 | E-24 |
| REQ-00-080 | Docs and the user manual are updated | TC-75 | E-01 |
| REQ-00-081 | Each unit has one job and clear boundaries | TC-76 | E-21 |
| REQ-00-082 | `go vet` reports zero warnings | TC-78 | E-01 |
| REQ-00-083 | Rust, C++ CUDA, and TypeScript functions are within 60 lines | TC-79 | E-06 |
| REQ-00-084 | No skipped or disabled test; the pinned official Go run (`go test -json`) is the skip authority and the text rules are an early warning; a package that runs zero tests fails | TC-18, TC-121 | E-01, E-62, E-63, E-64, E-65 |
| REQ-00-085 | Hooks and scripts are executable in the index | TC-81 | E-15 |
| REQ-00-086 | Workflows are pinned and least-privilege, and check out the SHA-256 repository with plain `git` | TC-82, TC-123 | E-01, E-66, E-67 |
| REQ-00-087 | The full-tree read is capped at 512 MB | TC-83 | E-06 |
| REQ-00-088 | Buck2, lefthook, and GoReleaser are pinned by version and SHA-256 | TC-92 | E-08 |
| REQ-00-089 | Builds run locally: no remote execution, remote cache, container, Bazel, Dagger, or self-hosted runner | TC-93, TC-94 | E-09 |
| REQ-00-090 | `lm stop` stops any Buck2 daemon | TC-95 | E-30 |
| REQ-00-091 | Claude plugin files match the owner plugin pins; hooks blocked unless pinned | TC-96, TC-97 | E-08 |
| REQ-00-092 | The Claude plugin keeps no second ledger | TC-98 | E-01 |
| REQ-00-093 | Lefthook has no bypass keys | TC-99 | E-10 |
| REQ-00-094 | The public repository slug appears only in `README.md` | TC-100 | E-01 |
| REQ-00-095 | Each failed heavy job opens or reopens its own `ci-failure` issue | TC-101 | E-33 |
| REQ-00-096 | A red `main` blocks every commit that is not a `Fixes #N` fix | TC-102, TC-103 | E-32 |
| REQ-00-097 | The red-`main` state is read before push; unreadable blocks the push | TC-104 | E-32 |
| REQ-00-098 | The gate, the installed app, and the prune workflow use the same root and the same values | TC-90, TC-91 | E-07, E-31 |
| REQ-00-099 | No build, test, or gate run in WSL; children start with `"$BASH"` | TC-106, TC-107 | E-35 |
| REQ-00-100 | Every build and test output lives under `{CACHE_ROOT}` or on the ADR-0003 list, and counts in the cap | TC-108 | E-36, E-37 |
| REQ-00-101 | Pruning removes whole units after each tool's own clean; 80% warning | TC-109, TC-111 | E-38 |
| REQ-00-102 | No shipped crate compiles native code without an ADR-0011 exception | TC-110 | E-39 |
| REQ-00-103 | The hooks check exactly the tree being committed or pushed | TC-112, TC-113, TC-114, TC-116 | E-40 |
| REQ-00-104 | Only owner-pinned official runs in a clean environment count; the forbid-level Rust official run is the authority for Rust; Rust source and TOML suppressions are blocked as an early warning, fail closed, with a bounded TOML reader; scripts and workflows may only clear flag variables (§3.4.1) | TC-115, TC-119 | E-41, E-45, E-46, E-47, E-48, E-49, E-50, E-51, E-52, E-53, E-54, E-55, E-56, E-57, E-58, E-59, E-60 |
| REQ-00-105 | The cache prune reaches every old file before the caps are judged | TC-117, TC-122 | E-42, E-04 |
| REQ-00-106 | Every tracked script, hook, workflow, Rust tool config, `build.rs`, and executable file is pinned by the owner; an unpinned or changed one is refused; the owner, or Claude on the owner's standing instruction, re-pins; every re-pin is journalled | TC-118, TC-65 | E-43, E-44, E-61 |

## 9. Open questions

None.
