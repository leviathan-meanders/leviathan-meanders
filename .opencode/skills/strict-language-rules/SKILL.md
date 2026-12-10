---
name: strict-language-rules
description: Apply when writing or reviewing any code, script, or config. Enforces the 400/60/80 geometry on code only, UTF-8 LF, zero suppressions, no Java or Python, PHP only in the two CMS plugins, Rust CPU hot paths, C++23 for CUDA only, and no fallback.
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
- Go does not implement a hot-path algorithm. It calls the Rust engine.

## 4. TypeScript and Angular rules

- `strict: true`, `noImplicitAny`, `strictNullChecks`.
- No `any`. No non-null assertion (`!`) without a comment proving it.
- No `@ts-ignore`. Fix the type.
- No business logic in templates.
- All UI text goes through i18n.
- Every list has a stable track key.

## 5. Rust, CUDA, and hot paths

- Rust is the only implementation for every CPU hot path. C++23 is
  for CUDA only. There is no fallback in any direction.
- Rust: `cargo fmt`, `cargo clippy -D warnings`, `cargo deny`, and
  `cargo audit` clean. No `#[allow]` to silence a lint.
- Rust: no `unsafe` without a `// SAFETY:` comment; no panic on a hot
  path; no unwinding across FFI; typed `Result` errors.
- Rust: bounded allocation; no allocation in a hot loop; no recursion
  or unbounded loop on a hot path.
- CUDA C++: no exceptions, no RTTI, no raw owning pointers,
  fixed-width types, no narrowing, no recursion, no `goto`.
- Every CUDA call is checked. Every kernel launch is checked.
- CUDA follows MISRA C++:2023, NASA Power of Ten, Google C++ Style,
  and DO-178C-aligned verification. See `misra-safety-rules`.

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

- No Python. No Java. No Gradle. No Bazel. No Dagger. No container
  runtime. No remote build execution and no self-hosted runner.
- No Wails and no embedded web view. No OpenEvolve. No swarm plugin.
- No WSL: nothing is built, tested, or run in WSL, and no tracked file
  calls `wsl`, `wsl.exe`, or the WSL `bash.exe` (ADR-0010).
- Scripts and hooks start child scripts with `"$BASH"`, never a bare
  `bash`.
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
