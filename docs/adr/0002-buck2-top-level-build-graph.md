# ADR-0002: Buck2 is the top-level build graph

Status: Accepted
Date: 2026-12-10
Decided by: Owner
Replaces: the owner's earlier chat rejection of Buck2. That rejection
was never written into a file in this repository, so this ADR is the
first written record. This is an owner reversal.

## Owner decision

The owner wrote, in chat on 2026-12-10:

> BUCK2 IS THE TOP-LEVEL BUILD GRAPH.
>
> - Buck2 orchestrates the repository build.
> - Native compilers remain rustc, nvcc, the Go toolchain, and
>   pnpm/Angular.
> - No Bazel. No Gradle. No containers. No remote execution. No
>   self-hosted GitHub runner.
> - Pin the Buck2 version and SHA-256. Record the exact binary size and
>   cache behaviour in an ADR. Buck2 was rejected before; this is an
>   owner reversal, so the ADR must say so and record the cost.

## Context

The repository will hold four native build systems: Go modules, Cargo
for Rust, nvcc for CUDA, and pnpm with the Angular CLI for the UI. A
change in one often needs a rebuild in another. For example, a new
field in the Rust ABI frame needs the Go host and its tests rebuilt.
Without a top-level graph, each tool runs on its own and the order is
kept by hand in Bash.

Example: Buck2 is the head chef. Each cook (rustc, go, nvcc, pnpm)
still cooks their own dish, but the head chef decides the order and
does not cook a dish twice when nothing changed.

## Decision

1. Buck2 is the one top-level build graph for the repository.
2. Buck2 calls the native tools. It does not replace them: `rustc` and
   `cargo`, `go`, `nvcc`, and `pnpm` with the Angular CLI stay the
   compilers.
3. Execution is local only. Remote execution, remote caches, and
   containers are banned. A self-hosted GitHub runner is banned.
4. The Buck2 binary is pinned by release tag and SHA-256, and fetched
   only from the official release page. An unpinned download is a
   gate failure.
5. Buck2's caches live under the one cache root (ADR-0003). Its
   output folder `buck-out/` stays at the repository root, because
   Buck2 hard-codes the name, and counts in the 4 GB cap (ADR-0003
   item 11). Spec 01 either redirects the daemon home or records it
   as an owner-approved exception; it counts in the cap either way.
   `lm stop` stops the Buck2 daemon.
6. Missing first-class rules (for example Go modules or Angular) are
   written as small Starlark wrapper rules. Each wrapper is recorded in
   `specs/01-architecture.md`.

### The pin

Release tag `2026-12-01` from the official `facebook/buck2` GitHub
releases. The values below are the release asset digests and sizes
as published by GitHub for that tag:

| Asset | Compressed size (bytes) | SHA-256 of the asset |
|---|---:|---|
| `buck2-x86_64-pc-windows-msvc.exe.zst` | 22,280,945 | `a7d8010ba158a396cdf76ab7b6cbd4d89ff3bca99f753c9d3760d0129dac1423` |
| `buck2-x86_64-unknown-linux-gnu.zst` | 27,616,131 | `bee8117b790b6bf39f6c94ae2c4e3a1105db940c2fd4ede2e8624b34acb0d8e8` |

The binary has not been downloaded yet. The decompressed size and the
SHA-256 of the decompressed binary are measured on the first pinned
fetch and added to this table by the same commit. Until then, no Buck2
build is claimed.

## Cost

- Download: about 22 MB on Windows and 28 MB on Linux, compressed.
  The decompressed binary is larger; it is measured on first fetch.
- Disk: Buck2 keeps an output folder (`buck-out/` at the repository
  root) and a daemon state folder. Both count against the 4 GB cache
  cap (ADR-0003 item 11), even though neither sits under the cache
  root. The cap, not Buck2,
  sets the upper bound.
- Memory: the Buck2 daemon stays resident between builds. It must be
  stopped by `lm stop` so the stopped app uses 0% CPU and RAM.
- Learning: Starlark build files (`BUCK`, `.bzl`) and a new prelude.
- Rules: Buck2 has strong Rust and C++ rules. Go and Angular support is
  weaker, so we write and maintain wrapper rules.
- Cache behaviour: Buck2 caches action results by content hash, locally
  only. A cache miss reruns the native tool. Deleting the cache root is
  always safe; it only costs a rebuild.

## Alternatives considered

- **Bazel.** Banned by the owner. It also needs a JVM, and Java is
  banned.
- **Gradle.** Banned. It needs a JVM.
- **Bash scripts only.** This was the earlier choice. It is simple, but
  the order and the skip rules are kept by hand and grow fragile with
  four toolchains.
- **Cargo as the top level.** Cargo builds Rust well but cannot drive
  Go, nvcc, or pnpm without build scripts that hide work.
- **Make or Ninja.** No content-hash cache and no hermetic toolchain
  model. Make also needs extra tools on Windows.

## Consequences

- Easier: one command builds and tests the whole tree, with correct
  rebuild order and skipped work when nothing changed.
- Harder: one more pinned binary, a resident daemon to stop, and
  wrapper rules to maintain.
- The Tier 1 Buck2 SHA-256 pin check and the remote-execution and
  remote-cache ban (`CheckBuildTools`, `REQ-00-088`, `REQ-00-089`) are
  live in the commit gate today. Buck2 build wiring
  (`specs/01-architecture.md`) and the `lm stop` daemon check
  (`REQ-00-090`) remain planned, and no machine pass is claimed for
  them until they exist.

## Rollback

Write a new ADR that supersedes this one, delete the `BUCK` and `.bzl`
files, and return to the Bash build scripts. Each native tool still
builds on its own, so the rollback costs only the build-order scripts.
