---
name: strict-modular-monolith
description: Apply when adding, moving, or reviewing code across modules. Enforces the nine bounded modules, one database schema per module, ports-only calls, Rust hot-path ownership, CUDA-only C++, and no cross-schema joins.
---

# Skill: Strict modular monolith

One host, nine modules, hard walls between them. This is a modular
monolith, not a set of services and not a ball of mud.

## 1. The nine modules

| Module | Owns | Database schema |
|---|---|---|
| `mod_shell` | runtime, settings, security, jobs, MCP, model manager, plugin registry, Aegis, policy | `shell` |
| `mod_corpus` | WordPress and XenForo content, cleaning, chunking, storage, NLP, embeddings, retrieval, search model | `corpus` |
| `mod_graph` | link graph, knowledge graph, topics, PageRank | `graph` |
| `mod_discover` | content and link methods, opportunities, clusters, rankings, evidence | `discover` |
| `mod_gate` | duplicate checks, cannibalization, 12-family checks, placement safety, exports | `gate` |
| `mod_ledger` | plans, reservations, blueprints, published inventory, page states, topic groups, outcomes | `ledger` |
| `mod_learn` | XGBoost, feature store, ranking model, evaluation, autotuner | `learn` |
| `mod_telemetry` | read-only connectors and metrics | `telemetry` |
| `mod_bridge` | signed suggestion batches and feedback for the two CMS plugins | `bridge` |

Each module has one owner and one spec in `specs/`.

## 2. Wall rules

- A module exposes a small Go interface (a port) and hides everything
  else. Other modules import the port, never the internals.
- No module reads another module's database schema.
- No SQL joins across schemas. Compose data in Go through ports.
- No shared mutable global state between modules.
- Dependencies point one way. No cycles. Draw the graph before adding
  an edge.
- Events between modules go through NATS JetStream, not function calls
  that reach inside another module.
- Long workflows go through Temporal, not a chain of hidden retries.

Example: nine shops on one street. Each has its own stockroom. One
shop asks another through the front counter, never by walking into the
back room.

## 3. The hot-path boundary

- Every CPU hot path is Rust in `engine_rust/`. C++23 lives only in
  `engine_cuda/` for CUDA. Go must not implement a hot-path algorithm.
- There is no fallback. If the Rust engine or a CUDA kernel is missing
  or fails, the job fails with a clear error and a Repair action.
- Go owns HTTP, MCP, settings, jobs, database access, orchestration, and
  plugin delivery.
- The Go to Rust C ABI or IPC frame, and the Rust to CUDA C ABI, are
  small, fixed-width, versioned, and checked. Spec 01 owns them.
- CUDA work runs in short slices that respect the 3.8 GB soft cap.

## 4. The API and UI boundary

- The Angular app talks only to `mod_shell` over `127.0.0.1:7777`.
- The browser never talks to the database, NATS, Temporal, or the
  engine.
- MCP tools are thin wrappers over the same module ports as the API.
- One request shape, one response shape, one error shape.

## 5. Contracts

- Shared data shapes live in `contracts/` as JSON Schema.
- A contract change needs a version bump and a migration note.
- Events carry `event_id`, `site_id`, `occurred_at`, and `version`.
- Consumers must ignore unknown fields.

## 6. What blocks

A change blocks when it crosses a schema, adds a dependency cycle,
puts state in the engine, moves a hot path into Go, lets the UI reach
past `mod_shell`, or changes a contract without a version bump.

## 7. Output

Report each finding as: file, line, rule, fix. End with one line:
`PASS` or `FAIL`.
