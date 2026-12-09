---
name: strict-language-rules
description: Apply when writing or reviewing any code, script, or config. Enforces the 400/60/80 geometry on code only, UTF-8 LF, zero suppressions, no Java or Python, PHP only in the two CMS plugins, and C++ hot paths with no Go fallback.
---

# Skill: Strict language and size rules

Load this with `google-standards` before writing or reviewing code.

## 1. Size and encoding

- Code, scripts, and configs: max 400 lines per file.
- Code, scripts, and configs: max 60 lines per function or method.
- Code, scripts, and configs: max 80 characters per line.
- Markdown docs have no size limit.
- UTF-8 without a byte-order mark.
- Unix line endings only (`LF`, `\n`). No `CRLF`.
- One final newline at the end of every file.

Split a long file by job, not by line count. Never cram two statements
on one line to fit the limit. Never drop an error check to fit.

Example: a 900-line Go file is three 300-line files with clear names,
not one file with tiny type.

## 2. Zero suppressions and zero bypass

These are forbidden anywhere in the repo:

- `//nolint`, `NOLINT`, `NOLINTNEXTLINE`
- `#pragma warning(suppress`
- `no_sanitize`
- `eslint-disable`
- `@ts-ignore`, `@ts-expect-error`
- `--no-verify`
- skipped or disabled tests
- empty `catch` or empty error branch

If a rule is wrong, change the rule in writing. Do not silence it.

## 3. Go rules

- `gofmt` clean, `go vet` clean, `golangci-lint` clean.
- No `panic` for expected errors. No `log.Fatal` outside `main`.
- Every goroutine has a stop path and a bound.
- Every I/O call takes `context.Context` first.
- No global mutable state. No `init()` doing real work.
- Errors are wrapped with `%w` and context.
- Tests use the table pattern and run with `-race`.
- Go does not implement a hot-path algorithm. It calls the C++ engine.

## 4. TypeScript and Angular rules

- `strict: true`, `noImplicitAny`, `strictNullChecks`.
- No `any`. No non-null assertion (`!`) without a comment proving it.
- No `@ts-ignore`. Fix the type.
- No business logic in templates.
- All UI text goes through i18n.
- Every list has a stable track key.

## 5. C++23, CUDA, and hot paths

- C++23 is the only implementation for every hot path. There is no Go
  fallback.
- No exceptions, no RTTI, no raw owning pointers.
- `absl::StatusOr<T>` for fallible returns.
- Fixed-width types: `int32_t`, `uint64_t`, `size_t`.
- No narrowing conversions without an explicit checked cast.
- No heap allocation in a hot loop or a kernel.
- No recursion, no `goto`, no unbounded loop.
- Every CUDA call is checked. Every kernel launch is checked.
- MISRA C++:2023, NASA Power of Ten, Google C++ Style, and DO-178C
  aligned verification are mandatory.

## 6. SQL rules

- Parameterized statements only. No string-built SQL.
- One schema per module. No cross-schema joins.
- Migrations are forward only and safe to re-run.
- Every query is bounded. No unbounded `SELECT`.

## 7. Bash rules

- `#!/usr/bin/env bash` and `set -euo pipefail`.
- Quote all variables. Use `local` in functions.
- No `eval`. No `ls` parsing. No unquoted globs.
- `shellcheck` and `shfmt` clean.

## 8. Banned runtimes and tools

- No Python. No Java. No Gradle. No container runtime.
- No Wails and no embedded web view.
- PHP is allowed only in `wp-plugin/` and `xenforo-addon/`.
- No PowerShell. No `.ps1`, `.psm1`, or `.psd1` file.
- Bash is the only shell in this repository.
- If a tool needs one of these runtimes, pick another tool.

## 9. What blocks

A change blocks when any limit is broken, any suppression appears, a
hot path is written in Go, any banned runtime appears, or any file is
not UTF-8 LF.

## 10. Output

Report each finding as: file, line, rule, fix. End with one line:
`PASS` or `FAIL`.
