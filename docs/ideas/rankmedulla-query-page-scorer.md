# Idea: RankMedulla, a learned query-to-page scorer for one site

Status: Idea only. Not approved, not in any spec. Owner request in
chat, 2026-12-15 ("what about a full blown RankBrain? We would call
ours RankMedulla", then "Yes, add note"). Owner decisions recorded
2026-12-15. Every number here belongs
to the spec that adopts it (spec 06, with specs 03 and 04 citing it);
this note owns none.

## What it is

RankMedulla is our own engine part that learns which page on a site
best answers each search query, including queries it has never seen
before. It is not a copy of any search engine's system. The name is
ours.

Public reports describe a search engine adding a learned system in
2015 that turns search words into vectors (lists of numbers that hold
meaning), so it can understand new queries and match pages that use
different words. That system's design was never published. RankMedulla
takes only that general, public idea (learned meaning vectors for
queries and pages) and builds it from standard methods, at the size of
one site. We never claim it matches or copies anyone's system.

Example: someone searches "why does my sourdough go flat". No page
uses those words, but the site's "over-proofing" guide answers the
question. RankMedulla scores that guide highly for that query.

## Why it could help us

It feeds four jobs the engine already has:

- **Cannibalization** (`mod_gate`): two pages of the site win
  impressions for the same meaning, not just the same words.
- **Content gaps** (`mod_discover`): queries, including long-tail ones
  never seen before, that no page answers well. These become
  opportunities in the blueprint for Claude.
- **Link targets** (`mod_discover`): "this paragraph is about X, and
  the best page for X is Y".
- **Anchor text**: the words searchers really use for a page, as
  candidate anchors for anchor safety to check.

## How it fits what is planned

- **Embeddings**: the planned Qwen embedding model turns each query
  and each page into a meaning vector. Queries come from the app's own
  read-only Search Console connector (`mod_telemetry`).
- **Learning**: a small MLP head learns from outcomes: which queries
  showed which page, and which got clicks. It is its own model,
  separate from the MLP pair scorer (`mlp-embedding-pair-scorer.md`),
  so it can be tuned and retrained on its own (owner decision 1).
- **Ranking**: its score is one feature for the XGBoost ranking model,
  shown in the console as its TreeSHAP share. It is evidence, never a
  gate, and a human still approves every link and every article.
- **Rust only**: Candle on the CPU under the section 4.1 safety
  profile. No new runtime, inside the 8 GB RAM cap.

## Cost and limits

- **Little data per site.** A large search engine learns from billions
  of searches; one site has thousands. RankMedulla starts from a
  generic pre-trained model and learns the site over time, like the
  pair scorer's cold-start decision.
- **Position bias.** Clicks depend on where a page ranked, not only on
  how good it is. A page in position 1 gets clicks it may not deserve.
  The training must correct for this (for example by weighting clicks
  by position), or the model just learns the current rankings back.
- **Bounded work.** It scores only query and page pairs that retrieval
  already found (top neighbours by embedding search), so the pair
  count is fixed before allocation. No unbounded loop.
- **Privacy.** Search queries can contain personal details. Queries
  are stored in the vault, never logged in full, and redacted like all
  other logs (CLAUDE.md section 12).
- **Drift.** When the embedding model changes, RankMedulla is
  retrained; its file records the embedding model it was trained on
  and refuses to load against another.

## Owner decisions (2026-12-15)

The owner answered the open questions in chat. They steer the spec
that adopts this idea; every number stays with that spec (spec 06,
with specs 03 and 04 citing it), not with this note.

1. Model: **its own model**, not a third head on the MLP pair
   scorer. It can be tuned and retrained on its own. The cost is two
   models to pin, train, benchmark, and explain instead of one.
2. Learning signal: **both** clicks with a position-bias correction
   and impressions with their positions. This gives the most signal,
   and the spec must say how the two are weighted.
3. Sources: **Search Console and Bing Webmaster**, both from the
   app's own read-only connectors in `mod_telemetry`.
4. Unseen queries: **yes, through the content-gap flow**. When Claude
   finds new queries with its own DataForSEO connector, it can ask the
   engine over read-only MCP to score them against the site's pages.
   The engine answers and does not store those queries as site
   telemetry. Spec 08 owns that MCP tool; it stays read-only, like
   every engine tool the plugin uses.

Still open, for the adopting spec: which generic model to start from
and its pin, the click and impression weights and the position-bias
method, the size of the model, the candidate-pair limit, whether
the console shows "best page for this query" as its own screen or as
evidence in the cannibalization and gap views, and the retraining
rhythm.

## Clean-room note

The only outside input is the public, general idea that search queries
and pages can be matched through learned meaning vectors. No design,
text, code, or data of any search engine's system was used; none has
been published. Embeddings, MLPs, and position-bias correction are
standard, public methods, described here in our own words. When a spec
adopts this idea, its clean-room section names the primary papers for
each method and marks the method proposed until that check is done.
