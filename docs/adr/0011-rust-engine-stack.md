# ADR-0011: The Rust engine stack

Status: Accepted
Date: 2026-12-10
Decided by: Owner
Replaces: "All via ONNX Runtime or GGML" and "native XGBoost C API
(`xgboost.dll` or `.so`) ... called from Rust" in `AGENTS.md` section
9, and the "Connect `xgboost.dll` or `.so`" item in `ROADMAP.md`.
Amends: ADR-0001 decision 1, by the dated exceptions E1 and E3 below.

## Owner decision

The owner wrote, in chat on 2026-12-10:

> we should also use Tantivy, rustworkx

The same message pasted a stack plan. Its closing line reads:

> Bottom line: Candle for Rust inference, Tract for unsupported ONNX,
> cudarc plus engine_cuda for CUDA, a Rust XGBoost evaluator for
> scoring, Linfa for classical ML, Faer/Ndarray for math, and Cargo +
> reindeer + Buck2 for the build.

The plan also said: train XGBoost offline with the C API, serve it with
a Rust tree evaluator and Rust TreeSHAP, and do not use tch/LibTorch,
rust-bert, dfdx, pyo3, TensorFlow, or a C++ CPU inference library as
the serving path.

An independent crate audit (licence, native code, maintenance, and
RustSec advisories, every red flag cross-checked) then found clashes
with ADR-0001. The owner answered three questions in chat:

- Tract: "Candle + Tract safety net". Earlier: "i don't want each model
  to be converted by me i don't know how to do that so what should we
  use that always works".
- GPU: "Candle CPU + our kernels (Recommended)".
- Native code in test and build tools: "Allow, tools only
  (Recommended)".

## Context

ADR-0001 makes Rust the only CPU hot-path language and C++23 the CUDA
language only. The engine needs search, graphs, model inference, math,
and ranking. Many popular crates hide C, C++, or assembly in their
default build. The audit found these facts:

- **Tantivy** compiles the zstd C library by default. Its scorer is
  per-field BM25, not BM25F.
- **tokenizers** compiles the Oniguruma C library and esaxx C++ by
  default. The `fancy-regex` feature is pure Rust.
- **Candle** is pure Rust on the CPU. Its `cuda` feature compiles
  Hugging Face's own CUDA C++17 kernels outside `engine_cuda/`.
- **Tract** always assembles hand-written x86-64 kernels. No feature
  turns them off. A malicious model file could read local files
  through ONNX `external_data` (CVE-2026-55832, GHSA-h668-6x6g-f8r5),
  and a crafted file could overflow a reader in `tract-nnef`
  (RUSTSEC-2026-0217). Reviewers reported that the first CVE fix was
  incomplete. Version 0.23.11 closes every advisory known today.
- **ort** (ONNX Runtime) downloads and links a C++ CPU runtime. It is
  still a release candidate.
- **polars** always compiles assembly and C (through `stacker` and
  `psm`), even with default features off.
- **bincode** is unmaintained (RUSTSEC-2025-0141). Its 3.0.0 release
  only fails to compile.
- **criterion** 0.8 compiles a small C file; **libfuzzer-sys** compiles
  LLVM libFuzzer C++; **cargo-deny** and **cargo-audit** build `ring`
  C and assembly from source.
- **rustworkx-core**, **petgraph**, **faer**, **ndarray**,
  **nalgebra**, **linfa**, **cudarc**, **half**, **bytemuck**,
  **memmap2**, **rayon**, **crossbeam**, **parking_lot**, **arrow**,
  **serde**, **thiserror**, **tracing**, **metrics**, **proptest**,
  and **insta** are pure Rust in the feature sets named below.

Example: a recipe that says "flour" may hide a packet of something
else inside the bag. We read every bag's label before it goes in the
cupboard.

## Decision

1. **Search:** Tantivy is the lexical index, with
   `default-features = false` and only `mmap`, `stopwords`,
   `lz4-compression`, and `stemmer`. Spec 09 (old 03) owns BM25F: it is
   our own Rust scorer, because Tantivy scores per-field BM25 only. The index
   is a derived copy of `mod_corpus` data in PostgreSQL and can always
   be rebuilt from it. `mod_corpus` (Go host) owns its path, its single
   writer, and its rebuild job. It passes the index path and the
   writer lock on each call, and the engine keeps no state between
   calls (an open writer is released when the call ends). The Rust
   engine writes the index only when `mod_corpus` asks. It lives in
   the vault data folder, never under `{CACHE_ROOT}`, so the cache
   prune can never delete it. The one allowed engine state is a
   read-only cache of loaded model weights. The `mod_shell` model
   manager owns its life: it is released on `lm stop`, so a stopped
   app holds 0% RAM and VRAM. Spec 01 owns the details, and its
   licence review names the stemmer crate and its Snowball data.
2. **Graphs:** rustworkx-core (the Rust crate, never the Python
   package) and petgraph for graph algorithms, pinned to exact
   versions because the 0.x API changes. The hot PageRank is our own
   CSR kernel with no allocation in the loop. sprs is allowed with
   `default-features = false` (no `alga`).
3. **CPU inference:** Candle is the engine. The app downloads each
   published model file (safetensors or GGUF) and checks it against a
   SHA-256 pin in the vault. The owner never converts a model by hand.
   When Candle lacks an architecture, agents write it in Rust on top
   of Candle in `engine_rust/`. Model files live in the vault model
   store, never under `{CACHE_ROOT}`: they are large, permanent, and
   must not be pruned. A download goes to a partial file in the vault
   model store, on the same disk as the final file, and is renamed
   only after its SHA-256 matches. Model bytes never count against
   the 4 GB cache cap, and the rename never crosses disks. Spec 01 owns the download timeouts, the retry cap
   with backoff and jitter, and resume.
4. **Safety net:** Tract runs an ONNX model only when Candle cannot,
   under exception E1 below.
5. **GPU:** Candle runs on the CPU only. Its `cuda`, `cudnn`,
   `flash-attn`, `mkl`, and `accelerate` features are banned. The GPU
   path is our own `engine_cuda/` C++23 kernels and NVIDIA libraries
   such as cuBLAS, called from Rust through cudarc with dynamic
   loading. Our own kernels are launched only through the
   `engine_cuda/` C ABI wrappers (ADR-0001 decision 4), never through
   cudarc, so every launch is checked under `AGENTS.md` section 4.2.
   If CUDA is missing, the GPU job fails closed with a Repair
   action.
6. **Text:** tokenizers with `default-features = false` and
   `fancy-regex` only.
7. **Math and classical ML:** faer and ndarray (never the `blas`
   feature), nalgebra for small fixed-size math, linfa with default
   features (pure-Rust linear algebra, never BLAS or LAPACK).
8. **Ranking:** XGBoost trains offline through its C API (exception
   E3). Serving uses our own Rust tree-ensemble evaluator and Rust
   TreeSHAP, reading the saved `.ubj` or `.json` model. A parity test
   compares Rust TreeSHAP with XGBoost `pred_contribs` (exact mode,
   `approx_contribs=False`) within a tolerance, and checks that each
   row sums to the raw margin. Spec 20 (old 06) owns the model format
   and the tolerance; spec 21 (old 06) owns the rollback.
9. **Runtime crates:** rayon, crossbeam, parking_lot, thiserror (anyhow
   only at binary edges), tracing, metrics, memmap2 (0.9.11 or newer),
   half, bytemuck, serde, and arrow (`default-features = false`, never
   `ipc_compression`). **postcard** replaces bincode for versioned
   frames; rkyv may serve zero-copy reads. Spec 01 confirms both.
10. **Evidence:** criterion, proptest, insta, cargo-fuzz,
    cargo-mutants, Miri, cargo-deny, and cargo-audit.
11. **Build:** a Cargo workspace in `engine_rust/` with a committed
    `Cargo.lock`. reindeer generates the Buck2 rules from Cargo
    metadata. Buck2, reindeer, and the Rust toolchain are pinned by
    version and SHA-256.
12. **Optional training:** Burn with a pure-Rust CPU backend only, for
    small experiments. It is never the main inference engine.
13. **Banned:** ort and ONNX Runtime, tch and LibTorch, rust-bert,
    dfdx, pyo3, TensorFlow, llama.cpp bindings, polars, bincode,
    candle-kernels, candle-flash-attn, any BLAS or LAPACK backend
    (`cblas-sys`, `openblas-src`, `intel-mkl-src`, `netlib-src`,
    `ndarray-linalg`), `zstd-sys`, `lz4-sys`, and `onig_sys`;
    the native features `esaxx-rs/cpp` (tokenizers' `esaxx_fast`)
    and tokenizers' `onig`; and wgpu on the inference path. The
    crate `esaxx-rs` itself stays allowed: tokenizers needs it, and
    only its `cpp` feature compiles C++. Spec 01 checks the feature
    names against the pinned versions. Spec 01 owns the
    `deny.toml` list. A shipped crate that compiles C, C++, or
    assembly is banned unless an exception below names it.
14. **One model, one engine.** A model family has exactly one engine.
    No job switches engines silently.

### Exceptions

- **E1. Tract's x86-64 assembly.** Tract (0.23.11 or newer, exact pin)
  may run an ONNX model that Candle cannot. Model files are untrusted
  input: pinned by SHA-256, loaded only from the vault, and fuzzed
  through the loader. The loader refuses ONNX `external_data` and
  symbolic links. Tract's GPU crates (`tract-cuda`, `tract-metal`,
  `tract-gpu`) are banned. Each model that uses Tract is listed
  in spec 01 with the reason. This exception is reviewed on
  2027-06-10. It ends early when Candle or a Rust port covers every
  listed model.
- **E2. Test and build tools.** Code that is never shipped and never
  on a hot path may contain C, C++, or assembly. Tool binaries
  (cargo-deny and cargo-audit with `ring`, and reindeer) are pinned
  by version and SHA-256. Dev-only crates (criterion with its small C
  file, and libfuzzer-sys with libFuzzer) are pinned by exact version
  in `Cargo.lock` and allowed only in `dev-dependencies` and the fuzz
  crate, so they never reach a shipped file. Fuzzing runs mainly on
  Linux.
- **E3. XGBoost training.** Offline training (a batch job, not a hot
  path) calls the XGBoost C API. Only a Rust training job in
  `engine_rust/` calls it, never Go, and it loads the library at run
  time; it is never linked into the serving code. Serving and TreeSHAP
  never call it. The library is pinned by version and SHA-256 in the
  vault.

Inside the Rust engine (`engine_rust/` and its crates), E1 and E3 are
the only non-Rust CPU code. The Go host, the bundled runtimes
(PostgreSQL, AGE, pgvector, NATS, Temporal), the `engine_cuda/` host
wrappers, and the NVIDIA libraries are governed by `AGENTS.md`
sections 4 and 9.1, not by this list. E1 and E3 are named, dated or
scoped, and reviewed like any other exception.

## Cost

- Work: Rust ports for architectures Candle lacks (GLiNER is likely),
  our own BM25F scorer, our own CSR PageRank, our own tree evaluator
  and TreeSHAP, and our own GPU kernels for attention and the layers
  around it.
- Time: some models reach the GPU later than with Candle's CUDA path.
- Risk: Tract's assembly is outside Miri and cargo-mutants. E1 keeps
  it small and dated.
- Licences: NVIDIA libraries (CUDA runtime, cuBLAS) and the XGBoost
  library need a licence review in spec 01 before they are bundled.

## Alternatives considered

- **Candle with its `cuda` feature.** Rejected by the owner. That CUDA
  C++17 code sits outside `engine_cuda/` and our CUDA profile.
- **ONNX Runtime as the safety net.** Rejected. It is a C++ CPU
  runtime and a release candidate.
- **No safety net.** Rejected by the owner. Some models would wait for
  a Rust port with no way to run them.
- **polars for batch features.** Rejected. Every build compiles
  assembly and C. arrow and our own Rust code cover the need.
- **bincode for frames.** Rejected. It is unmaintained.
- **XGBoost C API on the serving path.** Rejected. It puts C++ on the
  CPU hot path.

## Consequences

- Easier: one inference engine on the CPU, one GPU path we fully own,
  and a clear list of what may hide native code.
- Harder: more Rust to write and test, and a parity test for every
  hand-written model and for TreeSHAP.
- Spec 01's licence review lists the SPDX licence of every pinned
  crate. cargo-deny allows only permissive licences (MIT, Apache-2.0,
  BSD, and similar). Every shipped crate named here offers MIT or
  Apache-2.0. The tool and dev-only code under E2 adds other
  permissive licences (ring: Apache-2.0 AND ISC; libfuzzer-sys:
  (MIT OR Apache-2.0) AND NCSA). XGBoost is Apache-2.0. Spec 01
  records the exact SPDX expression of each pinned crate and allows
  ISC and NCSA only for those E2 crates.
- Spec 01's model registry records the SPDX licence of every pinned
  model file next to its SHA-256. Only permissive licences that are
  compatible with Apache-2.0 are allowed: no CC-BY-NC and no
  research-only licence. The download refuses a model whose registry
  entry has no licence.
- Spec 01 must settle the crate versions, `deny.toml`, the model
  registry, the engine for each model family, CUDA runtime packaging,
  and the licence review. Spec 05 (old 01) (`specs/05-gpu-and-cuda.md`)
  owns the VRAM budget inside the 4 GB soft cap (raised from 3.8 GB on
  2026-12-15; ADR-0012, planned; the owner proposed about 3.5 GB for
  the engine).
- Spec 09 (old 03) owns Tantivy's index layout and BM25F. Spec 20
  (old 06) owns the XGBoost model format and parity tolerance.
- Spec 09 (BM25F) and spec 10 (PageRank), both old 03, and spec 20
  (old 06; the tree evaluator and TreeSHAP) cite each method's primary
  paper, carry a clean-room note, and record any patent status.
- The cargo-deny bans become a machine check when the Rust workspace
  exists. Until then, reviewers apply this list by hand.

## Rollback

Write a new ADR, change `AGENTS.md` section 9, `deny.toml`, and spec
01 together. Dropping E1 means models that need Tract stop until a Rust
port lands. Switching engines for a model family needs its parity test
re-run.

## Amendment (2026-12-15)

ADR-0012 (planned) adds one dated exception to the Candle CUDA ban: automatic
training may use Candle's CUDA features on the RTX 3050, under the
4 GB VRAM cap and the CUDA alerts of hard law 11. Inference still uses
CPU Candle plus the `engine_cuda/` kernels only. Python stays banned;
E3 (XGBoost through its C API from a Rust job) is unchanged.

Amendment 2 (2026-12-15, owner, ADR-0024 C2): the pure-Rust `parquet`
crate joins `arrow` for long telemetry history files, with
`default-features = false` and only pure-Rust codecs (for example
`snap` and `lz4_flex`); the C-backed codecs (zstd, brotli, the C lz4
and snappy bindings) stay banned. Spec 01 pins both crates and checks
their licences with `cargo deny` when `engine_rust/` is created;
spec 02 owns the file layout. PostgreSQL stays the source of truth.
