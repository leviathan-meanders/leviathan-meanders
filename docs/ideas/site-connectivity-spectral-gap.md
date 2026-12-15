# Idea: site connectivity score from the spectral gap

Status: Idea only. Not approved, not in any spec. Found while reviewing
the public openai/math repository (Apache-2.0), 2026-12-15. Owner
decisions recorded 2026-12-15.

## What it is

Think of a reader who clicks internal links at random. After a few
clicks, where are they likely to be? On a well-joined site, almost
anywhere. On a site made of islands, they stay stuck on the island
where they started.

The **spectral gap** puts one number on this. A hard word first: the
"eigenvalues" of the random-walk matrix are a few special numbers that
describe how fast the walk forgets where it started. The largest is
always 1. The gap is the distance between 1 and the next largest one
(in size). A big gap means the walk forgets its start fast. A tiny gap
means some part of the site is only weakly joined to the rest.

The idea comes from the study of **expander graphs** and
**Ramanujan graphs** (problem families 177 and 178 in the source
repository). An expander has few links per page, yet the walk spreads
over the whole graph very fast. For a graph where every node has
exactly d links, there is a known best possible value for the second
eigenvalue, the Ramanujan bound, 2 times the square root of d minus 1.
Graphs that reach it are, in a sense, the best-joined graphs for
their link budget.

We would compute the gap of the internal-link graph, using the
directed random walk with teleport that PageRank already uses (the
owner's choice; see "Owner decisions" below).

## Why it could help us

- **One health number for the console**: a site-wide "how well joined
  is this site" score, tracked over time. A falling gap after a
  migration or a menu change is a warning.
- **Island warning**: a tiny gap says the site has parts hanging off
  a few links. The vector that goes with the second eigenvalue also
  points at where the split is, which helps find the weak bridge.
- **Before and after for a link batch**: compute the gap with and
  without a batch of suggested links. Does the batch improve reach
  across the whole site, or only shuffle links inside one cluster?
- **PageRank speed**: a larger gap also means PageRank-style scores
  settle in fewer steps. That is a useful side fact for sizing the
  step cap of the planned CSR PageRank.

It is evidence only. It never blocks a link or an article by itself,
and it is never a gate.

## Everyday example

Picture two cities. In the first, the road network is a grid with a
few ring roads; from any district you reach any other in a few turns.
In the second, the east side hangs off the west side by one bridge. A
taxi driver who turns at random soon covers all of the first city, but
stays on one side of the second for a long time. The spectral gap
tells the two cities apart with one number, and a new bridge shows up
as a bigger gap.

## Where it would live

- Code: Rust, in the `engine_rust/` graph crate, next to CSR PageRank.
  It reuses the same compressed sparse row (CSR) layout and the same
  link weights. It is never written in Go, and there is no Go fallback
  and no slower fallback path (`CLAUDE.md` section 4). If the engine
  fails, the job fails with a clear error and a Repair action.
- Evidence: `mod_graph` would call the engine, store the gap as graph
  evidence, and show it in the console; `mod_discover` could use the
  before and after values when it ranks a link batch.
- Owning spec: spec 03 (corpus, index, and graph) would own it.
  Spec 04 may cite it for link-batch evidence. No value here is owned
  by this note.
- Proofs: if it is adopted, a Lean theorem could state a narrow,
  standard fact, for example that every eigenvalue of the random-walk
  matrix has size at most 1, with its scope and trusted
  assumptions written out (spec 00 §3.5.4, REQ-00-135).

## Cost and limits

- **The Ramanujan bound is inspiration, not a target.** It holds for
  undirected graphs where every node has the same number of links.
  Site graphs are directed and very uneven: a home page may have
  hundreds of links, an old post two. So we cannot say "this site is
  80% of Ramanujan". The score is only compared with itself over time
  and before and after a change.
- **Directed graphs are harder.** For a directed graph, the second
  eigenvalue can be a complex number and the clean theory weakens.
  So the score is the gap between 1 and the size of the second-largest
  eigenvalue. The teleport also sets a floor: the gap can never be
  smaller than the teleport chance. On a site made of islands the
  score sits near that floor, and the spec must say so plainly.
- **Iterative method, hard bounds.** The full set of eigenvalues is far
  too costly for a large site. We need only the second one, found by
  a power-style or Arnoldi-style iteration (a method that repeatedly
  multiplies a vector by the matrix; Lanczos needs a symmetric matrix,
  which the directed walk is not). It needs a fixed step cap, a
  tolerance, bounded memory (a few arrays the size of the page count),
  no recursion, and no allocation in the hot loop (section 4.1).
- **Slow convergence when it matters most.** When the gap is tiny, the
  iteration itself converges slowly. The step cap may stop it first,
  so the result must say "gap below X" rather than give a false exact
  value.
- **Floating point.** Sums run in a fixed order so results repeat
  exactly. Arnoldi-style methods lose accuracy over many steps and may
  need re-orthogonalization, which costs memory.
- **Dangling pages and nofollow** follow the same rule as PageRank, so
  the two numbers describe the same graph.
- **Not a ranking signal by itself.** A higher gap does not prove
  better search outcomes. Any use in `mod_learn` would have to earn its
  place on real outcomes.
- **Theory results are not practical recipes.** Much of the expander
  literature gives existence results and bounds with loose constants or
  terms that only matter for huge graphs. We take the plain meaning of
  the gap, not those constructions.

## Owner decisions (2026-12-15)

The owner answered the open questions in chat. They steer the spec
that adopts this idea; the numbers themselves will be owned by that
spec (spec 03, with spec 04 citing it), not by this note.

1. Matrix: **the directed random walk with teleport**, the same walk
   PageRank uses, not the undirected Laplacian. Its eigenvalues can be
   complex, so the score is the gap between 1 and the size of the
   second-largest eigenvalue. The teleport chance sets a floor under
   the gap, so the spec must state that floor clearly.
2. Edge weights: **the same placement weights as graph diffusion**
   (`graph-diffusion.md`). A body link counts more than a menu or
   footer link, so both scores describe the same graph.
3. Scope: **the whole site and each topic cluster**. The site number
   is the health score; the cluster numbers show which area is weakly
   joined inside.
4. Link batches: **a before-and-after check on every batch of
   suggested links, with no time budget**. The batch waits for the
   check to finish. The rulebook still requires a fixed upper bound on
   the iterations (`CLAUDE.md` section 4.1: no unbounded loop on a
   hot path); the owner chose no time cap, so the spec sets that bound
   high enough that a normal site converges first, and reports "did
   not converge" in plain words if it is ever reached.

Still open, for the adopting spec: the iteration method, the
iteration bound and tolerance, the teleport
value (likely shared with diffusion), and the plain-English wording in
the console.

## Clean-room note

The source repository is Apache-2.0, like ours. Only its problem
topics (expander and Ramanujan graphs) were used as inspiration. The
ideas here are standard, public graph theory, described in our own
words. No text, code, or proof was copied.

When a spec adopts this idea, its clean-room section names the primary
papers or textbooks for each method, checks every tool licence against
the upstream LICENSE file, and marks the method as proposed until
those checks are done.
