# Spec rewrite plan

This page is the map for rewriting the two old spec sets into one
clean set for Leviathan Meanders. It exists so we never copy a
duplicate, overlap two owners, or contradict ourselves.

## The one rule

**Every value has exactly one owning spec.** Every other spec cites the
requirement ID and never restates the number.

Example: the cache cap lives in `specs/00-gates.md`. The operations
spec says "see REQ-00-013" and does not repeat "4 GB".

## The rewrite order

Gates first, then architecture, then data, then product, then the
surfaces, then operations and install. After the gate spec, we write
exactly one spec per baby step.

| # | New spec | Owns | Old sources it absorbs | What it drops |
|---|---|---|---|---|
| 00 | `specs/00-gates.md` | Gate tiers, the skill gate (all 44 skills, path-scoped at commit/push), review model, commit rules, license, privacy, one cache root, Rust and CUDA evidence, build-tool pins, plugin pins, heavy-failure rules, the red-`main` freeze, and the release gate (ADR-0018, ADR-0019), Lean 4 and Kani evidence, traceability | Meanders 15, 17, 23, 24, 29, 30; Leviathan 00, 12 | Java/Gradle/Docker/CodeBuild/Dagger/OpenEvolve gates |
| 01 | `specs/01-architecture.md` | Nine modules, schemas, ports, dependency layers, Rust workspace and crates, Go-Rust ABI frame, Rust-CUDA bridge, Buck2 graph and wrapper rules, cache-root variables, plugin boundaries, MCP/CLI, the model registry with each model's SHA-256 and licence (ADR-0011); the items spec 00 delegates: the full tool list and pins for `engine_rust/`, `engine_cuda/`, and `proofs/` (with the Miri nightly toolchain and rustup), the cache budget sizes, the Kani exclusions, and the local CUDA evidence runner with its hard stop | Meanders 03, 25, 26, 28; Leviathan 01, 02, 08 | 24 Java modules, Spring, Kafka, OpenSearch, Compose |
| 02 | `specs/02-data-and-connectors.md` | WordPress, XenForo, the app's own Go connectors for GSC, GA4, and Bing Webmaster (rankings and the search model), the boundary with Claude's Windsor and DataForSEO connectors, vault, retention, read-only law | Meanders 05, 13; Leviathan 03 | OpenSearch, Kafka, DataForSEO exclusion |
| 03 | `specs/03-corpus-and-index.md` | Ingest, clean, chunk, embed, search, graph, models, Tantivy, BM25F, GLiNER and Candle NLP (Rust hot paths, ADR-0011) | Meanders 06, 21; Leviathan 04, 06, 09 | OpenSearch, Java NLP runtime, CoreNLP, C++ CPU index code |
| 04 | `specs/04-discovery-and-gates.md` | Methods, opportunities, duplicates, cannibalization, 12 families, placement safety, exports | Meanders 07, 08, 10; Leviathan 05, 06, 07 | Java method runtime, Kafka, 700 Java classes |
| 05 | `specs/05-ledger-and-brief.md` | Plans, reservations, blueprint, published inventory, page states, topic groups, outcomes | Meanders 09, 12; Leviathan 10 | Google Sheets ledger, two ledgers |
| 06 | `specs/06-learning-and-ranking.md` | Features, XGBoost, evaluation, shadow mode, autotuner | Meanders 08, 21; Leviathan 07 | XGBoost4J, Tribuo, Smile runtime |
| 07 | `specs/07-plugins.md` | Claude plugin (built around the writer zip, ADR-0004), WordPress plugin, XenForo add-on, shared contract, check skills, connectors, the plugin workflow below, reserved chat words, the writer scripts rebuilt as engine checks | Meanders 10, 11; Leviathan 10; the writer zip via `docs/plugin-inventory.md` | Python scripts, spreadsheet ledger, PHP add-on with no spec |
| 08 | `specs/08-ui-and-api.md` | Angular console, MCP tools (the read-only tools the plugin uses to read everything it needs), CLI, SSE, settings, approvals | Meanders 11, 12; Leviathan 10, 11 | Spring AI, WebView, React |
| 09 | `specs/09-operations.md` | Jobs, recovery, Aegis, observability, backups, runbooks | Meanders 14, 22, 23, 30, 31; Leviathan 08 | Compose, Kafka, OpenSearch, CodeBuild, Dagger |
| 10 | `specs/10-install-and-lifecycle.md` | Windows installer, Linux packages (GoReleaser under Buck2, ADR-0006), start, stop (including the Buck2 daemon), update, uninstall, data preservation, shipping the plugin and the setup guide; the release packaging steps spec 00 §3.9.2 delegates (the temporary clone of the recorded commit, its time limits, the release build's size for the spec 01 cache budget, stopping the Buck2 daemon after a killed run, the atomic move into the release folder) and the `lm-gate release --after` hand-off | New | Portable-folder design, no-installer design |

## The plugin workflow

The owner set this flow on 2026-12-10. Specs 02, 07, 08, and 10
own it together; none restates another's values.

1. The app installs and ships the Claude plugin
   (`plugins/claude-leviathan/`, ADR-0004). Spec 10.
2. The user installs the plugin in Claude. Spec 10 owns the setup
   guide.
3. Inside Claude, the user connects Windsor.ai (Search Console, GA4,
   and Bing) and DataForSEO. These are Claude connectors, never app
   connectors. Spec 07.
4. The user connects the plugin to the engine MCP server. Claude can
   read everything it needs to judge well: ledger, published
   inventory, duplicates, cannibalization, links, rankings, search
   model, and outcomes. Every tool is read-only and returns no
   secrets. Spec 08.
5. The app reads Search Console, GA4, and Bing Webmaster itself,
   through its own read-only Go connectors, for rankings and the
   search model. Spec 02.
6. The reserved chat words keep working: "autopilot", "daily run",
   "continue autopilot", "use fallback", "fallback mode", and in
   pillar mode a pasted pillar URL, "go", "next", a node name,
   "handover", and "clean copy". Spec 07.
7. The writer's three Python checker scripts are rebuilt as engine
   checks (Rust hot path, Go host) that Claude calls over MCP. No
   Python ships in the plugin. Spec 07, with the rules in spec 04.
8. Its Google Sheets ledger is replaced by the engine ledger
   (spec 05). Humans still publish every article and approve every
   link.

## The rewrite sequence

Each step ends with one reviewed spec, committed and pushed.

1. **Gates** (`00`). The first spec. It rules everything else.
   Then the two source inventories: `docs/merge-inventory.md` for the
   old repositories and `docs/plugin-inventory.md` for the writer zip.
   Every source item gets one owner or a superseded reason before
   spec 01 starts.
2. **Architecture** (`01`). The nine modules and their walls.
3. **Data and connectors** (`02`). WordPress, XenForo, GSC, GA4, Bing,
   the Claude-side connector boundary, vault, retention.
4. **Corpus and index** (`03`). Content, embeddings, search, graph,
   GLiNER, Tantivy, and Candle (ADR-0011).
5. **Discovery and gates** (`04`). The method catalog and the hard
   refusals.
6. **Ledger and brief** (`05`). The noob blueprint and the single
   ledger.
7. **Learning and ranking** (`06`). XGBoost and evaluation.
8. **Plugins** (`07`). Claude, WordPress, XenForo, shared contract.
9. **UI and API** (`08`). The Angular console and the MCP tools.
10. **Operations** (`09`). Jobs, recovery, Aegis, backups.
11. **Install and lifecycle** (`10`). The Windows and Linux web app.
12. **Contracts** (`contracts/`). OpenAPI, JSON Schema, plugin protocol,
    method settings, fixtures.
13. **ADRs** (`docs/adr/`). One per real decision.
14. **Traceability** (`docs/traceability/`). REQ to test to code.
15. **Delete the old duplicates.** The old source repos stay read-only.

## The spec template

Every spec has these sections, in this order:

1. Status, owner, and related specs.
2. Context, goals, and non-goals.
3. Design.
4. **Test cases.**
5. **Edge cases.**
6. **BDD scenarios.**
7. **Clean-room implementation notes**: sources used, what was not
   copied, and why.
8. Requirement IDs and trace.
9. Open questions. This must say "none" before approval.

A spec without all nine sections is not ready. A spec with an open
question is not approved.

## The no-duplicate checklist

Every new spec is checked against this list before it is approved.

- [ ] One owning spec per value.
- [ ] No copied paragraph from an old spec.
- [ ] No two specs define the same table or setting.
- [ ] One page identity: `(site_id, content_type, remote_id, page_number)`.
- [ ] One ledger schema: `ledger` owns plans, states, and outcomes.
- [ ] One method catalog: the old 700 methods become one merged list.
- [ ] One lexical index (Tantivy with our Rust BM25F) and one vector
      store (pgvector), with Rust hot paths serving both.
- [ ] One ranking model: XGBoost trained offline, served by a Rust
      evaluator and Rust TreeSHAP (ADR-0011).
- [ ] One inference engine per model family: Candle, with Tract only
      as the dated safety net (ADR-0011).
- [ ] One plugin contract: `contracts/plugin-suggestion.v1.json`.
- [ ] One blueprint format: `blueprint.md` in the Claude plugin.
- [ ] One place for the master prompt: `v3-prompt.md`.
- [ ] One license: Apache-2.0.
- [ ] One install story: Windows installer and Linux package, same
      start, stop, update, and uninstall behavior.
- [ ] No Python. No Java. No Gradle. No containers. PHP only in the
      two CMS plugins.
- [ ] Rust for every CPU hot path, C++23 for CUDA only, no fallback.
- [ ] One cache root under REQ-00-013; no tool caches elsewhere.
- [ ] Buck2 is the only build graph; no Bazel, Dagger, or containers.
- [ ] No PowerShell.
- [ ] No Kafka, OpenSearch, Compose, or CodeBuild.
- [ ] No real domain or personal identifier.

## What the old repos still give us

- **Leviathan:** the governance gate, the config/job/lease/model/plugin
  validators, the ideas behind five real C++ algorithms (rewritten
  clean-room in Rust, not ported), and the Claude plugin design.
- **Meanders:** the canonical URL algorithm, the security stack, the
  settings registry, the fenced lease and outbox SQL, the redaction and
  audit design, the 700-method catalog, the synthetic corpus, and the
  best specification set.

We keep the ideas and the tests. We rewrite the code and the specs for
Go, Rust, CUDA C++23, Buck2, Angular, PostgreSQL, NATS, and Temporal.

- **The writer zip:** the v3 master prompt and the reference files.
  Every file will be mapped in `docs/plugin-inventory.md` (Baby Step
  4c).

## The ADR policy

- Old runtime ADRs that depend on Java, Spring, Gradle, Docker,
  OpenSearch, Kafka, CodeBuild, Dagger, or OpenEvolve are
  **superseded**, not edited.
- New ADRs start at `docs/adr/0001`. ADR-0001 to ADR-0011 record the
  owner decisions of 2026-12-10. Every old ADR is mapped in
  `docs/merge-inventory.md`.
- New ADRs are written in `docs/adr/` with one decision each.
- Accepted ADRs are never edited except the status line.
- Only the owner moves a Proposed ADR to Accepted.

## The contract set

| Contract | Purpose |
|---|---|
| `contracts/api/openapi.yaml` | The local HTTP API for the Angular app |
| `contracts/plugin-suggestion.v1.json` | Shared WordPress and XenForo suggestion shape |
| `contracts/plugin-protocol.md` | Signed batch, feedback, status, and reconcile endpoints |
| `contracts/methods/settings.yaml` | One settings block per method family |
| `contracts/events/*.json` | NATS event schemas |
| `contracts/fixtures/synthetic-forum/*` | Clean-room test corpus |
| `contracts/fixtures/golden-ranking/*` | Locked ranking baseline |
| `contracts/xenforo/vectors.json` | Shared UTF-8, BBCode, and Ed25519 vectors |

## The traceability chain

1. A spec row has a requirement ID: `REQ-00-001`.
2. A test carries the ID.
3. A code file carries the ID in a comment.
4. The traceability file records the test and the code home.
5. The gate fails if the ID is missing or the test does not exist.

## What "done" means for the rewrite

- All 11 specs exist.
- Every spec has a status, an owner, and no open questions.
- Every spec has test cases, edge cases, BDD, and clean-room notes.
- The no-duplicate checklist passes for every spec.
- The contracts exist.
- The ADRs are written.
- The old duplicate specs are archived, not copied.
- The green gate passes and the commit is pushed.
