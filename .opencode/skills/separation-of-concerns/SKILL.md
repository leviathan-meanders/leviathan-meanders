---
name: separation-of-concerns
description: Use for every code change to check that each module, file, and function has one job and that UI, business rules, data access, and side effects are not mixed.
---

# Separation of concerns

Read the staged diff and the owning spec. Name the job of every file and
function you touched.

## One job per unit

- A module owns one bounded area. It does not reach into another
  module's schema or private functions.
- A file has one reason to change. A file that parses input, applies
  business rules, writes the database, and formats HTML has four jobs.
- A function does one thing at one level of abstraction. A function that
  validates, retries, logs, and computes a score is too broad.
- A package stops at a boundary: parsing returns data, policy returns a
  decision, storage returns rows. It does not start a job or send HTTP.
- A test tests one behaviour. A test that asserts five unrelated things
  hides which one broke.

## Boundaries

- UI talks to the host, never to the database or the engine.
- The Go host calls Rust through the versioned C ABI or IPC frame, and
  Rust calls CUDA through its own small C ABI.
- A module calls another module through a port, not a concrete struct.
- Connectors are read only and return data; they do not write.
- The engine produces evidence, briefs, and scores. Claude writes.
- The WordPress and XenForo plugins place only human-approved links.

## Smells that block

- A God file over 300 lines with unrelated helpers.
- A function over 40 lines that mixes I/O with pure logic.
- A shared mutable global or a package-level cache with no owner.
- A circular dependency, or a package importing its caller.
- Business rules inside an HTTP handler, an Angular component, or a SQL
  statement.
- A cross-schema SQL join, or a direct read of another module's tables.
- A new abstraction with one caller and no boundary value.
- Duplicate logic in two places that can drift.

## Example

Bad: one `handleSave` function validates the request, writes PostgreSQL,
calls the Rust engine, logs, and renders HTML.

Good: the handler parses, the gate decides, `mod_ledger` stores, the
engine returns evidence, and the UI renders. Each has one job.

## What blocks

A change blocks when it crosses a schema, mixes two layers in one unit,
adds a cycle, or hides side effects inside a pure function. Fix the
boundary; do not add a comment that explains the mess.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
