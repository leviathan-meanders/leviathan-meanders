# ADR-0024: Google-style architecture at single-PC scale

Status: Accepted (owner, 2026-12-15; amended 2026-12-16: spec list)
Date: 2026-12-10
Decided by: Owner (answers recorded below)
Replaces: nothing. It would add requirements to specs 00 to 28 (old
00 to 10). It changes no hard law. ADR numbers 0012 to 0017 are reserved by
ADR-0018, so this record uses 0024.

## Owner decision

Accepted on 2026-12-15, with the answers in "Owner answers" below.
On 2026-12-10 the owner asked for an architecture similar to
Google's: parity with Google's published architecture and engineering
practice, scaled to one PC. The reply that started the research was:

> Yes, start it

No private value appears in this quote.

## Context

The owner wants the engine to follow the way Google publishes its
search design and runs large systems. A one-to-one copy is impossible
for three reasons:

- **Scale.** Google runs on millions of machines. This project runs on
  one PC with 16 GB of RAM, an 8 GB app cap, and an RTX 3050 with a
  6 GB VRAM card and a 4 GB soft cap.
- **Secrecy.** Most of Google's live systems are not published.
- **Patents.** Some published methods are still under active patents.

Research across eight areas found 124 distinct ideas in Google's
papers, books, and Search Central pages. The map is dated 2026-12-10
and is kept in `{VAULT}`. It is research input, not an approved
requirement list: 35 ideas are ADOPT, 80 are ADAPT, and 9 are SKIP.
Every idea must fit the hard laws in `AGENTS.md` and ADR-0001 to
ADR-0012 (planned).

Everyday example: we follow a famous cookbook's methods, cook in a
home kitchen, and never say the dish came from the restaurant.

## Decision

This section is the **accepted** decision (owner, 2026-12-15). It does
not change a hard law.

1. **Target published parity.** Aim for parity with Google's published
   architecture and practice, scaled to one PC. The 124-idea map is the
   starting list. Each spec adopts each idea it uses with a requirement
   ID, or rejects it with a written reason. Nothing is silently
   dropped.
2. **Never claim equal ranking.** Docs and the UI say "Google
   published" or "modelled on". They never claim that this app ranks
   like Google. Every method is clean-room, in our own words. We never
   claim that Google or another search engine uses a patent unless
   that company has said so itself.
3. **One staged serving funnel.** Recall runs in the Rust engine:
   hybrid lexical and vector recall, then XGBoost scoring, then the
   reranker, then gate checks. One deadline per request travels in the
   versioned C ABI frame. If time runs out, the engine returns the
   best results so far and marks them "partial". Spec 09 (old 03)
   owns the stage sizes, and spec 04 (old 03) owns the time budgets.
4. **One runtime supervisor.** `mod_shell` owns priority bands,
   admission against the RAM and VRAM budget, fenced leases, a
   reconcile loop, and process isolation through Linux cgroups or
   Windows Job Objects. Containers stay banned.
5. **Evaluation follows published practice.** This includes a golden
   set and blind side-by-side review, calibrated scores, click-bias
   correction, counterfactual outcomes, canary rollout, and a
   one-PC ML readiness score. Specs 20, 21, and 22 (old 06) own the
   exact values.
6. **Avoid active patents.** Patent status is checked on a primary
   source within 90 days, with a claim-by-claim design-around note.
   Nothing near an active patent is built until the owner decides, and
   an expiry date is never relied on. The map's active-patent methods
   are replaced: seed-distance ranking uses personalized PageRank,
   ego-splitting uses soft clustering, culprit heuristics use plain
   `git bisect`, and MapReduce-style batching uses simple shards with
   retry of failed shards.
7. **No banned tool returns.** Training follows ADR-0012 (planned): Rust with
   Candle, linfa, and the XGBoost C API, with Python banned. Columnar
   files need an ADR-0011 amendment with pure-Rust codecs only. A
   model or engine failure still fails the job with a Repair action;
   a "do less" mode is shown in a banner and never swaps the engine.

## Questions answered by the owner (C1 to C14)

These are the conflicts the research map raised. They are accepted
with the owner's answers on 2026-12-15; the answers are in "Owner
answers" below, and the questions are kept as history:

- **C1 (training):** the map was written when a Python training worker
  was planned. ADR-0012 (planned) now bans Python and trains in Rust with
  Candle, linfa, and the XGBoost C API. Which fine-tuning ideas stay
  under that Rust path, and which are dropped?
- **C2 (columnar files):** Parquet and Arrow are not in ADR-0011.
  Keep monthly PostgreSQL partitions now, or amend ADR-0011 later with
  pure-Rust codecs only?
- **C3 (patents):** Google Patents status is an assumption, not a
  legal conclusion. Does the owner or a lawyer confirm the active and
  expired entries before a spec relies on them? The four active
  patents named above stay avoided until then.
- **C4 (protected paths):** many ideas need edits to the gate, hooks,
  or the plugin check skills. Does the owner give one written yes per
  step for the listed protected paths, or one per file?
- **C5 (sources not from Google):** topic-sensitive PageRank and
  block PageRank are Stanford papers, and interleaving is Microsoft.
  Keep the two PageRank variants labelled "Stanford published", or
  drop them?
- **C6 (restore drills):** a scratch restore database must fit inside
  `{CACHE_ROOT}` and the 45 GB free-disk assumption. Cap the drill, or
  restore a sample and delete it right after?
- **C7 (RAM budget):** new buffers (result cache, metrics, traces,
  topic vectors, admission ledger) share the 8 GB cap with NATS and
  Temporal. Approve one RAM budget table owned by spec 01, with hard
  byte caps and a test?
- **C8 (degradation and baseline v0):** may the app use "do less"
  modes with a banner and a test, and serve baseline v0 only as a
  comparison? The rule stays: a model failure fails the job with a
  Repair action and never switches engine.
- **C9 (unverified sources):** some Borg details, author lists, and
  the rater-guidelines date are unconfirmed. Must every such row be
  re-checked against the primary source before a spec cites it?
- **C10 (link position claim):** the manual says early, relevant
  placement is preferred and labels it as modelled on the expired
  reasonable-surfer patent, not a claim about search engines today.
  Confirm that wording is enough, or remove the claim?
- **C11 (Aegis):** the name is used for `mod_shell` and specs 06 and
  27 (old 09) but is not defined. Does the owner define Aegis before
  specs 06 and 27 (old 09)?
- **C12 (labels from Claude):** synthetic queries and pairwise gold
  labels need a write path. Import them through the UI with human
  approval (preferred), or approve one narrow audited write tool?
  Current MCP tools are read-only.
- **C13 (holdback group):** a long-term holdback withholds
  engine-driven links and suggestions from a slice of pages. Make it
  opt-in and releasable from settings, with the default size set by
  the owner?
- **C14 (rulebook and Python):** the rulebook now says Rust training
  only (ADR-0012, planned). Confirm that the map's Python training row is void
  and removed from every spec.

There is also one general question: is the 124-idea map approved as
the requirement source for specs 06 to 17, 19 to 22, and 27 (old 03,
04, 06, and 09), or does it stay
research input that each spec adopts or rejects with a written reason?

## Owner answers (2026-12-15)

The owner answered the questions one by one:

- **Map status:** research input: each spec adopts or rejects each idea with
  a written reason, through the same dedupe as the arXiv ideas and the
  old-repo imports.
- **C1:** fine-tuning ideas stay only where Rust (Candle, linfa, the XGBoost
  C API) can do them (ADR-0012, planned); the rest are dropped.
- **C2:** add the pure-Rust `parquet` crate next to `arrow` now, with
  pure-Rust codecs only (ADR-0011 amendment 2).
- **C3:** treat the possibly active patents as active and design around
  them; `clean-room-ip-review` checks each spec; no lawyer step.
- **C4:** settled by the standing owner yes for agent edits to protected
  gate paths, re-pinned with `PIN_ACTOR=agent`.
- **C5:** keep the Stanford and Microsoft ideas, labelled with their real
  source.
- **C6:** restore drills restore a small sample, check it, and delete it
  right after, inside the cache cap.
- **C7:** spec 01 owns one RAM budget table with a hard byte cap per buffer
  and a test.
- **C8:** a "do less" mode is allowed (fewer candidates, smaller batches)
  with a banner and a test; results are marked partial until a full run ends;
  never another engine or a slower path.
- **C9:** an unconfirmed fact is re-checked at its primary source before a
  spec cites it; otherwise it is left out.
- **C10:** the placement advice no longer rests on the single expired
  reasonable-surfer patent; it cites the patent set below, as evidence only.
- **C11:** spec 06 (old 09) defines the Aegis resource guard and spec 27
  (old 09) its safety policy, and the owner approves each with its spec.
- **C12:** agent-made labels reach the engine through one audited import job
  (schema, dedupe, and personal-data checks plus an audit log); every MCP tool
  stays read-only and no human click is needed.
- **C13:** a long-term holdback is on by default: 5% of eligible pages get
  no engine-made links until released in settings.
- **C14:** void: Python is banned (ADR-0012, planned); no spec keeps a Python
  training row.

## Link placement patents (C10)

Found and checked on 2026-12-15 against Google Patents pages. The
legal status is Google's own assumption, not a legal conclusion. Each
line is a summary in our own words. They are evidence about what
search and link systems have described, not proof of how any search
engine ranks today. Expired ones may be used as ideas; active ones are
designed around and never copied (C3).

- US8117209B1, Google LLC, 2012-02-14 (expired): Ranking documents based on
  user behavior and/or feature data. A continuation of the reasonable-surfer
  patent US7716225. It builds a model from feature data about a link from one
  document to another, such as where the link sits and what surrounds it,
  together with user behaviour data about clicks on that link. The model
  weights each link by how likely a user is to follow it, and that weight
  feeds the linked document's rank.
- US9305099B1, Google LLC, 2016-04-05 (expired): Ranking documents based on
  user behavior and/or feature data. This is a continuation in the
  reasonable-surfer family. The system builds a model from link features and
  from records of which links users clicked, then uses that model to set each
  link's weight and the page's rank. Claim 1 names the nearby words before or
  after the link, the anchor words, and how many words are in the anchor.
  Claims 6 and 7 add font size, font colour, and where the link sits on the
  page.
- US9953049B1, Google LLC, 2018-04-24 (expired): Producing a ranking for
  pages using distances in a web-link graph. A continuation of US9165040
  (application 11/546,755). It ranks pages by their shortest distance from
  trusted seed pages, and each link's length, which sets its value, comes from
  link and page properties. The claims cover the source page's out-degree and
  the link's weight in detail. The description names link position and font
  only as possible inputs, and anchor text is not mentioned.
- US10210256B2, Google LLC, 2019-02-19 (expired): Anchor tag indexing in a
  web crawler system. Claim 1 covers a crawler that finds 'annotation text'
  within a set distance of an outbound link in a source page. It indexes the
  terms in that text against both the source page and the linked target page,
  so a query for those terms can return the target. Claim 3 narrows the
  annotation to anchor text. So text near a link, and the anchor text itself,
  become searchable evidence for the target page. This is about indexing link
  context more than weighting links. It continues US9305091.
- US10152520B1, Google LLC, 2018-12-11 (expired): Ranking documents based on
  user behavior and/or feature data. This is the latest reasonable-surfer
  continuation (filed 2016-03-30, continuing US9305099B1). It uses click data
  from many pages to estimate how likely users are to click links that share
  certain features, such as anchor text, the words around the link, or its
  position. It gives each incoming link a weight from that estimate and ranks
  the page from those weights.
- US9305091B2, Google LLC, 2016-04-05 (expired): Anchor tag indexing in a
  web crawler system. Claim 1: a crawler builds a sorted anchor map listing
  each target page, the pages that link to it, and short text passages near
  each link (within a set distance, such as a character count in the HTML),
  then indexes those anchor and nearby-text terms under the target page. So
  link context changes what queries the target page can be found for. It does
  not say this changes PageRank, which the patent computes separately from
  link maps.
- US9002832B1, Google LLC, 2015-04-07 (active, design around): Classifying
  sites as low quality sites. It scores each page that links to a site, sorts
  those pages into quality bands, and turns the weighted band counts into a
  link-quality score for the site. A site that scores below a threshold is
  flagged as low quality. Dependent claim 4 drops any linking page whose only
  link to the site sits in a boilerplate section, so template links do not
  count. The description's example of such a section is a navigation bar.
- US9165040B1, Google LLC, 2015-10-20 (active, design around): Producing a
  ranking for pages using distances in a web-link graph. Ranks pages by their
  shortest link-graph distance to trusted seed pages, using the k-th closest
  seed (k greater than 1), so one seed alone cannot lift a page. Each link
  gets a length that grows with the source page's outgoing-link count, and the
  length may also include a weight for the link. The description says the
  link's position and font may also set its length, but gives no formula for
  them.
- US8959093B1, Google LLC, 2015-02-17 (active, design around): Ranking
  search results based on anchors. Claim 1: when one search result links to
  another result for the same query, the linked page gets a quality score that
  also uses past user clicks on the linking page for that query. Dependent
  claims add a check that the anchor text is relevant to the query (claims
  5-6) and scale the score by how relevant the anchor text is (claim 10). The
  description adds that nearby text in the same sentence can raise relevance,
  boilerplate or site-wide anchors lower it, and credit can be limited to
  off-domain links.
- US12216985B2, Graphite Growth Inc, 2025-02-04 (granted; earlier
  publication US20240211679A1 on 2024-06-27) (active, design around): Analysis
  and restructuring of web pages of a web site. Claim 1 scores how
  semantically alike each pair of a site's pages is, counts each page's in-
  and out-links, and adds internal links that maximise a relevance score for
  the new link structure. Dependent claims add per-page in/out link limits and
  a 'traffic gap' (expected minus actual visits) that changes the score. The
  description also covers co-view and embedding similarity, exact (ILP) or
  greedy solving, and keyword search volume summed per topic. It mentions
  editing anchor text, but no claim does.
- US11120092B1, Microsoft Technology Licensing LLC, 2021-09-14 (granted)
  (active, design around): Optimization of links to electronic content.
  Chooses which pages each linking page should link to. It scores how similar
  page pairs are, sorts candidates into obligatory, optional and prohibited
  links, weights each linking page by its search volume, and treats the choice
  as a Markov decision process that maximises weighted PageRank within
  link-count limits. Link slots on the page are ordered, so the highest-scored
  target goes in the first slot.
- US12271681B2, Rock Cube Holdings LLC, 2025-04-08 (granted) (active, design
  around): Systems and methods for structure-based automated hyperlinking. A
  continuation in the same family. It picks where each link anchor goes from
  the type of structural element it is in, and styles the anchor with rules
  set for each element type. The claims also cover a keyword and destination
  database built with machine learning, and changing anchors based on how
  often a keyword appears.
- US11586824B2, Royal Bank of Canada, 2023-02-21 (granted; pre-grant
  publication US20210103702A1 on 2021-04-08; filed 2020-10-07 as US17/065,234)
  (active, design around): System and method for link prediction with semantic
  analysis. It compares a one-way content-overlap score between two pages (the
  share of the target page's semantic elements found in the source page) with
  how often users actually follow the link between them, taken from web logs,
  and flags the link for improvement when the gap is above a threshold. The
  description says high overlap with no link means a link is missing, high
  overlap with a little-used link means the link should be made clearer or
  more visible, and low overlap with a busy link means the link may mislead
  users.
- US11238211B2, Google LLC, 2022-02-01 (granted) (active, design around):
  Automatic hyperlinking of documents. While a user edits a document, a
  machine-learned model uses a phrase and the context around it to decide
  whether the phrase should become a hyperlink. The model then picks candidate
  documents to link to, and the link is added after the user chooses one. The
  description adds embedding-based matching and ranking of target documents,
  but the abstract and main claim do not recite those steps.
- US12561514B2, Samsung Electronics Co., Ltd., 2026-02-24 (granted); first
  published as US20240126977A1 on 2024-04-18; filed 2023-12-07 (US18/532,356)
  (active, design around): Method and system for classifying one or more
  hyperlinks in a document. Uses the text around each link in a document, not
  the linked page, to sort the link as pre-requisite, co-requisite or
  post-requisite reading (read before, alongside or after), then shows a
  categorized link list in the interface. The description, but not the
  independent claim, adds a knowledge graph of what the user already knows,
  used to lower the priority of links to concepts the user already knows.
- US11954422B2, Rock Cube Holdings LLC, 2024-04-09 (granted); pre-grant
  publication US20230062267A1 on 2023-03-02 (active, design around): Systems
  and methods for structure-based automated hyperlinking. Inserts links
  automatically. Where each anchor goes and how it is shown depend on the kind
  of structural element it sits in, such as a paragraph, list, heading, or
  table. The claims also merge anchors that sit too close together, picking
  the target by rank or weight; cap links per section; use a minimum character
  gap between links; and reset the count at a new section. The description
  adds a cap on links visible on one screen and min/max character gaps.

## Amendment (2026-12-16): the 29-spec list

On 2026-12-16 the owner approved a new spec list. It replaces the 11
specs (00 to 10) with 29 specs (00 to 28). Specs 00, 01, and 02 keep
their numbers. The spec numbers above now name the new specs, with the
old number in brackets. Two answers move to a new owner:

- **C7:** the RAM budget table moves from spec 01 to spec 04
  (performance and memory). It keeps one hard byte cap per buffer and
  a test.
- **K3:** the CUDA kernel list moves from spec 01 to spec 05 (GPU and
  CUDA). Spec 05 owns every kernel's device code, launch wrapper, VRAM
  use, and sanitizer evidence. The algorithm spec still owns the math
  and the Rust reference the kernel must match.

Example: the same furniture goes into a bigger house. The RAM table
now sits in the performance room, and the kernel list in the GPU room.

## Cost

- **Time.** About 50 high-priority requirements are added across 11
  specs (old list; now 29). Specs 07 to 12 (old 03), 13 and 19 to 22
  (old 06), and 06 and 27 (old 09) grow the most.
- **Memory.** New in-memory buffers (result cache, metrics, traces,
  topic vectors) need hard caps inside the 8 GB budget.
- **Disk.** Backups, page versions, and the feature log must fit in
  the vault and the 45 GB free-disk assumption.
- **Risk.** More moving parts in `mod_shell`, offset by the scheduler
  simulator, restore drills, and readiness checks.

## Alternatives considered

- **A one-to-one Google copy.** Impossible because of scale, secrecy,
  and patents.
- **No reference architecture.** Rejected. It loses decades of
  published lessons on tail latency, overload, data integrity, and ML
  debt.
- **Adopt Google's open-source tools** (TFX, TF-Ranking, ScaNN,
  Bazel). Rejected. They are TensorFlow, Python, a C++ CPU path, or
  Bazel, which the hard laws ban. We take the ideas, not the tools.
- **A distributed design** (replicas, consensus, sharded clusters).
  Rejected. One PC does not need it, and it breaks the "stopped means
  0% CPU, RAM, and VRAM" rule.
- **Accept the research map as a package without checking each idea.**
  Rejected. Each idea must fit the one-PC limits and the clean-room
  and patent rules, and the owner decides the open points above.

## Consequences

- Easier: latency and overload behavior become predictable, outcomes
  come with honest error bars, model changes are gated and reversible,
  and every claim about Google has a cited source.
- Harder: more spec work before code, and more gate checks to keep
  healthy.
- The map's unverified items (C9) must be checked against the primary
  source before any spec cites them.
- If the owner rejects this ADR, no requirement is added and the
  research stays in `{VAULT}` only.
- Revisit: after ADR-0012 (planned) lands its first training slice; when a
  benchmark shows PostgreSQL partitions are too slow; after the
  MapReduce patent expires; after the seed-distance patent expires; or
  when a SKIP idea later shows a measured need.

## Rollback

Withdraw this ADR and remove any added requirement IDs from specs 00
to 28. No hard law changes, so no other ADR is affected. Work built on
these requirements is re-reviewed against the specs that remain. The
cost is the spec and gate work already done.
