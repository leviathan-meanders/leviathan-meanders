---
name: google-standards
description: Apply when writing or reviewing Go, Rust, CUDA C++, TypeScript, Angular, SQL, Bash, JSON, YAML, TOML, or Markdown. Names the exact Google style guide and the rules we enforce for each language.
---

# Skill: Google engineering standards

This is the master style skill. Load it before writing any code.
Every other skill assumes these rules.

## 1. Which guide applies to which language

| Language | Google guide | Enforced by |
|---|---|---|
| Go | Google Go Style Guide | `gofmt`, `go vet` |
| Rust | Rust API Guidelines and the `rustfmt` default style (Google has no Rust guide) | `cargo fmt`, `cargo clippy -D warnings` |
| CUDA C++23 | Google C++ Style Guide | `clang-format`, `clang-tidy` |
| Starlark (Buck2) | Buck2 Starlark conventions | `starlark_fmt` (planned) |
| TypeScript | Google TypeScript Style Guide | `eslint`, `tsc` |
| HTML/SCSS | Angular and Google CSS conventions | `stylelint` |
| SQL | Google SQL Style Guide | `sqlfluff` |
| Bash | Google Shell Style Guide | `shellcheck`, `shfmt` |
| Markdown | Google Markdown Style Guide | `markdownlint` |
| JSON | JSON Schema, 2-space indent | `prettier` |
| YAML | Google YAML conventions, 2-space indent | `yamllint` |
| TOML | Simple documented keys, 2-space indent | review |

If a guide is silent, follow the closest guide and the code around you.

## 2. Go rules

- Run `gofmt` on every file. Never hand-format Go.
- Package names are short, lowercase, and one word. No underscores.
- Accept `context.Context` first on every call that does I/O.
- Wrap errors with `%w` and add what failed, not just the error text.
- Return errors. Never `panic` for a normal failure.
- Keep interfaces small and define them where they are used.
- No `init()` for real work. Wire dependencies in `main`.
- Every goroutine has an owner, a stop path, and a bound.
- Table-driven tests with a clear name for each case.
- No global mutable state. Pass what you need.

Example: `fmt.Errorf("open corpus: %w", err)` tells the next reader
both what we were doing and what broke.

## 3. Rust rules

- `snake_case` files, functions, and variables; `PascalCase` types.
- Typed errors with `Result`; no `unwrap` or `expect` outside tests.
- No `unsafe` without a `// SAFETY:` comment.
- Public items have doc comments.
- One crate, one job. Spec 01 owns the crate list.

## 3a. CUDA C++23 rules

- Two-space indent, 80-column code, `snake_case` files.
- Types are `PascalCase`, functions and variables are `snake_case`.
- No exceptions and no RTTI. Return `absl::StatusOr<T>`.
- No raw `new` or `delete`. Use `std::unique_ptr` and containers.
- Prefer `absl::Mutex` with thread-safety annotations.
- Mark every CUDA kernel `__global__` and check every CUDA call.
- No heap allocation inside a kernel.
- Keep host and device code in separate functions and files.
- Every borrowed pointer states who owns it in a comment.

## 4. TypeScript and Angular rules

- `strict: true`. Never use `any`. Use `unknown` and narrow it.
- One job per function. Prefer pure functions.
- Angular uses standalone components, signals, and `OnPush`.
- Use `inject()` instead of constructor parameter lists.
- Never put business logic in a template.
- Use `trackBy` or `@for` tracking on every list.
- Unsubscribe with `takeUntilDestroyed` or a signal effect cleanup.
- User-facing text goes through Angular i18n. No hardcoded strings.
- Dates, numbers, and money go through `Intl`, never string maths.

## 5. SQL rules

- Keywords in uppercase. Names in `snake_case`.
- One clause per line. No `SELECT *`.
- Always use parameters. Never join SQL strings with values.
- Every table has a primary key and a `site_id` where it is per-site.
- Every foreign key has an index.
- Paginate with a key or a bounded `LIMIT`, never unbounded scans.
- Migrations are forward only and safe to re-run on a fresh database.
- One schema per module. No joins across module schemas.

## 6. Bash rules

- Start with `#!/usr/bin/env bash` and `set -euo pipefail`.
- Quote every variable: `"$name"`.
- Use `local` inside functions.
- Use `[[ ... ]]`, not `[ ... ]`.
- Check that a command exists before using it.
- No `eval`. No parsing `ls`. No unquoted globs.
- Print errors to stderr and return a non-zero code.
- Keep one `main` function and call it at the end.

## 7. Markdown, JSON, YAML, and TOML rules

- Markdown uses ATX headings (`#`), one sentence per line, and a
  language on every fenced code block.
- JSON is 2-space indented, has no comments, and is valid against the
  schema in `contracts/`.
- YAML is 2-space indented, uses lowercase keys, and quotes version
  strings.
- TOML groups keys under clear tables and documents each setting.

## 8. Naming and comments

- A name says what the thing is or does, not how it is built.
- Avoid stutter: `corpus.Open`, not `corpus.OpenCorpus`.
- Comments explain why. The code explains what.
- Every exported Go name has a doc comment that starts with the name.
- No commented-out code. Delete it. Git remembers.

## 9. What blocks

A change blocks when it breaks a rule in this skill, when a linter
fails, or when the reviewer cannot tell which guide applies.

## 10. Output

Report each finding as: file, line, rule, fix. End with one line:
`PASS` or `FAIL`.
