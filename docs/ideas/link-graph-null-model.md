# Idea: a random baseline (null model) for link-graph signals

Status: Idea only. Not approved, not in any spec. Found while reviewing
the public openai/math repository (Apache-2.0), 2026-12-15. Owner
decisions recorded 2026-12-15.

## What it is

A null model is a "what chance alone would give" baseline. Before we
trust a link-graph score, we ask: would a random site with the same
basic shape score just as high?

The random sites come from **degree-preserving edge switches**. Take
two random links, A to B and C to D. Swap their ends, so they become
A to D and C to B. Every page keeps exactly the same number of links
out and links in. Repeat this many times. The result is a rewired copy
of the site: same link counts on every page, but the topical pattern
is scrambled.

We then compute the same score (for example graph diffusion or cut
rank between two topic clusters) on many rewired copies. The real
score is compared with that spread of random scores. Only a score well
above chance, by its percentile among the random copies, is flagged as
real.

Terms used here:

- **Degree**: how many links a page has. In a directed graph a page has
  an in-degree (links in) and an out-degree (links out).
- **z-score**: how many "typical wobbles" (standard deviations) the
  real score sits above the average random score. It is stored as
  extra context only; the owner chose the percentile for the
  "above chance" call.
- **Percentile**: the share of random copies that scored lower than
  the real site.

The public repository includes a result on how fast these swaps mix
(how quickly the rewired copies become truly random). We use only the
general idea of the swap, which is a standard public method.

## Why it could help us

- **Separates topic from hubs**: a few big hub pages (home page, menu
  targets, a popular forum index) link to almost everything. Raw
  scores make clusters near a hub look "tightly tied". The rewired
  copies keep the hubs, so hub effects show up in the baseline too and
  cancel out.
- **Decides which pair scores matter**: the owner decided that graph
  diffusion (`graph-diffusion.md`) and cut rank (`graph-cut-rank.md`)
  run on every topic-cluster pair. That gives many numbers. The null
  model says which of them are above chance, so the console shows the
  few that matter.
- **Fairer "under-linked" calls**: a page with few links in may be
  normal for its place in the site. Comparing it with random copies
  says whether it is truly short of links, or just average.
- **Better model features**: a "score above chance" is a cleaner
  feature for the ranking model than a raw score that grows with site
  size.

## Everyday example

A coin lands heads 7 times in 10 throws. That is not proof of a trick
coin. Throw many fair coins 10 times each and see how often 7 heads
happens by luck. Only a result that fair coins rarely reach is
evidence. The rewired sites are our fair coins.

## Where it would live

- Code: Rust, in the `engine_rust/` graph crate, next to CSR PageRank,
  diffusion, and cut rank. The swaps and the repeated scoring run over
  every link many times, so this is a hot path. It is never written in
  Go, and there is no fallback (`CLAUDE.md` section 4).
- Evidence: `mod_graph` would call the engine and store "observed
  score, baseline mean, baseline spread, percentile" as graph evidence
  for `mod_discover` and `mod_gate`, and as a feature for the
  `mod_learn` ranking model.
- Owning specs: spec 03 (graph) and spec 04 (discovery and gates) would
  own the swap count, the number of random copies, the thresholds, and
  the memory limit. The owner chose no sampling (decision 6). No
  value here is owned by this note.
- Proofs: if adopted, a Lean theorem could state that one swap keeps
  every page's in-degree and out-degree unchanged, with its scope and
  trusted assumptions written out (spec 00 §3.5.4, REQ-00-135). That
  small fact is provable; the mixing speed is not something we would
  prove (see below).

## Cost and limits

- **The proven mixing bound is not practical.** Known results show the
  swaps mix in time bounded by a polynomial in the page count, but the
  power is high. As a guarantee it is far too slow for a real site.
  In practice people use a fixed number of swaps per link (a rule of
  thumb). The spec must say plainly that this is a heuristic, not a
  proven guarantee of randomness.
- **Directed links need the directed variant.** Our links have a
  direction. The swap must keep in-degree and out-degree separately.
  Some directed graphs cannot reach every rewiring with simple
  two-link swaps alone; a three-link swap step may be needed. The
  spec must pick one rule and test it.
- **Rejected swaps**: a swap that would make a self-link (a page
  linking to itself) or a duplicate link is skipped. On dense parts of
  a site, many swaps are skipped, which slows mixing further.
- **Cost multiplies**: every random copy repeats the score. Ten copies
  cost about ten times the work. One set of copies is reused for all
  scores, which saves work without sampling. The owner chose no
  sampling and no time budget (decision 6), so the cost is bounded
  only by the memory check and the fixed loop bounds.
- **Many pairs, many chances**: testing every cluster pair means some
  will pass by luck. The owner chose the Bonferroni correction for
  this (see the decisions below).
- **Bounded and repeatable**: a seeded random number generator so runs
  repeat exactly; fixed loop bounds; no recursion; the swap buffers are
  allocated once at setup (section 4.1).
- **Weights**: if links are weighted by placement (as decided for
  diffusion), the swap must say what happens to the weight. Moving the
  weight with the link is the simple choice; it still needs a decision.
- **Only a baseline**: a high percentile says "unlikely by chance", not
  "good" or "bad". It is evidence, never a verdict on its own.

## Owner decisions (2026-12-15)

The owner answered the open questions in chat. They steer the spec
that adopts this idea; the numbers themselves will be owned by that
spec (spec 03 or 04), not by this note.

1. Scope: **every graph score gets a baseline**: diffusion, cut rank,
   the under-linked checks, and the site health score, not only
   cluster pairs. This adds real compute cost, because each score is
   repeated on every rewired copy.
2. Measure: **the percentile against the rewired copies**. A score
   counts as above chance only when few random copies reach it.
3. Many tests: **the Bonferroni correction**. The threshold is made
   stricter in step with the number of pairs tested. It is very
   strict, so few pairs pass by luck, but some real ties will be
   missed. The owner accepts that trade.
4. Use: **a feature for the XGBoost ranking model and evidence shown
   in the console**. It never blocks anything on its own and is not a
   gate signal.
5. Rebuild: **when the link graph changes by an amount the spec sets,
   and at least once a week**. A quiet site still gets a fresh
   baseline every week.
6. Cost limits: **no sampling and no time budget**. Every score gets
   its full baseline, however long a large site takes. The rulebook's
   safety bounds still apply and cannot be waived by a note: memory is
   sized and checked before allocation inside the 8 GB app cap, and
   every loop has a fixed bound (`CLAUDE.md` hard law 9, section
   4.1). A site too large for memory fails with a clear error and a
   Repair action; it is never silently sampled.

Still open, for the adopting spec: the swaps per link, the number of
random copies, the percentile threshold, the directed
swap rule (two-link swaps only, or with a three-link step), and what
happens to placement weights and nofollow links during a swap. One
rule ties two of these together: with R random copies, the smallest
percentile result is about 1 in R + 1, and Bonferroni over N tests
needs a result below alpha divided by N. So nothing can ever pass
unless R is at least about N divided by alpha. Example: 1,000 cluster
pairs at alpha 0.05 need about 20,000 copies. The adopting spec must
set R from the test count, or report that the test is too weak to
flag anything, and size memory and run time against that R. Two more rules belong to
the adopting spec: whether the before-and-after health check on each
link batch (`site-connectivity-spectral-gap.md`) is also baselined,
or only the weekly site score is; and what happens to a rebuild
trigger that arrives while a rebuild is still running (for example,
at most one runs and one waits, and later triggers merge into the
waiting one).

## Clean-room note

The source repository is Apache-2.0, like ours. The idea came from a
problem family in it about the mixing speed of degree-preserving edge
switches. Edge switching and null-model testing are standard public
methods. They are described here in our own words. No text, code, or
proof was copied.

When a spec adopts this idea, its clean-room section names the primary
papers or textbooks for each method, checks every tool licence against
the upstream LICENSE file, and marks the method as proposed until
those checks are done.
