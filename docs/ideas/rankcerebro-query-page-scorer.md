# Idea: RankCerebro, a learned query-to-page scorer for one site

Status: Idea only. Not approved, not in any spec. Owner request in
chat, 2026-12-15 ("what about a full blown RankBrain? We would call
ours RankMedulla", then "Yes, add note"; the owner later renamed it
RankCerebro, see L-059). Later the same day the owner
asked that every researched ranker method be added here and specced
out for clean-room implementation. Owner decisions recorded 2026-12-15. Every
number here belongs to the spec that adopts it (spec 06, with specs 03,
04, and 08 citing it); this note owns none.

## What it is

RankCerebro is our own engine part that learns which page on a site
best answers each search query, including queries it has never seen
before. It is not a copy of any search engine's system. The name is
ours.

Public reports describe a search engine adding a learned system in
2015 (the adopting spec cites the public source, or drops the claim)
that turns search words into vectors (lists of numbers that hold
meaning), so it can understand new queries and match pages that use
different words. That system's design was never published. RankCerebro
takes only that general, public idea (learned meaning vectors for
queries and pages) and builds it from standard methods, at the size of
one site. We never claim it matches or copies anyone's system.

Example: someone searches "why does my sourdough go flat". No page
uses those words, but the site's "over-proofing" guide answers the
question. RankCerebro scores that guide highly for that query.

## Public record, used only as context

These are public statements, not a design document. The adopting spec
names the exact source before it uses any sentence from this section.
They do not show that any search engine uses any patent listed below.

- A Google Search Central blog post, "How AI powers great search
  results" (2022-02-03), says RankBrain launched in 2015 as Search's
  first deep learning system, relates words to concepts, and still
  helps rank results.
- A Google blog post in the same period describes "neural matching"
  and BERT as other language-understanding systems.
- In the United States antitrust trial (`United States v. Google`),
  Pandu Nayak testified on 2023-10-18. Trial reporting and the court
  record describe RankBrain as a cheaper feed-forward network that
  re-scores the top 20 to 30 documents, is trained partly on query and
  click data, is fine-tuned on human information-satisfaction ratings,
  is retrained with fresh data, and must not be trained on rater data
  alone. The same record says DeepRank is BERT used for ranking and is
  taking over more of RankBrain's work.
- A public trial exhibit (PXR0357) says Google avoids simply predicting
  clicks, because clicks can be gamed and are a poor proxy for a good
  user experience. User interaction data is one signal among many.

Example: a school report card can tell you a student's grades. It does
not tell you the lesson plan, the textbooks, or the teacher's marking
rules. The public record gives us the grades and a few remarks, not the
whole classroom.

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
  read-only Search Console and Bing Webmaster connectors
  (`mod_telemetry`, owner decision 3). New queries can also arrive,
  unstored, over the read-only MCP tool (owner decision 4).
- **Learning**: a small MLP head learns from outcomes: which queries
  showed which page, and which got clicks. It is its own model,
  separate from the MLP pair scorer (`mlp-embedding-pair-scorer.md`),
  so it can be tuned and retrained on its own (owner decision 1).
- **Ranking**: its score is one feature for the XGBoost ranking model,
  shown in the console as its TreeSHAP share. It is evidence, never a
  gate, and a human still approves every link and every article.
- **Rust only**: Candle on the CPU under the section 4.1 safety
  profile. No new runtime, inside the 8 GB RAM cap.

## Method catalog

This catalog records every ranker method found in the public research
on 2026-12-15. Status labels mean:

- **adopted**: the idea belongs in the clean-room spec hand-off below.
  A qualifier after it ("shape", "idea", "through the planned
  stack") narrows what is adopted to that part only.
  It is still not built.
- **proposed**: keep it in the record; the adopting spec and the owner
  must accept it, verify its primary source and any patent, and mark it
  proposed until then.
- **background**: recorded so no idea is lost; not built now; the
  reason is stated.
- **rejected**: conflicts with a hard rule or our product boundary.

### Representation and retrieval

- **RC-01 Word-vector training (background).** CBOW and skip-gram
  (Mikolov, Chen, Corrado, Dean, 2013), negative sampling (Mikolov et
  al., 2013), paragraph vectors / doc2vec (Le and Mikolov, 2014),
  GloVe (Pennington, Socher, Manning, 2014), and fastText subword
  vectors (Bojanowski et al., 2017). Not built: spec 01 and spec 03
  already own one embedding model (planned Qwen), and a second
  embedding model would duplicate it.
- **RC-02 Contextual embeddings and dual encoders (adopted through the
  planned stack).** BERT (Devlin et al., 2019), Sentence-BERT (Reimers
  and Gurevych, 2019), and Dense Passage Retrieval (Karpukhin et al.,
  2020). The planned Qwen embedding and reranker models belong to spec
  03; RankCerebro consumes their vectors and does not add a model.
- **RC-03 Two-tower retrieval and vector search (adopted shape).**
  Encode query and page separately, then find nearest pages by vector
  search (DSSM, Huang et al., 2013; DPR, Karpukhin et al., 2020). Reuse
  the planned `pgvector` / `halfvec` index; no second index or vector
  store. Candidate count is fixed before allocation; spec 03 owns the
  retrieval details.
- **RC-04 Two-stage cascade (adopted shape).** A cheap retriever finds
  candidates, then a small reranker scores the top few. This mirrors
  the public testimony that a learned reranker can run only on a small
  final set. The exact top-k value belongs to spec 06.

### Query understanding

- **RC-05 Concept-based query term substitution (background).** A
  Google patent (US9104750B1) describes grouping words into concepts
  and learning substitute terms. Not adopted: our unseen queries are
  handled by vector similarity and by queries passed over the read-only
  MCP tool. The spec must not implement the patent's claimed steps; the
  design-around is to use published embedding-neighbour expansion
  (RC-08) instead.
- **RC-06 Related-query click scoring (background).** Google patents
  US8380705B2 and US8452758B2, and Microsoft patent US8370337B2, score
  a document from clicks on related queries. Not adopted: one site has
  too few repeated queries, and we do not have the query graph or
  click volume those methods assume.
- **RC-07 Query pattern graph (background).** Google patent
  US10467256B2 groups query patterns into a graph by similarity. Not
  adopted: it needs a large query corpus and overlaps the planned
  corpus graph owned by spec 03.
- **RC-08 Embedding query expansion (proposed).** Add nearest-neighbour
  terms or queries from the embedding space (Kuzi, Shtok, Kurland,
  2016). Useful for rare queries; keep it bounded and never invent
  terms for a query when the neighbour score is below the spec's
  threshold.
- **RC-09 Pseudo-relevance feedback (proposed, optional).** Take the
  top retrieved pages of a query, extract terms, and search again
  (standard information-retrieval method; the adopting spec records
  the primary paper). Risk: feedback loops and noise; only enable after
  an offline check.
- **RC-10 Large language model query rewriting (rejected for the
  engine).** Query2Doc (Wang et al., 2023), HyDE (Gao et al., 2023),
  and Rewrite-Retrieve-Read (Ma et al., 2023). Rejected inside the
  engine: it needs a generative model, and writing is Claude's job.
  Claude can already send new queries through the read-only MCP tool
  (owner decision 4).
- **RC-11 Query classification, tagging, spelling correction, and
  suggestion (background).** Book: Deng et al., "Query Understanding
  for Search Engines" (2020). The engine's existing cleaning and
  query-ingest rules own any spelling or normalisation; RankCerebro
  does not add a second query cleaner.
- **RC-12 Entity linking and knowledge-graph embeddings (background).**
  TransE (Bordes et al., 2013) and an entity-linking survey (Shen,
  Wang, Han, 2015). Not adopted for v1: the app has no general
  knowledge graph, and building one would duplicate `mod_graph`'s topic
  clusters.

### Ranking and scoring

- **RC-13 Learning-to-rank losses and models (background).** Pointwise,
  pairwise, and listwise learning to rank: RankNet (Burges et al.,
  2005), LambdaRank (Burges, Ragno, Le, 2006), LambdaMART (Burges,
  2010), ListNet (Cao et al., 2007), ApproxNDCG (Qin, Liu, Li, 2010),
  and XGBoost (Chen and Guestrin, 2016). The engine's XGBoost ranker
  and its losses belong to spec 06 (`mod_learn`); RankCerebro's output
  is one feature for it, not a second ranker.
- **RC-14 Neural ranking models (background, except the planned Qwen
  reranker).** DSSM (Huang et al., 2013), CDSSM (Shen et al., 2014),
  DRMM (Guo et al., 2016), KNRM (Xiong et al., 2017), Conv-KNRM (Dai
  et al., 2018), BERT passage reranking (Nogueira and Cho, 2019),
  ColBERT (Khattab and Zaharia, 2020), monoT5 (Nogueira et al., 2020),
  and LLM rerankers (survey: Zhu et al., 2025). The planned Qwen
  reranker is owned by spec 03/04; RankCerebro does not add a second
  cross-encoder.
- **RC-15 Small query-page MLP head (adopted, owner decision 1).** A
  small multilayer perceptron scores a query-page pair from their
  embedding features plus a few scalar signals. It is its own model,
  separate from the page-page MLP pair scorer. Hidden width, layer
  count, feature list, and weights stay with spec 06. The pair-feature
  pattern (two vectors, their element-wise product, and their absolute
  difference) is the standard public pattern described in
  `mlp-embedding-pair-scorer.md`; do not invent or copy code here.
- **RC-16 Score calibration (adopted idea).** Calibrate the head's
  score so the console and thresholds mean the same thing over time
  (Guo et al., 2017, on miscalibration of modern networks; standard
  calibration methods such as Platt scaling or isotonic regression).
  Spec 06 owns the method and stores calibration metadata with the
  model file.
- **RC-17 Knowledge distillation and compression (proposed, not v1).**
  Distilling a large model into a small one (Hinton, Vinyals, Dean,
  2015), ranking distillation (Tang and Wang, 2018), and RankDistil
  (Reddi et al., 2021). Not needed first: the head is already small.
  If a future spec adds a teacher, spec 06 owns the teacher, licence,
  data, and evaluation cost.
- **RC-18 Click-through and feature-interaction models (background).**
  Wide and Deep (Cheng et al., 2016) and DeepFM (Guo et al., 2017).
  Recorded as background for feature ideas; RankCerebro does not add
  these as separate models.

### Learning from clicks and impressions

- **RC-19 Click models (adopted idea, with a data limit).** Position
  Based Model, Cascade Model (Craswell et al., 2008), Dependent Click
  Model, User Browsing Model (Dupret and Piwowarski, 2008), Dynamic
  Bayesian Network model (Chapelle and Zhang, 2009), and Click Chain
  Model (Guo et al., 2009); survey book: Chuklin, Markov, de Rijke,
  "Click Models for Web Search" (2015). They explain why a click is
  evidence only after accounting for where the result sat.
  **Data limit:** the app's Search Console and Bing connectors provide
  daily query-page aggregates (clicks, impressions, CTR, average
  position), not per-user or per-impression click logs. The spec must
  use a bounded aggregate correction (for example, a position-bucket
  baseline) and record this limitation; it must not fabricate
  per-impression click chains.
- **RC-20 Unbiased learning to rank (adopted idea).** Propensity
  weighting (Joachims, Swaminathan, Schnabel, 2017), Dual Learning
  Algorithm (Ai et al., 2018), and Unbiased LambdaMART (Hu et al.,
  2019). The spec chooses one method and its weights. With aggregated
  data, full propensity identification may not be possible; the spec
  must state the assumption and fall back to a conservative correction,
  never to unweighted clicks presented as unbiased.
- **RC-21 Impressions and clicks together (adopted, owner decision
  2).** Train from both clicks and impressions with their positions,
  never clicks alone. The spec owns the weights and the position-bias
  method and must show them in model metadata. Impressions with no
  click are a useful signal, not noise.
- **RC-22 Click-manipulation and spam features (belong to
  SpamCerebro).** Spam, bot, or link-ring signals used to distrust
  clicks belong to `spamcerebro-spam-detector.md`, not here. This keeps
  one owner for spam-risk methods and one for relevance learning.

### Evaluation, retraining, and operations

- **RC-23 Offline ranking metrics (adopted idea).** NDCG, MRR, MAP,
  and recall at k (standard information-retrieval metrics; primary
  source: Liu, "Learning to Rank for Information Retrieval", 2011).
  Spec 06 owns the exact metrics, slices, and pass thresholds.
- **RC-24 Online evaluation (background for the engine).** A/B tests
  (Kohavi, Tang, Xu, 2020) and interleaving (Radlinski, Kurup,
  Joachims, 2008) belong to running a search engine. The engine does
  not control the search results page, so it cannot run those tests on
  Google or Bing. Use offline validation and shadow/evidence checks in
  the console instead; do not claim an online ranking experiment.
- **RC-25 Human rating guides (background, no text copied).** Google's
  public Search Quality Evaluator Guidelines are an example of how
  human relevance ratings are collected. We do not copy their text or
  scoring rules; the engine uses its own outcomes and approvals.
- **RC-26 Fresh-data retraining and drift guard (adopted from the
  original note).** Retrain with fresh data on the spec's schedule.
  When the embedding model changes, retrain RankCerebro. The model file
  records the embedding model, its version, the pin, and the training
  snapshot; it refuses to load against any other embedding model. The
  console states which state the model is in; nothing switches
  silently.

### Patent background register (not adopted)

These public patent records were seen on Google Patents on 2026-12-15.
They are background only. We do not claim any product uses them, and we
do not copy claim text, formulas, tables, or code. The adopting spec
must re-check owner, status, expiry, and licence with counsel before
any overlapping method is built. Where a method is recorded as
considered and not adopted, the design-around is written here.

| Patent | Owner | Public subject | Our decision and design-around |
|---|---|---|---|
| US9037464B1, with US9740680B1, US10241997B1, US10922488B1, US11809824B1 | Google | Word-vector training in high-dimensional space; family record shows active (US9740680B1 adjusted expiry 2033-06-06; verify) | Background only. No word2vec training in RankCerebro; use the planned pre-trained Qwen embedding model under spec 03's licence and pin check. |
| US9104750B1 | Google | Concept contexts for query term substitution | Not adopted. No concept grouping or substitute-rule collection; query expansion uses published embedding neighbours (RC-08) if accepted. |
| US8380705B2, US8452758B2 | Google | Ranking with related queries and click data | Not adopted. No related-query click weights; one-site data is too small. |
| US10467256B2 | Google | Automatic query pattern graph generation | Not adopted. No second query graph; existing corpus graph stays with spec 03. |
| US10496652B1 | Google | Methods and apparatus for ranking documents | Background only. Not implemented; ranking stays with spec 06. |
| US11816114B1, US10229166B1, US8661029B1 | Google | Ranking from implicit feedback; long/short view ratio and weighted click fractions | Not adopted. We do not measure page stay time, views, or long/short clicks. We use aggregate clicks, impressions, and average position from the app's connectors with the spec's own position correction. |
| US20260300306A1 | Google (application) | Transformer similarity matrix and neural scorer for ranking | Background only. No new transformer ranker in RankCerebro; planned Qwen models stay with spec 03. |
| US12632457B2 | Google | Contextualized token retriever | Background only. Not implemented. |
| US20230214633A1 | Google (application) | Sparse neural ranking representations | Background only. Not implemented. |
| US11615149B2 | Microsoft | Neural network for search retrieval and ranking | Background only. Not implemented. |
| US8370337B2 | Microsoft | Ranking search results from click-based data | Background only. Not implemented. |
| US20230177097A1 (grant US12801677B2) | Yandex | Multi-phase training from interactions then assessor labels | Background only. The public testimony's click-plus-human-rating idea is general; our training recipe is written by spec 06, not copied from this patent. |
| US11853309B2 | Home Depot | Two-model click modelling in search | Background only. Not implemented. |
| US11269898B1 | A9 (an Amazon subsidiary) | Cold-start ranking from historical signals | Background only. Cold-start choice stays open for spec 06. |
| US12079185B2 | Yext | Vector-based search result generation | Background only. Reuses standard embedding comparison, not this patent's claimed system. |

## Boundaries and no-duplication rules

- One embedding model (planned Qwen) and one vector index, owned by
  spec 03. RankCerebro does not train or ship a second embedder.
- One page-page MLP pair scorer (`mlp-embedding-pair-scorer.md`).
  RankCerebro is a separate query-page model with its own file, pin,
  benchmark, and retraining schedule.
- One ranking model (XGBoost, spec 06). RankCerebro's score is one
  feature; it does not replace XGBoost or TreeSHAP.
- One query clean-up and storage path. Queries from the app's own
  read-only telemetry connectors live in the vault; unseen queries over
  MCP are answered and not stored as site telemetry (owner decision 4).
- Spam, bot, and link-manipulation methods live in
  `spamcerebro-spam-detector.md`, not here.
- RankCerebro is evidence for the console and a ranking feature. It
  never blocks a link, never writes content, and never publishes.

## Clean-room implementation notes

- The only outside input to the original idea was the public, general
  idea that search queries and pages can be matched through learned
  meaning vectors (plus the public facts in "Public record" above).
  No design, code, text, or data of any search engine's RankBrain
  system was used; none has been published.
- Every method above is described in our own words. No paper, patent,
  or blog code, formulas, tables, or sentences are copied. The source
  list names the primary paper or patent for each family; the adopting
  spec re-verifies each primary source before building and marks
  unverified items `proposed`.
- Styled as "modelled on" or "inspired by" a public method. Never
  claim that Google or another search engine uses a patent, and never
  claim RankCerebro matches RankBrain.
- Active patents in the register above are background only, with a
  design-around written in the last column. If a spec later wants a
  method that may touch an active patent, it needs the owner's written
  decision and a fresh design-around before code.
- The confidential part that remains ours: our own feature list,
  weights, training data handling, tests, and code, written from
  scratch in Rust with Candle on the CPU.

## Owner decisions (2026-12-15)

The owner answered the open questions in chat. They steer the spec
that adopts this idea; every number stays with that spec (spec 06,
with specs 03 and 04 citing it), not with this note. The owner also
asked for the full method catalog above to be recorded here.

1. Model: **its own model**, not a third head on the MLP pair scorer.
   It can be tuned and retrained on its own. The cost is two models to
   pin, train, benchmark, and explain instead of one.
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

## Cost and limits

- **Little data per site.** A large search engine learns from billions
  of searches; one site has thousands. RankCerebro starts from a
  generic pre-trained setup or small head and learns the site over
  time. This is proposed to follow the pair scorer's cold-start
  decision; the owner has not answered it for RankCerebro yet, so it
  is listed as still open.
- **Position bias.** Clicks depend on where a page ranked, not only on
  how good it is. A page in position 1 gets clicks it may not deserve.
  Training must correct for this using the aggregate telemetry we
  really have, and must state when it cannot fully correct it.
- **Bounded work.** It scores only query and page pairs that retrieval
  already found (top neighbours by embedding search), so the pair
  count is fixed before allocation. No unbounded loop.
- **Privacy.** Search queries can contain personal details. Queries
  are stored in the vault, never logged in full, and redacted like all
  other logs (CLAUDE.md section 12). MCP queries are not stored.
- **Drift.** When the embedding model changes, RankCerebro is
  retrained; its file records the embedding model it was trained on
  and refuses to load against another.

## Still open for the adopting spec

- The cold-start approach, which generic model to start from with its
  pin and its licence (checked by the adopting spec), and how
  the Rust training job is shaped (the owner decided on 2026-12-15
  that all training is Rust, with Candle, and Python stays banned).
- The most queries per MCP call, the longest query in bytes, and the
  refusal error when a call goes over either limit (spec 08 owns the
  tool).
- The click and impression weights, the exact position-bias method,
  and how the aggregate telemetry limit is reported in the console.
- The size of the MLP head, the candidate-pair limit, the top-k
  cascade size, the calibration method, the embedding-neighbour
  expansion threshold, and the retraining rhythm.
- Whether the console shows "best page for this query" as its own
  screen or as evidence in the cannibalization and gap views.
- Whether RC-08 (embedding query expansion) and RC-09 (pseudo-
  relevance feedback) enter the first spec or stay proposed.

## Spec hand-off: what the adopting specs must write

The owner asked that these ideas be specced out for clean-room work.
The formal specs 01 to 05 are not written yet and repo rule 10.2 says
one spec at a time, so this note is the complete design brief. The
adopting spec copies these requirements into its own numbered
requirements and tests; no number or requirement ID is owned here.

### Ownership map (one owner per value or method)

| Area | Owning spec | What it owns |
|---|---|---|
| Connector data and privacy | 02 | GSC and Bing Webmaster fields, retention, redaction, no new connector |
| Embeddings and retrieval | 03 | Qwen model, pin, `halfvec` index, candidate retrieval, top-neighbour rules, shared reranker |
| Evidence and product jobs | 04 | How RankCerebro evidence appears in cannibalization, gaps, link targets, and anchors; never a gate |
| Model and evaluation | 06 | MLP head shape, features, training, calibration, weights, position-bias method, metrics, shadow mode, retraining, cold start |
| Console and MCP | 08 | Screen or evidence placement, read-only unseen-query tool, call limits, refusal errors, unstored queries |

### Requirement checklist for the adopting spec

1. Input contract: query text, page identity, page embedding, query
   embedding, aggregate clicks, impressions, CTR, average position,
   date, country, device; missing fields carry an explicit "missing"
   state, never a zero.
2. One embedding model and one vector index, reused from spec 03; the
   model file records embedding model name, version, pin, and training
   snapshot and refuses a mismatch.
3. Candidate pairs are bounded before allocation; no unbounded loop,
   no panic, no fallback to Go or another runtime, no allocation in the
   hot loop (CLAUDE.md sections 4 and 4.1).
4. RankCerebro is its own model file, separate from the page-page MLP
   pair scorer and from XGBoost; its score is one XGBoost feature and
   its TreeSHAP share is shown.
5. Training uses clicks and impressions with a documented position
   correction; the spec states the aggregate-data limitation and never
   claims unbiasedness it cannot prove.
6. Calibration metadata ships with the model; a stale calibration
   refuses to load.
7. Queries are vault data: full query text never appears in logs,
   metrics, or error messages; MCP queries are not stored.
8. An unseen-query MCP call is read-only and bounded; over-limit calls
   fail with a plain error naming the limit.
9. Evidence is never a gate; human approval of every link and article
   is unchanged.
10. Offline evaluation uses time-split data and named metrics (NDCG,
    MRR, MAP, recall at k); no claim of an online search A/B test.
11. Dark launch: the score is computed and recorded in shadow mode
    before the console shows it.
12. Tests: unit tests with synthetic fixtures and no real domains;
    golden test for model/embedding pin mismatch; calibration test;
    empty/zero/missing telemetry tests; bounded-pair refusal test;
    deterministic repeat-score test; privacy redaction test; MCP limit
    tests.
13. Clean-room check: every method cites its primary paper or patent
    record, no copied code or text, active-patent design-around
    recorded, `clean-room-ip-review` passes before code lands.

### Edge cases the spec must cover

- Empty, one-word, very long, Unicode, or mixed-script query.
- Query with no page in the corpus above the neighbour threshold.
- Page with zero impressions or zero clicks; missing average position;
  GSC and Bing disagreeing for the same query-page pair.
- A single-page site; a site with thousands of pages; a huge candidate
  set hitting the pair cap.
- Brand/navigational queries where the home page is correct, and
  informational long-tail queries.
- Repeated identical query in one batch; duplicate pages; pages added
  or deleted between training and serving.
- Embedding model upgraded, pin changed, model file corrupt, or
  calibration file missing.
- Retention deletes old telemetry; retraining before and after the
  delete gives a recorded, explainable state.
- MCP call over query count or byte limit; MCP call with invalid input.
- Position 1 clicks that are mostly position bias; an accidental high
  click count from a bot or refresh loop (hand the spam decision to
  SpamCerebro, do not hide it here).

### BDD scenarios to copy into the spec

**BDD-RC-1: unseen query finds the right guide.**
Given a site with an "over-proofing" guide and a query "why does my
sourdough go flat" that has no exact word match,
When RankCerebro scores the site's candidate pages,
Then the guide is ranked highly, the score is recorded as evidence,
and no link or article is published or changed.

**BDD-RC-2: unseen query over MCP is not stored.**
Given Claude sends a new query over the read-only MCP tool,
When the engine returns page scores,
Then the response carries the scores and evidence, no full query is
written to logs, and the query is not stored as site telemetry.

**BDD-RC-3: embedding change is refused until retrained.**
Given a RankCerebro model file trained on embedding model version A,
When the engine loads it with embedding model version B,
Then loading fails with a plain error naming both versions, and no
silent fallback score is produced.

**BDD-RC-4: zero-click impressions still count.**
Given a query-page row with impressions above zero, average position,
and zero clicks,
When training prepares the row,
Then the impression is used as a training signal with the documented
position correction and is not silently dropped.
