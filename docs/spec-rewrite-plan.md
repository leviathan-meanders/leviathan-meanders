# Spec rewrite plan

This page is the map for rewriting the two old spec sets into one
clean set for Leviathan Meanders. It exists so we never copy a
duplicate, overlap two owners, or contradict ourselves.

## The one rule

**Every value has exactly one owning spec.** Every other spec cites the
requirement ID and never restates the number.

Example: the cache cap lives in `specs/00-gates.md`. The operations
spec says "see REQ-00-040" and does not repeat "2 GB".

## The rewrite order

Gates first, then architecture, then data, then product, then the
surfaces, then operations and install. After the gate spec, we write
exactly one spec per baby step.

| # | New spec | Owns | Old sources it absorbs | What it drops |
|---|---|---|---|---|
| 00 | `specs/00-gates.md` | Gate tiers, 18-skill gate, review model, commit rules, license, privacy, cache, hardware, traceability | Meanders 15, 17, 23, 24, 29, 30; Leviathan 00, 12 | Java/Gradle/Docker/CodeBuild/OpenEvolve gates |
| 01 | `specs/01-architecture.md` | Nine modules, schemas, ports, dependency layers, plugin boundaries, MCP/CLI | Meanders 03, 25, 26, 28; Leviathan 01, 02, 08 | 24 Java modules, Spring, Kafka, OpenSearch, Compose |
| 02 | `specs/02-data-and-connectors.md` | WordPress, XenForo, GSC, GA4, Bing, DataForSEO, Windsor, vault, retention, read-only law | Meanders 05, 13; Leviathan 03 | OpenSearch, Kafka, DataForSEO exclusion |
| 03 | `specs/03-corpus-and-index.md` | Ingest, clean, chunk, embed, search, graph, models, GLiNER/ONNX NLP | Meanders 06, 21; Leviathan 04, 06, 09 | OpenSearch, Java NLP runtime, CoreNLP |
| 04 | `specs/04-discovery-and-gates.md` | Methods, opportunities, duplicates, cannibalization, 12 families, placement safety, exports | Meanders 07, 08, 10; Leviathan 05, 06, 07 | Java method runtime, Kafka, 700 Java classes |
| 05 | `specs/05-ledger-and-brief.md` | Plans, reservations, blueprint, published inventory, page states, topic groups, outcomes | Meanders 09, 12; Leviathan 10 | Google Sheets ledger, two ledgers |
| 06 | `specs/06-learning-and-ranking.md` | Features, XGBoost, evaluation, shadow mode, autotuner | Meanders 08, 21; Leviathan 07 | XGBoost4J, Tribuo, Smile runtime |
| 07 | `specs/07-plugins.md` | Claude plugin, WordPress plugin, XenForo add-on, shared contract, check skills, connectors | Meanders 10, 11; Leviathan 10; SEO writer reference | Python scripts, PHP add-on with no spec |
| 08 | `specs/08-ui-and-api.md` | Angular console, MCP tools, CLI, SSE, settings, approvals | Meanders 11, 12; Leviathan 10, 11 | Spring AI, WebView, React |
| 09 | `specs/09-operations.md` | Jobs, recovery, Aegis, observability, backups, runbooks | Meanders 14, 22, 23, 30, 31; Leviathan 08 | Compose, Kafka, OpenSearch, CodeBuild |
| 10 | `specs/10-install-and-lifecycle.md` | Windows installer, Linux packages, start, stop, update, uninstall, data preservation | New | Portable-folder design, no-installer design |

## The rewrite sequence

Each step ends with one reviewed spec, committed and pushed.

1. **Gates** (`00`). The first spec. It rules everything else.
2. **Architecture** (`01`). The nine modules and their walls.
3. **Data and connectors** (`02`). WordPress, XenForo, GSC, GA4, Bing,
   DataForSEO, Windsor, vault, retention.
4. **Corpus and index** (`03`). Content, embeddings, search, graph,
   GLiNER, and ONNX.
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
6. **BDD scenarios** in Given/When/Then form.
7. **Clean-room implementation notes**: sources used, what was not
   copied, and why.
8. Requirement IDs and the trace to tests and code.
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
- [ ] One search index: pgvector for storage, C++ LSI for serving.
- [ ] One ranking model: native XGBoost.
- [ ] One plugin contract: `contracts/plugin-suggestion.v1.json`.
- [ ] One blueprint format: `blueprint.md` in the Claude plugin.
- [ ] One place for the master prompt: `v3-prompt.md`.
- [ ] One license: Apache-2.0.
- [ ] One install story: Windows installer and Linux package, same
      start, stop, update, and uninstall behavior.
- [ ] No Python. No Java. No Gradle. No containers. PHP only in the
      two CMS plugins.
- [ ] C++ for every hot path, with no Go fallback.
- [ ] No PowerShell.
- [ ] No Kafka, OpenSearch, Compose, or CodeBuild.
- [ ] No real domain or personal identifier.

## What the old repos still give us

- **Leviathan:** the governance gate, the config/job/lease/model/plugin
  validators, five real C++ algorithms, and the Claude plugin design.
- **Meanders:** the canonical URL algorithm, the security stack, the
  settings registry, the fenced lease and outbox SQL, the redaction and
  audit design, the 700-method catalog, the synthetic corpus, and the
  best specification set.

We keep the ideas and the tests. We rewrite the code and the specs for
Go, C++23, Angular, PostgreSQL, NATS, and Temporal.

## The ADR policy

- Old runtime ADRs that depend on Java, Spring, Gradle, Docker,
  OpenSearch, Kafka, CodeBuild, or OpenEvolve are **superseded**, not
  edited.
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
