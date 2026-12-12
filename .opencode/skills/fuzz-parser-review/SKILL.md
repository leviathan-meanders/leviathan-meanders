---
name: fuzz-parser-review
description: Use when a change adds or edits a parser of outside data such as HTML, BBCode, JSON, URLs, or feeds. Checks fuzz targets, input caps, and safe failure.
---

# Fuzzing and parser safety review

Every parser will meet a hostile input. Make sure it survives.

## Checklist

- Every parser of outside data has a fuzz target.
- Go uses native `testing.F` fuzz targets.
- Rust uses `cargo fuzz` with a seed corpus, kept under `{CACHE_ROOT}`
  when it is generated.
- The seed corpus includes real and broken samples.
- Input size is capped before parsing.
- Nesting depth is capped before parsing.
- Regexes over untrusted text are linear time.
- No catastrophic backtracking.
- Parse errors fail closed with a clear message.
- No crash, hang, or out-of-memory on a bad input.
- The parser never executes or evaluates the input.
- The fuzz target ran for at least 60 seconds with no finding.
- A found crash becomes a regression test.

## Good inputs to try

- Empty file, one byte, 100 MB file.
- Deeply nested tags.
- Broken UTF-8 and zero-width characters.
- A URL with `..`, a drive letter, or a reserved Windows name.
- A JSON document 10,000 levels deep.
- A BBCode quote inside a quote inside a quote.

## What blocks

A change blocks when a parser has no fuzz target, no input cap, or any
crash, hang, or unbounded memory use.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
