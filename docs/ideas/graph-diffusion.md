# Idea: graph diffusion for topic reach

Status: Idea only. Not approved, not in any spec. Owner decision
2026-12-15: keep on the ideas list.

## What it is

Pour some "heat" onto one page, or a small set of pages, in the
internal-link graph. Let it spread along the links, step by step, and
cool a little at every step. After a few steps, every page holds some
amount of heat. Pages close to the start, by many short paths, hold the
most.

Two standard forms exist:

- **Personalized PageRank**: a random reader starts at the chosen
  pages, follows a link most of the time, and jumps back to the start
  pages the rest of the time. The heat on a page is how often the
  reader is there.
- **Heat kernel diffusion**: heat flows along links for a fixed
  "time". A short time keeps the heat near the start; a long time
  spreads it far.

Both are standard, public graph methods. Plain PageRank, which is
already planned, is the special case where the reader may restart on
any page.

## Why it could help us

- **Topic reach**: start the heat on the pages of one topic cluster.
  Pages outside the cluster that collect a lot of heat are strongly
  tied to it. They are candidates for internal links, or warnings of
  overlap.
- **Link suggestions**: for a new article, start the heat on the
  pages it is about. Pages with high heat but no link yet are good link
  targets.
- **Orphans and weak pages**: a page that gets almost no heat from any
  cluster is cut off. It needs links in.
- **Cannibalization evidence**: two pages that heat each other
  strongly and target close search intent may compete for the same
  queries. One signal among others, never a verdict by itself.

## Everyday example

Drop food colouring into one spot of a garden pond full of channels.
After a minute, the colour is strong in channels well connected to
that spot and faint in far ones. You learn which channels belong
together without measuring every path.

## Where it would live

- Code: Rust, in the `engine_rust/` graph crate, next to CSR PageRank.
  It runs on every cluster and every new brief, so it is a hot path. It
  is never written in Go, and there is no Go fallback (`CLAUDE.md`
  section 4).
- Evidence: `mod_graph` would call the engine and store the scores as
  graph evidence for `mod_discover` and `mod_gate`.
- Owning specs: spec 03 (graph) and spec 04 (discovery and gates) would
  own it. No value here is owned by this note.
- Proofs: if it is adopted, a Lean theorem could state that the scores
  stay non-negative and sum to one, with its scope and trusted
  assumptions written out (spec 00 §3.5.4, REQ-00-135).

## Cost and limits

- Each step is one pass over the links, using the same compressed
  sparse row (CSR) layout as PageRank: about the number of links per
  step.
- A fixed number of steps, or a stop when the change falls below a set
  tolerance, with a hard step cap. No recursion, and every loop has a
  fixed bound (section 4.1).
- Memory is fixed after setup: two score arrays the size of the page
  count. Hot loops do not allocate.
- Floating-point sums need care: scores are summed in a fixed order so
  results repeat exactly.
- Dangling pages (no links out) and nofollow links need a clear rule,
  the same one PageRank uses.

## Owner decisions (2026-12-15)

The owner answered the five open questions in chat. They steer the
spec that adopts this idea; the numbers themselves will be owned by
that spec (spec 03 or 04), not by this note.

1. Form: **personalized PageRank**. It shares the CSR PageRank code
   path. Heat kernel diffusion is not planned.
2. Restart chance: **a spec default, which the `mod_learn` autotuner
   may move only inside bounds the spec sets**, judged on real search
   outcomes.
3. Edge weights: **weighted by placement**. A link in the body counts
   more than one in a menu or footer, and anchor quality adds weight.
   A nofollow link keeps **a small weight**, as a hint of topical
   connection; dangling links are dropped. The placement data comes
   from the corpus parser.
4. Use: **a feature for the XGBoost ranking model and evidence shown
   in the console**. It never blocks anything on its own and is not a
   gate signal.
5. With cut rank (`graph-cut-rank.md`): **both are computed on every
   topic-cluster pair**. Diffusion says how strongly two areas are
   tied; cut rank says in how many independent ways.

Still open, for the adopting spec: the default restart chance and its
bounds, the placement weights, the nofollow weight, the step cap and
tolerance, and a size cap that keeps "every pair" affordable on a
large site.

## Clean-room note

This idea came from a chat question about fluid-flow equations; those
equations do not fit our data, and graph diffusion is the simple,
well-understood method for "flow" on a link graph. No outside text was
used. Personalized PageRank and heat kernel diffusion are standard
public methods, described here in our own words.
