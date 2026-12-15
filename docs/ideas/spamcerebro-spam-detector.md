# Idea: SpamCerebro, a learned spam-risk detector for one site

Status: Idea only. Not approved, not in any spec. Owner request in
chat, 2026-12-15 ("for spam stuff add all those to SpamCerebro", then
"spec all things out so that they can be done with clean room
implementations"). No scope, model, or threshold decisions have been
recorded from the owner yet; items marked proposed below need the
owner's yes. Every number here belongs to the spec that adopts it
(spec 04 for methods, evidence, and policy; spec 06 for learned models;
specs 02, 03, and 08 own their areas); this note owns none.

## What it is

SpamCerebro is our own engine part that estimates how much a page, a
link pattern, or a site pattern looks like search spam or ranking
manipulation. It is modelled on general public spam-detection methods.
It uses only the site's own stored content, internal link graph, and
allowed telemetry. It is not a copy of any search engine's spam
system, and the name is ours.

Public reports describe a search engine's AI spam-prevention platform
called SpamBrain, launched in 2018. Google has described it as a
platform for many abuse types. Its design was never published.
SpamCerebro takes only the general, public idea: several learned
checks share features and watch different kinds of abuse. We never
claim it matches or copies that system.

Example: a smoke-alarm system. Cheap sensors watch every room (page
features for every page). A smarter alarm checks a suspicious room
(link-ring and near-duplicate evidence). A firefighter confirms a real
fire (a human reviews the evidence). SpamCerebro is the sensors and
alarms, never the firefighter.

## Why it could help us

- **Safer link suggestions**: do not recommend a link to a page or
  cluster that shows link-farm, doorway-like, or scaled-content signs.
- **Honest cannibalization and gap evidence**: show when two pages are
  near-duplicates by copying rather than by topic, or when a page looks
  like a doorway page made for a query it does not answer.
- **Risk disclosure to the owner**: show evidence of keyword stuffing,
  hidden text, template farms, link rings, and sudden content changes
  so a human can decide.
- **One risk feature for the ranking model**: feed the XGBoost ranker
  in `mod_learn` and show its TreeSHAP share, like other evidence.
- **Guards for plugin workflows**: Claude and the human can see that a
  page is flagged as risky before writing a blueprint or approving a
  link.
- **Memory of past decisions**: learn from explicit human
  confirmations and rejections over time, without accusing anyone
  automatically.

## Public record, used only as context

These are public statements, not a design document. The adopting spec
names the exact source before using any sentence from this section.
They do not show that any search engine uses any patent listed below.

- Google Search Central blog posts "How we fought Search spam on
  Google in 2021" (2022-04-21) and "How we fought spam on Google
  Search in 2022" (2023-04-11) describe SpamBrain as an AI-based spam
  prevention system launched in 2018 and as a platform for several
  abuse types: link spam, hacked spam, gibberish spam on hosting
  platforms, and scams. The 2022 post says SpamBrain helps detect spam
  at crawling time, before indexing. Both posts report large increases
  in spam sites caught and claim more than 99% of Search visits were
  spam-free.
- Google's March 2024 core update and spam-policy post describes three
  abuse types: scaled content abuse, expired domain abuse, and site
  reputation abuse. The November 2024 update clarifies the site
  reputation abuse policy.
- We found no public paper or patent named SpamBrain. The patents in
  the register below are background only; we do not claim they are how
  SpamBrain works.

## Boundaries and non-goals

- **One site only, no web-wide crawler.** SpamCerebro reads the site's
  own data through existing connectors and stores no second copy.
  External crawling, WHOIS lookups, blacklist downloads, and cloud calls
  are out of scope.
- **No live cloaking fetch in v1.** Comparing crawler and user views
  needs multiple requests, spoofed headers, browser profiles, or an
  embedded web view. Those conflict with our read-only connector rule,
  no-embedded-web-view rule, and privacy rules. Missing cloaking data
  is reported as "not checked", never as "safe".
- **No automatic enforcement.** SpamCerebro never edits, deletes,
  publishes, or reports a page, never blocks a human decision, and
  never files a spam report. Its output is evidence, a feature, and a
  reason code for a human review queue. Any hard gate rule that spec 04
  chooses is owned by spec 04, not invented by this note.
- **No duplicate of existing checks.** Near-duplicate, SimHash, and
  embedding-duplicate detection stay with `mod_corpus` and `mod_gate`;
  cannibalization and the 12-family checks stay with `mod_gate`. We
  reuse their outputs as features and never rebuild them.
- **One link graph, one vector index, one embedding model.** Generic
  PageRank, graph diffusion, cut rank, and topic clusters belong to
  `mod_graph` (spec 03). Query-page relevance and click/position-bias
  learning belong to RankCerebro (`rankcerebro-query-page-scorer.md`)
  and spec 06. SpamCerebro adds no second graph store, vector index,
  embedding model, ranker, or click model.
- **No new runtime.** Rust hot paths under section 4; Candle on CPU or
  the existing XGBoost path; Go host only; no Python, no GPU, no cloud.
  Inside 8 GB RAM. Model files live in the vault model store and carry
  SHA-256 pins and embedding-version metadata.
- **No tenth module.** SpamCerebro lives inside the nine modules:
  evidence and policy checks in `mod_gate`, learned model pieces in
  `mod_learn`, consuming `mod_corpus`, `mod_graph`, `mod_telemetry`,
  and `mod_ledger` through ports.

## Method catalog

This catalog records every spam method found in the public research on
2026-12-15. Status labels mean:

- **adopted**: belongs in the clean-room spec hand-off below; still
  not built.
- **proposed**: keep in the record; the adopting spec and owner must
  accept it, verify its primary source and any patent, and mark it
  proposed until then.
- **reused**: already owned by another planned module; use its output
  and do not rebuild it.
- **background**: recorded so no idea is lost; not built now; the
  reason is stated.

### Content and page-level methods

- **SC-01 Standard content-spam features (adopted).** Surveys:
  Spirin and Han (2012), Castillo and Davison (2011), and the
  systematic review by Kaddoura et al. (2022); primary study: Ntoulas,
  Najork, Manasse, Fetterly (2006). The web spam taxonomy (Gyöngyi and
  Garcia-Molina, 2005) is background for naming the categories, not
  copied. Signals include keyword and phrase
  density, repeated terms, hidden or boilerplate text, title and
  heading mismatch, anchor-text statistics, and link density. Computed
  in Rust from the cleaned corpus owned by spec 03. The spec lists each
  feature and its failure mode in our own words; no text or formula is
  copied.
- **SC-02 Language-model coherence between linked pages (proposed,
  optional).** Martinez-Romo and Araujo (2009) compare the language
  models of two linked pages and use divergence as a spam signal. Our
  spec may use a standard distribution distance between page token
  distributions if it stays bounded and explains its false positives.
  Primary source and formula check belong to the adopting spec.
- **SC-03 Phrase-relation keyword-stuffing patent (background).**
  Google patent US8078629B2 detects spam by comparing the actual and
  expected number of related phrases. Not adopted; the design-around is
  to use ordinary density features from SC-01 and never build the
  patent's phrase-prediction count.
- **SC-04 Mixed-script and gibberish scoring (background; a plain
  language-identity feature is proposed).** Google patent US9465789B1
  scores spam from character-set transition counts and ratios. Not
  adopted as claimed; we do not compute that transition score. If the
  spec wants a gibberish signal, it may use a standard language
  identification confidence or rare-script share as one plain feature,
  with owner and legal review first, because the area can overlap
  active patent claims.
- **SC-05 Learned text classifiers (background, with a clean path).**
  Deep text classifiers: fastText classifier (Joulin et al., 2016),
  CNN/LSTM text models, and fine-tuned BERT (Devlin et al., 2019).
  Google patent US9147154B2 describes a deep network that embeds each
  resource feature type, applies neural layers, and outputs category
  scores including spam categories. Not adopted as claimed. The
  clean-room path is a tree ensemble on explicit features plus
  separate simple calibrated heads over the planned Qwen embeddings;
  it must not copy the claimed per-feature embedding plus deep
  multi-category network. Any neural multi-category version needs the
  owner's written decision and legal review before build.
- **SC-06 URL-only spam models (background, not v1).** Microsoft
  patent US11829423B2, URLNet (Le et al., 2018), and the malicious URL
  survey (Sahoo, Liu, Hoi, 2017). Not v1: we do not crawl external
  URLs or fetch domain reputation. If added later, it uses standard
  lexical URL features in the existing tree model, not the claimed URL
  sequence network, and never a cloud lookup.
- **SC-07 Page structure and media features (background, not v1).**
  Pinterest application US20240020476A1 scores linked page text,
  keyword, media, and DOM tag-path features. Not v1 because the app
  cannot crawl arbitrary linked pages. Own-site DOM text features from
  the corpus parser may be used only if spec 03 exposes them and the
  claimed combination is avoided.
- **SC-08 Large-scale rule learner (background).** Google patent
  US8364618B1 builds a spam model from features and candidate rules
  with learned weights. Not adopted; our path is the existing XGBoost
  classifier stack, not the claimed rule generation.
- **SC-09 Context-processed and listing-spam patents (background).**
  Google patents US8452746B2 (spam in context-processed search),
  US8332415B1, US8738557B1, and US8909591B1 (business listing spam).
  Not applicable to the app: no programmable search verticals and no
  local business listing feed.

### Link and graph methods

- **SC-10 Trust and spam propagation ideas (adopted ideas, bounded).**
  TrustRank (Gyöngyi, Garcia-Molina, Pedersen, 2004), SpamRank
  (Benczúr et al., 2005), Anti-TrustRank with site-level seeds (2020; citation to be found by the adopting spec),
  and link-statistics classifiers (Castillo et al., 2007; Becchetti et
  al., 2008). Generic PageRank and the compressed sparse row layout
  stay with `mod_graph`. Spam-seeded propagation is abuse-specific and
  would share that same Rust graph crate, with fixed loop bounds and no
  allocation in the hot loop. Seeds need explicit human labels or
  high-precision rules, and the spec states the cost and failure mode.
- **SC-11 Link-farm graph algorithms (proposed).** Large-scale study
  using strongly connected components, maximal cliques, and minimum
  cuts (AIRWeb 2007; authors and title to be found by the adopting spec); link-farm seed expansion (Wu and Davison, 2005);
  spam link generator prediction with online learning (Chung, Toyoda,
  Kitsuregawa, 2010). For one site, clique enumeration must have a hard
  size cap and fixed work bound; no unbounded loops (section 4.1).
  Online learning needs labels and drift checks; spec 04 and spec 06
  decide whether it enters the first version.
- **SC-12 Graph regularization and smooth classification (background,
  not adopted v1).** Zhou, Burges, Tao (2007); Abernethy, Chapelle,
  Castillo (2008 and 2010); Microsoft patents US7941391B2 and
  US8494998B2 describe a smooth classifier on a directed graph. Not
  adopted because the patent claims and cost are risky. Design-around:
  local graph features with a tree ensemble; do not compute the claimed
  random-walk stationary probabilities and smooth classification
  function. Any later graph propagation needs owner and legal review.
- **SC-13 PageRank-derivative inflation detector (background, not
  adopted).** Google patent US7953763B2 compares a derivative of the
  importance function across a coupling factor; a public record shows
  it expired on 2024-11-17, to verify. Not adopted; design-around avoids
  any derivative of PageRank and uses ordinary degree ratios, anchor
  diversity, and reciprocal-link ratios instead.
- **SC-14 Affiliation and site grouping (background, not applicable).**
  Google patent US8825645B1 groups affiliated documents by link graph,
  traffic patterns, hostnames, or IP addresses. We have no traffic or
  IP graph; topic clusters from `mod_graph` are reused instead, and no
  second clustering is built.
- **SC-15 Graph neural networks (proposed, future).** Graph neural
  network for web spam (Scarselli et al., 2013); fraud-graph methods
  CARE-GNN (Dou et al., 2020), GraphConsis (Liu et al., 2020), PC-GNN
  (Liu et al., 2021), SEINE (Chowdhury et al., 2022), and a multi-view
  GNN web-spam model (2026; citation to be found by the adopting spec). Useful ideas for camouflage, class
  imbalance, and edge types. Not v1: one site's graph is small, labels
  are scarce, and a GNN adds cost without proof. If adopted later, it
  runs in Rust/Candle only and spec 06 owns its evaluation.
- **SC-16 Reuse of graph evidence (reused).** Degree, PageRank
  percentile, anchor diversity, reciprocal links, orphan pages, topic
  clusters, diffusion, and cut rank are consumed from `mod_graph`
  through its port. SpamCerebro does not own or duplicate their values.

### Cloaking and deception methods

- **SC-17 Cloaking detection (background, not v1).** Semantic cloaking
  (Wu and Davison, 2006), double-funnel redirection analysis (Wang,
  Ma, Niu, Chen, 2007), Microsoft patents US7873635B2 and US8972401B2
  (Search Ranger and cloaking), Microsoft US8745736B2 (testing from
  several apparent network sources), Meta US10616274B1 and
  US10616255B1 (redirect logs and semantic content comparison), and
  Palo Alto Networks US11444977B2 (multi-profile recrawling). All need
  requests with different agents, browser profiles, IP views, or
  stored snapshots we do not have. Not built; a later connector or
  user-supplied evidence needs spec 02/04 and owner approval.
- **SC-18 Redirect and ad-funnel analysis (background, not
  applicable).** Double-funnel study (Wang et al., 2007) needs an
  external crawl of spam ads and redirection domains. Out of scope.

### Behaviour and telemetry methods

- **SC-19 User-behaviour spam detection (background, not adopted).**
  Access-log and click behaviour analysis (Ru and Wu, 2008) and
  social/review spam surveys. The app has no per-user clickstream or
  access logs, only aggregate telemetry from read-only connectors;
  privacy rules forbid collecting more. RankCerebro owns click and
  position-bias relevance models. Do not duplicate them here.
- **SC-20 Aggregate telemetry anomalies (proposed, optional).** Derived
  aggregates from `mod_telemetry` such as sudden impression, CTR, or
  average-position shift, or odd query mix. Supporting evidence only,
  never proof. Uses no user-level rows and no new connector; spec 02
  owns privacy and retention.

### New abuse types and policy mapping

- **SC-21 Near-duplicate and scaled-content evidence (reused).**
  Shingling (Broder, 1997), SimHash (Charikar, 2002), near-duplicate
  crawling (Manku, Jain, Das Sarma, 2007), and template detection.
  SpamCerebro must consume the existing duplicate, SimHash, and
  embedding-similarity outputs owned by `mod_corpus` and `mod_gate`;
  it does not build a second near-duplicate detector. A duplicate
  cluster is one feature for the "scaled or copied content" risk.
- **SC-22 AI-generated text detection (proposed, cautious).**
  Surveys: Yang et al. (2024) and Wu et al. (2024); shared benchmarks
  such as M4GT-Bench (2024) and RAID (2024). Detectors are unreliable
  under attacks and domain shift, and Google's 2024 policy says the
  abuse is producing content at scale to manipulate rankings, whether
  by automation, humans, or both. If enabled, it is one calibrated
  evidence feature, never a verdict and never a reason to reject a
  page on its own; requires spec 04 opt-in and no new generative model.
- **SC-23 Expired-domain abuse signals (proposed, future).** Domain
  age, ownership change, and sudden topic shift relative to history,
  as described in Google's 2024 policy. Not v1: the app has no WHOIS
  or domain-history source, and adding one would need a new connector
  and privacy review. Only user-entered or already-stored site facts
  may be used.
- **SC-24 Site-reputation abuse signals (proposed, future).** Separating
  host content from third-party or sponsored sections and spotting a
  topic or intent mismatch, as described in the 2024 policy updates.
  Needs editorial context and labels; not v1; never inferred from
  wording alone.
- **SC-25 Hacked-spam change detection (proposed, dependency).** Large
  content changes, injected links, or new scripts compared with a
  stored earlier snapshot. Only possible if the vault keeps versions
  (spec 02 retention owns that); uses standard diff and embedding-shift
  features; no external malware or safe-browsing lookup.
- **SC-26 Scam, phishing, and malicious-link detection (background,
  not v1).** Surveys and models: Sahoo et al. (2017), URLNet (Le et
  al., 2018), and recent malicious-URL surveys. Needs external crawling
  and reputation data; out of scope for the own-site first version.

### Adversarial drift, evaluation, and human review

- **SC-27 Concept-drift handling (adopted idea).** Spam shifts on
  purpose. Case-based tracking of concept drift (Delany et al., 2005),
  windowed incremental learning (Sheu et al., 2017), and robust drift
  detection under poisoning (2022; citation to be found by the adopting spec). Time-split validation, periodic
  retraining, drift monitoring, and model metadata with embedding and
  policy versions. No silent automatic adaptation.
- **SC-28 Adversarial and poisoning defense (adopted idea).** Wild
  patterns (Biggio and Roli, 2018) and the cybersecurity adversarial-ML
  survey (Rosenberg et al., 2021). Add red-team fixtures, poisoning-
  resistant validation, and human confirmation. Never self-train on
  unverified spam flags that an attacker could poison.
- **SC-29 Public benchmarks for offline validation (proposed).**
  WEBSPAM-UK2006, WEBSPAM-UK2007, and UK-2014; a 2019 machine-learning
  study on web-graph features is one example (citation to be found by
  the adopting spec). Public datasets contain
  real domains, so they are never committed to Git or copied into
  fixtures; any experiment stays local in cache or vault with
  redaction. Their web-scale distribution differs from one site, so
  they validate methods, not product accuracy.
- **SC-30 Human review and active learning (adopted).** Evidence goes
  to a review queue; an explicit user confirmation is the only label
  used for retraining. Uncertainty sampling is bounded. The user can
  dispute a flag and the reason is recorded. Never auto-accuse.

### Patent background register (not adopted)

These public patent records were seen on Google Patents on 2026-12-15.
They are background only; we do not claim Google or any vendor uses
them in SpamBrain or any product. The adopting spec re-checks owner,
status, expiry, and licence with counsel before any overlapping method
is built.

| Patent | Owner | Public subject | Our decision and design-around |
|---|---|---|---|
| US9147154B2 | Google | Deep network classifies resource features into spam categories | Background only. Use a tree ensemble on explicit features plus separate simple calibrated heads; do not build the claimed per-feature embedding plus deep multi-category network without owner and legal review. |
| US8364618B1 | Google | Large-scale spam model from features, rules, and weights | Background only. Existing XGBoost path, no rule generation as claimed. |
| US8078629B2 | Google | Spam document detected by phrase-relation count | Background only. No phrase-prediction count; ordinary density features only. |
| US9465789B1 | Google | Spam score from character-set transition count or ratio | Background only. No transition-count score; optional plain language-identity feature with review. |
| US8452746B2 | Google | Spam in context-processed search results | Background only; not applicable. |
| US8332415B1, US8738557B1, US8909591B1 | Google | Business-listing spam from trusted and untrusted source statistics | Background only; not applicable (no listing feed). |
| US7953763B2 | Google | Link-spam detection using derivative of importance | Background only. Record shows expired 2024-11-17, to verify; no derivative of PageRank anyway. |
| US8825645B1 | Google | Affiliated documents from link graph, traffic, hostname, or IP | Background only. No IP or traffic graph; reuse `mod_graph` clusters only. |
| US7941391B2, US8494998B2 | Microsoft | Link spam via smooth classification on a directed graph | Background only. No random-walk smooth classification; local graph features in a tree ensemble. One record shows fee-related expiry; verify. |
| US11829423B2 | Microsoft | URL-only spam prediction from a token sequence | Background only. No URL sequence neural model in v1. |
| US8972401B2, US7873635B2 | Microsoft | Search Ranger and click-through cloaking detection | Background only. No multi-agent or scripted fetch in v1. |
| US8745736B2 | Microsoft | Cloaking detection across apparent network sources | Background only. Not built. |
| US11444977B2 | Palo Alto Networks | Recrawling with multiple browser profiles | Background only. Not built. |
| US10616274B1, US10616255B1 | Meta | Cloaking detection from redirect logs or semantic content comparison | Background only. Not built. |
| US20240020476A1 | Pinterest (application) | Linked spam content from text, media, and DOM features | Background only. No external page crawl in v1. |

## Boundaries and no-duplication rules

- **No tenth module.** SpamCerebro is a set of abuse-specific methods
  and models inside existing modules. It has no new database schema and
  no cross-schema join.
- **Reused data and features**: corpus text and tokens, embeddings,
  vector search, near-duplicate/SimHash clusters (`mod_corpus`);
  duplicate, cannibalization, and 12-family outputs (`mod_gate`);
  PageRank, diffusion, cut rank, clusters (`mod_graph`); aggregate
  query metrics (`mod_telemetry`); explicit human decisions and
  published inventory (`mod_ledger`). Copying their computation would
  create two owners for one value.
- **One ranking model**: XGBoost and TreeSHAP in `mod_learn` (spec 06).
  SpamCerebro's risk scores can be features; SpamCerebro does not
  replace or duplicate the ranker.
- **One relevance model**: RankCerebro owns query-page learning and
  click position correction. SpamCerebro has no direct dependency on
  RankCerebro and does not model relevance.
- **Advisory by default**: evidence and risk reason codes only. A
  human approves every link and every article. Any hard gate rule is
  spec 04's separate decision and must cite its own requirement and
  test.

## Clean-room implementation notes

- The only outside inputs are public descriptions of a search engine's
  spam-prevention platform and the general published methods named
  above. No design, code, text, or data of SpamBrain or any vendor's
  system was used; none has been published.
- Every method is described in our own words. No paper, patent, blog,
  or dataset code, formula, table, or sentence is copied. The adopting
  spec records the primary source for each method, verifies it, checks
  the licence, and marks anything unverified `proposed`.
- We write "modelled on" or "inspired by". We never claim Google or
  any vendor uses a patent, and never claim SpamCerebro matches
  SpamBrain.
- Active patents in the register are background only, each with a
  design-around. If a spec later wants a method that may touch an
  active patent, it needs the owner's written decision, a fresh
  design-around, and legal review before code.
- Public spam datasets with real domains never enter Git. Tests use
  synthetic data with placeholders such as `{SITE_DOMAIN}` and
  `{FORUM_ROOT}`.
- The confidential part that remains ours: our own feature list,
  weights, labels, thresholds, tests, and code, written from scratch in
  Rust with Candle or the existing XGBoost path.

## Where it would live

- **Rust hot paths** (`engine_rust/`): feature extraction for spam
  signals, any bounded link-graph abuse checks, and model inference
  under the section 4.1 safety profile. No Go hot path, no fallback.
- **Go host**: orchestration and ports in `mod_gate` (evidence and
  policy checks), `mod_learn` (training/evaluation features), with
  reads through `mod_corpus`, `mod_graph`, `mod_telemetry`, and
  `mod_ledger`. No tenth module and no new schema.
- **Models**: small trained files in the vault model store, SHA-256
  pinned, carrying embedding model/version, calibration, feature list,
  policy version, and training snapshot. Missing or mismatched files
  fail closed with a plain error; no silent fallback.
- **Console**: per-page and site risk evidence with reason codes,
  plain-English tooltips naming the source method, and a review queue
  (spec 08 owns the screen).

## Cost and limits

- **Few labels and class imbalance.** One site has few confirmed spam
  examples. A naive classifier learns "not spam" for almost everything.
  The spec must define label sources, class weighting, calibration,
  and a precision-first evaluation. Start with transparent features
  and human confirmation; a generic pre-trained model needs a checked
  pin and licence.
- **False positives hurt trust.** Calling a legitimate page spam is a
  real harm. Show evidence, not an accusation. Let the user dispute a
  flag and record the outcome. Example: a smoke alarm can be set off by
  burnt toast; you check before calling the fire brigade.
- **Missing data is stated, not guessed.** If content snapshots or
  cloaking variants are absent, the result says "not checked", never
  "clean".
- **Bounded work.** Feature count per page is fixed; graph checks have
  hard caps and fixed loop bounds; no unbounded clique search; no
  allocation in the hot loop; deterministic tie-breaking and sum
  order; typed errors, no panic, no unwinding across FFI.
- **Privacy.** Content, queries, and labels live in the vault. Full
  text never appears in logs, metrics, or error messages; redaction
  follows CLAUDE.md section 12. No external calls.
- **Drift and policy change.** When the embedding model or the risk
  categories change, retrain and re-validate; model files record the
  embedding model and policy version and refuse to load on mismatch.
  A category rename must not silently change history.

## Open questions for the owner and adopting specs

- The first category set and its exact names, and how each maps to the
  existing 12-family checks and the duplicate/cannibalization checks
  without owning them twice.
- Which data sources are allowed in v1 (own site only is proposed) and
  whether user-supplied domain history or stored page snapshots are
  ever added.
- Model family, size, cold start, training stack (Rust/Candle versus
  the existing XGBoost trainer), and whether there is one multi-label
  model or several binary calibrated heads.
- Whether any risk evidence can block a link suggestion, or whether it
  stays advisory and only a feature/evidence item (advisory proposed).
- Label source, cold-start approach with a pin and licence, class
  weights, calibration method, thresholds, precision target, and
  retraining rhythm.
- Console placement, wording, dispute flow, and label retention.
- Whether optional methods (SC-02 coherence, SC-20 telemetry anomaly,
  SC-22 AI-text detection, SC-25 hacked-change detection, SC-15 GNNs)
  enter the first spec or stay proposed.

## Spec hand-off: what the adopting specs must write

The owner asked that these ideas be specced out for clean-room work.
Formal specs 01 to 05 are not written yet and repo rule 10.2 says one
spec at a time, so this note is the complete design brief. The
adopting spec copies these requirements into its own numbered
requirements and tests; no number or requirement ID is owned here.

### Ownership map (one owner per value or method)

| Area | Owning spec | What it owns |
|---|---|---|
| Connectors, telemetry fields, retention, privacy | 02 | What may be read, how long it stays, redaction, no new crawl, no WHOIS or cloud |
| Corpus, embeddings, vector index, duplicate/SimHash outputs | 03 | Cleaned text, DOM features exposed by the parser, Qwen embedding, vector search, near-duplicate clusters |
| Graph metrics and clusters | 03 (with `mod_graph`) | PageRank, diffusion, cut rank, reciprocal links, anchors, topic clusters; one graph store |
| Gates, 12-family checks, evidence, policy, category list | 04 | What risk evidence means, whether any gate rule exists, console review wording, action boundaries |
| Learned models, training, calibration, evaluation, shadow mode | 06 | Model shape, features, labels, class weighting, thresholds, drift, TreeSHAP share, retraining |
| Console and MCP | 08 | Risk evidence view, tooltips, dispute flow, read-only tool exposure; no write tool |

### Requirement checklist for the adopting spec

1. Categories are written in plain English with examples and mapped
   one-to-one to existing checks where overlap exists; no duplicate
   owner for duplicate, cannibalization, or 12-family values.
2. Every input feature names its owning module, type, missing-data
   state, and privacy class; a missing field never becomes zero or
   "clean".
3. Reuse, never rebuild: duplicate/SimHash/embedding clusters from
   `mod_corpus` and `mod_gate`, graph metrics from `mod_graph`,
   embeddings from spec 03, telemetry from spec 02, human decisions
   from `mod_ledger`.
4. Models are separate files in the vault model store with SHA-256
   pins, embedding model/version, feature list, calibration, policy
   version, and training snapshot; a mismatch fails closed with a
   plain error naming both versions.
5. Training and serving use Rust/Candle or the existing XGBoost path;
   no Python, no new runtime, no cloud, no fallback, inside 8 GB RAM;
   model training and feature extraction are hot paths in Rust where
   they run per page or per query.
6. Scores are calibrated per category, with reason codes and evidence
   references. If tree models are used, the TreeSHAP share is shown in
   the console. Scores are evidence, never an automatic accusation.
7. Advisory by default: no edit, delete, publish, report, or block of
   a human decision. Any hard rule is spec 04's own requirement with
   its own test, and a human can review it.
8. Labels come only from explicit human confirmation. Never self-train
   on unconfirmed flags; guard against label poisoning; bounded active
   learning; disputes are recorded and can correct the label.
9. Privacy: content and queries stay in the vault; full text never in
   logs, metrics, or errors; redaction follows CLAUDE.md section 12;
   tests use synthetic placeholders, never real domains; public
   benchmark datasets stay out of Git.
10. Bounded resources: fixed feature count per page; graph algorithms
    have hard caps and fixed loop bounds; no unbounded loops or
    recursion; no allocation in the hot loop; deterministic repeat
    scores; typed errors, no panic, no FFI unwind.
11. Evaluation is time-split and precision-first, with per-category
    metrics, calibration checks, review-cost estimates, adversarial
    fixtures (obfuscated text, link rings, near-duplicate farms), and a
    legitimate keyword-rich page as a false-positive control. Never
    claim accuracy equal to any search engine.
12. Drift: model state shown in the console; retraining schedule and
    policy-version change are explicit; old scores keep their policy
    and model version; no silent switch.
13. Missing data is visible: cloaking, snapshots, domain history, and
    telemetry each show "not checked" when their source is absent.
14. Clean-room check: each method cites its primary paper or patent
    record; unverified items marked `proposed`; active patents have a
    written design-around; owner approval before any overlapping
    method; `clean-room-ip-review` passes before code lands.

### Edge cases the spec must cover

- Empty, very short, very long, or non-Latin/mixed-script page.
- Legitimate keyword-rich buying guide or glossary (must not be
  blocked; evidence only, human decides).
- Page with template boilerplate shared by every page; single-page
  site; huge site; page count at the cap.
- Site with no links, only orphans, or a link graph too small for
  propagation.
- Forum threads with user-generated spam versus editorial pages.
- Admin, private, draft, or noindex pages included or excluded by a
  clear rule; deleted or redirected pages.
- Duplicate cluster shared across locales; near-duplicate output
  missing or stale.
- Zero labels; very few spam labels; contradictory human labels;
  label deleted by retention; model file missing, corrupt, or trained
  on another embedding version.
- Connector down; telemetry empty; snapshots absent; content changed
  since the snapshot; policy category renamed or removed.
- User disputes a risk flag; flag reason no longer applies after page
  edit; attacker poisons feedback or hides links.
- MCP/console read-only surface cannot mutate state; no write path.

### BDD scenarios to copy into the spec

**BDD-SC-1: a keyword-rich legitimate page is evidence, not a block.**
Given a page with repeated query terms but useful content,
When SpamCerebro scores it,
Then it shows a content-risk score with reason codes and evidence, no
link or article is blocked automatically, and a human decides.

**BDD-SC-2: duplicate evidence is reused, not rebuilt.**
Given `mod_corpus` already owns a near-duplicate cluster for two pages,
When SpamCerebro scores scaled-content risk,
Then it reads that cluster and similarity value as a feature, no second
near-duplicate computation runs, and the console names the source.

**BDD-SC-3: missing cloaking data is "not checked", not "safe".**
Given no stored crawler-versus-user variants exist for a page,
When SpamCerebro builds its evidence,
Then the cloaking item says "not checked", no external or spoofed fetch
is attempted, and the page is not described as clean.

**BDD-SC-4: embedding change refuses the model until retrained.**
Given a SpamCerebro model trained on embedding model version A,
When the engine loads it with embedding model version B,
Then loading fails with a plain error naming both versions and no
silent fallback score is produced.

**BDD-SC-5: only confirmed labels train the next model.**
Given a user disputes a risk flag and marks the page as ordinary,
When the next training snapshot is built,
Then only explicitly confirmed labels are used and the disputed flag is
not treated as spam evidence on its own.
