# Idea: degree caps for internal-link suggestions

Status: Idea only. Not approved, not in any spec. Found while reviewing
the public openai/math repository (Apache-2.0), 2026-12-15. Owner
decisions recorded 2026-12-15.

## What it is

Today's plan for link suggestions scores every candidate link. A
simple next step is to give each source page its own top few. This
idea changes that last step into one joint choice.

From all scored candidate links, pick the set with the highest total
score, under two caps:

- Each source page gets at most `k` new outgoing links.
- Each target page receives at most `m` new incoming links.

The caps grow with page length, so a long page may take more links
than a short one. Body links that already exist count against the
caps. So a page that already has many body links in gets fewer new
ones. Menu, footer, and nofollow links do not count.

In graph terms this is a "b-matching": a choice of edges where each
node may touch at most a set number of chosen edges (its "degree
cap"). When every page has an exact number instead of a cap, it is
called a "prescribed-degree subgraph" or "factor". Plain one-to-one
matching is the case where every cap is 1.

The source repository holds a theory result about exact matching and
prescribed-degree factors in general graphs in almost-linear time.
That result is the inspiration only. We would not implement it.

Our problem has a simpler shape. Every candidate link goes from a
source page to a target page, so we can split the pages into two
sides. This "bipartite" form has well-known, practical exact methods:

- **Min-cost flow**: a start node feeds each source with capacity
  the larger of 0 and `k` minus its existing out-links, so a page
  already over its cap gets no new links. Each candidate link is an
  edge of capacity 1 whose cost is minus its score. Each target
  drains to an end node with the larger of 0 and `m` minus its
  existing in-links. The answer is the cheapest flow of any size, not
  the largest flow: the flow stops when no path left has a negative
  cost, so a weak link is never forced in just to fill a slot. That
  flow is the best capped link set. This is exact.
- **Greedy**: sort candidates by score, and take each one while both
  of its pages still have room. Simple and fast. Its total score is
  known to be at least half of the best possible. The owner chose
  the exact min-cost flow instead (see below), so greedy is not
  planned.

## Why it could help us

- **No pile-up on one popular page**: if every page picks its top
  links alone, many may point to the same strong hub. The target cap
  spreads links over more good pages.
- **Respects pages that are already full**: a page with many body
  links in or out gets fewer new ones. This keeps link counts natural.
- **Better total value**: a joint choice can find a set worth more in
  total than many separate top-k lists with caps applied afterwards.
- **One clear rule for the human**: the console can say "this link
  was dropped because the target already had `m` new links".

## Everyday example

You seat wedding guests. Each guest has a list of tables they would
like, with a score for each. Each guest may join up to a set number
of tables, and each table has a fixed number of chairs. If every guest just takes their
favourite table, the table by the dance floor overflows. A seating
plan that fills each table up to its chairs, and keeps the total
happiness as high as it can, is this idea. Here a page is both a guest
(it sends links) and a table (it receives links).

## Where it would live

- Code: Rust, in `engine_rust/`, as a step after candidate scoring.
  It runs on every suggestion round, so it is a hot path. It is never
  written in Go, and there is no Go fallback or slower fallback path
  (`CLAUDE.md` section 4).
- Callers: `mod_discover` would ask the engine for the capped set.
  Links already known to be unsafe are removed before the choice.
  `mod_gate` anchor and placement safety would then check each chosen
  link. If it refuses one, the choice runs once more without it. A
  link refused after that second run is dropped and its slot stays
  empty; there is no third run.
- Owning spec: spec 04 (discovery and gates) would own the base caps,
  the length scale, the size limit, the time budget, and the tie-break
  rule. No value here is owned by this note.
- Proofs: if adopted, a Lean theorem could state that the chosen set
  never breaks a cap and has the highest total score. Scope and
  trusted assumptions would be written out (spec 00 §3.5.4).

## Cost and limits

- The almost-linear general-graph algorithm in the source is a theory
  result. Its hidden factors (the "o(1)" in the exponent and large
  constants) make it unusable in practice. We would not build it.
- Min-cost flow on our bipartite graph is exact and practical for a
  few hundred thousand candidate links. Run time grows faster than
  linear, so a hard size limit and a time budget are needed. The
  adopting spec sets both. There is no silent switch to greedy or any
  other slower or weaker path.
- The re-run after a refusal happens once, so the extra work has a
  fixed bound.
- Every loop has a fixed bound, there is no recursion, and hot loops
  do not allocate after setup (section 4.1). Flow algorithms need
  care here: their augmenting loops need a proven step cap.
- Ties must break in a fixed order, such as by page ID, so the same
  input always gives the same output.
- Scores must be comparable across pages. If they are not, the joint
  choice favours pages with inflated scores.

## Owner decisions (2026-12-15)

The owner answered the five open questions in chat. They steer the
spec that adopts this idea; the numbers themselves will be owned by
that spec (spec 04), not by this note.

1. Method: **exact min-cost flow, in Rust**. It always finds the best
   capped link set. The greedy pass is not planned.
2. Caps: **scaled by page length**. A long page may send and receive
   more new links than a short one. The spec sets the base caps and
   the scale.
3. Fairness: **no per-cluster quota**. The total score alone decides
   which links win, even if one cluster takes many slots.
4. Anchors and placement: **links already known to be unsafe are
   filtered out before the choice**. If a later anchor or placement
   check refuses a chosen link, the choice runs once more without it.
   This keeps the extra work bounded.
5. Existing links: **only existing body links count against a page's
   caps**. Menu, footer, and nofollow links do not count.

Still open, for the adopting spec: the base caps and the length
scale, the size limit and time budget for the flow, and the
tie-breaking rule.

## Clean-room note

The source repository is Apache-2.0, like ours. Only the general idea
of degree-capped matching was taken from it, and it is described here
in our own words. No text, code, or proof was copied. Min-cost flow,
b-matching, and the greedy half-of-best bound are standard public
methods.

When a spec adopts this idea, its clean-room section names the primary
papers or textbooks for each method, checks every tool licence against
the upstream LICENSE file, and marks the method as proposed until
those checks are done.
