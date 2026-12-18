# ADR-0026: Lean 4 design proofs and Kani bounded checks

Status: Accepted
Date: 2026-12-10
Decided by: Owner
Replaces: nothing. It records and explains the proof rules already in
`AGENTS.md` sections 2.4, 4.1, 9, and 15 and `specs/00-gates.md`
sections 3.5.1 and 3.5.4. It changes no value and adds no tool. ADR
numbers 0012 to 0017 are reserved by ADR-0018, so this record uses
0026.

## Owner decision

The owner decided on 2026-12-10, as recorded in ADR-0018: the owner
asked that Lean 4, Kani, MISRA, and every skill hard-block ("Yes,
write it"). For proofs, the owner chose two tools with two separate
jobs: Lean 4 proves the math of the design, and Kani checks the real
Rust code for bounded inputs.

No private value appears in this decision.

## Context

The CPU hot paths are Rust (`ADR-0001`). The Rust safety profile in
`AGENTS.md` section 4.1 already uses format, lint, tests, fuzzing,
mutation, Miri, and typed errors. Those checks find many defects, but
two questions remain hard to answer with tests alone:

- Does an algorithm's math always hold, not only for the inputs we
  thought to test?
- For every input up to a stated size, can this real Rust function
  panic, overflow, or read out of bounds?

Lean 4 and Kani answer different halves of that:

- **Lean 4** is a proof assistant. It proves the math of the scoring
  and graph algorithms that matter most. Lean never reads Rust, so the
  theorem is about the design, not about the shipped code.
- **Kani** is a bounded model checker for Rust. It reads the actual
  Rust code and proves, for inputs up to a stated bound, that panic,
  arithmetic overflow, and out-of-bounds access cannot happen. Kani
  cannot reason about inline assembly, threads, or many SIMD
  intrinsics, which Candle and faer reach.

The honest limit: Lean proves the design, not the Rust code. Kani
checks bounds, not all inputs. Tests, fuzzing, Miri, and parity tests
cover the rest. This is a quality rule, not a certification claim.

Everyday example: an architect proves the design maths on paper
(Lean), an inspector checks the built machine for every load up to its
rating (Kani), and road tests cover the rest.

## Decision

1. **Lean 4 proves the design maths.** Lean 4 is allowed only for
   machine-checked proofs, in `proofs/`, a `lake` project whose
   toolchain is pinned in `proofs/lean-toolchain`. Spec 00
   section 3.5.4 owns the exact rules. In short:
   - The math of each scoring and graph algorithm that matters most
     has a theorem in `proofs/`.
   - A proof builds with `lake build` and has no `sorry`, `admit`, or
     `axiom` outside the owner-approved list in `proofs/AXIOMS.md`.
   - Every theorem says in plain words what it covers and what it does
     not cover, and names every assumption it takes on trust.
   - A theorem names the Rust function it describes in its doc
     comment, and that Rust function links back to the theorem. A
     rename, delete, or lost link blocks the commit. A body-only change
     passes the link check, and `spec-compliance-review` confirms the
     theorem still describes the function.
   - `lake build` hard-blocks a commit that changes `proofs/`. It runs
     in the heavy job and before release. A missing Lean tool fails
     closed once `proofs/` exists.
   - No Mathlib or other Lean library is added without an owner
     decision about its size against the 4 GB cache cap.
   - Lean never ships. It proves design only.

2. **Kani checks the real Rust code for bounded inputs.** Spec 00
   section 3.5.1 owns the exact rules. In short:
   - There is a Kani proof harness for every `extern "C"` entry point,
     every parser and frame decoder, and every first-party hot-path
     function whose call graph Kani supports.
   - Each harness states its input bound. `cargo kani` proves that, for
     inputs up to that bound, there is no panic, no arithmetic
     overflow, and no out-of-bounds access.
   - When Kani cannot analyze a function, spec 01 lists the function,
     the reason, and the substitute evidence (fuzzing, Miri, and
     tests). The owner approves each exclusion.
   - Kani runs in the heavy job and before release, never on the
     developer PC. Its setup folder sits under `{CACHE_ROOT}`.
   - A missing Kani tool fails closed once `engine_rust/` exists.

3. **The checks work together.** Lean proves the design; Kani and the
   tests check that the Rust code follows the design; Miri checks
   `unsafe` and aliasing sites. One check never replaces another. The
   Rust safety profile in `AGENTS.md` section 4.1 and spec 00 still
   applies in full. Spec 00 sections 3.5.1 and 3.5.4 own the exact
   rules, test cases, edge cases, and pins; this ADR only records the
   proof posture.

4. **Pinned tools, never shipped.** Spec 01 owns the exact release and
   SHA-256 pins for the Lean toolchain and Kani, the cache variables,
   and the list of Kani exclusions. Proof tools are build and test
   tools that never ship. Spec 01 confirms how they sit under
   ADR-0011 exception E2 when `engine_rust/` and `proofs/` first land.

5. **Honest status.** The gate checks are planned until `engine_rust/`
   and `proofs/` exist. Until then, reviewers apply this decision by
   hand and no machine pass is claimed. Once a folder exists, a
   missing tool blocks rather than passing.

## Cost

- **Proof effort is large.** One Lean proof of a scoring or graph
  algorithm can take days or weeks. A changed algorithm needs a
  changed proof, so proved code changes more slowly.
- **The theorem can be wrong.** A true proof of the wrong statement is
  still wrong. The scope line and the independent spec review reduce
  that risk; they do not remove it.
- **Kani bounds are finite.** A harness proves only up to its stated
  input size, and larger bounds take more time and memory.
- **Disk and time.** The Lean toolchain, Kani, and its solver bundle
  add size under the 4 GB cache cap and minutes to each heavy run.
- **New skills.** Lean 4 is new to the team and to agents. Reviewers
  need to read the theorem scope and assumption lines.

## Alternatives considered

- **Aeneas to translate the real Rust into Lean.** Considered and
  superseded. Aeneas reads only a safe Rust subset, which would force
  style limits on proved functions. The owner chose Lean design
  theorems plus Kani bounded checks on the real Rust instead.
- **SPARK/Ada proven core.** Rejected and superseded. SPARK proves
  only Ada, so it would add a second backend language and a binary
  the Go gate must call.
- **Gobra and Viper to prove the Go gate.** Rejected and superseded.
  They need the Java runtime, which hard law 4 bans. The Go gate
  stays under its normal tests, fuzzing, race, and mutation checks.
- **GPUVerify for CUDA kernels.** Rejected and superseded. It needs
  the .NET runtime, which the rulebook does not allow. CUDA keeps its
  section 4.2 profile and local compute-sanitizer evidence.
- **Rewrite the engine in a proof language.** Rejected. It would
  replace the Rust engine and Go host and break ADR-0001 and
  ADR-0011.
- **Prove every line of code.** Rejected. It would stop all other
  work, and Lean cannot read Go, TypeScript, or Rust.
- **Keep tests and fuzzing only.** Rejected. They cannot prove an
  algorithm's maths or show safety for every input up to a size.

## Consequences

- Easier: the maths of key scoring and graph algorithms has a
  machine-checked proof; Kani catches panic, overflow, and
  out-of-bounds for bounded Rust inputs; traceability links each
  theorem to its Rust function.
- Harder: proved algorithms need more care to change; each Kani
  harness states a bound; each exclusion needs the owner's approval;
  proof tools must be pinned and fit the cache budget.
- Specs 07 to 17 and 19 to 22 (old 03, 04, and 06) name which
  algorithms get a theorem and which functions get a Kani harness.
  Spec 01 owns the tool pins, cache variables, and Kani exclusions.
  Spec 00 owns the gate checks.
- Once `proofs/` or `engine_rust/` exists, a missing Lean or Kani tool
  blocks the commit or heavy run. Until then, no machine pass is
  claimed.
- Revisit after the first two proofs land: measure the effort, time,
  and cache use, and report them to the owner.

## Rollback

Write a new ADR. Remove `proofs/` and the Kani harnesses, and remove
the Lean and Kani checks from the gate. The owner changes the three
rulebooks and spec 00 back in the same step. Rust format, lint, tests,
fuzzing, mutation, Miri, and the rest of the safety profile stay. The
cost is the proof work already done; parity vectors and test cases can
stay as ordinary tests. No data or history is touched.
