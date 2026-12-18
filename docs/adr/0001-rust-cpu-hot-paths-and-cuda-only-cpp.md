# ADR-0001: Rust owns CPU hot paths; C++23 owns CUDA only

Status: Accepted
Date: 2026-12-10
Decided by: Owner
Replaces: the "C++ hot paths, no Go fallback" law in `AGENTS.md`
section 4 (commit `982f565`) and REQ-00-035 to REQ-00-042 as first
written in `specs/00-gates.md`.
Amended by: ADR-0011, exceptions E1 (Tract's assembly) and E3
(XGBoost training).

## Owner decision

The owner wrote, in chat on 2026-12-10:

> RUST IS THE CPU HOT-PATH LANGUAGE.
>
> - Rust owns every hot path, kernel, engine, scoring function, math
>   routine, and algorithm that runs on the CPU.
> - Go owns the host only: HTTP, MCP, settings, jobs, database access,
>   orchestration, plugin delivery, and calling the Rust engine through
>   a small versioned C ABI or IPC frame.
> - C++23 owns CUDA only. No C++ CPU hot paths. No Go hot-path
>   fallback. No Rust hot-path fallback to Go.
> - If the Rust engine is missing, the job fails with a clear error and
>   a Repair action. It never silently falls back.

The same message gave the written yes to edit `AGENTS.md`, `CLAUDE.md`,
and `GEMINI.md` for this decision.

## Context

The first rulebook made C++23 the language for every hot path. That
gave speed, but it put every CPU kernel under a heavy manual safety
burden: MISRA C++:2023, sanitizers, and hand review for memory errors.
Rust gives the same native speed with memory safety checked by the
compiler. The GPU still needs CUDA, and CUDA device code is C++.

Example: Rust is a car with the roll cage built in at the factory. C++
is a fast car where we weld the roll cage on ourselves. We keep C++
only for the GPU, where no factory roll cage exists.

## Decision

1. Every CPU hot path is Rust, in `engine_rust/`.
2. C++23 is allowed only for CUDA device code and its thin host launch
   wrappers, in `engine_cuda/`. No C++ CPU hot path.
3. Go owns the host only. It never implements a hot-path algorithm.
4. Go calls Rust through one small versioned C ABI or IPC frame. Rust
   calls the CUDA wrappers through one small C ABI.
5. No fallback in any direction. A missing or failing engine is a typed
   error with a Repair action.
6. The Rust safety profile in `AGENTS.md` section 4.1 applies to every
   Rust change. The C++ CUDA profile in section 4.2 applies to every
   CUDA change.

The exact crate layout, ABI frame, and version rules are owned by
`specs/01-architecture.md`.

## Cost

- A third native toolchain (rustup, cargo, rustc) on both platforms.
- Rust tool caches: `CARGO_HOME`, `RUSTUP_HOME`, and the target
  folder. They live under the one cache root (ADR-0003).
- New evidence tools: clippy, cargo-deny, cargo-audit, cargo-fuzz,
  cargo-mutants, and Miri.
- The old plan for five C++ algorithms from Leviathan is now a
  clean-room Rust rewrite, not a port.
- A Rust to C++ bridge for CUDA. Every crossing is `extern "C"`, with
  no panic and no C++ exception crossing it.

## Alternatives considered

- **Keep C++23 for every hot path.** Rejected by the owner. The manual
  safety burden is too high for a small team.
- **Go for hot paths.** Rejected. Go has a garbage collector and no
  SIMD control. It was already banned for hot paths.
- **Rust for CUDA too (rust-cuda or similar).** Rejected. The Rust GPU
  tool chains are not mature enough for our safety and sanitizer
  evidence. compute-sanitizer and nvcc are the proven path.
- **Zig or another systems language.** Rejected. Smaller ecosystem and
  no safety advantage over Rust.

## Consequences

- Easier: memory safety by default, one package manager for the
  engine, and `cargo test`, `cargo fuzz`, and `cargo mutants` for
  evidence.
- Harder: three native languages (Go, Rust, C++ for CUDA). The FFI
  boundaries need care and tests.
- The section 4 hot-path list is unchanged. Only the language changes.
- The gate's hot-path scans are still planned. No machine check is
  claimed until it exists.

## Rollback

Write a new ADR that supersedes this one, and change `AGENTS.md`
section 4 and `specs/00-gates.md` REQ-00-035 to REQ-00-042 in the same
commit. Rust code would need a clean-room rewrite in the chosen
language. The cost grows with every crate we write, so the rollback is
cheapest before spec 01 lands.
