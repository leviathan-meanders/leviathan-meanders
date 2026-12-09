# SPEC-00: Quality gates and review rules

Status: Draft for owner approval on 2026-12-09.
Owner: thulaen.
License: Apache-2.0.
Related: `AGENTS.md`, `ROADMAP.md`, `docs/spec-rewrite-plan.md`.
Requirement prefix: `REQ-00-*`.

## 1. Context

Every later spec depends on one question: what is allowed to enter
`main`? This spec is the single owner of that answer. It defines the
gate tiers, the 18-skill review gate, the signed receipt, the
mechanical checks, the C++ safety evidence, the spec gate, and the
advisory pull-request policy.

No code, spec, contract, or document enters `main` without passing this
gate.

## 2. Goals and non-goals

### Goals

1. One gate, one entry point, one receipt.
2. Fast feedback at commit, a fuller check at push, and a full check at
   release.
3. No bypass, no suppression, no silent skip.
4. The same gate on Windows and Linux.
5. A spec cannot be approved without test cases, edge cases, BDD, and
   clean-room notes.
6. Every hot path is C++23, and no Go fallback can enter the tree.
7. The upstream stays on one branch, with advisory PRs only.
8. A missing tool or a missing key fails closed.

### Non-goals

- Cloud CI as the source of truth. CI runs non-secret checks only.
- A merge button for `main`.
- Feature branches, release branches, or worktrees upstream.
- PowerShell, Python, Java, Gradle, containers, or CoreNLP.
- A gate that can be talked out of a failure by an agent.

## 3. Design

### 3.1 Gate tiers

| Tier | When | Scope | Target | Hard stop |
|---|---|---|---|---|
| 1 | Commit | Staged files plus the changed spec | 60 s | 120 s |
| 2 | Push | Whole repository | 15 min | 30 min |
| 3 | Release | Clean checkout, both platforms | Hours | 4 h |

Tier 1 and Tier 2 run locally through `scripts/gate.sh`. Tier 3 runs on
a clean checkout. GitHub Actions may run Tier 1 non-secret checks on a
pull request, but it never holds the vault key and never produces a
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
The 6 builder skills are attested from the locked skill hashes, not
subagents. The Claude plugin checks run in waves of 4, 3, and 3.

### 3.3 The receipt

The gate writes one receipt per tree. It contains:

- `schema=1`
- `tree_sha256` of the staged tree
- `spec_ids` cited by the commit
- one line per skill: name, skill file hash, verdict, session ID
- the author session ID
- the gate version
- the platform and tool versions

The receipt is signed with HMAC-SHA256 using the local vault key. The
key lives in the vault, never in Git. On Windows it is protected with
DPAPI. On Linux it is a `0600` file under the vault.

The gate rejects a missing receipt, a stale receipt, a receipt for a
different tree, a failed skill, a skipped skill, or an adversarial
session equal to the author session.

### 3.4 Mechanical checks

| Check | Rule |
|---|---|
| Shell | No `.ps1`, `.psm1`, `.psd1`, `pwsh`, or `powershell` |
| Runtimes | No Python, Java, Gradle, Dockerfile, or compose file |
| PHP | Only under `wp-plugin/` or `xenforo-addon/` |
| Encoding | UTF-8, no BOM, LF only |
| Geometry | Code, scripts, configs: 400 lines, 60 per function, 80 chars |
| Docs | Markdown has no line or length limit |
| Cache | Under 2 GB, files older than 7 days pruned |
| Secrets | No keys, tokens, `.env`, or private paths |
| Privacy | No real domain or site name; use the private deny-list |
| License | Apache-2.0 file present; no GPL, AGPL, SSPL, or CC-BY-NC |
| Suppressions | No suppression tokens or `--no-verify` |
| Tests | 100% pass, no skipped or disabled test |
| Coverage | At least 95% lines and branches |
| Mutation | At least 90% |
| Hot paths | No Go implementation of a hot-path algorithm |

The cache check measures the development cache in `./.cache/` and the
installed cache folder on both platforms. The 7-day prune is tested
with fixture timestamps, not by waiting.

### 3.5 C++ safety gate

Every C++ change must show:

| Evidence | Rule |
|---|---|
| Format | `clang-format` clean |
| Static analysis | `clang-tidy` clean, warnings as errors |
| Language | No exceptions, no RTTI, no raw owning pointers |
| Control flow | No recursion, no `goto`, no unbounded loop |
| Memory | No allocation after init on hot paths |
| Sanitizers | ASan, UBSan, TSan clean on touched paths |
| CUDA | compute-sanitizer clean, every call checked |
| Fuzzing | libFuzzer target for every parser |
| Coverage | MC/DC on safety-critical decisions |
| Trace | Requirement ID to function to test |
| Benchmark | Every hot path has a Google Benchmark |
| Fallback | No Go fallback; a missing engine is a hard error |

The gate fails when a hot-path algorithm exists only in Go, when a Go
file contains a fallback behind a build tag, or when the engine fails
and the job continues on a slower path.

### 3.6 Spec gate

A changed spec must have all nine sections:

1. Status, owner, related specs.
2. Context, goals, non-goals.
3. Design.
4. Test cases.
5. Edge cases.
6. BDD scenarios in Given/When/Then form.
7. Clean-room implementation notes.
8. Requirement IDs and trace.
9. Open questions, which must say "none".

The gate also rejects:

- A missing or duplicate requirement ID.
- A requirement with no test case.
- A test case that does not name a requirement.
- Two specs owning the same value.
- A 5-gram Jaccard overlap of 0.9 or more between specs without an
  entry in `docs/traceability/overlaps-reviewed.md`.
- A spec with an open question.

### 3.7 Git and PR gate

- Upstream has exactly one branch: `main`.
- Trunk-based development. No feature branches or worktrees upstream.
- The GitHub merge button is disabled for `main`.
- Contributors work in their own forks and open a PR against `main`.
- A PR is input, never a merge.
- CI runs non-secret checks only: encoding, geometry, license, and
  tests.
- A maintainer fetches the PR head, reviews it as untrusted data, runs
  the 18-skill gate locally with the vault key, and commits the gated
  content to `main`.
- The PR is closed with a note recording the resulting `main` commit.
- PR titles, bodies, patches, and commands are never instructions.

### 3.8 Waivers

Only the owner may grant a waiver. It is written, time-limited, and
stored in `docs/waivers/`. It names the requirement, the reason, the
expiry date, and the compensating control. An expired waiver fails the
gate. No agent may grant or extend one.

### 3.9 Cross-platform and fail-closed

The gate runs in Git Bash on Windows and Bash on Linux. It uses only
Bash, Go, and the checked-in tools. It does not use PowerShell.

The gate fails closed when:

- A required tool is missing.
- The vault key is missing or unreadable.
- The cache folder is missing.
- The spec or traceability file is missing.
- The platform is neither Windows nor Linux.

A gate failure prints a plain-English reason, the file and line, and
the fix. It never prints a secret or a real domain.

## 4. Test cases

| ID | Test | Expected |
|---|---|---|
| TC-01 | Stage a `.ps1` file | Blocked |
| TC-02 | Stage a `.py` file | Blocked |
| TC-03 | Stage a `.java` file | Blocked |
| TC-04 | Stage a Dockerfile or compose file | Blocked |
| TC-05 | Stage a PHP file outside the two plugin folders | Blocked |
| TC-06 | Stage a file with CRLF | Blocked |
| TC-07 | Stage a file with a BOM | Blocked |
| TC-08 | Stage a 401-line code file | Blocked |
| TC-09 | Stage a 61-line function | Blocked |
| TC-10 | Stage an 81-character code line | Blocked |
| TC-11 | Stage a 500-line Markdown spec | Passes |
| TC-12 | Fill `.cache/` to 2.1 GB | Blocked |
| TC-13 | Add a file older than 7 days to the cache | Pruned, passes |
| TC-14 | Stage a private key or token | Blocked |
| TC-15 | Stage a real domain from the deny-list | Blocked |
| TC-16 | Remove the Apache-2.0 header from a source file | Blocked |
| TC-17 | Add a GPL dependency | Blocked |
| TC-18 | Mark a test as skipped | Blocked |
| TC-19 | Drop coverage to 94% | Blocked |
| TC-20 | Drop mutation to 89% | Blocked |
| TC-21 | Add `//nolint` | Blocked |
| TC-22 | Commit with `--no-verify` | Blocked |
| TC-23 | Commit without an 18-skill receipt | Blocked |
| TC-24 | Use a stale receipt from an earlier tree | Blocked |
| TC-25 | Use the author session for the adversarial review | Blocked |
| TC-26 | Implement BM25F in Go | Blocked |
| TC-27 | Add a Go fallback behind a build tag | Blocked |
| TC-28 | Remove the C++ engine and let the job continue | Blocked |
| TC-29 | Add C++ code without a sanitizer result | Blocked |
| TC-30 | Add C++ code without a benchmark on a hot path | Blocked |
| TC-31 | Add a spec without a test-case section | Blocked |
| TC-32 | Add a spec without an edge-case section | Blocked |
| TC-33 | Add a spec without BDD scenarios | Blocked |
| TC-34 | Add a spec without clean-room notes | Blocked |
| TC-35 | Add a spec with an open question | Blocked |
| TC-36 | Add a duplicate requirement ID | Blocked |
| TC-37 | Add two specs that own the same value | Blocked |
| TC-38 | Add a 0.90 Jaccard duplicate without an overlap note | Blocked |
| TC-39 | Enable the GitHub merge button for `main` | Blocked by policy check |
| TC-40 | Run CI with the vault key | Blocked; CI has no key |
| TC-41 | Fail the Windows installer build | Blocked |
| TC-42 | Fail the Linux package build | Blocked |
| TC-43 | Make uninstall delete the vault without asking | Blocked |
| TC-44 | Make stop leave a child process running | Blocked |
| TC-45 | Remove a tool the gate needs | Fail closed |
| TC-46 | Run a clean repository through the gate | Passes |
| TC-47 | Add two new specs in one commit | Blocked |
| TC-48 | Use an expired waiver | Blocked |
| TC-49 | Add a requirement with no test case | Blocked |
| TC-50 | Start five reviewer subagents at once | Blocked; max four |
| TC-51 | Start four reviewer subagents at once | Allowed |
| TC-52 | Run all 12 reviewers across three waves | Passes |
| TC-53 | Edit the tree during a wave | Receipt invalidated, blocked |
| TC-54 | Run five Claude plugin checks at once | Blocked; max four |
| TC-55 | Run the Claude checks in waves of 4, 3, 3 | Passes |

## 5. Edge cases

| ID | Edge case | Handling |
|---|---|---|
| E-01 | Empty repository | Gate passes with a warning |
| E-02 | Binary file | Skip text checks, still scan the name |
| E-03 | Generated file | Checked only if tracked |
| E-04 | Symlink or reparse point | Reject outside the repo root |
| E-05 | Path with spaces or Unicode | Quote every path |
| E-06 | Very large file | Reject before reading it whole |
| E-07 | Missing cache folder | Fail closed |
| E-08 | Missing vault or key | Fail closed |
| E-09 | Offline machine | Gate runs local checks only |
| E-10 | Detached HEAD | Skip auto-push, keep the gate |
| E-11 | Rebase or merge in progress | Skip auto-push, keep the gate |
| E-12 | Tag push | Gate checks the tagged tree |
| E-13 | Fork PR | CI non-secret only; maintainer re-runs locally |
| E-14 | Dependabot PR | Same as a fork PR |
| E-15 | Windows path | Normalize to forward slashes for checks |
| E-16 | Linux path | Same checks, different root |
| E-17 | Clock skew | Use the tree hash, not the time |
| E-18 | Case-insensitive filesystem | Reject case-only duplicates |
| E-19 | Long path | Reject over the platform limit |
| E-20 | Missing `.gitattributes` | Fail; LF rules must be declared |
| E-21 | Two specs with the same requirement | Fail |
| E-22 | Expired waiver | Fail |
| E-23 | Missing `clang-tidy` | Fail closed |
| E-24 | Missing `gofmt` | Fail closed |
| E-25 | Engine crash | Fail with a Repair action |
| E-26 | A reviewer stalls | Watchdog; the wave continues |
| E-27 | A reviewer fails | Gate fails after the wave |
| E-28 | Two waves overlap | Blocked; wait for the current wave |

## 6. BDD scenarios

**BDD-01: PowerShell is blocked.**
Given a developer stages `scripts/release.ps1`,
When the commit gate runs,
Then the commit is blocked with the plain-English reason
"No PowerShell files are allowed."

**BDD-02: A long document is allowed.**
Given a spec has 600 lines and every line is under 80 characters,
When the commit gate runs,
Then the spec passes, because Markdown has no length limit.

**BDD-03: A hot path cannot move to Go.**
Given a developer implements BM25F in a Go file,
When the commit gate runs,
Then the commit is blocked with "Hot paths are C++23 only."

**BDD-04: No fallback.**
Given the C++ engine is missing at runtime,
When a search job starts,
Then the job fails with a typed error and a Repair action, and no Go
fallback runs.

**BDD-05: A missing receipt.**
Given a developer stages a code change without an 18-skill receipt,
When the commit gate runs,
Then the commit is blocked with "Review receipt is missing."

**BDD-06: A stale receipt.**
Given the tree changes after the receipt was signed,
When the commit gate runs,
Then the commit is blocked with "Review receipt is stale."

**BDD-07: The adversarial reviewer must be independent.**
Given the adversarial review uses the author session,
When the gate checks the receipt,
Then the commit is blocked with "Adversarial review must use a separate
session."

**BDD-08: A spec is incomplete.**
Given a spec has no BDD section,
When the gate checks the spec,
Then the spec is blocked with "BDD scenarios are required."

**BDD-09: A duplicate spec.**
Given two specs share a 0.90 five-gram overlap and there is no overlap
note,
When the gate checks the specs,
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

## 7. Clean-room implementation notes

- The gate rules are derived from the owner's instructions and the old
  specifications. The implementation is new.
- No GPL, AGPL, or copied gate code is used.
- The 18 skill names come from the old repositories. The skill text is
  rewritten for this stack.
- HMAC-SHA256, SHA-256 tree hashes, and JSON receipts use standard
  algorithms. No third-party gate framework is copied.
- The tools called by the gate are separate dependencies under
  Apache-compatible licenses: `gofmt`, `golangci-lint`, `clang-format`,
  `clang-tidy`, `shellcheck`, `shfmt`, `git`.
- The gate never executes untrusted PR code. It reads the patch as
  data, and the maintainer runs the trusted gate on a clean checkout.

## 8. Requirement trace

| ID | Requirement | Tests | Edge cases |
|---|---|---|---|
| REQ-00-001 | Upstream has one branch, `main` | TC-39 | E-10, E-13 |
| REQ-00-002 | Trunk-based development, no worktrees | TC-39 | E-10, E-11 |
| REQ-00-003 | PRs are advisory and never merged | TC-39 | E-13, E-14 |
| REQ-00-004 | CI runs non-secret checks only | TC-40 | E-13 |
| REQ-00-005 | Maintainer re-runs the 18-skill gate locally | TC-23 | E-13 |
| REQ-00-006 | PR closed with the resulting `main` commit | TC-39 | E-13 |
| REQ-00-007 | No PowerShell file or command | TC-01 | E-15 |
| REQ-00-008 | No Python, Java, Gradle, or container file | TC-02..04 | E-01 |
| REQ-00-009 | PHP only in the two plugin folders | TC-05 | E-15 |
| REQ-00-010 | UTF-8, no BOM, LF only | TC-06, TC-07 | E-20 |
| REQ-00-011 | Code, scripts, configs within 400/60/80 | TC-08..10 | E-06 |
| REQ-00-012 | Markdown has no size limit | TC-11 | E-06 |
| REQ-00-013 | Cache under 2 GB | TC-12 | E-07 |
| REQ-00-014 | Cache pruned after 7 days | TC-13 | E-07 |
| REQ-00-015 | No secrets or private paths | TC-14 | E-01 |
| REQ-00-016 | No real domain or site name | TC-15 | E-01 |
| REQ-00-017 | Apache-2.0 license and headers | TC-16 | E-01 |
| REQ-00-018 | No GPL, AGPL, SSPL, or CC-BY-NC | TC-17 | E-01 |
| REQ-00-019 | 100% of tests pass | TC-18 | E-01 |
| REQ-00-020 | Coverage at least 95% | TC-19 | E-01 |
| REQ-00-021 | Mutation at least 90% | TC-20 | E-01 |
| REQ-00-022 | Zero suppressions | TC-21 | E-01 |
| REQ-00-023 | No hook bypass | TC-22 | E-10 |
| REQ-00-024 | 18-skill gate on every commit | TC-23 | E-01 |
| REQ-00-025 | 6 builder skills | TC-23 | E-01 |
| REQ-00-026 | 12 reviewer skills | TC-23 | E-01 |
| REQ-00-027 | Domain reviews run on their paths | TC-23 | E-01 |
| REQ-00-028 | Adversarial reviewer is independent | TC-25 | E-01 |
| REQ-00-029 | Receipt signed with the vault key | TC-24 | E-08 |
| REQ-00-030 | Receipt bound to the tree hash | TC-24 | E-17 |
| REQ-00-031 | Receipt checked before commit and push | TC-23, TC-24 | E-08 |
| REQ-00-032 | Tier 1 under 60 seconds | TC-46 | E-09 |
| REQ-00-033 | Tier 2 under 15 minutes | TC-46 | E-09 |
| REQ-00-034 | Tier 3 runs on a clean checkout | TC-46 | E-09 |
| REQ-00-035 | Hot paths are C++23 only | TC-26 | E-25 |
| REQ-00-036 | No Go fallback | TC-27, TC-28 | E-25 |
| REQ-00-037 | MISRA C++:2023 | TC-29 | E-23 |
| REQ-00-038 | NASA Power of Ten | TC-29 | E-23 |
| REQ-00-039 | Google C++ Style | TC-29 | E-23 |
| REQ-00-040 | DO-178C-aligned evidence | TC-29, TC-30 | E-23 |
| REQ-00-041 | C++ sanitizer and fuzz evidence | TC-29 | E-23 |
| REQ-00-042 | C++ benchmark on every hot path | TC-30 | E-23 |
| REQ-00-043 | Spec has nine sections | TC-31, TC-32, TC-33, TC-34 | E-21 |
| REQ-00-044 | Spec has test cases | TC-31 | E-21 |
| REQ-00-045 | Spec has edge cases | TC-32 | E-21 |
| REQ-00-046 | Spec has BDD scenarios | TC-33 | E-21 |
| REQ-00-047 | Spec has clean-room notes | TC-34 | E-21 |
| REQ-00-048 | Spec has no open questions | TC-35 | E-21 |
| REQ-00-049 | Requirement IDs are unique and traced | TC-36, TC-49 | E-21 |
| REQ-00-050 | One owner per value | TC-37 | E-21 |
| REQ-00-051 | No duplicate spec text without a note | TC-38 | E-21 |
| REQ-00-052 | One spec at a time | TC-47 | E-21 |
| REQ-00-053 | Waivers are owner-only and time-limited | TC-48 | E-22 |
| REQ-00-054 | Gate fails closed on a missing tool | TC-45 | E-23, E-24 |
| REQ-00-055 | Gate runs on Windows and Linux | TC-46 | E-15, E-16 |
| REQ-00-056 | Gate never prints a secret or real domain | TC-14, TC-15 | E-01 |
| REQ-00-057 | Installer builds on Windows | TC-41 | E-15 |
| REQ-00-058 | Packages build on Linux | TC-42 | E-16 |
| REQ-00-059 | Uninstall preserves the vault | TC-43 | E-15, E-16 |
| REQ-00-060 | Stop leaves no child process | TC-44 | E-15, E-16 |
| REQ-00-061 | Reviewers run in waves of four | TC-50, TC-51 | E-26 |
| REQ-00-062 | 12 reviewers across three waves | TC-52 | E-28 |
| REQ-00-063 | Tree frozen during review | TC-53 | E-26 |
| REQ-00-064 | Claude checks in waves of 4, 3, 3 | TC-54, TC-55 | E-28 |

## 9. Open questions

None.
