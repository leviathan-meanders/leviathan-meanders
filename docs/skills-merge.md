# Skill merge record

This page explains how the two source skill sets became one folder.
It is the plain-English audit trail for Baby Step 2.

## The rule we followed

- Keep every **distinct** job.
- Merge two skills only when they do the **same** job.
- Rewrite a skill when its job is still needed but its old tool is
  banned.
- Drop nothing that still has a job.

## Counts

| Item | Count |
|---|---|
| Leviathan source skills | 18 |
| Meanders source skills | 31 |
| True duplicates merged | 9 |
| Rewritten or replaced for our stack | 16 |
| Skills from the merge | 40 |
| Process skills added later (`documentation`, `separation-of-concerns`) | 2 |
| Owner-added after the merge (`scalability-review`, `wordpress-connector-review`) | 2 |
| Owner-added mandatory canaries after the merge (`best-practices-review`, `tech-debt-review`, `stability-review`, `reuse-before-build`, `spec-depth-review`, `consistency-review`, `worked-example-review`, `unfinished-work-review`) | 8 |
| Final skills in `.opencode/skills/` | 52 |

After the merge, the owner added four mandatory canaries on 2026-12-15
(`best-practices-review`, `tech-debt-review`, `stability-review`,
`reuse-before-build`), then `spec-depth-review` and three quality
canaries (`consistency-review`, `worked-example-review`,
`unfinished-work-review`) on 2026-12-16. They were
not merged from a source set.

## Leviathan skills

| Source | Result | Action |
|---|---|---|
| `google-benchmark` | `google-benchmark` | Kept |
| `google-standards` | `google-standards` | Kept, expanded to 11 languages |
| `misra-safety-rules` | `misra-safety-rules` | Kept |
| `strict-language-rules` | `strict-language-rules` | Kept, Windows shell teaching removed |
| `strict-modular-monolith` | `strict-modular-monolith` | Kept |
| `subagent-architecture` | `architecture-review` | Merged |
| `subagent-clean-room` | `clean-room-ip-review` | Merged |
| `subagent-code-quality` | `code-review` | Merged |
| `subagent-defects` | `defect-hunting-review` | Renamed, tools updated |
| `subagent-high-availability` | `resilience-fault-review` | Merged |
| `subagent-maintainability` | `maintainability-review` | Merged |
| `subagent-performance` | `performance-review` | Merged |
| `subagent-race-conditions` | `race-conditions-review` | Renamed |
| `subagent-red-team` | `adversarial-review` | Merged |
| `subagent-regression` | `regression-review` | Renamed |
| `subagent-security-review` | `security-review` | Merged |
| `subagent-spec-review` | `spec-compliance-review` | Merged |
| `ultra-low-latency` | `ultra-low-latency` | Kept |

## Meanders skills

| Source | Result | Action |
|---|---|---|
| `accessibility-i18n-review` | `accessibility-i18n-review` | Kept, Angular wording |
| `adversarial-review` | `adversarial-review` | Merged with red-team |
| `aegis-lessons-review` | `lessons-review` | Renamed, vendor name removed |
| `api-contract-review` | `api-contract-review` | Rewritten for Gin and NATS |
| `architecture-review` | `architecture-review` | Merged |
| `caching-consistency-review` | `caching-consistency-review` | Rewritten for PostgreSQL and pgvector |
| `clean-room-ip-review` | `clean-room-ip-review` | Merged |
| `code-review` | `code-review` | Merged |
| `concurrency-idempotency-review` | `concurrency-idempotency-review` | Rewritten for Go |
| `container-deploy-review` | `web-app-runtime-review` | Replaced |
| `database-rls-review` | `database-review` | Renamed, rewritten for Go |
| `documentation-review` | `documentation-review` | Kept |
| `frontend-state-review` | `frontend-state-review` | Rewritten for Angular |
| `fuzz-parser-review` | `fuzz-parser-review` | Rewritten for Go fuzz and libFuzzer |
| `jit-tests-review` | `jit-tests-review` | Kept |
| `maintainability-review` | `maintainability-review` | Merged |
| `ml-ranking-eval-review` | `ml-ranking-eval-review` | Rewritten for XGBoost |
| `observability-review` | `observability-review` | Kept |
| `openevolve` | `candidate-evolution` | Replaced with our own loop |
| `operator-ux-review` | `operator-ux-review` | Kept, new design blend |
| `performance-review` | `performance-review` | Merged |
| `policy-guardrail-review` | `policy-guardrail-review` | Rewritten, no OPA |
| `privacy-redaction-review` | `privacy-redaction-review` | Kept |
| `qa-review` | `qa-review` | Kept |
| `resilience-fault-review` | `resilience-fault-review` | Merged |
| `security-review` | `security-review` | Merged |
| `spec-compliance-review` | `spec-compliance-review` | Merged |
| `storage-backup-review` | `storage-backup-review` | Rewritten for vault and cache |
| `supply-chain-license-review` | `supply-chain-license-review` | Rewritten for Apache-2.0 |
| `tdd-review` | `tdd-review` | Kept |
| `xenforo-addon-review` | `xenforo-connector-review` | Updated for read-only REST sync and PHP 8.3+ `xenforo-addon/` (`AGENTS.md` §5.3) |

## The nine true duplicates

These pairs did the same job, so they became one skill:

1. `subagent-code-quality` + `code-review`
2. `subagent-architecture` + `architecture-review`
3. `subagent-performance` + `performance-review`
4. `subagent-security-review` + `security-review`
5. `subagent-maintainability` + `maintainability-review`
6. `subagent-clean-room` + `clean-room-ip-review`
7. `subagent-spec-review` + `spec-compliance-review`
8. `subagent-red-team` + `adversarial-review`
9. `subagent-high-availability` + `resilience-fault-review`

## The rewrites and why

| Old idea | New skill | Why |
|---|---|---|
| Container deploy with memory caps | `web-app-runtime-review` | We ship an installed web app, not containers |
| OpenEvolve with a Python host tool | `candidate-evolution` | Python is banned, so we built the loop in Go |
| OpenSearch for vectors | `caching-consistency-review` | pgvector is the one vector store |
| Caffeine caches | `caching-consistency-review` | Go memory caches with size and TTL |
| Flyway, jOOQ, Spring Data | `database-review` | Go migrations and pgx |
| React, Zustand, TanStack | `frontend-state-review` | Angular 22 with signals |
| Jazzer, PHPStan, Psalm | `fuzz-parser-review` | Go fuzz and libFuzzer |
| Kafka, OPA, Spring | `api-contract-review` | NATS JetStream and Go policy tables |
| GPL-3.0 supply chain | `supply-chain-license-review` | Apache-2.0 only |
| `/srv/data` paths | `storage-backup-review` | `../leviathan-meanders-vault/` and `./.cache/` |
| XenForo PHP add-on | `xenforo-connector-review` | Read-only REST sync in `mod_telemetry` plus PHP 8.3+ human-approved links in `xenforo-addon/` |

## The three non-skill files

- `.claude/hooks/block-unsafe-git.sh` blocks force push and hook
  bypasses. Its rules already live in `strict-language-rules`, and the
  blocking check moves to the Bash gate in Baby Step 3.
- `.claude/agents/adversarial-reviewer.md` defines a fresh reviewer.
  Its behavior is now the `adversarial-review` skill.
- `.claude/settings.json` is vendor-specific hook wiring. It is not
  copied. Our own Bash hook is wired in Baby Step 3.

## What "no leftovers" means here

- No skill teaches Python, Java, Gradle, containers, React, Spring,
  Kafka, OpenSearch, or PowerShell.
- The only time a banned tool is named is in the ban list itself, so an
  agent knows it is forbidden.
- Every engineering skill uses Go, Rust, CUDA C++23, TypeScript,
  Angular, SQL, Bash, or the agreed data formats, while PHP 8.2+
  (`wp-plugin/`) and PHP 8.3+ (`xenforo-addon/`) apply only to the two
  CMS plugin connectors per `AGENTS.md` §2 law 4 and §5.2-5.3.

## Verification

- Every folder has one `SKILL.md`.
- Every frontmatter `name` matches its folder name.
- No two skills share a name.
- Every reviewer skill ends with the shared `BLOCK`/`NOTE`/`VERDICT`
  output in `docs/review-protocol.md`, and a skill that lists its
  checks keeps a `Checklist` heading.
- The size limits now apply to code only, so skills may be detailed.
