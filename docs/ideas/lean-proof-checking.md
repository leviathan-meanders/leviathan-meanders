# Idea: a challenge-and-solution check for our Lean proofs

Status: Idea only. Not approved, not in any spec. Found while
reviewing the public openai/math repository (Apache-2.0), 2026-12-15.
Owner decisions recorded 2026-12-15.

## What it is

The source repository splits every main Lean result into two files:

- **The challenge**: a short file that states the theorem and leaves
  the proof as `sorry`. A human can read it in a minute. It is the only
  file a person has to trust.
- **The solution**: a separate module that holds the long proof. A
  machine wrote most of it. Nobody needs to read it line by line.

A small JSON config ties them together. It names the challenge module,
the solution module, the theorem names, and the axioms the proof may
use. In that repository the list is the three standard Lean axioms:
`propext`, `Quot.sound`, and `Classical.choice`. The config can also
ask for a second check by an independent Lean kernel (a "kernel" is
the small core program that finally accepts or rejects a proof). That
second kernel, nanoda, is written in Rust and is Apache-2.0.

A Lean FRO tool called **comparator** (Apache-2.0) runs the check. It
confirms three things:

1. The solution states exactly the same theorem as the challenge.
2. The proof uses no axiom outside the permitted list.
3. The Lean kernel accepts the proof.

It exports the proof with lean4export and runs inside a sandbox built
on landrun (Linux Landlock, MIT). Its README says the tool was merged
into core Lean from v4.35.0 as `lake comparator` and `lake check`. We
have not confirmed that ourselves yet.

The repository also keeps a YAML catalogue (`formalization.yaml`, a
community schema). Each main result has one entry: the declaration,
the file, the comparator config, and honest status fields. Examples of
those fields: scope "partial progress", review status "unchecked",
automation method "agent". The catalogue does not pretend a result is
more finished than it is.

The Lean project file sets `autoImplicit false` (no silently invented
variables) and `fixedToolchain true`. Every dependency is pinned by
commit, and a patches folder per dependency holds the fixes needed
when the toolchain moves.

## Why it could help us

- **A ready machine check for TC-230.** Spec 00 wants the axioms a
  theorem declares to equal the axioms Lean reports. The permitted
  axiom list in the config, checked by the tool, gives only the
  ceiling half of that: the proof uses no axiom outside the list. It
  does not check equality. A doc comment that names more axioms than
  the proof uses, or that differs from the config, would still pass
  the tool. TC-230 still needs its own equality check between the
  declared list and Lean's report, and the reviewer still checks the
  link between the doc comment and the config. The challenge file
  helps with REQ-00-135 (scope and trusted assumptions), but the
  plain-words judgement stays with the reviewer (TC-231).
- **Humans read only the short file.** Claude may write the long
  proof. The owner and `spec-compliance-review` read only the
  challenge statement, its scope line, and its assumptions. The
  machine checks the rest. That fits a solo owner who cannot read a
  thousand lines of tactic proof.
- **No quiet change of the claim.** If someone edits the solution so
  it proves a weaker statement, the comparison fails. This is the
  overclaim risk in E-144 and TC-231, caught by a machine for the
  Lean side. (The Rust side of E-144 still needs the reviewer.)
- **A machine-readable Link row.** A catalogue entry per theorem could
  hold: theorem, requirement ID, Rust function, check config, and
  review status. The §3.5.4 Link check could then read one file
  instead of parsing doc comments.
- **Honest status.** Fields like "partial" and "unchecked" match our
  proof-honesty rule. A theorem can be merged as partial and still be
  labelled as such, but it blocks a release (owner decision 6).

## Everyday example

A school exam has a printed question sheet and a student's long
answer. The teacher does not reread the question inside the answer.
A clerk first checks that the answer is for the same question, with
no extra notes smuggled in. Only then is it marked. The question sheet
is the challenge file; the clerk is comparator; the marker is the
kernel.

## Where it would live

- Proofs: the challenge files, solution modules, configs, and the
  catalogue would sit in `proofs/`, which does not exist yet.
- The check: on the Windows PC, the commit gate runs `lake build` and
  the axiom-list check. The sandboxed `lake check` runs in Linux CI
  and in every heavy run (owner decision 2). The gate would call the
  pinned Lean tool. No Go or Rust code re-implements a proof checker,
  and there is no fallback: a missing or failing tool fails closed.
- Not a hot path. This is a build-time check, so the Rust-only rule for
  hot paths does not apply. If we added the second kernel, it is
  already Rust.
- Owning spec: spec 00 (§3.5.4, REQ-00-135, TC-230) would own the
  check, the config shape, and the axiom list file. No value is owned
  by this note.

## Cost and limits

- **The sandbox is Linux-only.** landrun uses Linux Landlock. Our
  developer PC is Windows 11, and WSL is banned. So the sandboxed
  check runs only in Linux CI and the heavy run (owner decision 2).
  The PC runs only `lake build` and the axiom-list check, so the full
  statement comparison is not seen until CI.
- **Trust assumptions.** The tool trusts the challenge file, the
  challenge's imports, and the lakefile. It also says the solution
  must not be compiled before the challenge. A bad lakefile or a
  poisoned import defeats it. Those files need human review and pins.
- **It checks the statement, not its meaning.** If the challenge
  states the wrong theorem, the check passes happily. Reviewers still
  judge whether the statement matches the Rust function and the
  requirement.
- **It says nothing about Rust.** Lean never reads Rust. Kani, tests,
  and the link check still tie the theorem to the code.
- **Mathlib.** Our rule is no Mathlib without an owner decision. The
  checker does not need Mathlib, but long machine-written proofs often
  lean on it. Without it, proofs may be harder to write.
- **Pins.** Lean, lean4export, landrun, and nanoda would each need a
  SHA-256 pin under spec 00. Each new tool is another thing to keep
  current. Dependency patch folders add upkeep at every toolchain bump.
- **Version claims.** The "merged into core Lean 4.35" claim comes
  from the tool's README. We must check it on the pinned toolchain.

## Owner decisions (2026-12-15)

The owner answered the six open questions in chat. They steer the
spec that adopts this idea; every number and pin will be owned by
that spec (spec 00), not by this note.

1. Tool: **core Lean `lake check`, Lean 4.35 or newer**. We do not
   pin the standalone comparator tool, which its README says is now
   deprecated. This choice depends on confirming that `lake check`
   exists on the pinned toolchain; we have not checked that yet. If
   it does not, the question goes back to the owner.
2. Where it runs: **the sandboxed check runs in Linux CI and the
   heavy run**. The Windows PC runs `lake build` and the axiom-list
   check at commit.
3. Second kernel: **nanoda runs in the heavy run and at release
   only**. It never runs at commit.
4. Axiom lists: **per-theorem lists under the owner-approved list**.
   Each theorem's config names the axioms it may use, and every entry
   must also be on the owner-approved list in `proofs/AXIOMS.md`.
   The owner first chose fully free lists, then, told that this
   clashed with spec 00 §3.5.4 "No gaps", settled on this form, which
   keeps the owner's ceiling and needs no spec change. Also, Lean's
   three core axioms (`propext`, `Quot.sound`,
   `Classical.choice`) appear in almost every report, so the adopting
   spec must say whether each list names them.
5. Catalogue: **a small YAML catalogue of our own, beside
   `proofs/AXIOMS.md`**. It holds only the fields the gate reads:
   theorem, requirement ID, Rust function, check config, and review
   status. We do not follow the full community schema.
6. Status: **a theorem marked partial or review-unchecked always
   blocks a release**. It may be merged, but it never ships.

Still open, for the adopting spec: the exact pins and versions, how
the Windows run names the CI-only part in its output, and the
catalogue field list.

## Clean-room note

The source repository is Apache-2.0, like ours, and so is the
comparator tool; landrun is MIT. We read them only as data. The ideas
here are described in our own words. No text, code, config, or proof
was copied.

When a spec adopts this idea, its clean-room section names the primary
papers or textbooks for each method, checks every tool licence against
the upstream LICENSE file, and marks the method as proposed until
those checks are done.
