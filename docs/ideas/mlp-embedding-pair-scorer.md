# Idea: a small MLP that scores page pairs from their embeddings

Status: Idea only. Not approved, not in any spec. Owner request in
chat, 2026-12-15 ("can we have a full blown multilayer perceptron
(MLP) in our engine?", then "Yes, add MLP note"). Owner decisions
recorded 2026-12-15. Every number here
belongs to the spec that adopts it (spec 06, with specs 03 and 04
citing it); this note owns none.

## What it is

A multilayer perceptron (MLP) is a stack of simple layers. Each layer
multiplies its input by a table of learned numbers (a weight matrix),
adds a learned offset, and bends the result with a simple function
such as ReLU (negative numbers become zero). Two or three layers can
learn patterns that no single straight-line rule can.

Example: a recipe card that says "add 2 parts flour and 1 part sugar,
then throw away anything burnt", applied three times in a row. Each
pass mixes the ingredients a little more cleverly.

The engine already runs MLPs: every planned model (Qwen embeddings
and reranker, DeBERTa, GLiNER) has MLP layers inside it. This idea is
about one small MLP of our own, trained on our own outcomes.

## Why it could help us

The engine turns each page into an embedding: a long list of numbers
(1,024 in our `halfvec(1024)` columns) that describes its meaning.
Many engine questions are about a pair of pages:

- Should page A link to page B?
- Do pages A and B compete for the same search (cannibalization)?
- Is page B a near-duplicate of page A in meaning, not just wording?

Cosine similarity (how closely two embeddings point the same way)
answers these only roughly. It cannot learn that, for this site, a
how-to page linking to a buying guide works well but the reverse does
not. A small MLP can learn that from the pair of embeddings and a few
extra numbers, trained on real outcomes from `mod_ledger`.

## Where it fits, and where it does not

- **It feeds XGBoost; it does not replace it.** The MLP's output
  becomes one more feature for the XGBoost ranking model (spec 06).
  On table-like inputs (clicks, link counts, rankings) tree models
  usually match or beat an MLP, and Rust TreeSHAP gives exact
  per-feature reasons that the console shows. The MLP handles what
  trees handle badly: long embedding vectors.
- **Never a gate on its own.** Like the other learned scores, it is
  evidence and a feature. A human still approves every link.
- **Rust and Candle only.** Inference runs in Candle on the CPU under
  the section 4.1 safety profile: sizes checked before allocation, no
  allocation in the hot loop, no panic, a benchmark with p50, p95, and
  worst case. No new crate is needed for inference.

## Shape (a starting sketch, numbers for the spec)

- Input: the two embeddings, their element-wise product and absolute
  difference (a standard way to show a pair to an MLP), plus a few
  scalar features such as the current link count.
- Hidden layers: two or three, each a few hundred wide.
- Output: one number between 0 and 1, the learned chance that the
  pair is a good link (or a cannibalization risk, as a second head).
- Size: a few hundred thousand to a few million weights, which is a
  few megabytes. Far inside the 8 GB RAM cap; no GPU needed.

## Cost and limits

- Scoring every possible pair is too many pairs on a big site. The MLP
  scores only candidate pairs that retrieval already found (for
  example the top neighbours by embedding search), so the count is
  bounded before allocation.
- Training needs labelled outcomes. Early on there are few, so the
  model starts from a generic pre-trained pair model and is
  fine-tuned on the site as outcomes arrive (owner decision 3). The
  console says which state the model is in; nothing switches
  silently.
- Explanations are weaker than TreeSHAP: an MLP's reasons can only be
  estimated. The console shows the MLP as one named feature with its
  TreeSHAP share inside XGBoost, not its inner workings.
- Drift: when the embedding model changes, the MLP must be retrained,
  because its input meaning changed. The model file records which
  embedding model and version it was trained on, and refuses to load
  against another.

## Owner decisions (2026-12-15)

The owner answered the open questions in chat. They steer the spec
that adopts this idea; every number stays with that spec (spec 06,
with specs 03 and 04 citing it), not with this note.

1. Jobs: **two heads on one shared body**: "should page A link to
   page B" and "do A and B compete for the same search"
   (cannibalization). Near-duplicates stay with SimHash and the
   embedding checks.
2. Training: **in Rust with Candle**, the same language and library
   as inference. The owner decided on 2026-12-15 that all training is
   Rust and Python stays banned, so no Python training worker is
   planned.
3. Cold start: **start from a generic pre-trained pair model**, then
   fine-tune on the site. That model file is downloaded and checked
   against a SHA-256 pin like every other model (CLAUDE.md section
   4.3), lives in the vault model store, and must have a licence the
   adopting spec has checked. No such model has been chosen yet.
4. Explanation: **its exact share inside the XGBoost TreeSHAP
   explanation**. The console shows the MLP as one named feature; it
   does not guess at the MLP's inner reasons.

Still open, for the adopting spec: which generic pair model to start
from and its pin, the layer count and width ("full blown" within the
8 GB RAM cap), the outcome count at which fine-tuning starts, the
retraining rhythm (each learning round or on demand), and the
candidate-pair limit per page.

## Clean-room note

MLPs, ReLU, and the pair features (product and absolute difference)
are standard, public machine-learning methods, described here in our
own words. No source text or code was copied.

When a spec adopts this idea, its clean-room section names the primary
papers for each method, checks the licence of any tool or model, and
marks the method as proposed until those checks are done.
