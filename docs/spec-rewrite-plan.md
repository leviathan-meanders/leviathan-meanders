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

The owner replaced the 11-spec list (specs 00 to 10) with 29 specs on
2026-12-16, so no spec is crammed. Each spec holds at most 50 idea
register rows; spec 00 is the one approved exception.

Gates first, then architecture, then data and the clean-room rules,
then the budgets (RAM, then VRAM, then jobs), then the product specs
in dependency order, then the surfaces, then operations and install.
After the gate spec, we write exactly one spec per baby step.

A spec only depends on earlier specs. When an earlier spec needs data
that a later spec makes, the earlier spec defines a port (a small,
named input slot) and the later spec fills it. Example: spec 10 runs
PageRank, but the topic hubs come from spec 12, so spec 10 defines a
topic-and-hub port and spec 12 fills it.

| # | New spec | Owns | Comes from (old spec) | Old sources it absorbs | What it drops |
|---|---|---|---|---|---|
| 00 | `specs/00-gates.md` | Gate tiers, the skill gate (all 52 skills, path-scoped at commit/push), review model, commit rules, license, privacy, one cache root, Rust and CUDA evidence, build-tool pins, plugin pins, heavy-failure rules, the red-`main` freeze, and the release gate (ADR-0018, ADR-0019), Lean 4 and Kani evidence, traceability, `lm-coord` (approved, unchanged) | 00 | Meanders 15, 17, 23, 24, 29, 30; Leviathan 00, 12 | Java/Gradle/Docker/CodeBuild/Dagger/OpenEvolve gates |
| 01 | `specs/01-architecture.md` | Nine modules, schemas, ports, dependency layers, Rust workspace and crates, Go-Rust ABI frame (deadline and trace fields), Rust-CUDA bridge, Buck2 graph and wrapper rules, cache-root variables, plugin boundaries, the model registry with each model's SHA-256 and licence (ADR-0011), parity and proof methods, build and dependency pins; the items spec 00 delegates: the full tool list and pins for `engine_rust/`, `engine_cuda/`, and `proofs/` (with the Miri nightly toolchain and rustup), the cache budget sizes, the Kani exclusions, and the local CUDA evidence runner | 01 | Meanders 03, 25, 26, 28; Leviathan 01, 02, 08 | 24 Java modules, Spring, Kafka, OpenSearch, Compose |
| 02 | `specs/02-data-and-connectors.md` | WordPress, XenForo, the app's own Go connectors for GSC, GA4, and Bing Webmaster (rankings and the search model), sync, watermarks, snapshots, retry, circuit breakers, the boundary with Claude's Windsor and DataForSEO connectors, vault, retention, read-only law, the internal link status probe | 02 | Meanders 05, 13; Leviathan 03 | OpenSearch, Kafka, DataForSEO exclusion |
| 03 | `specs/03-clean-room-and-patents.md` | Clean-room method, source rules, the patent register and design-around list; area specs cite its rows | New (ADR-0024 patent notes) | The patent background registers in `docs/ideas/` and ADR-0024 | Nothing |
| 04 | `specs/04-performance-and-memory.md` | RAM budget table, thread pools, result caches, data layouts, compact indexes, bounded buffers, zero-alloc evaluators, stage latency budget numbers | 01 (RAM table, ADR-0024 C7) | Old 01 sources (Meanders 03, 25, 26, 28; Leviathan 01, 02, 08), shared with 01 and 05 | Nothing |
| 05 | `specs/05-gpu-and-cuda.md` | VRAM manager, every CUDA kernel's device code and launch wrapper (MaxSim, SpMV, CSR, top-k, pooling), batching, load and unload, training VRAM fit, compute-sanitizer, the local CUDA runs and their hard stop (spec 00 E-93), no fallback | 01 (kernel set, K3) and 03 | Old 01 sources (Meanders 03, 25, 26, 28; Leviathan 01, 02, 08) and old 03 sources (Meanders 06, 21; Leviathan 04, 06, 09), shared with 01, 04, and 07 to 12 | Candle CUDA inference (banned) |
| 06 | `specs/06-jobs-and-resource-guard.md` | Runtime supervisor, priority bands, NATS queue, Temporal, leases, checkpoints, cadences; every admit, slow, pause, shrink, and shed decision, and the Aegis resource guard | 09 (jobs, Aegis resource guard) | Old 09 sources (Meanders 14, 22, 23, 30, 31; Leviathan 08), shared with 27 | Compose, Kafka |
| 07 | `specs/07-corpus-ingest.md` | HTML and BBCode cleaners, Unicode, sentences, chunker, boilerplate, page versions, ingest filters, language and content-type labels, the no-link zone map, soft-404 labels, the one page SimHash fingerprint | 03 (ingest) | Old 03 sources (Meanders 06, 21; Leviathan 04, 06, 09), shared with 07 to 12 | C++ CPU ingest code |
| 08 | `specs/08-nlp-and-embeddings.md` | Tokenizers, Candle models (Qwen, GLiNER, DeBERTa), entities and the entity graph, embeddings, quantization, fine-tuning, the one anchor-text normaliser, the question-sentence labeller (Rust hot paths, ADR-0011) | 03 (NLP) | Old 03 sources (Meanders 06, 21; Leviathan 04, 06, 09), shared with 07 to 12 | Java NLP runtime, CoreNLP |
| 09 | `specs/09-search-and-retrieval.md` | Staged funnel, Tantivy, BM25F, TF-IDF, pgvector HNSW, hybrid RRF, reranker, MaxSim math and Rust reference, query understanding and expansion, ANN | 03 (search) | Old 03 sources (Meanders 06, 21; Leviathan 04, 06, 09), shared with 07 to 12 | OpenSearch, C++ CPU index code |
| 10 | `specs/10-link-graph-and-pagerank.md` | Link-graph model, edge weights, PageRank family (math and Rust CPU reference), personalized and local PageRank, centralities, click depth, paths, random walks, node embeddings, redirect resolution, crawl reach, the equity flow ledger, the topic-and-hub and seed-tag input ports | 03 (graph) | Old 03 sources (Meanders 06, 21; Leviathan 04, 06, 09), shared with 07 to 12 | C++ CPU graph code |
| 11 | `specs/11-graph-structure-analytics.md` | Null models, spectral gap, backbones, motifs, snapshot comparison, error bars, sampling, fixed graph signal smoothing | 03 (graph analytics) | Old 03 sources (Meanders 06, 21; Leviathan 04, 06, 09), shared with 07 to 12 | C++ CPU graph code |
| 12 | `specs/12-topics-and-clustering.md` | HDBSCAN topics, labels, subspace projection, graph cut rank, community detection, NMF and topic models, cluster validity; fills the spec 10 topic-and-hub port | 03 (topics) | Old 03 sources (Meanders 06, 21; Leviathan 04, 06, 09), shared with 07 to 12 | C++ CPU clustering code |
| 13 | `specs/13-telemetry-statistics.md` | Seasonality, freshness, click models, streaming moments, the shared Poisson bootstrap, smoothing, heavy tails, missing-signal-safe series statistics | 06 (telemetry statistics) and 01 | Old 06 sources (Meanders 08, 21; Leviathan 07), shared with 19 to 22 | Smile runtime |
| 14 | `specs/14-spam-and-quality.md` | Spam-policy hard blocks, spam features, link-farm and trust propagation, label-free anomaly forests, own-site abuse signals, AI-text checks, the thin-content ban, and the advisory score slot | 04 (spam and quality rules) | Old 04 sources (Meanders 07, 08, 10; Leviathan 05, 06, 07), shared with 14 to 17 | Java method runtime |
| 15 | `specs/15-duplicates-and-cannibalization.md` | Near-duplicate collapse, cannibalization radar, consolidation advice, fact conflict, record linkage, pair FDR, the advisory slot for a learned pair score | 04 (duplicates) | Old 04 sources (Meanders 07, 08, 10; Leviathan 05, 06, 07), shared with 14 to 17 | Java method runtime |
| 16 | `specs/16-discovery-and-opportunities.md` | Methods and the one method catalog, query and content gaps, question mining, striking distance, decay, forum mining, effort and expected gain, orphan audit, link hygiene and site-architecture audits, forum answer coverage | 04 (methods, opportunities) | Old 04 sources (Meanders 07, 08, 10; Leviathan 05, 06, 07), shared with 14 to 17 | Java method runtime, 700 Java classes |
| 17 | `specs/17-link-recommendation-and-placement.md` | Link candidates and the six-source generator, the anchor engine, placement scoring and safety, guardrails, degree caps, link budgets and the link slot reservation ledger, link repairs and reverts, exports, the advisory slot for a learned link score | 04 (links, placement safety, exports) | Old 04 sources (Meanders 07, 08, 10; Leviathan 05, 06, 07), shared with 14 to 17 | Kafka |
| 18 | `specs/18-ledger-and-brief.md` | Plans, article plan reservations, published inventory, page states, topic groups, the brief data the engine sends over MCP, outcome records, the link decision-record port, digest | 05 | Meanders 09, 12; Leviathan 10 | Google Sheets ledger, two ledgers |
| 19 | `specs/19-features-and-labels.md` | Feature store, point-in-time joins, snapshots, labels from decisions, weak and noisy labels, active learning, feature selection, outcome-derived link labels | 06 (features) | Old 06 sources (Meanders 08, 21; Leviathan 07), shared with 13 and 19 to 22 | Tribuo, Smile runtime |
| 20 | `specs/20-learned-models-and-ranking.md` | Every learned scoring, ranking, and classifier model (XGBoost LambdaMART, Rust evaluator, calibration, RankCerebro, SpamCerebro, learned link and placement models), per-score reasons (Rust TreeSHAP) | 06 (models) and 04 (learned detectors) | Old 06 sources (Meanders 08, 21; Leviathan 07), shared with 13 and 19 to 22 | XGBoost4J, Tribuo, Smile runtime |
| 21 | `specs/21-evaluation-and-autotuner.md` | Golden sets, offline metrics, splits, counterfactual evaluation on logged decisions, shadow mode, promotion, drift measurement, every staged canary, model cards, TPE autotuner, global explanation checks | 06 (evaluation) and 08 | Old 06 sources (Meanders 08, 21; Leviathan 07), shared with 13 and 19 to 22 | Smile runtime |
| 22 | `specs/22-outcome-experiments.md` | Before and after with controls, holdback, uplift, guardrail metrics, significance, attribution, the experiment registry; fills the spec 17 harm-input port | 06 (outcomes) and 05 | Old 06 sources (Meanders 08, 21; Leviathan 07), shared with 13 and 19 to 22 | Nothing |
| 23 | `specs/23-api-mcp-cli.md` | Gin HTTP and SSE, every read-only MCP tool (the tools the plugin uses to read everything it needs), CLI, settings, the localhost trust boundary, feature flags, the read-only observability port | 08 (API, MCP, CLI) | Old 08 sources (Meanders 11, 12; Leviathan 10, 11), shared with 24 | Spring AI |
| 24 | `specs/24-ui-console.md` | Angular console, approvals, suggestion reasons, the experiment page, SLO and trace views (through the spec 23 port), banners, accessible charts | 08 (UI) | Old 08 sources (Meanders 11, 12; Leviathan 10, 11), shared with 23 | WebView, React |
| 25 | `specs/25-claude-plugin.md` | Claude plugin (built around the writer zip, ADR-0004), the `blueprint.md` file and the master prompt file, check skills, Windsor and DataForSEO use, the plugin workflow below, reserved chat words, the writer scripts rebuilt as engine checks | 07 (Claude plugin) and 05 (blueprint file) | Old 07 sources (Meanders 10, 11; Leviathan 10), shared with 26; the writer zip via `docs/plugin-inventory.md` (planned) | Python scripts, spreadsheet ledger |
| 26 | `specs/26-cms-plugins.md` | WordPress plugin, XenForo add-on, shared suggestion contract, signed batches, reversible edits, feedback intake | 07 (CMS plugins) | Old 07 sources (Meanders 10, 11; Leviathan 10), shared with 25 | PHP add-on with no spec |
| 27 | `specs/27-operations.md` | SLOs, golden signals, alerts, recovery, live model monitoring, health checks, integrity and scrub, backups and restore drills, the Aegis safety policy and memory, the Repair loop, runbooks | 09 (operations) | Old 09 sources (Meanders 14, 22, 23, 30, 31; Leviathan 08), shared with 06 | OpenSearch, CodeBuild, Dagger |
| 28 | `specs/28-install-and-lifecycle.md` | Windows installer, Linux packages (GoReleaser under Buck2, ADR-0006), start, stop (including the Buck2 daemon), update, rollback, uninstall, data preservation, shipping the plugin and the setup guide; the release packaging steps spec 00 §3.9.2 delegates (the temporary clone of the recorded commit, its time limits, the release build's size for the spec 01 cache budget, stopping the Buck2 daemon after a killed run, the atomic move into the release folder) and the `lm-gate release --after` hand-off | 10 | New | Portable-folder design, no-installer design |

The full scope, the "Must NOT own" list, the dependencies, and the
boundary rules for each spec are in the owner-approved spec list
(`{VAULT}/drafts/spec-list/spec-list.md`). The per-row map of the idea
register, `docs/idea-register.md` (planned), is `row-map.tsv` next to
it.

## Old to new spec numbers

Use this table to read an old reference. Example: "old spec 04
placement safety" is now spec 17. When an old spec split, pick the
new spec by topic.

| Old spec | Old file | New spec or specs |
|---|---|---|
| 00 | `specs/00-gates.md` | 00 (unchanged) |
| 01 | `specs/01-architecture.md` | 01; RAM budget table and stage budgets to 04; CUDA kernel set to 05 |
| 02 | `specs/02-data-and-connectors.md` | 02 (unchanged number) |
| 03 | `specs/03-corpus-and-index.md` | 07 ingest, 08 NLP and embeddings, 09 search, 10 link graph and PageRank, 11 graph analytics, 12 topics |
| 04 | `specs/04-discovery-and-gates.md` | 14 spam and quality, 15 duplicates and cannibalization, 16 discovery and opportunities, 17 link recommendation and placement |
| 05 | `specs/05-ledger-and-brief.md` | 18 ledger and brief; the `blueprint.md` file to 25 |
| 06 | `specs/06-learning-and-ranking.md` | 19 features and labels, 20 learned models, 21 evaluation and autotuner, 22 outcome experiments; telemetry statistics to 13 |
| 07 | `specs/07-plugins.md` | 25 Claude plugin, 26 CMS plugins |
| 08 | `specs/08-ui-and-api.md` | 23 API, MCP, and CLI; 24 UI console |
| 09 | `specs/09-operations.md` | 06 jobs and resource guard, 27 operations |
| 10 | `specs/10-install-and-lifecycle.md` | 28 install and lifecycle |
| new | none | 03 clean room and patents, 04 performance and memory, 05 GPU and CUDA |

The existing `docs/ideas/*.md` design briefs were written under the old
11-spec numbering (`00` to `10`) as pre-renumber history and are
intentionally left untouched in the gates commit so their 29-spec
updates land in the dedicated `docs/ideas/` follow-up commit (use the
old-to-new table above to map them).

## The plugin workflow

The owner set this flow on 2026-12-10. Specs 02, 18, 23, 25, and 28
own it together (before the 2026-12-16 renumbering: specs 02, 05,
07, 08, and 10); none restates another's values.

1. The app installs and ships the Claude plugin
   (`plugins/claude-leviathan/`, ADR-0004). Spec 28.
2. The user installs the plugin in Claude. Spec 28 owns the setup
   guide.
3. Inside Claude, the user connects Windsor.ai (Search Console, GA4,
   and Bing) and DataForSEO. These are Claude connectors, never app
   connectors. Spec 25.
4. The user connects the plugin to the engine MCP server. Claude can
   read everything it needs to judge well: ledger, published
   inventory, duplicates, cannibalization, links, rankings, search
   model, and outcomes. Every tool is read-only and returns no
   secrets. Spec 23.
5. The app reads Search Console, GA4, and Bing Webmaster itself,
   through its own read-only Go connectors, for rankings and the
   search model. Spec 02.
6. The reserved chat words keep working: "autopilot", "daily run",
   "continue autopilot", "use fallback", "fallback mode", and in
   pillar mode a pasted pillar URL, "go", "next", a node name,
   "handover", and "clean copy". Spec 25.
7. The writer's three Python checker scripts are rebuilt as engine
   checks (Rust hot path, Go host) that Claude calls over MCP. No
   Python ships in the plugin. Spec 25, with the rules in specs 14
   (spam and quality), 15 (duplicates and cannibalization), and 17
   (link placement safety).
8. Its Google Sheets ledger is replaced by the engine ledger
   (spec 18). Humans still publish every article and approve every
   link.

## The rewrite sequence

Each step ends with one reviewed spec, committed and pushed.

1. **Gates** (`00`). The first spec. It rules everything else.
   Then the two source inventories: `docs/merge-inventory.md` (planned)
   for the old repositories and `docs/plugin-inventory.md` (planned) for
   the writer zip.
   Every source item gets one owner or a superseded reason before
   spec 01 starts.
2. **Architecture** (`01`). The nine modules and their walls.
3. **Data and connectors** (`02`). WordPress, XenForo, GSC, GA4, Bing,
   the Claude-side connector boundary, vault, retention.
4. **Clean room and patents** (`03`). The clean-room method and the
   patent register that every later spec cites.
5. **Performance and memory** (`04`). The RAM and latency budgets.
6. **GPU and CUDA** (`05`). The VRAM manager and every CUDA kernel.
7. **Jobs and resource guard** (`06`). Jobs, admission, and the Aegis
   resource guard.
8. **Corpus ingest** (`07`). Cleaning, chunking, and the page
   fingerprint.
9. **NLP and embeddings** (`08`). Tokenizers, GLiNER, and Candle
   (ADR-0011).
10. **Search and retrieval** (`09`). Tantivy, BM25F, and pgvector.
11. **Link graph and PageRank** (`10`). The link graph and its walks.
12. **Graph structure analytics** (`11`). Graph statistics.
13. **Topics and clustering** (`12`). Topics and communities.
14. **Telemetry statistics** (`13`). Statistics on search telemetry.
15. **Spam and quality** (`14`). Spam rules and quality signals.
16. **Duplicates and cannibalization** (`15`). Duplicate verdicts.
17. **Discovery and opportunities** (`16`). The method catalog,
    gaps, and link audits.
18. **Link recommendation and placement** (`17`). Link suggestions
    and the placement hard refusals.
19. **Ledger and brief** (`18`). The single ledger and the brief data.
20. **Features and labels** (`19`). The feature store and labels.
21. **Learned models and ranking** (`20`). XGBoost and every learned
    score.
22. **Evaluation and autotuner** (`21`). Offline checks, canaries,
    and the autotuner.
23. **Outcome experiments** (`22`). Live outcome measurement.
24. **API, MCP, and CLI** (`23`). The HTTP API and the MCP tools.
25. **UI console** (`24`). The Angular console.
26. **Claude plugin** (`25`). The plugin, the noob blueprint file,
    and the master prompt.
27. **CMS plugins** (`26`). WordPress, XenForo, shared contract.
28. **Operations** (`27`). Observability, recovery, Aegis safety,
    backups.
29. **Install and lifecycle** (`28`). The Windows and Linux web app.
30. **Contracts** (`contracts/`). OpenAPI, JSON Schema, plugin protocol,
    method settings, fixtures.
31. **ADRs** (`docs/adr/`). One per real decision.
32. **Traceability** (`docs/traceability/`). REQ to test to code.
33. **Delete the old duplicates.** The old source repos stay read-only.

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
  Every file will be mapped in `docs/plugin-inventory.md` (planned, Baby
  Step 4c).

## The ADR policy

- Old runtime ADRs that depend on Java, Spring, Gradle, Docker,
  OpenSearch, Kafka, CodeBuild, Dagger, or OpenEvolve are
  **superseded**, not edited.
- New ADRs start at `docs/adr/0001`. ADR-0001 to ADR-0011 record the
  owner decisions of 2026-12-10. Every old ADR will be mapped in
  `docs/merge-inventory.md` (planned).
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

- All 29 specs exist (specs 00 to 28).
- Every spec has a status, an owner, and no open questions.
- Every spec has test cases, edge cases, BDD, and clean-room notes.
- The no-duplicate checklist passes for every spec.
- The contracts exist.
- The ADRs are written.
- The old duplicate specs are archived, not copied.
- The green gate passes and the commit is pushed.
