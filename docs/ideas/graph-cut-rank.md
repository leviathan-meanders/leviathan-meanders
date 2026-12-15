# Idea: graph cut rank for topic clusters

Status: Idea only. Not approved, not in any spec. Owner decision
2026-12-15: keep on the ideas list.

## What it is

Take the pages of the internal-link graph and split them into two
groups, A and B. Build a small table (a matrix) with one row for each
page in A and one column for each page in B. Put a 1 in a cell when the
two pages are linked, and a 0 when they are not.

The **cut rank** of the split is the rank of that 0/1 matrix. Rank
means the number of rows that are truly different from each other: a
row that is just a copy, or a mix, of other rows adds nothing. The rank
can be taken over GF(2), the two-number system where 1 + 1 = 0, or over
the ordinary real numbers.

Cut rank is a standard term from graph theory. It is also the building
block of rank-width, a known way to measure how "tree-like" a graph is.

## Why it could help us

It could score how tangled two topic clusters are in the internal-link
graph.

- Low cut rank: the clusters touch through a few shared hubs. Example:
  every link from cluster A to cluster B goes to one hub page. Every
  page in A that links across has the same row, and a page with no
  link across has a row of zeros, so the rank is 1.
- High cut rank: many pages link across in many independent ways. The
  two clusters are not cleanly separate.

This gives evidence for two jobs:

- Cluster boundaries: a split with a low cut rank is a clean boundary.
  A high cut rank says the boundary may be in the wrong place.
- Cannibalization: when two clusters that target close search intent
  are heavily cross-linked in many independent ways, they may compete
  for the same queries. Cut rank would be one signal among others, never
  a verdict by itself.

## Everyday example

Think of two neighbourhoods. If one bridge joins them, all traffic goes
through that bridge. That is cut rank 1: easy to see where one area
ends. If dozens of separate streets join them, the two areas blur into
one. That is a high cut rank.

## Where it would live

- Code: Rust, in the `engine_rust/` graph crate. It runs over many
  splits and many documents, so it is a hot path. It is never written
  in Go, and there is no Go fallback (`CLAUDE.md` section 4).
- Evidence: `mod_graph` would call the engine and store the score as
  graph evidence for `mod_discover` and `mod_gate`.
- Owning specs: spec 03 (graph) and spec 04 (discovery and gates)
  would own it. No value here is owned by this note.

## Cost and limits

- Rank of an a x b matrix by Gaussian elimination costs about
  O(a * b * min(a, b)) steps. Over GF(2), rows can be packed into
  machine words, which is much faster in practice.
- The block size must be bounded before any allocation. A cluster pair
  larger than the cap is sampled or refused with a clear error.
- No recursion, and every loop has a fixed bound, per the Rust safety
  profile (section 4.1).
- Dense blocks (almost every pair linked) need a cap, because cost and
  memory grow fast.
- Dangling links (to missing or deleted pages) and nofollow links need
  a clear rule: drop them, or count them with a lower weight.
- Finding the best place to cut a graph into clusters (sparsest cut)
  is known to be hard to do exactly. So the engine must never promise
  the best possible cluster boundaries; cut rank scores a boundary,
  it does not prove it is optimal.

## Open questions before it can be specified

1. Which field: GF(2) or the real numbers? They can give different
   ranks for the same matrix.
2. Weighting: plain 0/1, or weights for link position, anchor quality,
   or nofollow?
3. Size cap: the largest block we score, and what happens above it.
4. How it combines with PageRank and with the topic clusters: a new
   feature for the ranking model, a gate signal, or display only.
   Partly answered (owner, 2026-12-15): it is computed on **every
   topic-cluster pair**, alongside graph diffusion
   (`graph-diffusion.md`). Because cost grows fast with block size,
   the size cap in question 3 decides whether "every pair" stays
   affordable on a large site.

## Clean-room note

This idea was inspired by an undergraduate maths text whose licence is
not stated, so it is treated as all rights reserved. Only the general
idea was used. No text, figure, exercise, or notation was copied. Cut
rank itself is standard public graph theory, and this note describes it
in our own words.
