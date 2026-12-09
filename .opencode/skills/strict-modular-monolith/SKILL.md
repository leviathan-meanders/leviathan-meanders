---
name: strict-modular-monolith
description: Apply when adding, moving, or reviewing code across modules. Enforces the seven bounded modules, one database schema per module, ports-only calls, and no cross-schema joins.
---

# Skill: Strict modular monolith

One binary, seven modules, hard walls between them. This is a modular
monolith, not a set of services and not a ball of mud.

## 1. The seven modules

| Module | Owns | Database schema |
|---|---|---|
| `mod_shell` | app start, Job Object, settings, Gin API, MCP | `shell` |
| `mod_corpus` | import, clean, chunk, store content | `corpus` |
| `mod_graph` | links, topics, knowledge graph | `graph` |
| `mod_discover` | opportunities, gaps, clusters, ranking | `discover` |
| `mod_gate` | duplicate checks, rule checks, quality gates | `gate` |
| `mod_learn` | outcomes, XGBoost training, evaluation | `learn` |
| `mod_telemetry` | read-only connectors, metrics | `telemetry` |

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

Example: seven shops on one street. Each has its own stockroom. One
shop asks another through the front counter, never by walking into the
back room.

## 3. The engine boundary

- `engine_cpp/` is stateless. It receives a request, returns a result,
  and keeps nothing between calls.
- Go owns all state, all scheduling, and all database writes.
- The C ABI between Go and C++ is small, fixed-width, and versioned.
- CUDA work runs in short slices that respect the 3.8 GB soft cap.

## 4. The API and UI boundary

- The Angular app talks only to `mod_shell` over `127.0.0.1:7777`.
- The browser never talks to the database, NATS, Temporal, or C++.
- MCP tools are thin wrappers over the same module ports as the API.
- One request shape, one response shape, one error shape.

## 5. Contracts

- Shared data shapes live in `contracts/` as JSON Schema.
- A contract change needs a version bump and a migration note.
- Events carry `event_id`, `site_id`, `occurred_at`, and `version`.
- Consumers must ignore unknown fields.

## 6. What blocks

A change blocks when it crosses a schema, adds a dependency cycle,
puts state in the engine, lets the UI reach past `mod_shell`, or
changes a contract without a version bump.

## 7. Output

Report each finding as: file, line, rule, fix. End with one line:
`PASS` or `FAIL`.
