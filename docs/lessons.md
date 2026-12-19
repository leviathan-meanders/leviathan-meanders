# Lesson log

Read this before work. Each entry: date, symptom, cause, fix, lesson,
and the test that catches it again. One short entry per lesson. No
private names, domains, tokens, or user data.

## L-001: A rule promised a mechanism that did not exist

- Date: 2026-12-10.
- Symptom: the rulebook said reviewers' test runs "wait in a queue on
  the build host". 9 of 12 reviewers failed the change: no queue
  existed, and the watchdog would have restarted a waiting reviewer.
- Cause: the rule was written before the mechanism, and nothing
  marked it as planned.
- Fix: reviewers only read and run no tests (ADR-0018). Every rule
  that names an unbuilt check says "planned" and names its step.
- Lesson: never write a rule as if it is enforced until the code that
  enforces it exists. Write "planned" and the Baby Step.
- Test: spec 00 TC-51 and TC-137; the review brief asks every
  reviewer to fail any claim that something is built when it is not.
- Repeated: 2026-12-10, in the first review of the ADR-0018 change. The
  rulebook listed the domain-skill check as if built, and a ROADMAP
  [x] item claimed planned checks were done. Escalated: every line
  that names an unbuilt check now carries "planned" and its Baby Step,
  and the author searches for unmarked claims before each review
  (L-004).
- Repeated again: 2026-12-10, second review: the release gate read an
  unsigned "review report" no rule stored, and the `misra-safety-rules`
  review was named although that skill never ran as a reviewer. Fixed
  by moving every verdict into the signed receipt (planned, 4b) and a
  named `misra-safety-rules/review` record.
  Escalated: a gate or release rule names the signed record it reads,
  and that record is in the receipt list (spec 00 §3.3).
- Repeated a third time: 2026-12-10, fourth review: rulebook 4.2 named
  the MISRA profile and map as if they existed. Fixed by marking 4.2
  planned, like 4.1.
  Escalated again: before each review the author searches every changed
  line for a file, tool, or check named in the present tense, confirms
  each one exists in the tree, and marks every other one "planned"
  with its Baby Step.
- Repeated a fourth time: 2026-12-10, sixth review: the older-commit
  reopen rule (E-88) was written as if the nightly workflow already did
  it. Fixed by marking it planned with a by-hand rule until then.
  Escalated: a rule about a step that a workflow or script performs
  names that workflow or script and is checked against it before it
  is written in the present tense; otherwise it says planned, with its
  Baby Step and the by-hand rule until then.
- Repeated a fifth time: 2026-12-11, heavy-scope delta review: spec 00
  §3.9.1 said the benchmark guard compares with the last green heavy
  run as if built, while the workflow compared with the parent and
  §3.11 said the last-green comparison was planned; REQ-00-115 and
  E-78 kept the same claim. Fixed: §3.9.1 says the parent comparison is
  built; REQ-00-115 marks both the last-green and last-release
  comparisons planned, and E-78 marks the last-green one (4b;
  TC-146). Escalated: when a feature's
  status is corrected, the author greps every REQ, E, TC, and rulebook
  line that names it, not only the changed line and not only the words
  "planned" or "when built".
- Repeated a sixth time: 2026-12-17, see `L-078` (`F79` / `B35`):
  uncommitted files were marked `[x]` or cited as existing in
  `ROADMAP.md`, the rulebooks, and ADRs. Escalated: cross-check every
  `[x]` item and file or ADR citation against `git ls-files` before
  staging, and keep the `unfinished-work-review` and
  `tech-debt-review` canaries hard-blocking any unbacked claim.

## L-002: A test command ran on the PC through a hook

- Date: 2026-12-10.
- Symptom: a push ran the full test suite on the developer PC while
  the owner rule then said no tests on the PC.
- Cause: the pre-push hook called the Tier 2 script directly, and no
  check looked at where a hook runs.
- Fix: the owner rule was revised (ADR-0018): fast tests may run on
  the PC; heavy runs never do. The four heavy scripts refuse on a
  developer PC outside GitHub Actions; the general check for future
  scripts is planned (4b).
- Lesson: when a rule says where something runs, check every caller
  (hooks, scripts, workflows), not only the command typed by hand.
- Test: spec 00 TC-134 (the four scripts refuse now; future scripts
  4b).

## L-003: A tool was assumed to check a standard it does not check

- Date: 2026-12-10.
- Symptom: the first draft of ADR-0018 said `clang-tidy` checks MISRA
  C++:2023. Upstream `clang-tidy` has no MISRA rule set.
- Cause: a tool's ability was assumed, not checked against its
  documentation.
- Fix: a pinned `clang-tidy` profile with each check mapped to the
  MISRA rule it covers, plus `misra-safety-rules` run as an independent reviewer for
  the rest (spec 00 §3.4, §3.5.2).
- Lesson: before a rule names a tool, confirm from the tool's own
  documentation that it does the job.
- Test: spec 00 TC-128 and BDD-27.
- Repeated: 2026-12-10, second and third reviews of the ADR-0018 change:
  Kani was assumed to check every hot path (it cannot analyse inline
  assembly, threads, or many SIMD intrinsics); Lean was assumed to
  re-check Rust (it never reads Rust); and a `cargo audit fetch`
  command was named that cargo-audit does not have. Escalated: every
  tool command or ability a rule names is confirmed against the pinned
  version's own documentation when its check is built, and the spec
  says so next to the command (§3.1).
- Repeated: 2026-12-10, sixth review: the spec said `git read-tree`
  runs no Git hook; it runs `post-index-change`. A reviewer proved it
  in a scratch repository. Escalated: a claim about what a tool does or
  does not run is tested in a scratch repository, or written as
  "planned, confirmed when built", before it enters a rule.

## L-004: A rule change left old wording in other files

- Date: 2026-12-10.
- Symptom: after ADR-0018 removed the red-`main` freeze, the README,
  the hard-block matrix, the spec plan, ROADMAP, and the performance
  doc still described it. Reviewers found it twice.
- Cause: only the files named in the plan were edited; nobody
  searched the whole tree for the old words.
- Fix: every stale line was rewritten.
- Lesson: when a rule changes, search every tracked Markdown file for
  its old key words (for example "freeze", "every push", "build
  host") before the review, and fix each hit or confirm it is history.
- Test: the reviewer brief asks every reviewer for old-model wording.
- Repeated outside Git: 2026-12-10, seventh review: the owner's local
  PC guard still blocks unit tests, against ADR-0018, so Tier 2 could
  not run before the review. Claude may not edit its own safety hook;
  the owner edits it. Escalated: when a rule changes, the author also
  lists local tools and hooks outside Git that enforce the old rule
  and tells the owner which ones need an edit.
- Repeated: 2026-12-10, fourth and fifth reviews: the spec's "Heavy on
  the PC" row and E-76 kept the old CUDA exception, and ADR-0009 kept
  its green-run close rule after ADR-0018 dropped it. Escalated: every
  fix lists its sibling places (each spec section, TC, E, BDD, REQ,
  ADR, and rulebook line that names the same step) and edits or
  confirms each one before the review (L-008).
- Repeated: 2026-12-10, eighth and ninth reviews: when the Lean,
  Kani, clang, and cargo tools joined, spec 00 §3.11 kept its old
  "uses only" tool list; the round-eight fix then made it fail closed
  without naming the awk, grep, and diff the gate already calls, or
  pinning the cargo tools it allowed. Fixed: §3.11 cites the section 7
  tool list and the Build pins row, which now pins the cargo tools and
  the CUDA toolkit (REQ-00-088, TC-92). Escalated: when a tool joins,
  grep every "only" or allowlist sentence and check it against the
  scripts it governs.
- Repeated: 2026-12-10, tenth review: the fail-closed tool list in
  §3.11 still missed reindeer and the GitHub-only tools, and named
  Miri as a part of the stable toolchain. Fixed: §3.11 no longer
  holds a closed list; it covers the developer PC, cites the Build
  pins row (now with reindeer and elan), and leaves the full engine
  tool list to spec 01. Escalated: the L-009 rule applies to lists of
  unbuilt tools too; a spec names the owner of such a list, not every
  item in it.
- Repeated: 2026-12-10, eleventh review: the review brief said elan
  had joined the ROADMAP pin item and ADR-0018 item 10; it had not, and
  both still held hand-kept partial tool lists. Fixed: both now point
  at the spec 00 §3.4 Build pins row. Escalated: before a review, the
  author greps the staged tree for every edit the brief claims.
- Repeated: 2026-12-10, twentieth review: the brief claimed an L-008
  entry that a text edit had silently failed to add; one combined
  match count hid the miss. Escalated: every scripted edit prints its
  own match count, and the author stops on any 0.
- Repeated: 2026-12-10, seventeenth review: "red `main`" had two
  parts in spec 00 §3.9.1 and rulebook section 14 (a failed latest
  heavy run, or an open issue), but the release gate list checked only
  the open issue. Fixed: §3.9.2, rulebook 11.3, and ADR-0018 item 5
  also require a green latest Tier 3 run on `main` (TC-160).
  Escalated: a term defined in one place is checked against every
  place that uses it, in the same edit.
- Repeated: 2026-12-10, nineteenth review: the spec, the rulebook, and
  ADR-0018 each gave a different list of failures with no repository
  cause. Fixed: spec 00 §3.9.1 holds the only list; the others cite
  it. Escalated: a list or definition lives in one place, and every
  other file cites it instead of copying it.
- Repeated: 2026-12-11, first review of the ADR-0019 change: E-96,
  the README red rule, the release gate, a ROADMAP law line, and a
  hard-block matrix note kept the old wording, and the brief claimed
  E-96 was changed when its edit matched a different line. Fixed:
  every one now cites the one green definition in spec 00 §3.9.1.
  Escalated: for a rule change the author greps each changed term
  ("nightly", "latest Tier 3 run", "red", "keeps working") across the
  whole tree, and checks each claimed row by its ID, not only by the
  phrase the edit matched.
- Repeated: 2026-12-11, second review: narrowing "items 3 and 4" in
  the two ADRs left the same phrase in the spec 00 introduction.
  Fixed: spec 00 now names item 3 and the never-stops-work part of
  item 4. Escalated: after narrowing a statement, the author greps
  the old phrase itself across the tree, not only the new one.
- Repeated: 2026-12-11, third review: E-09 was changed to "offline
  means no commit", but TC-138 still expected an offline commit to
  pass. Fixed: TC-138's third case passes the advisory check only.
  Escalated: when a rule changes what a state allows (here
  "offline"), the author greps every test row that uses that state.
- Repeated: 2026-12-11, step 1a full review: after every skill became
  mandatory, `README.md` and `docs/agent-watchdog.md` still said the
  receipt holds 18 skills. Fixed: both now say all 42, plus
  `misra-safety-rules/review` when spec 00 §3.2 asks for it.
  `.opencode/skills/documentation/SKILL.md`, `AGENTS.md`,
  `CLAUDE.md`, and `GEMINI.md` say the same and are owner-only, so
  the owner is told. Escalated: when a count changes, the author
  searches every tracked file for the old number next to the word it
  counts (for example "18 skills", "18 gate", "18 review") and lists
  the owner-only hits for the owner before the review.
- Repeated: 2026-12-11, heavy-scope pre-flight round 3 and full
  review: spec 00 §3.12 still listed per-job issues as planned after
  they were built, the manual still said every upload runs everything
  heavy (and its full-run list missed `.githooks/`, `go.sum`,
  `go.work`, `lefthook.yml`, and the E-108 refusal), and §3.9.3
  claimed a leading `-` in a folder name is refused when the code
  already makes it `./-x`. Fixed: the planned list, the manual bullet,
  and §3.9.3 and E-108 now match the code. Escalated: when a step
  builds something the spec called planned, the author greps every
  tracked Markdown file, including the rulebooks and the ADRs, for
  "planned" and "when built" next to that feature before the review.
- Repeated: 2026-12-11, heavy-scope delta review: `AGENTS.md`,
  `CLAUDE.md`, and `GEMINI.md` still said a per-job issue was planned
  (old lines 819-820) and the rulebook release rule still accepted a
  push run (old lines 717-722, key line 721). All three files are
  owner-only; the owner authorized the edit in this step. All three now
  say one issue per failed job is built and the release needs a full
  nightly or hand-started run on the exact commit. The owner's written
  yes also covered the `documentation` skill text then at
  `.opencode/skills/documentation/SKILL.md:60`, which said the receipt
  lists all 42 skills; that copy has since given way to the shared
  output section, and the owning spec for the 42-skill rule is spec
  00 §3.2.
  Escalated: the owner-only hits are listed for the owner by file and
  line before every review; an owner yes is recorded in the lesson,
  and all three copies change together.
- Repeated: 2026-12-11, full review: current rules still said "12
  reviewers" in spec 00 (four receipt lines), `README.md:157`,
  `ROADMAP.md:100`, and ADR-0018 item 8, and ADR-0018 item 5 still
  accepted a push run for a release. Fixed: 42-skill and 36-reviewer
  wording everywhere, ADR-0018 item 8 says 36, item 5 names the full
  nightly or hand-started run, and ROADMAP keeps "12 then; 36 now".
  Escalated: search both old numbers (18 and 12) and every word they
  count ("skills", "reviewers", "gate", "receipt") before each review.
- Repeated: 2026-12-11, canary round 1: the 12-to-36 sweep fixed the
  count but left "all 36 start at once" in TC-50, TC-52, E-27, BDD-13,
  REQ-00-061/062, §3.12, the watchdog, ROADMAP, and ADR-0018, and it
  left "12-reviewer" in `scripts/pin-gate.sh`. Fixed to the two-wave
  rule and 42-skill wording. Escalated: a count change also searches
  the words around it ("start at once", "at the same time", "all ...
  end"), not only the number.

## L-005: A rule relied on a step that cannot reach its target

- Date: 2026-12-10.
- Symptom: the draft said the nightly GitHub run refreshes the
  advisory database on the developer PC. A GitHub runner cannot write
  to the PC, so after 7 days every Rust commit would have been
  blocked.
- Cause: a step was named without checking which machine it runs on
  and which machine holds the file.
- Fix: the commit-time language check refreshes the PC copy itself
  when online (spec 00 §3.1, E-79, TC-138).
- Lesson: for every "X refreshes Y" rule, name the machine that runs X
  and the machine that holds Y. They must be the same, or a transfer
  must be named.
- Test: spec 00 TC-138.
- Repeated: 2026-12-10, fourth review: the release gate was told to
  read a benchmark comparison with the last release that no job
  produced. Fixed: the nightly benchmark job records it (TC-146).
  Escalated: the same check now covers "X reads Y": name the job that
  writes Y.
- Repeated: 2026-12-10, seventh and eighth reviews: the release rule
  "a skipped job is a failure" would have blocked every release, because
  the nightly `report` job is skipped on every green run; and the
  release gate left out the CI and Security workflow jobs and named no
  record for its Tier 2 result. Fixed: spec 00 §3.9.2 names the check
  jobs, exempts `report`, reads the CI and Security jobs, and names the
  CI `test` job as the Tier 2 result (TC-126). Escalated: a rule about
  jobs, files, or tools is checked against the real workflow or file
  it governs before the review.
- Repeated: 2026-12-10, eighth review: the new rule that reviewers get
  the fast-check results was not checked against the
  `adversarial-review` skill, whose input line names only the diff
  and the paths. Fixed: spec 00 §3.2 says the results are machine
  evidence, not the author's reasoning; the owner aligns the skill
  (ROADMAP). Escalated: a rule about what a reviewer gets is checked
  against every reviewer skill's input line.
- Repeated: 2026-12-10, fourteenth and fifteenth reviews: the release
  gate needed a kernel benchmark pass, but the benchmark guard runs on
  GitHub, which has no GPU; the new local rule then had no case for a
  kernel with no baseline. Fixed: spec 00 §3.5.2 compares each kernel
  with the last release, and a kernel with no baseline sets its first
  one (E-95, TC-159). Escalated: every benchmark or evidence step names
  its pass threshold, the record it compares against, and what happens
  when that record does not exist.
- Repeated: 2026-12-10, sixteenth review: the GitHub CPU benchmark
  guard, a sibling of the CUDA rule, still had no case for a missing
  baseline. Fixed: spec 00 §3.9.1 (E-96, TC-146). Escalated: an
  escalation is applied to every existing sibling in the same edit
  that adds it.
- Repeated: 2026-12-10, eighteenth review: the new rule that the
  latest Tier 3 run on `main` must pass had no case for a run still in
  progress or no run at all. Fixed: spec 00 §3.9.2 counts both as not
  passed, and the ROADMAP release item names the rule. Escalated: the
  same missing-record check is run on every rule that reads a run or a
  record, before the review.
- Repeated: 2026-12-11, first review of the ADR-0019 change: the
  freeze check was planned in the push check, but every commit
  auto-pushes, so a push-time check cannot stop a commit. Fixed: spec
  00 §3.9.1 plans it in the commit check, repeated at push (TC-102,
  TC-163). Escalated: a rule that must stop an act names the check
  that runs before that act, not after it.
- Repeated: 2026-12-11, heavy-scope pre-flight round 1: the scope
  compared each push with the commit before it, so a run GitHub
  dropped, cancelled, or that failed left its commit never tested.
  Fixed: the base is the newest passed heavy run on `main` (spec 00
  §3.9.3, E-107). Escalated: a rule that reads "the last run" names
  which run counts and what happens when it did not pass.

## L-006: Evidence was not tied to the exact tree being signed

- Date: 2026-12-10.
- Symptom: the review evidence could come from a dirty working tree,
  from an unsigned report, or from running untrusted fork or crate
  code on the key-holding PC before anyone read it; a release could
  package a commit made after the gate passed.
- Cause: each step named its evidence but not the tree it belongs to
  or when it may run.
- Fix: evidence carries the tree hash; Tier 2 for review needs a
  clean tree; verdicts live in the signed receipt; fork code and new
  crates compile only after the review; the release checks HEAD and
  the tree before and after packaging (spec 00 §3.2, §3.3, §3.9.2).
- Lesson: every piece of evidence names the exact tree it proves, and
  untrusted code is read before it runs.
- Test: spec 00 TC-137, TC-139, TC-140, TC-142, TC-143.
- Repeated: 2026-12-10, fifth review: a fork's tool configs could make
  even `cargo fmt` run its code, and an edit made and undone during
  packaging could reach the package. Fixed: a fork gets only
  `lm-gate check` from `main` before review, untrusted input gets no
  re-pin before review, and packaging builds from a fresh clone of the
  tag (TC-139, TC-143, TC-149). Escalated: "runs no untrusted code"
  is claimed only after naming every config file the command reads.
- Repeated again: 2026-12-10, fifth review: a nightly run on a commit
  older than the fix could reopen the issue the fix had closed (E-88,
  TC-148). Sixth review: `lm-gate check` built from the staged tree
  would run a new Go module's code, a fork's Git hook would run on
  checkout, and a moved tag could change what is packaged. Fixed: the
  check is built from `main`, the fork tree is placed with
  `git read-tree`, and packaging builds the recorded commit ID
  (TC-143, TC-150, TC-154).
  Escalated: superseded by the L-009 refusal below; an untrusted tree
  is now refused, not designed around.
- Superseded in part, later the same day (after the sixth review): `git read-tree` does run a hook
  (`post-index-change`), so a fork's tree is no longer placed before
  review at all; reviewers read Git objects (TC-139, E-91). The gate
  was never built from `main`: `lm-gate check` builds only the
  vault-pinned gate source (TC-150). Packaging builds the recorded
  commit ID, not a clone of the tag (TC-143).
- Superseded, later pass the same day: untrusted input (fork pull
  requests and third-party dependency changes) is now refused until
  Baby Step 4b builds and tests its review procedure (spec 00 §3.2,
  L-009). TC-139, TC-142, TC-149, TC-150, TC-153, and TC-154 now test
  that refusal; the read-tree and pre-review cargo designs are
  retired.
- Repeated: 2026-12-10, twelfth review: the local CUDA run checked
  for a clean tree only at the start and then built the working tree,
  so an edit made and undone during the run could earn a record.
  Fixed: spec 00 §3.5.2 builds a clean export of the captured commit
  and checks again at the end (E-94, TC-157).
  Escalated: the next entry (thirteenth review) replaces this design
  with a stated result and a named design owner (L-009).
- Repeated: 2026-12-10, thirteenth review: that export design had no
  cleanup rule, `git archive` can drop files marked `export-ignore`,
  and TC-157 expected a result the design could not give. Fixed: spec
  00 §3.5.2 now states only the result (the record is for exactly the
  tested commit, and no uncommitted change reaches it) and spec 01
  owns the runner design (E-94, TC-157). Escalated (L-009): for a step
  not built yet, the spec states the required result and names the
  owner of the design; it does not design the mechanism.
- Repeated: 2026-12-10, thirteenth review: the new Tier 1 language
  checks read files on disk while the gate signs the index. Fixed:
  spec 00 §3.1 runs them only when the working tree equals the index
  for the files they read (TC-158, REQ-00-103). Escalated: before a
  review, the author lists every check that reads the working tree
  instead of the index and confirms each one is tied to the signed
  tree or fails closed.
- Repeated: 2026-12-10, fourteenth review: that rule checked the
  files only at the start, and kernel benchmarks had no pass rule.
  Fixed: §3.1 counts the result only if the files equal the index for
  the whole run (TC-158). Escalated: a check that reads the working
  tree holds the tree-equals-index rule for the whole run, and every
  sibling that reads the working tree (Tier 2 included, fixed in the
  fifteenth review: §3.2, TC-140) changes in the same edit.

## L-007: A new tool skipped the standing tool rules

- Date: 2026-12-10.
- Symptom: Lean, Kani, and `clang-tidy` were added without SHA-256
  pins, Lean's build folder sat outside the cache root, and the
  whole-workspace Rust lint dropped out of the nightly run.
- Cause: the new tools were described one by one, not checked against
  the rules every tool already follows.
- Fix: all three are pinned by version and SHA-256, Lake writes under
  the cache root, and the nightly run lints the whole workspace.
- Lesson: when a tool joins, walk the standing list: pin and hash,
  cache root, prune unit, time limit, offline behaviour, and where it
  runs.
- Test: spec 00 TC-92, TC-138, TC-141, and the §3.4 Rust evidence row.
- Repeated: 2026-12-10, fourth and fifth reviews: the Lean toolchain had
  no restore after a prune, packaging had no time limit, and the new
  native steps had no way to stop on Windows. Fixed: E-87, the
  3,600-second packaging stop, and the Job Object rule (§3.9.2).
  Escalated: the standing list now also asks "how is it restored
  after a prune" and "how is it killed on Windows".
- Repeated: 2026-12-10, eighth review: Lake reads an unpinned
  `lakefile.lean` before the pinned `lakefile.toml`, and the Tier 2 Rust
  tests had no Windows stop. Fixed: E-92, TC-155, and the Job Object
  list in §3.1. Escalated: the standing list also asks "which other
  file can configure this tool".
- Superseded in part, sixth review: the packaging time limit moved to
  spec 28 (old 10) (spec 00 §3.9.2 delegates it), and the Job Object
  rule moved to §3.1 (E-90, TC-151).
- Repeated: 2026-12-10, ninth review: the local CUDA run, a native
  step on the developer PC, was left out of the Windows Job Object
  list and had no hard stop. Fixed: spec 00 §3.1, E-90, E-93, TC-151,
  and TC-156. Escalated: the standing questions are asked of every
  native step on the developer PC, not only the new ones in a fix.
- Repeated: 2026-12-10, tenth review: the Lean toolchain restore had
  no time-out and no temporary folder, unlike the advisory refresh.
  Fixed: §3.5.4 Restore row, E-87, TC-147, and E-81 for Cargo.
  Escalated: every download or unpack step gets the same three rules
  (own time-out, temporary folder then rename, a marker for complete).
- Repeated: 2026-12-10, eleventh review: the pinned Rust toolchain
  restore had none of the three download rules, and the local CUDA
  record had no clean-tree rule. Fixed: §3.1 and E-81 (rustup), and
  §3.5.2, E-94, and TC-157 (CUDA). Escalated: every piece of local
  evidence carries the commit ID and tree hash and needs a clean tree.
- Repeated: 2026-12-10, twelfth review: rustup joined as the Rust
  restore tool without a pin, an auto-install rule, or a cache budget
  line. Fixed: rustup joins the Build pins row (REQ-00-088, TC-92),
  never auto-installs, and the §3.5.4 Size row now covers every tool
  under `{CACHE_ROOT}`. Escalated: a tool named in a fix walks the
  whole standing list in the same edit, budget included.

## L-008: A fix broke another rule it did not read

- Date: 2026-12-10.
- Symptom: the third review asked that new third-party crates compile
  only after review. The fix said so, but another rule already said
  every reviewer needs test results before it starts. Together they
  made every review of a new crate fail; ten reviewers found it.
- Cause: the fix was checked against its own finding, not against the
  rules it touches.
- Fix: untrusted input (fork pull requests and crate changes) is the
  one named exception: reviewers start with the checks that run no
  untrusted code, and the compiling run after all PASS is binding
  (spec 00 §3.2, E-77, E-82).
- Lesson: before writing a fix, list every rule that names the same
  step or file, and walk one real example through all of them.
- Test: spec 00 TC-137 and TC-142.
- Superseded, later pass the same day: the untrusted-input exception
  above is retired. Fork pull requests and third-party dependency
  changes are now refused until Baby Step 4b builds their procedure
  (spec 00 §3.2, E-77, E-82, L-009); TC-142 now tests that refusal.
- Repeated: 2026-12-10, sixth review: the Windows Job Object rule said
  the language checks switch on only with the supervisor, against the
  rule that they switch on, fail closed, when their folder appears;
  and ADR-0018 item 11 kept the old packaging check. Escalated: after
  the fixes and before the full 15-reviewer review, a small delta
  review by 3 reviewers reads only the changed rules and their
  siblings (the review-preflight step).
- Corrected 2026-12-10, sixth review: the "full 15" above means the 12
  gate reviewers plus the `documentation` process skill and the two
  touched domain reviewers. The delta review is a working step before
  the gate review, not a gate rule.
- Repeated: 2026-12-10, thirteenth review: the twelfth-review Size
  row let a pinned tool live outside `{CACHE_ROOT}` with no ADR,
  against hard law 8 and ADR-0003. Fixed: spec 00 §3.5.4 Size row
  keeps every pinned tool under `{CACHE_ROOT}` until an ADR amends
  ADR-0003. Escalated: a fix that adds an exception to a hard law or
  an ADR is refused unless it cites the ADR that grants it.
- Repeated: 2026-12-10, eighteenth review: ADR-0018 withdrew the
  green-run close from ADR-0009 but gave nothing for a failure with no
  repository cause (a lost runner), so such an issue could never be
  closed and every release stayed blocked. Fixed: spec 00 §3.9.1 and
  rulebook section 14 allow one re-run and a by-hand close after a
  green re-run (E-97, TC-161). Escalated: when a rule is withdrawn, the
  author lists every case it handled and names the new rule for each.
- Repeated: 2026-12-10, nineteenth review: the by-hand close for a
  failure with no repository cause was too wide: it let a job that hit
  its own time limit count as "cancelled by GitHub", and one green
  re-run could close a combined issue that also named a real failure.
  Fixed then by narrowing the cases and the close conditions.
  Escalated: an exception to a close or block rule names its exact
  cases and is tested with a mixed case.
- Repeated: 2026-12-10, twentieth review: the narrowed rule left a
  cancel by a person with no rule, and its "fails again" sentence
  disagreed with E-97. Fixed: spec 00 §3.9.1 lets only the owner
  close such an issue; agents re-run once, tell the owner, and keep
  working (E-97, TC-161). Escalated (L-009): when an exception keeps
  drawing findings, hand that one decision to the owner instead of
  designing it further.
- Repeated: 2026-12-10, twenty-first review: the owner-only close
  clashed with an agent's `Fixes #N` push on today's combined issue,
  and the user manual did not tell the owner about the new task. The
  mixed-case escalation above was not applied. Fixed: such an issue
  takes `Refs #N` fixes only (E-97, TC-161), and the manual's "red"
  section names the owner's close. Escalated: before each review, the
  author runs every new rule against today's combined issue holding
  one failure of each kind, and checks the manual for every new owner
  task.
- Repeated: 2026-12-10, twenty-second review: the `Refs #N` rule said
  "records such a failure" with no time limit, and the rulebook said
  "while open"; an old comment would have locked the reused combined
  issue forever. Fixed: every file scopes it to "since it last opened",
  and the owner's close ends it (E-97, TC-161). Escalated: every rule
  about an issue is also run through a close-and-reopen cycle of the
  reused combined issue, and its time scope uses one wording.
- Repeated: 2026-12-10, twenty-third review: the agent chose
  `Fixes #N` or `Refs #N` from what the issue showed when it checked,
  but a nightly run could add a lost-runner comment before the push.
  Fixed: right after each `Fixes #N` push the agent reads the issue
  again and reopens it if needed (E-97, TC-161). Escalated: every rule
  that checks GitHub state and then acts later names a re-check right
  after the act, because GitHub offers no atomic check-and-update.
- Repeated: 2026-12-10, twenty-fourth review: the post-push re-read
  only moved the race later (a comment after the re-read), and the
  same race sat in the re-close. Fixed: the `Refs #N` rule and the
  re-read are removed; an agent never closes an issue for a
  no-repository-cause failure, a normal `Fixes #N` still closes a
  mixed issue, and release safety rests on the release gate, which
  reads run results on the exact commit and on `main` (E-97, TC-161).
  Escalated (L-009): a safety property is enforced at the one gate that
  reads final results, not by chasing every ordering of issue state.
- Repeated: 2026-12-10, twenty-fifth review: three files and the
  manual dropped "since it last opened" from the owner-only close, a
  repeat of the twenty-second review, and a starved runner (our bug)
  showed as a lost runner (not our fault). Fixed: every owner-close
  line carries the scope, and a re-run that fails the same way, or a
  log that points at memory, CPU, or disk, is a repository cause
  (E-97, TC-161). Escalated: before each review the author greps every
  line that states the rule (here "closed only by", "only you can
  close", and line-wrapped forms) and checks each one has the scope.
- Repeated: 2026-12-10, twenty-sixth review: the starved-runner fix
  caught only a job that fails on every run; one that starves its
  runner on some nights passed its re-run and stayed "not our fault".
  Fixed: a second such failure of the same job within 30 days is a
  repository cause (E-97, TC-161). Escalated: a rule that classifies
  a failure looks at that job's recent history, not one run.
- Repeated: 2026-12-10, twenty-seventh review: the 30-day rule turned
  two cancels or two GitHub outages into "our bug", and a re-counted
  failure with no cause found had nobody allowed to close its issue.
  Fixed: only a lost runner is re-counted, and with no cause found it
  stays a no-repository-cause failure that an agent closes for the owner (E-97,
  TC-161). Escalated: every new failure state names who closes it and
  how, and each new trigger lists the cases it must not catch.
- Superseded in part, 2026-12-11 (ADR-0019): the agent now waits for
  the re-run instead of working on; `main` stays red until a heavy
  run on the newest commit passes (E-97, TC-161).
- Repeated: 2026-12-11, first and second reviews of the ADR-0019
  change: the missing-run dispatch had no cap and counted a waiting
  or finished run as missing; a commit could stack on an unpushed one
  that GitHub never checked; an unpushed commit that could not be
  pushed had no allowed move; and the ADR-0018 status line replaced
  rules that ADR-0019 keeps. Fixed: E-98 dispatches once and counts
  only a run that does not exist at all, plus one owner alert for a
  run stuck past the Tier 3 hard stop; TC-164 and E-99 give the
  unpushed commit to the owner; both ADR lines name the parts kept.
  Escalated: every retry names its cap and its last step to the
  owner, and every new "wait" state is checked for a case with no
  allowed move, which goes to the owner (L-009).
- Repeated: 2026-12-11, third review: the manual gave the owner a new
  task, starting a heavy run, without saying how. Fixed: the manual's
  "red" section gives the Actions steps and the command. Escalated:
  every new owner task in the manual says how to do it, step by step.
- Repeated: 2026-12-11, heavy-scope pre-flight round 1: the new scoped
  push run would have let the release gate (§3.9.2) accept a run that
  did not test everything. Fixed: a release needs a nightly or
  hand-started run on the exact commit (E-109, TC-176). Escalated:
  when a step narrows what a run tests, the author reads every rule
  that reads that run, the release gate first.

## L-009: A design for an unbuilt safety step kept growing in review

- Date: 2026-12-10.
- Symptom: the procedure for reviewing untrusted input (fork pull
  requests and new dependencies) was written in prose before any code
  existed. Each of five review rounds found a new hole in it: build
  code running early, tool configs, Git hooks, an untested claim about
  `git read-tree`, and an undefined reviewed tree.
- Cause: a security procedure was designed only on paper, with no way
  to test each claim, while nothing in the project needed it yet.
- Fix: both kinds of untrusted input are refused, fail closed, until
  Baby Step 4b designs, scratch-tests, and builds the procedure
  (spec 00 §3.2, E-80, E-82).
- Lesson: when a planned safety step draws new findings round after
  round and nothing needs it yet, refuse the risky case until the step
  is built and tested, instead of designing it further in prose.
- Test: spec 00 TC-139, TC-142, TC-154.
- Repeated: 2026-12-10, fifteenth review: designs handed to spec 01
  were scheduled for Baby Step 4b, which comes before spec 01 is
  written. Fixed: the gate's own language-check rule stays in spec 00
  and is built in 4b; the tool pins and the CUDA hard stop moved to the
  spec 01 entry in the ROADMAP; `docs/spec-rewrite-plan.md` row 01
  lists every delegated item. Escalated: a delegation names a spec
  that comes before the step that builds it, and that spec's plan row
  lists it.
- Repeated: 2026-12-10, sixteenth review: the plan row of spec
  28 (old 10) did not list the release packaging steps spec 00 §3.9.2
  delegates to it. Fixed: `docs/spec-rewrite-plan.md` row 28 (old row
  10). Escalated: the author
  greps spec 00 for every "spec NN owns" and checks each plan row.

## L-010: Lesson entries were checked by eye and missed gaps

- Date: 2026-12-10.
- Symptom: in the fifteenth, eighteenth, and nineteenth reviews,
  `lessons-review` found "Repeated" entries with no "Escalated" line,
  and fixed failures that were never logged.
- Cause: the author checked the log by eye after each round instead
  of with a search.
- Fix: every "Repeated" entry now has an "Escalated" line, and the
  missing eighteenth-review entries are logged.
- Lesson: before each review, the author searches the log for every
  "Repeated" entry without an "Escalated" line, and lists every
  finding of the last round next to the entry that logs it.
- Test: `lessons-review` on each change; a search of this file for a
  "Repeated" bullet with no "Escalated" text finds none.

## L-011: A speed trade-off let unchecked work reach `main`

- Date: 2026-12-11.
- Symptom: under ADR-0018, new commits could land on a `main` that no
  heavy run had checked, for up to a day. The owner reversed it the
  next day because it would let low-quality work pile up.
- Cause: the proposal for ADR-0018 named the speed gain but did not
  state plainly what could reach `main` unchecked, and for how long.
- Fix: ADR-0019 runs the heavy tests on every push and freezes work
  until the run on the newest commit passes (spec 00 §3.9.1).
- Lesson: when a change trades checks for speed, the proposal states
  in one line what can reach `main` without a check and for how long,
  before the owner decides.
- Test: spec 00 TC-102, TC-162, and BDD-19; `adversarial-review` on
  each process change.

## L-012: A safety check trusted state a local command can change

- Date: 2026-12-11.
- Symptom: in step 1a pre-flight rounds 2 to 6, reviewers broke the
  skill gate five ways. A gate path sorted first hid a CUDA path; a
  grafts file, a shallow file, a replace ref, or a commit-graph file
  changed which parents Git reported; a changed link or a Windows
  short name hid CUDA code; and the retired skill pins trusted the
  local `refs/remotes/origin/main`, which one `git update-ref` moves.
  The environment filter also let `GIT_CONFIG`, `GIT_EXEC_PATH`,
  `GIT_ATTR_SOURCE`, `GIT_TEMPLATE_DIR`, `GIT_EXTERNAL_DIFF`, and
  `GIT_GRAFT_FILE` through.
- Cause: each design read a Git answer or a local ref as fact, without
  asking who can change it.
- Fix: every path is checked on its own; replace refs and the
  commit-graph file are off for every gate Git call; a grafts or
  shallow file makes the change unknown and stops the push; links and
  doubtful paths need the MISRA review; the environment filter drops
  those variables; and a retired pin counts only for the `upto=`
  commit the vault line names.
- Lesson: before a gate trusts any input, the author names who can
  change it. If a local command can, the input either makes the
  change unknown (fail closed) or is replaced by a value in the vault.
- Test: spec 00 TC-167, TC-169, TC-172, E-103, E-104, E-105, E-106;
  `TestShallowAndPushWithGrafts`, `TestLinkTurnedIntoFileNeedsMisra`,
  `TestVerifyRefRetiredSkillPin`; `adversarial-review` on each gate
  change.

## L-013: One of two reads that must match was changed alone

- Date: 2026-12-11.
- Symptom: step 1a added `--ignore-submodules=none` to the first
  staged-diff read but not to the second read that must match it. With
  `diff.ignoreSubmodules=all` set and a submodule change staged, the
  gate said "retry" forever instead of naming the submodule.
- Cause: the author searched for the call being changed, not for its
  twin in `samereads.go`.
- Fix: both reads use the same flags.
- Lesson: when a read has a twin that must match it byte for byte, the
  author changes both, and a test sets the local setting that would
  split them.
- Test: spec 00 E-105; `TestLoadIndexSubmoduleHidden`, which fails
  when the twin lacks the flag.

## L-014: Limits were tested only past their edge

- Date: 2026-12-11.
- Symptom: the step 1a full review found six limits with a test only
  above the limit: 20,000 changed paths, a 1,024-byte path, the
  non-ASCII byte 0x80, the 80-byte cut in messages, and the 1,000-line
  and 1 MiB history caps. A `>` turned into `>=` would pass every
  test. Round 5 also found a fuzz test whose oracle called the code it
  tested, so it could not catch a wrong rule.
- Cause: each test checked that a limit refuses, not where it starts.
- Fix: every limit now has a test at exactly the limit and one step
  past it, and `isCudaPath` has a fixed table written by hand.
- Lesson: every new limit gets two tests, at the limit and one past it.
  A test oracle never calls the function it checks.
- Test: `TestRequiredSkillsExactLimits`, `TestPathDoubtByteEdges`,
  `TestShowPathEdge`, `TestPinHistoryCaps`, `TestIsCudaPathTable`;
  `jit-tests-review` on each change.
- Repeated: 2026-12-11, heavy-scope full review: the new 20,000-path
  limit in the heavy scope had no test at all, and the importer search
  was tested only one level deep, so a loop that stopped after one
  pass would have passed. Fixed: `TestScopeEntriesPathCap` checks
  20,000 and 20,001 paths, and the test module has a chain a, b, f, g.
  Escalated: a limit a step reuses from another rule gets its own edge
  test in the new code, and a loop that must repeat until nothing
  changes is tested with a chain at least three deep.

## L-015: The manual missed cases the code already refused

- Date: 2026-12-11.
- Symptom: review #16 found that the user manual did not say a lint
  marker with a letter glued in front (`// xNOLINT`) or an upper-case
  name such as `MY_NOLINT_FLAG` is refused. The code already refused
  both (spec 00 E-69).
- Cause: the manual was written from the first form of the rule, not
  from the final test cases.
- Fix: the manual gives both cases and a rename example.
- Lesson: when a rule's test cases grow, the author reads the manual
  line for that rule against every test case.
- Test: `documentation-review` on each change; spec 00 E-69.

## L-016: An edit script read "$`" in new text as a pattern

- Date: 2026-12-11.
- Symptom: while writing spec 00 §3.9.3, a Node edit script doubled
  `specs/00-gates.md` from about 2,030 to 3,850 lines. The new E-108
  row named the characters `$` and `;` in Markdown code marks, so the
  new text held a dollar sign right before a backtick.
- Cause: JavaScript's `String.replace` reads `$` followed by a
  backtick in the replacement as "the text before the match", and the
  script passed the new text as a plain string.
- Fix: the file was restored from the last commit, which this step had
  not changed, and the edit was redone with a replacement function,
  which inserts the text as written. The line count was checked against
  the last commit.
- Lesson: an edit script always passes new text through a function
  (`s.replace(a, () => b)`), and the author compares the file's line
  count before and after each scripted edit.
- Test: the line-count comparison is a manual guard. No automated
  regression test is possible for an edit script that is not in the
  repo. `scripts/gate.sh` checks encoding and the 50 MB cap, not
  Markdown line count, because docs have no line limit. The owner is
  asked to accept this manual guard or fund a baseline check.
- Owner decision, 2026-12-15: a machine check. The commit gate refuses
  a staged Markdown file that holds the same 40-line block twice
  (`internal/gate/md_dup.go`, spec 00 REQ-00-143, TC-245). Regression
  test: `TestMarkdownDuplicates`, which replays the doubled spec.

## L-017: A Bash function called from `||` ignored `set -e`

- Date: 2026-12-11.
- Symptom: pre-flight round 2 of the heavy-scope step found that
  `scripts/heavy-report.sh` treated a failed `gh issue create` or
  `gh issue reopen` as success, so a failed heavy job could get no
  issue and the fallback step would not run.
- Cause: the script called `report_job "$job" || status=1`. Bash turns
  `set -e` off for every command inside a function called from an
  `||` or `&&` list, so each failed `gh` call fell through to the
  next line and the function returned 0.
- Fix: every `gh` call in `report_job` ends in `|| return 1`.
- Lesson: never rely on `set -e` inside a function that is called from
  `||`, `&&`, `if`, or `!`; check each command that matters by hand.
- Test: `TestHeavyReportIssues` runs the script with a stand-in `gh`
  that fails on list, create, view, reopen, and comment, and expects
  exit 1 each time (spec 00 TC-175).

## L-018: A stand-in program could not fail

- Date: 2026-12-11.
- Symptom: the heavy-scope full review found that the stand-in `go`
  used by `TestHeavyGoScope` always exited 0 for `go test` and
  `go run`, so no test could see `scripts/heavy-go.sh` turn a failing
  race or integration run into a failed job.
- Cause: the stand-in only failed on its second word, and every `go`
  call has an option or a path there.
- Fix: the stand-in also fails on demand on its first word, and the
  test checks that a failing `go test` fails the pass and still runs
  the `gotest` check, and that a failing `gotest` check fails it too.
- Lesson: a stand-in program can fail on every call the script under
  test makes, and each failure path has a test.
- Test: `TestHeavyGoScope`, `TestHeavyReportIssues` (spec 00 TC-175);
  `tdd-review` on each change.

## L-019: One function read Git and also decided the scope

- Date: 2026-12-11.
- Symptom: the heavy-scope full review found that `ScopeHeavy` read
  the packages, the commits, and the diff, and also decided the scope
  in the same 54 lines, so its rules (such as the 20,000-path limit)
  could only be tested through a temporary Git repository.
- Cause: the decision and the I/O were written in one function.
- Fix: `ScopeHeavy` gathers the inputs and decides the Git-only cases
  (a non-push event, a bad base); the pure `scopeEntries` decides the
  paths, and `TestScopeEntriesPathCap` tests it with no I/O.
- Lesson: a function that reads files, Git, or the network hands its
  inputs to a separate pure function that makes the decision.
- Test: `TestScopeEntriesPathCap`; `separation-of-concerns` on each
  code change.

## L-020: A scope list missed a file the tests read

- Date: 2026-12-11.
- Symptom: the heavy-scope full review found that a push changing only
  `specs/00-gates.md` got a smaller heavy scope than it needed: the
  gate's tests read that file (`TestCitedSpecIDsExist`,
  `TestBDDMessagesMatchTheGate`), but a Markdown file outside every
  package changed no package.
- Cause: the scope rule assumed only non-Markdown files can be read by
  a test, and nobody listed the files the tests really read.
- Fix: `specs/00-gates.md` is a full-run file (spec 00 §3.9.3).
- Lesson: when a step writes a scope or skip list, the author greps
  the tests for every file they open and checks that each one is
  covered by the list.
- Test: the `Specs/00-gates.md` case in `TestScopeHeavyFull` (spec 00
  TC-174).

## L-021: A scope seam had no test that could fail

- Date: 2026-12-11.
- Symptom: the heavy-scope delta review found six untested seams: the
  scope's package error path, the step-output contract, the
  multi-folder `--only` hand-off, the issue labels, a missing report
  variable, and a `commit-tree` fixture that needed the runner's Git
  identity.
- Cause: the tests checked exit codes and substrings, but not the
  exact output, the argument boundary, the label list, or the failure
  path; the fixture borrowed an identity from the machine.
- Fix: `scopeHeavy` takes its diff reader as a parameter; tests assert
  every step-output line, both `--only` folders, the labels, the
  missing variable, and the unknown mutation summary; `scopeRepo` sets
  a local Git identity; the stand-in program logs each argument on its
  own line.
- Lesson: every seam and every contract line gets a test that fails
  when the line or the seam is removed; a fixture never borrows state
  from the machine it runs on.
- Test: `TestScopeHeavyDiffFallbacks`, `TestHeavyScopeCommand`,
  `TestGoTestCommand`, `TestHeavyReportIssues`, and the `commit-tree`
  case in `TestScopeHeavyBaseChecks`.

## L-022: A test fixture invented a format the tool never writes

- Date: 2026-12-11.
- Symptom: `scripts/heavy-report.sh` parsed `"test_efficacy": 97.5` with
  a space, but Gremlins v0.8.0 writes compact JSON. Every real report
  printed "unknown"; the test passed because its fixture had a
  hand-written space.
- Cause: the fixture was written from the spec's prose, not from the
  tool's real output.
- Fix: the parser accepts optional whitespace, and the fixture is the
  compact line the tool writes.
- Lesson: every fixture is copied from the real tool's output or built
  by the tool itself; a hand-written format is a guess.
- Test: the gremlins fixture in `TestHeavyReportIssues`.

## L-023: A shared rule was fixed in name, not in every copy

- Date: 2026-12-11.
- Symptom: canary round 2 (tree 998ce553, repaired as df69ebcf) found
  10 root causes after round 1 had "fixed" the two-wave and count
  rules. 35 of the 36 reviewer skills still ended with the old
  `PASS`/`FAIL` line instead of the shared `BLOCK`/`NOTE`/`VERDICT`
  format. The receipt still accepted stale or unlabelled records. The
  review pack ignored untracked files and named the tree `<tree>`.
  BDD-13's title still said "all at once". REQ-00-107 still accepted a
  push run for a release. The manual and the README disagreed on E2E.
  The submodule `160000` case had no test. Workflow pins missed
  `always()`, the full mode, and `id: scope`. Deleting a `testdata`
  file ran everything. The protocol said `<tree>` and 43 records
  ambiguously.
- Cause: round 1 changed the rule text and the files its brief named,
  but the same rule also lives in 36 skill files and in each sibling
  line (a regression row, a REQ, a BDD title, a workflow). Each
  reviewer saw one slice, so no single review compared the copies.
- Fix: one shared output format in all 36 reviewer skills, checked by
  `TestReviewerSkillsPointToProtocol`; gate A1A4 needs `tree` and
  `wave` (`TestVerifyBadRecords`); the pack uses `tree8` and
  `review-tree.txt` and refuses an untracked file outside `.gitignore`
  (`TestReviewPack`); BDD-13's title is fixed; REQ-00-107 needs a full
  nightly or hand-started run (TC-176, E-109); the manual and README
  say E2E runs once the screens exist; the submodule change has cases
  (`TestScopeHeavyFull`, `TestReceiptMisraReviewRecord`); the workflow
  pins are asserted (`TestHeavyWorkflowJobs`).
- Lesson: when a rule changes, change every copy in the same commit,
  and add one test that reads the copies themselves. A brief that names
  "the" file is not a list of every copy.
- Test: the tests above, plus `TestCitedSpecIDsExist` and
  `documentation-review` on each change.
- Owner yes, 2026-12-11: the owner approved editing all 36 reviewer
  skills under `.opencode/skills/` for the shared `BLOCK`/`NOTE`/
  `VERDICT` output and the review-pack inputs. Without that yes, agents
  may not edit that folder.
- Owner yes, 2026-12-12: the owner approved the `internal/gate/`
  edits for this final canary round and the shared output edit to
  `.opencode/skills/misra-safety-rules/SKILL.md`.
  The 2026-12-11 yes for the 36 reviewer skills still stands.

## L-024: A gate change fixed the code but not every copy

- Date: 2026-12-12.
- Symptom: canary round 3 found faults in the gate change itself. The
  review pack, the receipt verifier, the protocol,
  and the tests each kept a wrong or weaker copy of a rule that
  another file had already fixed, and several tests could not fail.
- Cause: 27 root causes.
  - R11: the protocol said `<tree>` where the pack writes `<tree8>`.
  - R12: the A1A3 baseline said 18 skills while the code needed all
    42 plus the MISRA need.
  - R13: the pack test never proved `review-tree.txt` or the
    `review-pack-<tree8>` folder.
  - R14: the MISRA skill lacked the shared `BLOCK`/`NOTE`/`VERDICT`
    output.
  - R15: "or submodule" was missing from the MISRA triggers.
  - R16: the pack had no second `git write-tree` check.
  - R17: the Status cell held prose, not one of the three words.
  - R18: an old receipt with exactly one of Tree or Wave was
    accepted.
  - R19: Verify was weaker than Sign.
  - R20: two reviewer skills read the live index, not the pack.
  - R21: tests were tautological or missing.
  - R22: BDD-26 accepted a push run and BDD-30 lacked integration.
  - R23: no lesson entry covered the round-2 causes.
  - R24: ROADMAP called ADR-0012 accepted in Git.
  - R25: the GOFLAGS wording let a step set the variable.
  - R26: the pack had no isolated Go environment.
  - R27: `internal/gate/skill_commit_test.go` reached 522 lines.
  - R28: `GOTOOLCHAIN=local` broke the pack on go.mod 1.27.
  - R29: the A1A3 need for the MISRA record was dropped.
  - R30: a real A1A3 error was read as a stale receipt.
  - R31: the A1A3 one-field branch had no test.
  - R32: a test claim was false (BDD-13).
  - R33: A1A2 accepted both Tree and Wave.
  - R34: there was no owner-yes record for the gate edits.
  - R35: the waiver claimed a machine check that does not exist.
  - R36: `review-tree.txt` was written into the pack with no
    condition.
  - R37: a test function ran to 93 lines.
- Fix: the A1A3 verifier has its own 42-skill need set plus the MISRA
  record (`previousNeed`, `internal/gate/receipt_legacy.go`); one
  `checkShape` and `checkTreeWave` serve Sign and Verify and refuse a
  receipt with exactly one field (`internal/gate/receipt_verify.go`,
  `receipt_shape_test.go`); the pack writes `<tree8>`, a real
  `review-tree.txt`, and fails when a second `git write-tree`
  differs, with an isolated Go environment
  (`scripts/review-pack.sh`); all 36 reviewer skills and the MISRA
  skill share the `BLOCK`/`NOTE`/`VERDICT` output
  (`TestReviewerSkillsPointToProtocol`); findings Status is exactly
  `open`, `fixed` or `verified`, with details in Notes
  (`docs/review-protocol.md`); BDD-26 needs a full nightly or
  hand-started run and BDD-30 names integration
  (`specs/00-gates.md`); ROADMAP calls ADR-0012 owner-approved in the
  vault (`ROADMAP.md`); the GOFLAGS rule says a step may clear it and
  never set it (`.github/workflows/ci.yml`); `skill_commit_test.go`
  was split into `receipt_legacy_test.go` so both files sit under 400
  lines and every test function under 60; the owner-yes record for
  the gate edits sits in L-023.
- Lesson: change a rule in every copy in the same commit, then make a
  test read the copies and fail when the rule is removed. A test that
  passes on the broken tree proves nothing, and a claim in a lesson
  is checked against the test before it is written.
- Test: `TestVerifyRefPreviousReceipt`,
  `TestVerifyRefPreviousSubmodule`,
  `TestReceiptNeedsMisraForSubmodule`, `TestVerifyBadRecords`,
  `TestValidateReviews`, `TestLoadIndexSubmoduleToFile`,
  `TestLoadIndexSubmoduleHidden`, `TestScopeHeavyFull`,
  `TestReviewerSkillsPointToProtocol`, `TestReviewPack`,
  `TestTreeCommand`, `TestBDDMessagesMatchTheGate`,
  `TestSpecRowCounts`, `TestVerifyRefPreviousNeed`,
  `TestVerifyRefPreviousCuda`, `TestVerifyRefPreviousSymlink`,
  `TestVerifyRefPreviousNamesSkill`, `TestVerifyBadRecordsOlder`.
- Repeated: R11, R12 and R36 repeat L-004 and L-023 (a rule fixed in
  one copy, not in every copy); R21 and R32 repeat L-014 (a test that
  cannot fail is no test).
- Escalated: canary round 3, 2026-12-12. Change a rule in every copy,
  and prove each test fails on the broken tree before it is trusted.

## L-025: The final canaries found the next round of copies

- Date: 2026-12-12.
- Symptom: the final canary round found 12 more faults in the same
  change, after L-024 had recorded the round-3 fixes. They sat in the
  docs, the waiver, the workflow and one `AGENTS.md` line. None was a
  design defect, and each was a stale copy or a claim that another
  file had not updated.
- Cause: 12 root causes.
  - R38: `docs/skills-merge.md` claimed every reviewer skill has a
    `Checklist` section; three do not.
  - R39: the spec 00 release text, TC-171 and E-102 said an A1A3
    receipt has no tree or wave, against §3.3.
  - R40: the lessons log had no round-3 entry.
  - R41: ADR-0018 item 5 dropped the newest-commit heavy-run release
    condition.
  - R42: the `heavy.yml` fallback `gh issue list` had no
    `--limit 1000`.
  - R43: the protocol said there is no fourth round without naming
    the waiver exception.
  - R44: the protocol did not explain that `review-tree.txt` normally
    differs from `tree.txt`, or that `index.txt` binds `files/`.
  - R45: the README and ROADMAP MISRA trigger lists were incomplete.
  - R46: the ROADMAP named a real vault path.
  - R47: the user manual gave wrong Tier 2 and nightly timings.
  - R48: the lessons log said the 42-skill rule lives only in spec 00
    §3.2.
  - R49: one `AGENTS.md` line ran to 95 characters.
- Fix: `docs/skills-merge.md` now says what is true (the shared
  `BLOCK`/`NOTE`/`VERDICT` output, and a `Checklist` heading only
  where a skill lists checks); the spec 00 release text, TC-171 and
  E-102 say an A1A3 receipt may omit tree and wave or carry both,
  never one (`specs/00-gates.md`); ADR-0018 item 5 holds the
  newest-commit condition again
  (`docs/adr/0018-move-fast-release-hard.md`); the `heavy.yml`
  fallback passes `--limit 1000`, pinned by
  `TestHeavyWorkflowFallbacks`; the protocol names the waiver
  exception and explains `review-tree.txt` and `index.txt`
  (`docs/review-protocol.md`); the README, ROADMAP and user manual
  carry the complete MISRA triggers, `{VAULT}` in place of a real
  path, and the spec 00 timings; L-004 names spec 00 §3.2 as the
  owner of the 42-skill rule; `AGENTS.md`, `CLAUDE.md` and `GEMINI.md`
  stay byte-identical at 80 columns.
- Lesson: a round that fixes docs must search every copy before it
  ends, and a lesson is not complete until the round that found it is
  in the log. Prose gets no test, so name the reviewer that checks it,
  or the fix is only a claim.
- Test: `TestHeavyWorkflowFallbacks` for R42. R49 is caught by the
  Tier 1 geometry check. R38 to R41 and R43 to R48 are prose: no Go
  test can read a sentence, so each names its reviewer in the findings
  table, and lessons-review checks this entry.
- Repeated: R38, R40 and R48 repeat L-004, L-023 and L-024: a rule or
  a claim was fixed in one copy and left wrong in another, and a
  lesson was written without the test that proves it.
- Escalated: canary rounds 3 and 4, 2026-12-12. After a round, search
  every copy of the rule and write the new lesson in the same batch.

## L-026: Agents waited at the re-pin seal

- Date: 2026-12-12.
- Symptom: the 4b commit changed `internal/gate/` hardening and the
  Tier 1 pin check refused it until the owner re-pinned. Agents
  stopped and waited. The owner asked for fully agentic runs.
- Cause: the re-pin rule named the owner, or Claude on a standing
  instruction. Other agents had no path, so every gate-source fix
  waited for the owner.
- Fix: any agent may run `scripts/pin-gate.sh` on the owner's
  standing instruction, with `PIN_ACTOR=agent`. The owner granted it
  in this session on 2026-12-12 for re-pins. Scope: re-pin only, one
  staged tree at a time, after Tier 2 passes. Every run is
  journalled. The commit still needs the 43-skill receipt. Revoke
  with STOP. Changed files: `scripts/pin-gate.sh`,
  `specs/00-gates.md` (§3.13, REQ-00-106).
- Lesson: a wait that repeats gets a standing rule with scope,
  expiry, and revoke. Speed trades are written plainly (L-011).
- Risk, stated plainly: a bad pin can reach `main` if the 43-skill
  gate also misses it. The journal and the receipt are the
  backstop, not a second owner check.
- Test: Tier 1 pin check passes only after a journalled re-pin;
  `pin-journal.txt` holds the actor line.

## L-027: Two parsers shared one missing guard

- Date: 2026-12-12.
- Symptom: the final canary found `fileImports` parsed with no size
  cap and no fuzz target (R55). The next round found its sibling
  `goFileTests` parsed with no size cap and no fuzz target (R56).
  The round after found a third reader, `goModulePath`, reading
  `go.mod` with no size cap (R58), plus a raw import path print
  and an unproven guard order. Each fix was the same shape as the
  first.
- Cause: three readers shared one missing guard. R55 fixed
  `internal/gate/heavy_packages.go` only, so `goFileTests` and
  `goModulePath` in `internal/gate/gotest_expect.go` kept the gap.
  All three read repository files and none checked `sizeLimit`
  first.
- Fix: `goFileTests` refuses over-limit files before `ParseFile`
  with the same `Stat` plus `sizeLimit` guard, the size check runs
  before `MatchFile`, and errors use `showPath`. `goModulePath`
  refuses a `go.mod` over the limit before reading it. New
  `FuzzGoFileTests` is auto-discovered by `heavy-fuzz.sh`.
  At-limit and over-limit tests cover all three readers
  (`TestFileImportsSizeLimit`, `TestFileImportsSizeExact`,
  `TestGoFileTestsSizeLimit`, `TestGoFileTestsSizeExact`,
  `TestGoModulePathSizeLimits`,
  `TestGoFileTestsSizeRefusedWhenSkipped`).
- Lesson: when a guard is added to one reader, every sibling reader
  gets the same guard in the same batch (L-005). Every limit gets
  two tests, at the limit and past it (L-014).
- Test: the six size tests fail when the guard is removed and pass
  with it; `FuzzGoFileTests` proves no panic on hostile input.
- Repeated: R55, R56, and R58 repeat L-005 (a fix in one copy left
  the siblings wrong) and L-014 (a limit tested only past its
  edge).
- Escalated: restarts 4, 5, and 6, 2026-12-12. After a guard fix,
  the author searches every parser with grep for the same missing
  guard and every limit test for its at-limit twin before the
  review.
- Reviewers: `defect-hunting-review` found R56,
  `fuzz-parser-review` set the fuzz terms,
  `adversarial-review` found R58. Test-only follow-ups that name
  their reviewer need no new lesson entry.

## L-028: A new hard-blocking skill joined the gate

- Date: 2026-12-12.
- Symptom: the owner ordered a hard-blocking scalability skill on
  every commit, push, and release. The gate knew 42 skills, and
  every count, receipt, and review wave named that number.
- Cause: growth in data, users, and load had no named reviewer.
  Performance covered speed and budgets, caching covered one cache,
  but no skill owned scaling itself.
- Fix: new `scalability-review` skill (single job per file, bounded
  loops, pagination, no O(n squared), queue caps, degrade
  fail-closed) in `.opencode/skills/scalability-review/SKILL.md`;
  gate bumped A1A4 to A1A5 (43 skills, tree and wave on every
  record); A1A4 kept as previous gate (42 skills with tree and
  wave); A1A3 kept as the older gate (42 skills, no tree or wave);
  VerifyRef walks all four gates. Counts to update everywhere in the
  same commit: 43 skills, 37 reviewers, 31 follow-on reviewers
  (44 and 38 with the MISRA review).
- Lesson: a new mandatory reviewer changes the gate version, the
  receipt shape, the legacy chain, and every count in the same
  commit, with a test reading each copy (L-004, L-023).
- Test: `TestSkillMapCoversEverySkill` (folders equal the list),
  `TestPrevSkillsFrozen` (previous gate stays 42),
  `TestVerifyRefPrevGateReceipt` and `TestVerifyBadRecordsOlder`
  (A1A4 chain), `TestLiveSkillCounts` (the live count copies),
  `TestLiveLessonCounts` (the lesson copies),
  `TestLivePinCount` (the pin script), and
  `TestSpecTestPathDefinition` (the rule text), Tier 1 geometry, Tier 2
  43-skill suite.
- Repeated: the count sweep repeats L-004 (one rule lives in many
  copies) and L-023 (change every copy in the same commit); Canary
  round 13 (2026-12-13) found ADR-0018 and L-026 still named
  42/36/30, so the sweep repeated and was fixed in the same batch.
  Round 14 added L-030 for the test and parser gaps; the count sweep
  itself stayed correct.
- Escalated: owner order, 2026-12-12. When a new skill joins, bump
  the gate, extend the legacy chain, and sweep every number with
  the words it counts.

## L-029: The freeze was prose, and every commit auto-pushes

- Date: 2026-12-12.
- Symptom: the red-`main` freeze was a rule agents applied by hand.
  An offline read, a stale `origin/main`, or a run still in progress
  could let a commit stack on a base no heavy run had checked, and
  the post-commit hook pushed it at once.
- Cause: the rule was planned for Baby Step 4b but no gate code read
  GitHub. The plan named the act it must stop, but not the check that
  runs before that act (L-005).
- Fix: `lm-gate freeze` reads the origin `owner/repo`, `origin/main`,
  the heavy runs on it, and the open `ci-failure` issues under one
  60 s bound. The `commit-msg` hook refuses a commit on a red `main`
  unless the commit is the fix: it names a blocking open issue (not
  one held for the owner) with `Fixes #N` when one is open, and
  carries a regression test when it changes more than documentation.
  While the newest run has passed, a fix never names a held issue,
  because a landing commit would close it; after a repository failure
  the held issue blocks again and the fix may name it (L-031). On a
  failed run with no blocking issue it needs a test path, even for
  documentation, and no closing keyword (missing and pending runs with
  no blocking issue still refuse commits). The hook never
  counts a deleted test, and a deletion of a non-documentation path
  clears the documentation-only exemption. It
  also refuses a commit stacked on an unpushed one. An issue held
  under E-97 carries `held-for-owner` and blocks only releases. A new
  failure removes that label in `heavy-report.sh`. The state read
  fetches the origin push URL into a private ref, not `FETCH_HEAD`,
  so a fork fetch URL or a concurrent fetch cannot stand in. More than
  99 open issues fail the read closed, and the `pre-push` hook refuses
  any remote but `origin`. The `pre-push`
  hook repeats the read before a `main` push and refuses a non-fix
  push while the remote is red. `gh --repo` is pinned to the origin,
  `GH_REPO` and `GH_DEBUG` are dropped, and `GH_HOST` is pinned to
  `github.com`, so a synced fork cannot stand in for this repository. Every read failure fails closed; every
  GitHub read and the commit-message file is capped, and error text is
  capped at 4 KiB and redacted. `GODEBUG` is cleared in every hook and
  the gate launcher, and a relative `gh` is refused.
- Lesson: a rule that reads remote state is gate code. It gets a
  bounded read, a fail-closed path, an origin lock, and a test double,
  or it is only a wish.
- Test: `TestFreezeRedStatesRefuse`,
  `TestFreezeUnreadableStateRefused`, `TestFreezeTimeoutRefused`,
  `TestFreezeUnpushedCommitRefused`,
  `TestFreezePushRedRefusesNonFix`, `TestFreezeFetchFailureRefused`,
  `TestFreezeRunListErrorRefused`, `TestFreezeReadsFreshOrigin`,
  `TestFreezeRepoLock`, `TestFreezeHeldIssueDoesNotBlockCommit`,
  `TestFreezeHeldIssuePendingRefused`,
  `TestFreezeHeldIssueFailedRunIsBlocking`,
  `TestFreezeHeldIssueIsNotAFixTarget`, `TestFreezePushHeldIssueAllowed`,
  `TestFreezeUppercaseHeldLabel`,
  `TestFreezeClosingKeywordsAndComments`,
  `TestFreezePushTwoCommitsRefused`, `TestFreezePushInsteadOfRefused`,
  `TestFreezeInsteadOfSlugSplitRefused`,
  `TestFreezePushURLMismatchRefused`,
  `TestFreezePushNoRunAndPendingSayPush`,
  `TestFreezeRefUniqueAndDropped`, `TestGitCappedAtAndPastLimit`,
  `TestFreezeFixNamesSecondOpenIssue`, `TestGhReadCap`,
  `TestHooksDropGoDebug`, `TestSafeEnvDropsGoDebug`,
  `TestCommitMsgHookClearsGoDebug`, `TestGhReadRefusesRelativePath`,
  `TestGhReadRefusesToolInsideWorktree`, `TestCheckToolPaths`,
  `TestCheckEnclosingTools`,
  `TestInsideToolCaseAndLink`, `TestInsideToolHopLimit`,
  `TestResolvePathChainedDotDotAndDevicePrefix`,
  `TestStripDevicePrefix`, `TestAnchorPathAndWinRoots`,
  `TestParseSlugTraversalAndCap`, `TestParseFreezeJSONNullAndEmpty`,
  `TestFirstLineUTF8AndCap`, `TestParseNulPathsCap`,
  `FuzzParseSlug`, `FuzzParseFreezeJSON`, `FuzzClosingNumbers`,
  `FuzzRedactAndFirstLine`, `FuzzToolPathParsers`,
  `TestFreezeCLICheckToolPathsRefusal`, `TestFreezeCLINoRootFlag`,
  `TestFreezeUsage`, `TestHeavyReportIssues`,
  `TestClosingNumbersAll`, `TestFreezeHistoryFilesRefused`,
  `TestFreezePushOpenIssueRefusesFeature`,
  `TestFreezePushNoIssueRejectsClosingKeyword`,
  `TestBroadClosingNumbersNewline`,
  `TestRedactCreds`, `TestGhStderrRedacted`,
  `TestCappedWriterAtAndPastLimit`, `TestFreezeDefaultTimeout`,
  `TestReadMessageAtLimit`, `TestPushedPathsTooMany` (at and past the
  5,000-path cap), `TestStagedPathsBrokenIndex`,
  `TestFreezeDeletedTestCommitRefused`,
  `TestFreezeDeletedTestPushRefused`,
  `TestFreezeDeletedTestPlusDocsRefused`,
  `TestFreezeDeletedTestPlusDocsPushRefused`,
  `TestFreezeDeletedDocsKeepExemption`,
  `TestFreezeDeletedCodePlusDocsRefused`,
  `TestFreezeRenamedTestPushRefused`,
  `TestFreezeFetchErrorRefused`,
  `TestFreezeUsesPushURL`, `TestReadFreezeRefIgnoresFetchHead`,
  `TestFreezeTooManyIssuesRefused`, `TestPrePushRefusesOtherRemote`,
  `TestFreezeRefusesTwoPushURLs`, `TestFreezeCLISuccess`,
  `TestFreezeRefusal`, `TestParseSlug`, `TestCheckRequired`,
  `TestFreezeReadArgs`,
  `TestCommitMsgHookPassesAndFails`,
  `TestCommitMsgHookRefusals`, `TestCommitMsgHookTimeout`,
  `TestCommitMsgHookArgs`, `TestCommitMsgHookTimeoutArgs`,
  `TestCommitMsgHookMissingTimeout`, and
  `TestPrePushFreezeOnlyForMain`; the fake `gh` is the test binary
  and `origin` is a local bare repository.
- Owner yes, 2026-12-12: the owner's written order in this session
  approved the freeze check and its `.githooks/`, `internal/gate/`,
  `scripts/gate.sh`, `AGENTS.md`, `CLAUDE.md`, and `GEMINI.md` edits.
- Repeated: the first canary found stale "planned/by hand" copies in
  ADR-0009, ADR-0019, spec 00, and `docs/hard-block-matrix.md`, plus
  the 90 s Tier row, repeating L-004, L-005, and L-023 (a rule fixed in
  one copy, and a check that does not run before the act it must stop);
  R11's missing at-limit test repeats L-014; the missing Escalated line
  repeats L-010; the missing owner-yes line repeats L-024. Canary round
  2 found the held-issue ordering (R19), the deleted-test-plus-docs
  exemption (R32), the fetch/push URL split and `FETCH_HEAD` race
  (R33), the 100-issue cap (R34), and the non-origin push (R36),
  repeating L-004, L-005, and L-023 again. Canary round 3 found the
  held-issue target (R50), the `GODEBUG`/relative-`gh` risk (R51), the
  unbounded fetch stderr (R52), the one-push-URL copy gap (R53), the
  missing `--no-renames` (R54), the close-rule copy (R55), the
  deletion wording (R56), and the missing round-3 tests (R57 to R61),
  repeating L-004, L-005, L-014, L-023, and L-024; R62 corrects this
  bullet. Canary round 5 found the uncapped pushed commit message
  read, the missing `gh` stderr redaction, `safeEnv` not dropping
  `GODEBUG`, the overbroad one-push-URL wording, and missing tests
  for renamed tests, fetch errors, `commit-msg` clearing `GODEBUG`,
  push-mode CLI refusal, `http://` slugs, and `.githooks/commit-msg`
  in `requiredFiles`, plus adversarial checks for planted worktree
  tools (`CheckToolPaths`), per-run private freeze refs, strict slug
  characters, and all GitHub closing keywords, repeating L-004, L-014,
  and L-023. Canary round 6 found the pending/missing-run freeze bypass
  when a held issue exists (`blockingIssues`, `heldIssues`, and
  `fixDecision` in `freeze_rules.go`), `gitCapped`
  checking `cmd.Run()` before `cw.over` (dead overflow branch, L-014),
  multi-commit push smuggling (`unpushedCount > 1`), `pushInsteadOf`
  and `pre-push` `$2` URL checks, GitHub closing-keyword parity
  (`owner/repo#N`, URLs, `#` comments, comma lists), missing `gh` in
  `README.md` and spec 00 §3.11/§7 (L-004), "behind" vs "ahead of" in
  spec 00 §3.9.1, undocumented `held-for-owner` handling in
  `heavy-report.sh`, and missing tests for relative tool paths,
  `freezeRefName`, descending run IDs, and push-mode wording, repeating
  L-004, L-014, L-023, and L-024. Canary round 7 found the
  `url.*.insteadOf` slug-split bypass, case-sensitive `held-for-owner`
  matching in `heavy-report.sh`, and five mutant-killing test gaps
  (`stripComments`, later replaced by `gitStripspace` and `cutScissors`,
  `isTestPath`, `cappedWriter`, `resolveRoot("")`,
  and 5,000 added + 1 deleted in `TestPushedPathsTooMany`), repeating
  L-012, L-014, and L-021. Canary round 8 closed five final mutation
  gaps (`#0` in `broadClosingNumbers`, redundant `base` slicing in
  `isTestPath`, symlink/junction and Windows case-folding tests for
  `insideTool`, and empty-part `parseSlug` cases), repeating L-014.
  Canary round 9 found `resolvePath` failing open past 16 link hops
  and missing ancestor `.git` checks in `resolveRoot("")` from a
  subdirectory, repeating L-014 and L-021. Canary round 10 found
  bottom-up `expandLink` collapsing `..` across unresolved links,
  Windows `\\?\`/`\\.\` device prefixes, `CheckEnclosingTools`
  missing resolved ancestors for linked subdirectories, empty
  `--push --url ""`, and missing stderr/marker and non-git/vault
  error-branch assertions, repeating L-014 and L-021. Canary round 11
  found Windows drive-rooted, drive-relative, and NT `\??\` path
  anchoring gaps, `--root` subdirectory ancestor checks, and four
  boundary/loop-control mutant gaps in `freeze_tools.go` and
  `freeze_gh.go`, repeating L-014 and L-021. Round-12 follow-on review
  (`fuzz-parser-review`) found missing native Go `testing.F` fuzz
  targets for freeze parsers, `.`/`..`/leading-`-` segments and missing
  URL cap in `parseSlug`, uncapped `git(...)` URL reads, and JSON `null`
  accepted as empty slices in `readFreezeRuns`/`readFreezeIssues`,
  repeating L-012 and L-014. Round 13 (2026-12-13) also fixed the
  no-closing-keyword rule, the graft, plain-HTTP, newline-closing, and
  push-open-issue gaps; the tests are in `freeze_round13_test.go` and
  `TestParseSlug`. Round 14 added L-030 for the pinned-blob, keyword,
  scissors-line, and tag-metadata fixes.
- Escalated: canary round 1, 2026-12-12. After a gate rule changes,
  sweep every ADR, README, manual, spec, and matrix copy in the same
  batch, run the disposable hook, test each new limit at and past its
  edge, and record the owner's yes before the review. Round 2,
  2026-12-12: a remote-state rule gets an origin lock, a private ref,
  a deletion-aware test check, and a fail-closed read cap before the
  first review. Round 3: never let a fix name a held issue, cap and
  redact every error read, clear `GODEBUG` in every entry point, and
  pass `--no-renames` on pushed paths. Round 5: cap every subprocess
  output including `git log`, test every security and rename guard
  directly, and keep tag-only push exemptions accurate in every copy.
  Round 6: check `cw.over` before `cmd.Run()` error in every capped
  runner, update all local tool lists when a CLI joins the gate, keep
  pending/missing runs frozen even when held issues exist, and verify
  both push commit count and resolved push URL `$2`. Round 7: verify
  the resolved push URL keeps the same GitHub slug as the raw URL,
  fold label case on both read and remove, and test every boolean
  operator and arithmetic boundary against mutants. Rounds 8–12:
  resolve symlinks and junctions top-down (left-to-right), normalize
  Windows device/NT prefixes and drive-rooted paths while refusing
  drive-relative and UNC paths, fail closed past 16 link hops, walk
  both lexical and resolved `.git` ancestors for both implicit and
  explicit `--root` paths, add native Go `testing.F` fuzz targets and
  size/traversal/`null`-JSON guards for every outside-data parser, and
  kill every boundary and loop-control mutant with exact assertions.
- Main reviewers: `spec-compliance-review` and `adversarial-review`.

## L-030: Tests that cannot fail, and parsers that read too much

- Date: 2026-12-13.
- Symptom: Canary round 14 found hook tests that ran the same bytes as
  the worktree, singular closing keywords and a comma-newline list with
  no test, an empty `--message` case with no test, any `# ... >8 ...`
  line treated as Git's scissors line, and `scanTag` scanning the object
  ID so a random SHA could look like a token.
- Cause: the hook fixture copied the production bytes, so running the
  worktree script passed; the closing-keyword tests covered only the
  plural forms and a comma list on one line; the scissors check matched
  a substring; the tag scan read metadata as message text.
- Fix: `TestCommitMsgHookRunsPinnedBlob` and
  `TestPrePushHookRunsPinnedBlobs` overwrite the worktree scripts and
  prove the pinned blobs run; `TestBroadClosingNumbersKeywords` and
  `TestFreezeClosingKeywordsAndComments` cover `Fix`, `Close`,
  `Resolve`, and `Fixes #1,\n#8`; `TestFreezeUsage` covers
  `freeze --message ""`; `cutScissors` (called inside `gitStripspace`)
  matches only the exact scissors line; `scanTag` skips the object ID
  and tagger, and `TestScanTagSkipsMetadata` covers it.
- Lesson: a test must prove the exact value the code uses. A substring
  match is not a marker, and a parser must not read metadata as content.
- Test: `TestCommitMsgHookRunsPinnedBlob`,
  `TestPrePushHookRunsPinnedBlobs`, `TestBroadClosingNumbersKeywords`,
  `TestFreezeClosingKeywordsAndComments`, `TestFreezeUsage`,
  `TestFreezeGreaterThanEightCommentNotScissors`, `TestFreezeCommentChar`,
  and `TestScanTagSkipsMetadata`.
- Repeated: the test-strength gaps repeat L-010 (a test must be able to
  fail), L-014 (test each boundary), and L-024 (the claimed test must
  exist); R122 is the same lesson-log gap as L-025.
- Escalated: owner order, 2026-12-13. When a fixture copies production
  bytes, change the worktree copy and prove the pinned value still
  wins; when a parser looks for a marker, match the exact marker; when
  a scanner reads a structured object, scan only the content fields.

## L-031: A held label is not a permanent shield

- Date: 2026-12-13.
- Symptom: Canary round 15 found a stale `held-for-owner` label let a
  test-only commit land after a failed run, the gate re-implemented
  Git's comment cleanup and could disagree with Git, `ghEnv()` dropped
  `GH_HOST` without pinning `github.com`, `internal/gate/push.go`
  scanned commit and tag objects with uncapped `git(...)` instead of
  `gitCapped`, and the tag scan dropped message lines that start with
  `object` or `tagger` and a space.
- Cause: the held list was computed before the newest run; the gate
  parsed the message itself instead of using Git's cleanup; `ghEnv()`
  relied on ambient defaults; `push.go` missed the subprocess cap used
  in `freeze.go`; the tag scan filtered the whole body instead of the
  header.
- Fix: `repoFailure` makes a held issue blocking after `failure`,
  `timed_out`, `action_required`, or `stale`; `gitStripspace` refuses
  `core.commentChar=auto` and `core.commentString=auto` fail-closed via
  `refuseAutoComment` (honoring `-c` via `configEnv()`), applies Git's
  configured comment character, scissors line (`cutScissors`), and
  whitespace cleanup, and compares the raw and cleaned scans; `ghEnv()`
  appends `GH_HOST=github.com`; `scanTagChain`, `scanCommit`, and
  `scanTag` use `gitCapped` with `maxPushScan` (`MaxScanBytes`);
  `scanTag` splits the header from the message and drops only header
  lines.
- Lesson: a permission label must be re-checked against the newest
  run, a parser must follow the tool's real syntax, and every external
  command keeps the same host lock and byte cap.
- Test: `TestFreezeHeldIssueFailedRunIsBlocking`,
  `TestFreezeHeldIssueFailureConclusions`, `TestRepoFailure`,
  `TestFreezeCommentChar`, `TestFreezeCommentString`,
  `TestFreezeCommentOverride`, `TestFreezeCommentClosingAmbiguous`,
  `TestFreezeCommentCharAutoRefused`,
  `TestFreezeCommentStringSpaceScissors`,
  `TestReadCommentConfigAndStripspaceErrors`,
  `TestFreezeGreaterThanEightCommentNotScissors`,
  `TestFreezePushVerbatimCommentLine`, `TestGhEnvPinsHost`,
  `TestPushScanCap`, `TestScanTagNameTokenRefused`, and
  `TestScanTagMessageHeaderWords`.
- Repeated: the edge-case and parser gaps repeat L-014 (test each
  boundary) and L-024 (the claimed test must match the code); missing
  `GH_HOST=github.com` and uncapped `git(...)` in `push.go` repeat
  L-029's origin-lock and subprocess-cap lessons.
- Escalated: owner order, 2026-12-13. Recompute a permission from the
  newest state; read the tool's configured syntax; pin the remote host
  and cap every subprocess output across sibling gate files.

## L-032: A Python one-liner is still Python

- Date: 2026-12-13.
- Symptom: an agent used an inline `python3` script to move Go functions
  between files, breaking the no-Python law even though no Python file
  was committed.
- Cause: a bulk move looked faster with a script than with the editor.
- Fix: the move was redone with the repository's editor tools; no Python
  command runs in this repository, not even a one-off.
- Lesson: the language ban covers every command, not only committed
  files. A transient tool is still a tool the rule forbids.
- Test: none; this is a process rule. The mechanical gate covers Python
  files, so the owner alert is the control.
- Repeated: first time.
- Escalated: owner alert, 2026-12-13. An agent that reaches for a banned
  language stops and uses the allowed editor tools instead.

## L-033: Keep policy rules pure and separate from I/O

- Date: 2026-12-13.
- Symptom: `separation-of-concerns` rejected `internal/gate/freeze_rules.go`
  at 329 lines because it mixed pure freeze policy (`freezeDecision`,
  `fixDecision`) with `pushedPaths`/`pushedDiff`/`readMessage` I/O and
  called `gitStripspace` inside `fixDecision`.
- Cause: new git/file readers and subprocess cleanup landed inside the
  policy file instead of the git/remote adapters.
- Fix: moved remote URL helpers to `internal/gate/freeze_remote.go` and
  git/file path and stripspace readers to `internal/gate/freeze_git.go`,
  and split `freezeDecision` into pure `freezeStatus` and `fixDecision`
  in `internal/gate/freeze_rules.go` (272 lines, no `root` field or I/O
  imports).
- Lesson: keep policy files free of `os`/`io`/`os/exec` imports and push
  every file, git, and subprocess read into the caller shell before
  policy evaluation.
- Test: `TestFreezeRulesPureBoundary` and `TestFreezePolicyPure`
  (`internal/gate/freeze_parse_test.go`).
- Repeated: repeats L-019 (decision logic mixed with Git/file I/O in one
  unit).
- Escalated: canary round 27, 2026-12-13. Policy files stay under 300
  lines with zero `os`/`io`/`os/exec` imports, enforced mechanically by
  `TestFreezeRulesPureBoundary` before review.

## L-034: Guard subprocess output writers across cmd.WaitDelay

- Date: 2026-12-13.
- Symptom: `race-conditions-review` noted that `cappedWriter` had no
  mutex while `exec.CommandContext` with `cmd.WaitDelay` can return
  `exec.ErrWaitDelay` if a grandchild keeps stdout/stderr open, letting
  the `os/exec` copy goroutine write while the caller reads `over` or
  `buf`.
- Cause: `cappedWriter` assumed `cmd.Run()` always waited until every
  `io.Writer` goroutine finished before the caller read its fields.
- Fix: added `sync.Mutex` (`mu`) to `cappedWriter` in
  `internal/gate/freeze_gh.go`, guarded `Write`, added `isOver()`,
  `len()`, `text()`, and defensive-copy `bytes()` helpers, updated
  callers in `freeze.go`, `freeze_gh.go`, and `freeze_git.go`, and
  gated stderr reads behind `ctx.Err() == nil`.
- Lesson: any custom `io.Writer` passed to `exec.CommandContext` with
  `WaitDelay` must synchronize writes and post-`Run` reads with a mutex
  and return copied snapshots.
- Test: `TestCappedWriterSnapshot` (`internal/gate/freeze_parse_test.go`);
  `race-conditions-review` on code changes.
- Repeated: first time.
- Escalated: none.

## L-035: Go on Windows ignores SSL_CERT_FILE in gh

- Date: 2026-12-13.
- Symptom: `git commit -s` failed inside Antigravity's Windows proxy
  with `x509: certificate signed by unknown authority` from `gh run list`,
  even though `git fetch` and `git push` succeeded using
  `GIT_SSL_CAINFO`.
- Cause: Go's standard `x509.SystemCertPool` on Windows uses the
  Windows CryptoAPI root store and ignores `SSL_CERT_FILE`, so `gh`
  rejected the proxy's temporary CA certificate.
- Fix: added `internal/gate/freeze_http.go` so when `SSL_CERT_FILE` is
  set, `lm-gate` validates the PEM file (absolute regular file outside
  the worktree and vault, at most 2 MiB), fetches the token locally with
  `gh auth token`, and queries the GitHub REST API directly with
  `net/http` using `SystemCertPool()` plus `SSL_CERT_FILE`, proxy
  support, TLS 1.2+, redirect refusal, and `MaxScanBytes` caps.
- Lesson: a CLI tool written in Go may ignore `SSL_CERT_FILE` on
  Windows; when `SSL_CERT_FILE` is set, read the token locally and load
  the PEM pool explicitly in Go `net/http`.
- Test: `TestFreezeHTTPReadsRunsAndIssues`, `TestFreezeHTTPCertValidation`,
  `TestFreezeHTTPErrorsAndCaps`, `TestFreezeHTTPBadTokensAndFailureBranches`,
  `TestFreezeHTTPDefensivePaths`, `TestParseFreezeAPIJSONBounds`, and
  `FuzzParseFreezeAPIJSON`.
- Repeated: initial `freeze_http_test.go` omitted exact-limit tests for
  `maxTokenBytes` (`4096`) and `MaxScanBytes` (`50 MB`) and error-branch
  tests through `readFreezeAPI`, repeating `L-014` and `L-027`.
- Escalated: canary round 29, 2026-12-13. Every new byte cap or HTTP error
  branch ships with paired at-limit and past-limit tests and full
  error-path tests before the first canary run.

## L-036: Avoid loop-header length comparisons that mutate into infinite loops

- Date: 2026-12-13.
- Symptom: `gremlins` timed out on two mutants (`CONDITIONALS_BOUNDARY`
  `len(out) >= 0` and `CONDITIONALS_NEGATION` `len(out) <= 0`) at
  `for len(out) > 0` in `internal/gate/freeze_git.go` (`parseNulPaths`),
  failing the `heavy` GitHub job (Issue #17).
- Cause: a slice-draining `for len(out) > 0` header gives `gremlins` a
  comparison operator whose negated or boundary form stays true on empty
  input and loops forever until the mutant timeout.
- Fix: replaced the manual `for len(out) > 0` + `strings.Cut` loop in
  `parseNulPaths` with `for p := range strings.SplitSeq(out, "\x00")`
  (Go 1.27 streaming iterator), leaving no loop-header comparison
  operator to mutate.
- Lesson: scan delimited strings with `strings.SplitSeq` instead of a
  `for len(s) > 0` shrink loop so mutation testing cannot turn empty-input
  termination into an infinite loop.
- Test: `TestParseNulPaths` (`internal/gate/freeze_parse_test.go`).
- Repeated: first time.
- Escalated: none.

## L-037: Expand Windows 8.3 short names on the longest existing ancestor

- Date: 2026-12-13.
- Symptom: `TestInsideToolHopLimit` and `TestAnchorPathAndWinRoots`
  failed on `windows-latest` in Heavy run `49096368242` (Issue #18)
  because `t.TempDir()` uses an 8.3 short path (`RUNNER~1`) that
  remained unexpanded on missing leaf paths, causing `insideTool` to
  miss containment.
- Cause: `walkLinks` in `internal/gate/freeze_tools.go` called
  `filepath.EvalSymlinks(cur)` on the full path, which succeeds for an
  existing directory root (`RUNNER~1` -> `runneradmin`) but returns
  `ErrNotExist` when the trailing leaf does not exist yet.
- Fix: added `evalExistingPrefix` in `internal/gate/freeze_tools.go`
  to walk up to the longest existing ancestor, run `filepath.EvalSymlinks`
  there, and rejoin the missing tail components. Authorized for
  `internal/gate/` under the owner's standing red-`main` fix instruction
  (`Fixes #17`, `Fixes #18`).
- Lesson: on Windows, `filepath.EvalSymlinks` only expands 8.3 short
  names when the probed path exists; containment checks on possibly
  non-existent paths must evaluate the deepest existing ancestor.
- Test: `TestEvalExistingPrefix` (`internal/gate/freeze_parse_test.go`),
  `TestInsideToolHopLimit`, and `TestAnchorPathAndWinRoots`
  (`internal/gate/freeze_main_test.go`).
- Repeated: first time.
- Escalated: none.

## L-038: Match heavy-go.sh and windows job timeouts to -race runtime

- Date: 2026-12-13.
- Symptom: `windows` `Race` in Heavy run `49105330425` timed out at
  `600.120s` while `Tier 2` took `11m53s` and passed at `97.1%` coverage,
  keeping Issue `#18` open.
- Cause: `scripts/heavy-go.sh` omitted `-timeout` so `go test -race`
  used Go's 10-minute default, and the `windows` job's
  `timeout-minutes: 30` budget in `.github/workflows/heavy.yml` was too
  tight for both `Tier 2` and `-race`.
- Fix: added `-timeout=30m` to `scripts/heavy-go.sh` and raised the
  `windows` job `timeout-minutes` to `60` in `.github/workflows/heavy.yml`.
  Authorized under the owner's standing red-`main` fix instruction
  (`Fixes #18`).
- Lesson: pass an explicit `-timeout` to `go test` in CI scripts matching
  the job budget, and check GitHub Actions `conclusion == "success"`
  directly rather than relying on `freeze --push` when `HEAD` itself
  carries `Fixes #N`.
- Test: `TestHeavyGoScope` (`internal/gate/heavy_scripts_test.go`) and
  `TestHeavyWorkflowJobs` (`internal/gate/heavy_workflow_test.go`).
- Repeated: first time.
- Escalated: none.

## L-039: Scope domain reviewers by changed paths and route routine checks to fast models

- Date: 2026-12-13.
- Symptom: Every commit ran all 37 reviewer subagents on the full
  reasoning model even for tiny docs or CI changes where 20+ domain
  reviewers (such as XenForo, frontend UI, ML, or database checks) had
  zero touched files, burning tokens and time; WordPress (`wp-plugin/`)
  also lacked its own dedicated skill next to `xenforo-connector-review`.
- Cause: `internal/gate/skill_need.go` forced `allSkills()` for every
  tree under the 2026-12-11 all-skills rule, and no tool-agnostic
  `needed-skills.txt` manifest or `wordpress-connector-review` skill
  existed.
- Fix: added `.opencode/skills/wordpress-connector-review/SKILL.md` (44
  skills total: 6 builders, 38 reviewers = 6 core canaries + 32 follow-on
  reviewers), bumped receipt version to `A1A6` with `A1A5` legacy
  support in `internal/gate/receipt_legacy.go`, implemented Medium
  path-scoped triggers plus `NeededSkills` (`lm-gate needed` and
  `needed-skills.txt` in `scripts/review-pack.sh`) in
  `internal/gate/skill_scope.go` and `skill_need.go` with Strong/Fast
  model tiering, and updated rulebooks and `specs/00-gates.md`.
  Explicit owner authorization (`2026-12-13`, answers Medium / A1 / A2 /
  yes to `wordpress-connector-review`) covers edits to `internal/gate/`,
  `scripts/`, `.opencode/skills/`, `AGENTS.md`, `CLAUDE.md`, and
  `GEMINI.md`.
- Lesson: keep the 6 core canaries always-on, run domain reviewers only
  when their files change (failing closed to all 44 skills on CUDA,
  unknown, doubtful, symlink, or submodule paths, and running full
  44-skill sweeps on releases), and route routine checklists to fast
  models so every CLI agent (Antigravity, Claude Code, Codex, OpenCode)
  stays fast and token-lean.
- Test: `TestRequiredSkillsScoped`, `TestEverySkillReachable`,
  `TestNeededSkillsOrderingAndTiers`, `TestDocAndExcludedPathScopes`,
  `TestSubstrAndExactAreaRules`, `TestGateA1A5SkillsFrozen`,
  `TestVerifyRefGateA1A5Receipt`, `TestVerifyRefGateA1A5Failures`,
  `TestVerifyRefGateA1A5Cuda`, `TestVerifyRefGateA1A5TreeWave`,
  `TestNeededCommand`, and `TestLiveSkillCounts`.
- Round fixes: Canary Round 1 findings (`R1-01`..`R1-05`, repeating
  L-012/L-020 on fail-closed CUDA and excluded doc/area scoping, plus
  `docs/skills-merge.md` and `specs/00-gates.md` count/example alignment),
  Canary Round 2 findings (`R2-01`..`R2-04`: `TestVerifyRefGateA1A5TreeWave`
  for empty tree/wave on A1A5 receipts, strong-tier and alphabetical
  assertions on CUDA `NeededSkills`, and `L-001` planned qualifiers on
  `lm-gate release` in `AGENTS.md`/`docs/user-manual.md`), Canary Round 3
  (`R3-01`: `.opencode/config.json` non-doc test case, `addSkill`
  first-reason preservation assertion in `internal/gate/skill_scope_test.go`,
  and em-dash removal in `docs/user-manual.md:163`), and Canary Round 4
  (`R4-01`/`R4-02`: `L-039` completeness update and 1-day owner waiver
  `docs/waivers/2026-12-13-a1a6-canary-waiver.md` expiring `2026-12-14`
  for `REQ-00-119`, granted `2026-12-13`) were all applied before signing.
- Repeated: repeats L-001, L-004, L-010, L-012, L-014, L-020, L-023,
  L-025, and L-028 (planned markers, skill-count sweeps across rulebooks,
  specs, merge record, and tests, lesson logging of prior round fixes,
  and fail-closed/path-scoping gaps).
- Escalated: owner order, 2026-12-13; 1-day `REQ-00-119` waiver granted
  2026-12-13 in `docs/waivers/2026-12-13-a1a6-canary-waiver.md` (expires
  2026-12-14).

## L-040: Move Tier 3 heavy tests to nightly and release, fix CI Windows timeout, and codify parallel workers and v1 issues

- Date: 2026-12-13.
- Symptom: Commit `67f668c` CI `test (windows-latest)` failed at `600.1s`
  hitting Go's default 10-minute `-timeout` under `-race`, and every
  routine push waited 45+ minutes for `heavy.yml` mutation runs.
- Cause: `.github/workflows/ci.yml:92` ran `go test -json -race ./...`
  without `-timeout`, `.github/workflows/heavy.yml` triggered on every
  `push: main`, and `newestRun` (`internal/gate/freeze_rules.go`)
  rejected heavy runs whose `HeadSHA != st.Remote`.
- Fix: Moved `-race` out of `ci.yml` (adding `-count=1 -timeout=18m`
  and `timeout-minutes: 25`), removed `push:` from `heavy.yml` so all
  Tier 3 heavy checks run on `schedule` (nightly) and `workflow_dispatch`
  (release), updated `newestRun` and `runVerdict` in `freeze_rules.go`
  to check the latest heavy run on `main`, and recorded `ADR-0020` adding
  `@stryker-mutator/core` (`>= 95%`) for TypeScript mutation, max-6
  parallel disjoint coding workers (no worktrees, single commit
  coordinator) as default, Baby Step 5b (`v1-build` GitHub Issues
  after Specs `00` to `28` (old `00` to `10`)), and test-only fixture
  template caching (`internal/gate/tpl_cache_test.go`) eliminating
  redundant `git.exe` spawns so Windows Tier 2 finishes well under
  timeout. Owner order (`2026-12-13`) authorizes edits to `.github/workflows/`,
  `scripts/tier2.sh`, `internal/gate/`, `specs/00-gates.md`, `AGENTS.md`,
  `CLAUDE.md`, and `GEMINI.md`.
- Lesson: Keep push CI fast (Tier 1 + Tier 2 without `-race`), run all
  slow Tier 3 heavy checks (mutation across Go, Rust, and TypeScript,
  race, fuzz, integration, E2E, benchmarks) nightly and at release, and
  enforce the red-`main` freeze on the latest heavy run on `main` plus
  open `ci-failure` issues.
- Test: `TestFreezePassedEarlierCommitAllowsCommit`,
  `TestFreezeEarlierCommitPure`, `TestFreezePolicyPure`,
  `TestHeavyWorkflowTriggersAndCITimeout`, and
  `TestCopyTreeAndTemplateCache`.
- Repeated: repeats L-004, L-023, L-024, L-029, and L-038 (sweep every
  rulebook/spec/manual copy after rule changes, cite proving regression
  tests, and CI/workflow timeout tuning across Go test runs).
- Escalated: owner order, 2026-12-13 (`ADR-0020`).

## L-041: Live 3m/6m/10m watchdog, read-only reviewers, mandatory 6-worker workflow, and Brick B/C gate hardening

- Date: 2026-12-13.
- Symptom: A canary reviewer stalled in issue `#19` after invoking a
  shell command (`run_command`) with nested quotes while checking file
  geometry, even though Tier 1 already validates `400/60/80` limits.
  Meanwhile, sequential single-worker execution and unparallelized
  `internal/gate` tests slowed iteration, `skill_scope.go` needed
  hardened path/segment triggers and PHP 8.3+ XenForo alignment, and
  Tier 2/Tier 3 lacked a flaky-test hunt, reproducible build check, and
  SHA-256 bare-remote hook end-to-end test.
- Cause: Watchdog rules used a passive 5m/10m cadence without an armed
  live coordinator timer or a strict ban on reviewer shell commands;
  parallel 6-worker execution was only default rather than mandatory;
  `internal/gate` tests did not run in parallel with `sync.Map`
  (`vaultOverrides`) per-root vault overrides in `internal/gate/text.go`
  and `sync.Once` fixture template caching in
  `internal/gate/tpl_cache_test.go`; and Brick C gate checks were still
  pending in 4b.
- Fix:
  1. **Live watchdog and read-only reviewers:** Updated
     `docs/agent-watchdog.md`, `docs/review-protocol.md`, `AGENTS.md`
     (§14, §14.1), and `specs/00-gates.md` (`E-110`, `TC-50`) to arm a
     live coordinator timer (`schedule`, `180s`, `TimerCondition: "any"`)
     for every review wave and parallel coding wave: at 3m silent, check
     states, nudge via `send_message`, and re-arm `180s`; at 6m silent,
     kill, log in review notes and a `stalled` GitHub issue
     (`[WATCH] <run> <skill> stalled`), and respawn on the same frozen
     pack; at 10m wave cap, escalate to the owner if a replacement also
     stalls. Reviewers must use `read_file` only on the review pack and
     never call `run_command`.
  2. **Mandatory 6-worker parallel coding + Brick B Tier 2 speedup:**
     Updated `AGENTS.md` (§2 law 7, §14), `ADR-0020`, `specs/00-gates.md`
     (`REQ-00-002`), and `ROADMAP.md` so independent coding or
     file-editing tasks MUST run in parallel with up to 6 workers on
     strictly disjoint files/folders (no worktrees, single commit
     coordinator), and parallelized `internal/gate` tests
     (`t.Parallel()`, `sync.Map` via `vaultOverrides` for per-root vault
     overrides in `internal/gate/text.go`, and `sync.Once` for fixture
     template caching in `internal/gate/tpl_cache_test.go`).
  3. **Brick C skill scoping + flaky/repro/bare-remote gates:** Updated
     `xenforo-connector-review` for PHP 8.3+ safety, hardened
     `internal/gate/skill_scope.go` triggers, added `scripts/heavy-go.sh
     flaky` (shuffle/count hunt) and `scripts/heavy-repro.sh` in
     `.github/workflows/heavy.yml`, and added SHA-256 bare-remote hook
     end-to-end tests (`internal/gate/hook_bare_e2e_test.go`), syncing
     `specs/00-gates.md`, `docs/hard-block-matrix.md`, and `ROADMAP.md`.
  4. **Owner authorization (2026-12-13):** Owner authorized edits to
     `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `.opencode/skills/`,
     `.github/workflows/`, `scripts/`, `internal/gate/`, and
     `specs/00-gates.md`.
- Lesson: Enforce liveness with a live `180s` coordinator timer, ban
  shell calls in read-only reviewers so Tier 1 handles geometry, mandate
  disjoint 6-worker parallelism for independent edits, and keep every
  matrix/spec/roadmap copy aligned in the same wave.
- Test: Tier 1 gate, Tier 2 parallel `internal/gate` suite +
  `hook_bare_e2e_test.go`, `skill_scope` tests,
  `TestUseVaultForPerRootIsolation`, `TestReproScript`,
  `TestSkillScopeNoFalseSubstrings`, `TestHookBarePrePushCleanPass`,
  `TestHeavyGoScope`, `TestHeavyWorkflowJobs`, `TestCitedSpecIDsExist`,
  and `TestLiveSkillCounts`.
- Repeated: repeats L-004, L-023, L-024, and L-040 (rulebook/spec/matrix
  sweep across all copies and reviewer/watchdog process hardening).
- Escalated: owner order, 2026-12-13.

## L-042: Brick D cache, build-tool, plugin-pin, badge-slug, and Tier 2 tree-guard gates

- Date: 2026-12-13.
- Symptom: Five Baby Step 4b checks stayed prose-only in `specs/00-gates.md`
  and `ROADMAP.md`: (a) stray cache outputs, `buck-out/` and
  `ui/node_modules/` budget counting, 80% warning, `.prune.lock` and
  whole-unit pruning, and `TMPDIR`/`GOTMPDIR` redirection; (b) Buck2,
  lefthook, and GoReleaser pins, local-only rules, and `lefthook.yml`
  bypass checks; (c) Claude plugin and hook pin checks; (d) the
  `README.md`-only public repo slug check; and (e) `scripts/tier2.sh`
  clean-worktree refusal, `git write-tree` hash printing, and mid-run
  tree checks. Also, `scripts/heavy-repro.sh` (commit `99a5d5e1` NOTE)
  and `scripts/gate.sh` needed pre-set temp variables before `EXIT`
  traps under `set -u`.
- Cause: Baby Step 4a (`ADR-0003` items 9 to 14, `ADR-0005`,
  `ADR-0006`, `ADR-0008`, `REQ-00-088` to `REQ-00-114`) scheduled these
  for Baby Step 4b, leaving `ROADMAP.md`, `specs/00-gates.md`,
  `docs/hard-block-matrix.md`, `docs/user-manual.md`, ADRs, and rulebooks
  marking them planned.
- Fix:
  1. **One cache root & temp redirection (`internal/gate/cache.go`,
     `cache_outputs.go`, `report.go`, `scripts/*.sh`):** Enforced
     `CheckCacheOutputs` for stray build outputs (`engine_rust/target`,
     `ui/dist`, banned cache dirs), case-insensitive Windows cache dirs
     (`go-build`, `go-mod`, `tmp`), `buck-out/` and `ui/node_modules/`
     counting, 80% warning (`3,200,000,000` bytes), `.prune.lock` guard,
     whole-unit pruning (keeping Go caches whole),
     `TMPDIR`/`TMP`/`TEMP`/`GOTMPDIR` redirection to `{CACHE_ROOT}/tmp`
     in `gate.sh`, `tier2.sh`, `ci-check.sh`, and `heavy-repro.sh`, and
     pre-set `EXIT` trap variables (`b1`, `b2`, `c1`, `c2` in
     `scripts/heavy-repro.sh`; `ACT`, `EXP`, `SNAP` in
     `scripts/gate.sh`; `COV`, `EVENTS` in `scripts/tier2.sh`) before
     `mktemp` under `set -u`. Tier 3 CI leak audit and installed
     user-folder checks stay Tier 3 / future work.
  2. **Build-tool & local-only gate (`internal/gate/build_tools.go`,
     `internal/gate/build_tools_cfg.go`):** Added `CheckBuildTools` for
     Buck2/lefthook/GoReleaser SHA-256 pins and per-stanza unpinned
     download refusal (`REQ-00-088`) in scripts, hooks,
     `.github/workflows/`, and `.github/actions/`, with UTF-8-safe
     `low` slicing in `build_tools.go`; local-only checks banning Bazel,
     Dagger, and Buck2 remote execution/cache across `.buckconfig`,
     `BUCK`, and `*.bzl` (`REQ-00-089`); `lefthook.yml` `skip`/`only`,
     flow/TOML/JSON, tracked `lefthook-local.*`, and
     `LEFTHOOK=0`/`LEFTHOOK_EXCLUDE` bypass checks (`REQ-00-093`); and
     GoReleaser packaging-only checks requiring `release.disable: true`
     and checking flow forms (`ADR-0006`). Moving `.githooks/` to
     `lefthook.yml` and `scripts/hooks/` stays open for Brick E
     (`ROADMAP.md:117`).
  3. **Claude plugin & hook pins (`internal/gate/plugin_pins.go`,
     `workflows.go`, `scripts/pin-gate.sh`):** Added `CheckPluginPins`
     and case-insensitive `pin-gate.sh` checks for `plugin-pins.txt` and
     `plugin-hook-pins.txt` (`REQ-00-091`, `TC-96`, `TC-97`);
     `plugins/claude-leviathan/` itself lands in Baby Step 6.
  4. **README-only badge slug (`internal/gate/slug.go`):** Added
     `CheckBadgeSlug` (`REQ-00-094`, `TC-100`, `ADR-0008`), using
     `lineAt(lower, at)` in `slug.go` so multi-byte UTF-8 case folding
     never shifts offsets, allowing the public `owner/repo` slug only in
     `README.md` badge and link URLs.
  5. **Tier 2 clean-tree, tree-hash, and temp-isolation guards
     (`scripts/tier2.sh`, `cmd/lm-gate/`):** Added `check_clean`
     before/after tests (`git ls-files -v` hidden-flag guards),
     `git write-tree` printing (`Tier 2 tree: <hash>`), and mid-run tree
     checks (`TC-140`, `REQ-00-114`), keeping the untrusted-input
     `--no-compile` review procedure planned. Set
     `GIT_CEILING_DIRECTORIES` to `$ROOT/.cache` in `scripts/tier2.sh`
     so redirected `t.TempDir()` stays isolated from `$ROOT/.git`, and
     used an in-process `checkFreeze` seam in `cmd/lm-gate` so freeze
     CLI tests need no test binaries outside `.cache` while
     `CheckEnclosingTools` stays intact.
  6. **Docs sync & owner authorization (2026-12-13, `/goal complete all
     things asked`; 2026-12-14, 1-day `REQ-00-119` waiver):** Owner
     authorized edits to `internal/gate/`, `cmd/lm-gate/`, `scripts/`,
     `specs/00-gates.md`, `AGENTS.md`, `CLAUDE.md`, and `GEMINI.md`, plus
     the 1-day `REQ-00-119` owner waiver
     (`docs/waivers/2026-12-14-brickd-canary-waiver.md`, granted
     `2026-12-14` `01:01 UTC`, expires `2026-12-15`). Synced
     `specs/00-gates.md` (`BDD-16`, `BDD-21`), `ROADMAP.md`,
     `docs/hard-block-matrix.md`, `docs/user-manual.md`,
     `docs/adr/0002-buck2-top-level-build-graph.md`,
     `0003-one-cache-root-4gb-7-day-prune.md`,
     `0004-claude-writer-plugin-cockpit.md`,
     `0005-lefthook-replaces-githooks.md`,
     `0006-goreleaser-packages-releases-under-buck2.md`,
     `0007-dagger-stays-banned.md`,
     `0008-readme-badges-name-the-public-repo.md`, and the three
     identical rulebooks (`AGENTS.md`, `CLAUDE.md`, `GEMINI.md`).
- Round fixes: `R1-01`..`R1-09` (UTF-8 offsets, per-stanza pins,
  lefthook/GoReleaser guards, stray outputs, `checkFreeze` seam,
  BDD-16/21 sync, case-insensitive pins/caches), `R2-01`..`R2-04` (TOML
  `\"` escapes, GoReleaser `bKeyInd`, doc/BDD quotes, tracked
  `engine_rust/target`/`ui/dist`, read-only prune, orphan hook pin),
  `R3-01`..`R3-02` (dotted inline TOML keys, root `goreleaser.*`,
  `gh release download`), `R4-01`..`R4-03` (TOML triple quotes,
  `hasGHDownload`, mixed-case `GoReleaser.*`,
  `ADR-0002`/`0004`/`ROADMAP.md:115`), `R5-01`..`R5-02` (`ADR-0007`
  live Dagger block, `ADR-0005`/`0006` notes,
  `docs/waivers/2026-12-14-brickd-canary-waiver.md`, and `L-042`
  updates), `R6-01` (`plugin_pins.go` sanitized read errors and
  `"plugins/claude-leviathan"` failure path, `cache_outputs.go` stat
  error surfacing, `scripts/pin-gate.sh` plugin output message), and
  `R6-02` (`TestRound11PinPluginAndHooks` in `round11_pin_test.go`,
  `pin-gate.sh` trap pre-init, `cache_audit_test.go` link error checks,
  duplicate pin test).
- Lesson: Pre-set cleanup variables before `EXIT` traps under `set -u`,
  set `GIT_CEILING_DIRECTORIES` when redirecting temp dirs into
  `.cache`, use an in-process `checkFreeze` seam in `cmd/lm-gate`
  instead of test binaries outside `.cache` or weakening
  `CheckEnclosingTools`, keep UTF-8 offsets aligned across case folding,
  state exact planned boundaries (Tier 3 CI cache audit, `.githooks/` to
  `lefthook.yml`, `--no-compile`), and sync every spec, ADR, matrix,
  manual, roadmap, and rulebook copy in the same batch.
- Test: `TestCacheWarnAt80Percent`, `TestCachePruneLockSkipsPrune`,
  `TestCacheWholeUnitPrune`, `TestCacheCountsBuckOutAndNodeModules`,
  `TestCheckCacheOutputsTrackedAndStray`, `TestCacheAuditNoHomeWrites`,
  `TestCacheWindowsCaseInsensitiveGoAndTmp`
  (`internal/gate/cache_audit_test.go`); `TestTC94BazelAndDaggerBanned`,
  `TestTC93Buck2LocalOnly`, `TestTC99LefthookBypassGuard`,
  `TestTC99LefthookTOMLAndJSON`, `TestTC99LefthookEnvBypass`,
  `TestBuildToolsGoReleaser`, `TestTC92UnpinnedDownloadsFail`,
  `TestTC92WorkflowStanzaIsolation`, `TestTC92PinnedADRAssets`,
  `TestBuildToolsRealRepoPasses` (`internal/gate/build_tools_test.go`);
  `TestPluginPinsEmptyRepoPasses`,
  `TestPluginPinsMissingAndEmptyFail`,
  `TestPluginPinsMatchAndTamper`, `TestPluginHooksBlockedUnlessPinned`
  (`internal/gate/plugin_pins_test.go`); `TestRound11PinPluginAndHooks`
  (`internal/gate/round11_pin_test.go`); `TestBadgeSlugBlocksNonReadme`,
  `TestBadgeSlugBlocksFromOriginAndBlob`, `TestBadgeSlugOriginOnly`,
  `TestBadgeSlugReadmeRules`, `TestBadgeSlugRealRepoPasses`,
  `TestBadgeSlugLowercaseExpansionLine`,
  `TestBadgeSlugShieldsAndGenericLinks` (`internal/gate/slug_test.go`);
  `TestTier2TreeCleanAndTmp`, `TestTier2TreeDirtyWorktree`,
  `TestTier2TreeMidRunChange` (`internal/gate/tier2_tree_test.go`);
  `TestFreezeCLISuccess`, `TestFreezeCLICheckToolPathsRefusal`, and
  `TestFreezeCLINoRootFlag` (`cmd/lm-gate/freeze_test.go`);
  `scripts/tier2.sh`; `TestCitedSpecIDsExist`, `TestLiveSkillCounts`,
  `TestLiveLessonCounts`, and `TestSpecTestPathDefinition`.
- Repeated: `L-001`, `L-004`, `L-005`, `L-010`, `L-014`, `L-023`,
  `L-024`, `L-025`, and `L-041` (keep every copy aligned, handle parser
  edge cases, and separate live checks from still-planned work).
- Escalated: owner order, 2026-12-13 (`/goal complete all things asked`)
  and 2026-12-14 (1-day `REQ-00-119` Brick D waiver).

## L-043: Cross-platform whole-unit prune tests must age unit folders too

- Date: 2026-12-14.
- Symptom: After commit `5404446` pushed, `CI` `test (ubuntu-24.04)` (`49194005637` / job `151335566963`) failed `TestCacheWindowsCaseInsensitiveGoAndTmp` at `internal/gate/cache_audit_test.go:285` because `.cache/GO-BUILD/old.bin` and `.cache/Go-Mod/old.bin` were not pruned on Linux.
- Cause: `TestCacheWindowsCaseInsensitiveGoAndTmp` called `os.Chtimes` on `goBuildOld`, `goModOld`, and `tmpOld` without aging `filepath.Dir(goBuildOld)`, `filepath.Dir(goModOld)`, and `filepath.Dir(tmpOld)`. Because `scanUnit` (`internal/gate/cache.go`) inspects the unit folder's own modification time too, Linux kept those folders alive (their directory mtime stayed `now`), whereas Windows skipped unit pruning via `sameCacheName` so the bug only appeared on Linux.
- Fix: Added `filepath.Dir(goBuildOld)`, `filepath.Dir(goModOld)`, and `filepath.Dir(tmpOld)` to the `os.Chtimes` list in `TestCacheWindowsCaseInsensitiveGoAndTmp`.
- Lesson: When testing 7-day whole-unit pruning under `.cache`, always age both every child file and every unit subfolder inside the unit so behavior is identical on Windows and Linux.
- Test: `TestCacheWindowsCaseInsensitiveGoAndTmp` (`internal/gate/cache_audit_test.go`) and `TestLiveLessonCounts`.
- Repeated: `L-042`.
- Escalated: owner order, 2026-12-13 (`/goal complete all things asked`).

## L-044: Replace `.githooks/` with Lefthook v2.3.2, `LM_HOOK_ARG*` env handoff, and fail-closed hook stubs (Brick E1)

- Date: 2026-12-14.
- Symptom: `.githooks/` stayed live after Brick D (`ROADMAP.md` Baby Step 4b), `internal/gate/build_tools.go:33` held a 63-character SHA-256 string for `lefthook_2.3.2_Linux_x86_64` (missing its final `4`), and passing Git hook arguments via Lefthook `{1}`/`{2}` placeholders would interpolate unquoted into `sh -c`.
- Cause: The Lefthook migration (`ADR-0005`) had been deferred to Brick E1, the Linux SHA-256 constant in `internal/gate/build_tools.go:33` lost its trailing hex digit, and Lefthook's default generated hook files exit 0 silently when `lefthook` is missing while `{1}`/`{2}` expand unquoted under `sh -c`.
- Fix:
  1. Replaced `.githooks/` with root `lefthook.yml` (four hooks: `pre-commit`, `commit-msg`, `post-commit`, `pre-push`; `no_auto_install: true`) and `scripts/hooks/` (`pre-commit.sh`, `commit-msg.sh`, `post-commit.sh`, `pre-push.sh`, `install.sh`, `stubs.sh`).
  2. Replaced Lefthook `{1}`/`{2}` placeholders with `LM_HOOK_ARGC`, `LM_HOOK_ARG1`, and `LM_HOOK_ARG2` environment variables exported by `scripts/hooks/stubs.sh` and read then `unset` by `scripts/hooks/commit-msg.sh` and `scripts/hooks/pre-push.sh`, avoiding unquoted word-splitting and shell injection in `sh -c`.
  3. Fixed the 63-character SHA-256 bug at `internal/gate/build_tools.go:33` to the full 64-character `1e3fa8e82f7088a3a80811d32c2aeab3867b010c0fc184ef29cea8973a2caab4`.
  4. Made `scripts/hooks/install.sh` mark the pinned binary read-only (`chmod 0555`) so the `.cache/tools/` unit survives the 7-day whole-unit cache prune (`internal/gate/cache.go`, `E-38`), and replaced Lefthook's generated hooks via `scripts/hooks/stubs.sh` with fail-closed wrappers checking `LEFTHOOK*` environment switches and the binary's SHA-256 on every run; added strict `lefthook.yml`, local-override, and hook-folder checks (`internal/gate/lefthook.go`, `lefthook_read.go`, `hookspath.go`).
  5. Synced `specs/00-gates.md` (`§3.6.1`, `REQ-00-121`..`125`, `TC-187`..`200`, `E-114`..`126`, `BDD-31`..`34`), `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `README.md`, `ROADMAP.md`, `docs/adr/0005-lefthook-replaces-githooks.md`, `docs/hard-block-matrix.md`, and `docs/user-manual.md`.
  6. **Owner authorization (standing written instruction):** Owner authorized edits to `.githooks/`, `lefthook.yml`, `internal/gate/`, `scripts/hooks/`, `AGENTS.md`, `CLAUDE.md`, and `GEMINI.md` under Brick E1 (`ADR-0005`).
  7. Round 1 to Round 11 hardening and re-spec (with 1-day `REQ-00-119` owner waiver `docs/waivers/2026-12-14-bricke1-canary-waiver.md`, expires `2026-12-15`): re-specced `CheckHooksPath` (`internal/gate/hookspath.go`, `internal/gate/hookspath_lex.go`, `specs/00-gates.md` §3.6.1, `TC-198`, `TC-199`) to require explicit read/unset/list flags (eliminating `hpNoValue`/`hpEmptyArg`), added a quote-aware lexer (`hpLexer`, limiting backtick raw-string quoting to `.go` files and failing closed on shell/YAML backticks after `config`) plus strict read/bool/value-flag allow-list (`hpValidReadFlags`), shell odd-backslash `\<LF>` logical-line folding in `CheckHooksPath`, comment-aware odd-backslash continuation folding (`stripConfigComment` carrying `inQ` across `\`-continued lines, `hasOddTrailingBackslash`) and chained section-header parsing (`hpSection`) in `hooksPathSection`, mutant-killing, multi-match, list-mode, backtick, and multi-line quote tests (`hookspath_test.go`, `TestHooksPathMultiMatchAndModes` in `hookspath_lex_test.go`), quoted `LEFTHOOK` bypass checks (`text.go` incl. `.json`, `build_tools.go`), hardened `scripts/hooks/install.sh` (upfront `--global`/`--system` check, `LEFTHOOK*`/pipefail/WSL/`lefthook.cmd` guards), `TestLefthookInstallStandIn` + `.lefthook` disk/empty shape/JSON suppression/isolated `runHook` tests, removed duplicate `cd leviathan-meanders` in `README.md`, and synced doc details in `docs/user-manual.md`, `specs/00-gates.md`, and `docs/adr/0005-lefthook-replaces-githooks.md`.
- Lesson: Pass Git hook positional arguments via `LM_HOOK_ARG*` env vars from fail-closed `stubs.sh` wrappers instead of unquoted `{1}`/`{2}` placeholders, verify 64-char SHA-256 constants against the ADR table, mark `.cache/tools/` binaries `chmod 0555` so whole-unit cache pruning preserves them, and never write `core.hooksPath` setting commands in non-rule Markdown docs.
- Test: Brick E1 Lefthook, `stubs.sh`/`install.sh`, `hookspath`, and whole-unit cache tests, `scripts/tier2.sh`, `TestCitedSpecIDsExist`, `TestLiveSkillCounts`, and `TestLiveLessonCounts`.
- Repeated: repeats `L-004`, `L-023`, `L-042` (update every spec, ADR, rulebook, manual, matrix, and roadmap copy together).
- Escalated: owner order (`ADR-0005`, Brick E1).

## L-045: Guard heavy issue reopens against older commits with git merge-base --is-ancestor (E-88, Brick E2a)

- Date: 2026-12-14.
- Symptom: `scripts/heavy-report.sh` reopened any closed `ci-failure` issue regardless of commit ancestry, and `.github/workflows/heavy.yml`'s `report` job checked out `--depth=1` so `git merge-base --is-ancestor` could not run.
- Cause: The `E-88` older-commit guard had been deferred to Baby Step 4b (`ROADMAP.md`).
- Fix: Added `is_hex_sha()`, `should_reopen()`, and `report_body()` in `scripts/heavy-report.sh` (using `gh api --paginate` with a per-page `--jq` printing `c:<sha>` lines, last line wins, `E-33` empty-commit reopen, 40/64-hex SHA check, shallow/grafts check, fetch of `main` and then of the closing commit by name when it is missing locally, `GIT_NO_REPLACE_OBJECTS=1`, a SIGPIPE-safe bad-line check, `git -c core.commitGraph=false merge-base --is-ancestor`, and fail-closed returns), updated `.github/workflows/heavy.yml`'s `report` job checkout to fetch `"$GITHUB_SHA"` and `main` without `--depth=1`, split the check into `ggit()`, `last_close_sha()`, `full_history()`, `have_commit()`, and the decision `should_reopen()` (review round 2, `separation-of-concerns`), added `TestHeavyReportE88Ancestry`, `TestHeavyReportE88FailClosed`, and `TestHeavyReportCheckoutFullHistory` (`internal/gate/heavy_e88_test.go`), and synced `specs/00-gates.md` (`§3.9.1`, `§3.9.3`, `TC-148`, `TC-175`, `E-88`) and `ROADMAP.md`. The owner gave a standing written yes in chat on 2026-12-14 for agent edits to `scripts/`, `.github/workflows/`, `internal/gate/`, `cmd/lm-gate/`, `specs/00-gates.md`, and the three rulebooks. Review round 1 also removed the stale "planned" E-88 entries from spec 00 and ADR-0018, and limited the full-history checkout in `checkout_test.go` to the `report` job.
- Lesson: Never assume paginated `gh api` output is single-page (`--paginate` with a per-page `--jq`; real `gh` refuses `--slurp` with `--jq`, so a fake `gh` in tests must refuse it too), verify non-shallow/non-grafted history plus both commits locally before `git merge-base --is-ancestor`, and fail closed inside `|| status=1` helper chains.
- Test: `TestHeavyReportIssues`, `TestWorkflowsCheckOutSHA256` and `TestWorkflowJobCheckRefuses` (the report job may detach `"$GITHUB_SHA"` after a full fetch), `TestHeavyReportE88Ancestry`, `TestHeavyReportE88FailClosed`, `TestHeavyReportCheckoutFullHistory`, `scripts/tier2.sh`, `TestCitedSpecIDsExist`, `TestLiveSkillCounts`, `TestLiveLessonCounts`, `TestSpecTestPathDefinition`.
- Repeated: `L-004`, `L-023` (keep specs, workflows, scripts, tests, roadmap, and lessons synced).
- Escalated: owner order (2026-12-14 chat, standing yes for gate edits).

## L-046: Check untrusted input from Git objects with `lm-gate check --no-compile` (Brick E2b slice 1)

- Date: 2026-12-14.
- Symptom: spec 00 §3.2 refused every fork pull request and every new third-party dependency "until Baby Step 4b builds" a safe review procedure, but no procedure, no `--no-compile` mode, and no rule for which checks may run before review existed. Three draft designs disagreed: one fetched into the main `.git` and reviewed a `git archive` (which a candidate `.gitattributes` `export-ignore` or `export-subst` line can hide or change), one let a fork change gate files and re-pin them, and one ran Tier 2 on the PC before the full 44-skill review.
- Cause: the procedure had been deferred to Baby Step 4b, and the owner decisions it needed (gate-pinned paths, dependency Tier 2 evidence, Lean resolution, reviewer briefs) were not yet made.
- Fix:
  1. The owner decided on 2026-12-14: fork PRs may never change gate-pinned paths; new third-party libraries get Tier 2 evidence from a hand-started GitHub `dep-probe` job on a no-secret runner (slice 3); Lean dependencies are pinned by hand in `proofs/lake-manifest.json` and `lake` never resolves on the PC; `security-review` and `adversarial-review` get an untrusted-pack brief (ADR-0021).
  2. Wrote the whole procedure, steps S0 to S10, as spec 00 §3.2.1, split into three slices; slice 1 is built, slices 2 (fork pull request steps) and 3 (dependency path) are planned and their kinds stay refused until they land (E-80, E-82).
  3. Built slice 1: `lm-gate check --no-compile [--git-dir DIR --base REV --head REV] [--report FILE]` reads the candidate only from Git objects in a bare scratch repository under `{CACHE_ROOT}/untrusted/` (`SetObjectGitDir`, `LoadTreePair`, every read done twice and byte-identical), runs the mechanical, pin, and deny-list checks plus `CheckUntrusted` on every blob, turns off the working-tree fallbacks of `CheckLicenseFile` and `CheckAttributes`, prints every `SKIPPED (no-compile)` and `DEFERRED` check, and never starts anything but Git plumbing. `scripts/gate.sh` refuses a tracked `.cache` before it builds.
  4. Synced `specs/00-gates.md` (§3.2, §3.2.1, §3.4, §3.9, §3.12, `TC-139`, `TC-142`, `TC-149`, `TC-152` to `TC-154`, `TC-202` to `TC-209`, `TC-218`, `E-13`, `E-39`, `E-77`, `E-80`, `E-82`, `E-91`, `E-127` to `E-133`, `BDD-11`, `BDD-35`, `BDD-36`, `REQ-00-005`, `REQ-00-006`, `REQ-00-114`, `REQ-00-126`, `REQ-00-127`, `REQ-00-130`), added `docs/adr/0021-untrusted-input-procedure.md` and `docs/runbooks/untrusted-input.md`, and updated `docs/user-manual.md` and `ROADMAP.md`.
  5. Added by the coordinator after subagent edits under `internal/gate/` and `.opencode/skills/` were blocked by the session safety layer: `internal/gate/nocompile_test.go` (`TC-208`, `TC-209`), `cmd/lm-gate/nocompile_tools_test.go` (`TC-152`: stand-in `go`, `cargo`, `rustc`, `lake`, `pnpm`, `nvcc`, `clang-tidy`, and `lefthook` on PATH never start, and no `build.rs` or `init()` sentinel appears), the "Untrusted pack" briefs in the `security-review` and `adversarial-review` skills (owner written yes 2026-12-14), and a fix to `captureStdout` in `cmd/lm-gate/main_test.go`, which read the pipe only after the command returned and so hung on a long report. Also folded in the three E2a review notes: `TC-148` cited in `TestHeavyReportE88Ancestry`, `REQ-00-095` worded for divergent commits, and `have_commit` printing "closing commit not found on origin". Fixed an inverted name: `objectFileMissing` returned true when the file was present, so it was renamed `objectFilePresent` (covered by `TestNoCompileNoWorktreeFallback`). Round-2 review fixes: `FullIndex` now keeps the staged change list, because staged mode dropped it and so could never pass ("the list of changed paths is unknown"); under `--git-dir` the badge-slug check reads the trusted `origin` push URL before the switch to the scratch repository (`E-133`); and new tests cover `pairAgrees`, the blob size cap, the 2,000,000,000-byte tree cap, and the staged-index `TC-152` call.
- Lesson: an untrusted tree is data until the review and the owner yes are done. Read it from Git objects without filters, never through a checkout or `git archive`; refuse any change to the gate or to a tool config instead of re-pinning it; and never let a pre-review exit 0 count as a receipt pass. Mark every unbuilt slice "planned" and keep its refusal in force.
- Test: `TC-152`, `TC-202` to `TC-209`, and `TC-218` are covered by `internal/gate/nocompile_test.go`, `internal/gate/untrusted_test.go`, `internal/gate/gatesh_nocompile_test.go`, `cmd/lm-gate/nocompile_tools_test.go`, and `cmd/lm-gate/untrusted_test.go`, with `TestCitedSpecIDsExist`, `TestLiveSkillCounts`, and `TestLiveLessonCounts` keeping the spec, skills, and lessons in sync.
- Repeated: `L-001` (mark unbuilt parts as planned), `L-004` and `L-023` (keep the spec, ADR, manual, roadmap, and lessons in sync).
- Escalated: owner order (2026-12-14 chat, Brick E2b owner decisions).

## L-047: Split nightly mutation across 4 parallel runners (Fixes #17, E-140)

- Date: 2026-12-14.
- Symptom: the nightly heavy run on `main` was cancelled after its 90-minute job limit (issue #17 reopened, `main` red). The `Mutation tests` step had taken about 50 minutes on 2026-12-13; with more gate code and tests it ran past the job limit, and the job limit ended the run (run 49355743501).
- Cause: one Gremlins run mutated the whole `internal/gate` package on one 4-core runner, so its time grew with every new file and test, and nothing kept it inside the job limit.
- Fix: a new `mutation` job runs 4 shards at once (a matrix, fail-fast off, 90 minutes each). `scripts/mutate-shard.sh` deals the package's non-test Go files to the shards, longest first to the lightest shard, and prints the other shards' files as exclude flags (or `skip` when a shard owns no file); `scripts/heavy-mutate.sh` runs the tool on its shard and stops before the tool when the plan fails, so a shard never mutates everything. Each shard keeps the 95% thresholds and uploads `heavy-reports-N`; the report job gathers all 4 and reports a `mutation` result. The TC-124 pin now covers the short step and the script (by checksum), and no other script or workflow line may name the tool. Synced spec 00 (§3.9.2, §3.9.3, TC-124, TC-227, E-68, E-140, REQ-00-021), the user manual, and these lessons. The finished A1A7 speed work was set aside with `git stash` (plus a patch copy) so this fix lands alone, as the red-`main` freeze requires.
- Lesson: a heavy step whose cost grows with the code needs a way to scale out before it hits its limit. Split by a stable, balanced share of the inputs, keep every share at the full threshold, and make a bad plan fail closed rather than fall back to the whole run.
- Test: `TC-227` (`internal/gate/mutate_shard_test.go`), `TC-134` (`internal/gate/mutate_guard_test.go`: the script refuses a developer PC), `TC-124` (`internal/gate/cpu_plan_test.go`), `TC-175` (`internal/gate/heavy_workflow_test.go`), `TestCitedSpecIDsExist`, `TestLiveLessonCounts`.
- Repeated: `L-004`, `L-023` (keep the spec, workflow, scripts, tests, manual, and lessons in sync).
- Escalated: red-`main` freeze fix (issue #17), under the owner's standing written yes for `.github/workflows/`, `scripts/`, `internal/gate/`, and `specs/00-gates.md` (2026-12-14).

## L-048: Make test stand-in programs executable on Linux (Fixes #17, #20)

- Date: 2026-12-14.
- Symptom: right after the mutation split (`L-047`) was pushed, the Linux CI `test` job, the heavy job, and all 4 mutation shards failed in the hand-started heavy run 49403369426. The 4 new `heavy-mutate.sh` run tests exited 1 with no output on Linux, while they passed on the Windows developer PC (issues #17 reopened and #20 opened).
- Cause: the test helper first created each stand-in `go` and Gremlins file with mode `0600`, then wrote the body with `os.WriteFile(..., 0700)`. `os.WriteFile` keeps the mode of a file that already exists, so the stand-ins could not run. Linux Bash then passed over the stand-in `go` and ran the real `go` further down the PATH, which failed; Windows has no run bit, so the PC run could not show it.
- Fix: `writeExec` (`internal/gate/mutate_guard_test.go`) writes each stand-in, sets its mode with `os.Chmod`, and on Linux fails the test at once when the file still cannot run. The script runner now logs a failed script's error output, so a CI-only failure says why.
- Lesson: a test that only ever ran on Windows has not been tested for Linux file modes. Set the mode of a file you mean to run with `os.Chmod`, never by the mode argument of a write to a file that may already exist, and check it where the platform has a run bit.
- Test: `TC-227` and `TC-134` (`internal/gate/mutate_shard_test.go`, `internal/gate/mutate_guard_test.go`) on the Linux CI `test` job and in the heavy run.
- Repeated: `L-047` (the change this fixes).
- Escalated: red-`main` freeze fix (issues #17 and #20), under the owner's standing written yes for `internal/gate/` (2026-12-14).

## L-049: Match mutation exclude patterns the way the tool walks the folder (Fixes #20)

- Date: 2026-12-15.
- Symptom: in the hand-started heavy run 49413202474 (2026-12-14) every job passed except mutation. Shards 1 and 3 each mutated about 1,200 mutants across the whole package, the same set, and were stopped after about 55 minutes; shard 4 failed at 86 minutes and shard 2 hit the 90-minute job limit (issue #20).
- Cause: `scripts/mutate-shard.sh` wrote each exclude pattern with the package folder in it (`(^|/)internal/gate/a\.go$`). Gremlins v0.8.0 walks the package folder it is given (`os.DirFS` of the module root joined with that folder) and matches each pattern against the path inside that folder, such as `a.go`. No pattern ever matched, so every shard mutated every file. The earlier reading of the tool's source took the walk root to be the module root; no test checked the pattern against the tool's own rule, and mutation cannot run on the developer PC.
- Fix: each pattern is now the file name after a start or a slash, `(^|/)a\.go$`, which matches `a.go` (the path the tool sees) and also `internal/gate/a.go`, so a second misreading of the tool would still split the work. `TestMutateShardPlansMatchToolPaths` (`internal/gate/mutate_guard_test.go`) replays the tool's rule: it walks the package folder, matches every shard's patterns against the paths inside it, and checks that each file is kept by exactly one shard. Against the old script it reports every file kept by all 4 shards, as the heavy run did.
- Lesson: when a script feeds patterns to a tool we cannot run locally, test the patterns against the tool's own matching rule, copied from its source and cited, not against our guess of what the tool sees. A stand-in that only records flags proves the flags were passed, never that they work.
- Test: `TC-227` (`internal/gate/mutate_guard_test.go`, `internal/gate/mutate_shard_test.go`), and the next heavy run's mutation shards.
- Repeated: `L-047` (the mutation split this completes), `L-048` (a fix proven only on the platform that runs it).
- Escalated: red-`main` freeze fix (issue #20), under the owner's standing written yes for `scripts/` and `internal/gate/` (2026-12-15).

## L-050: Once the mutation split worked, the score was below 95% and loops could run away (Fixes #20)

- Date: 2026-12-15.
- Symptom: in the hand-started heavy run 49439355589 on 6091ffc, the 4 shards each mutated only their own files (the `L-049` fix held), but shards 1 and 3 scored 87.88% and 87.35% test efficacy against the 95% floor, and both also had timed-out mutants, which `--fail-on=timed-out` fails. Shard 2's runner "lost communication with the server" after about 54 minutes, twice (the second time on a re-run of that job alone), and GitHub kept no log for it. Shard 4 passed at 96.23%.
- Cause: (1) the gate package had never been scored: every earlier run timed out before the tool wrote a report, so 143 surviving mutants in 15 files were unseen. (2) Some loops moved their index by hand (`i++` or `n++` in the body, or a helper's `return i + 1`), so one operator change made them spin; in `hooksPathSection` an `n++` turned to `n--` kept appending to the joined line, so memory grew until the runner starved and lost its logs.
- Fix:
  1. Five workers wrote tests for the 143 survivors, one new file each (`build_tools_mut_test.go`, `build_tools_cfg_mut_test.go`, `slug_mut_test.go`, `untrusted_mut_test.go`, `misc_mut_test.go`). Five read-only checkers then traced every claim by hand: 114 are killed and 29 are equivalent (no input can tell them apart). The checkers found one claimed kill that did not hold (`workflow_rules.go` line 47, needing an input with no final newline); it now has that case.
  2. Every hand-moved loop in `hookspath.go`, `hookspath_lex.go`, `rust_attrs.go`, `lints.go`, `build_tools.go`, `build_tools_cfg.go`, and `slug.go` now runs over `range`, an iterator, or a "next index" that is only compared, so no single operator change can unbind it (`L-036`). New tests pin the loop edges (`*_loop_test.go`).
  3. `scripts/heavy-mutate.sh` caps each process at 6 GiB of address space (`ulimit -v`), so a runaway mutant crashes its own test (counted killed) instead of the runner (`E-141`, `TestHeavyMutateCapsMemory`).
- Lesson: a quality bar that has never been measured is not met; the first time a report can finish, expect a backlog. And a job that dies without logs points at the machine (memory or CPU), not the code under test: cap the resources of what the job runs so a failure stays inside one test.
- Test: `TC-227`, `E-141`; the new `*_mut_test.go` and `*_loop_test.go` files; the next heavy run's 4 mutation shards.
- Repeated: `L-036` (loops that a mutant makes endless), `L-047` and `L-049` (the mutation split).
- Escalated: red-`main` freeze fix (issue #20), under the owner's standing written yes for `scripts/` and `internal/gate/` (2026-12-15).

## L-051: Two shards missed 95% by a hair, and constants counted as untested code (Fixes #20)

- Date: 2026-12-15.
- Symptom: the hand-started heavy run 49466851144 on 450e5e9 kept all 4 runners alive with no timed-out mutant (the `L-050` loop and memory fixes held), and shards 1 and 4 passed. Shard 3 scored 94.83% efficacy (25 mutants lived), and shard 2 scored 94.52% mutant coverage (34 mutants not covered), each just under the 95% floor.
- Cause: (1) 28 of shard 2's 34 uncovered mutants, and 2 of shard 3's, were `+` or `*` signs in package-level `const` and `var` values. Go's coverage never counts such a value, so the tool marks every operator in one as not covered: a mutant of a text `+` could not compile, and a mutant of a number (such as `2 * time.Hour` to `2 / time.Hour`) would compile but sits where no test's coverage is counted. Writing the values with no operator removes both kinds, and the existing tests pin the numbers (`freezeTimeout`, `pairReadCap`, `cacheLockAge`). (2) The other survivors had no test that told them apart, and some of the `L-050` loop rewrites in `hookspath.go` added boundary mutants that no input can tell apart from the real code.
- Fix:
  1. Every package-level value in the gate's production files is written with no arithmetic operator: text through the existing `cat` helper in `names.go`, a duration or size as a literal with a comment. `TestNoOperatorInPackageInit` (`TC-228`) scans the package so a new one fails Tier 2.
  2. Five workers on separate files wrote tests for the remaining survivors (`*_mut2_test.go`), and a separate read-only checker traced each claim. The checkers found two tests that did not kill their mutant (`pruneDirs` in `cache.go`, the repeated-key line in `lefthook_read.go`), now fixed, and three mutants labelled killed that are in fact equivalent (`checks.go` 146 and two `stepBuild` boundaries in `build_tools_cfg.go`).
  3. `checkGoReleaserConfig` starts from the zero `grState`: `stepLine` sets each index when it opens its block, before any read, so the `-1` starting values (four mutants) were never used.
- Lesson: a tool's score can count code that no test can reach; find out what the tool counts before writing tests for it. And have a second, independent reader check every "killed" claim against the exact line and column: a test can kill a nearby mutant and look like it killed the one asked for.
- Test: `TC-228`, `E-142`; the new `*_mut2_test.go` files and `names_init_test.go`; the next heavy run's 4 mutation shards.
- Repeated: `L-050` (the first round of survivors), `L-049` (test against the tool's own rule).
- Escalated: red-`main` freeze fix (issue #20), under the owner's standing written yes for `scripts/` and `internal/gate/` (2026-12-15).

## L-052: Shard Tier 2, stamp a passed tree, and scope each reviewer to its domain (gate A1A7)

- Date: 2026-12-14.
- Symptom: one commit took about 40 minutes of waiting. Tier 2 ran the Go tests for about 17 minutes, and the pre-push hook ran the same suite again on the same tree. The CI `test` job took about 7 minutes on Windows. Under gate A1A6, every non-documentation path woke the same 9 code reviewers, so a change to the gate's own Go code started UI, API, database, and architecture reviewers that had nothing in their domain to read.
- Cause: `go test` ran `internal/gate` as one process on an 8-core PC that is bound by Windows process start-up (each `git.exe` takes about 79 ms), so cores sat idle. A few table tests ran their cases one after another, and one test helper started a `git cat-file` per skill. Nothing remembered that a tree had already passed. The A1A6 trigger table had one code-skill list for every path.
- Fix:
  1. `scripts/go-shards.sh` splits `internal/gate` into balanced parallel shards (longest test first, from the last passing run's times), with no CPU overcommit; `lm-gate gotest` still refuses a failed, skipped, or missing test (REQ-00-131).
  2. A full Tier 2 pass writes a vault-key-signed stamp for the tree, coverage, and Go context; `tier2.sh` ends at once on a valid stamp, so the push does not repeat the suite (REQ-00-132).
  3. The slowest table tests run as parallel subtests; `hasGrafts` makes one `git rev-parse` call; the receipt test helper reads every blob in one batch.
  4. Gate A1A7: each reviewer has its own domain rule (`skill_rules.go`, `skill_domains.go`), `lm-gate needed --paths` gives each reviewer its own paths, and a path in no domain goes to the security and defect reviewers. The A1A6 rules are frozen in `skill_scope_a1a6.go` for A1A6 receipts at or before the receipt-format baseline, which moved to the last A1A6 commit (REQ-00-133).
  5. Canary round 1 fixes: the other-packages shard now counts as a CPU slot (`-p 1`, shards capped, and it runs after the gate shards when two processes do not fit), so no run overcommits the cores (E-139); a shard name pattern over 30,000 characters fails early; the stamp refuses a coverage below 95.0% on write and on check; the `testdata/` exclusion for `separation-of-concerns` is now a folder-segment rule (it was a suffix test that never fired); stamp comments cite `REQ-00-132` (they cited a missing `REQ-00-137`), and `TestCitedSpecIDsExist` now scans gate source files too, not only tests; `cmd/lm-gate/stamp_test.go` covers the command; Tier 2 hides the stray `exit status 1` line from `go run`.
  6. Canary round 2 fixes: the coverage floor is tested at exactly 95.0% and 100.0%, and the 30,000-character pattern guard at exactly 30,000 and 30,001; a code, config, or dependency file that no `security-review` rule holds now also goes to the security and defect reviewers, even when a catch-all rule of another reviewer matches it (it was masked before); on a machine too small for two processes each phase gets half the timeout, so the run stays inside the pre-push hard stop; the stamp context adds the `git` and Bash versions; and wording in the spec, manual, review protocol, and rulebooks was aligned ("an unknown change list", no stale "15-minute").
  7. Canary round 3 fixes: Lean proofs, extension-less build files (`BUCK`, `.buckconfig`), and toolchain pins now count as code for the security fallback (they reached no security reviewer); `addPathSkills` and `needed --paths` share one list, and a test keeps them equal; a killed `go-shards.sh` now stops its shards; the "pattern too long" message says when the cores cap the shard count; the stamp folder error keeps its cause; and spec §3.13 bans running `tier2-stamp write` by hand, like `--no-verify`.
  8. Process slip: one fix worker used a one-off Python command as a text editor, which the no-Python rule forbids. No Python file entered the tree. Worker briefs now say "Bash, Go, or the Edit tool only; never Python".
  9. Canary round 4 and the re-specification: reviewer scoping failed a canary for the third time on the same root cause (a file type missing from a hand-written "code" list: `testdata`, then Lean and `BUCK` for the security fallback, then `BUCK` for `separation-of-concerns`). Per the three-round rule the area was re-specified instead of patched again: spec 00 §3.2 now defines a **code file** once (the gate's `IsSource` list in `names.go`, plus C, JavaScript, and Lean), every "any code" rule uses it (`code: true`), and a test walks the whole source list, so a new language is covered by every rule at once. Also: the other-packages shard's failure is now tested on both paths; the default shard count follows the cores (cores / 2 − 1, so 12 cores run 5 shards plus the other packages at 2 threads each); `TestHeavyReportE88FailClosed` runs its 19 cases as parallel subtests on their own clones (31 s to 7 s); and the rulebooks name a hand-run `tier2-stamp write` as a banned bypass.
  10. Canary round 5: the security safety net was still opt-in by file kind, so an extensionless root-run installer script (`installer/linux/postinst`) could reach no security reviewer. The real root cause of rounds 2 to 5 was an allow-list: every fix added one more kind. The net is now deny-by-default: every path that is not a plain document and that no security rule holds goes to the security and defect reviewers. Lesson: a safety net must list what it may skip, never what it must catch.
  11. Restored after the red-`main` fixes for issues #17 and #20 (`L-047`, `L-048`, `L-049`, `L-050`, `L-051`) landed: the test-case and edge rows sit after those fixes' `TC-227`, `TC-228`, `E-140`, `E-141`, and `E-142` in number order, this lesson moved to `L-052`, and the receipt-format baseline in the vault moved to the last fix commit, the last one signed under gate A1A6. The `L-048` Test line now also names `TC-134`, because `mutate_guard_test.go` also covers that row. Folded-in review notes: the `TC-224` row names its timeout bounds (`1000000m` refused, `999999s` runs), the `isCodeFile` comment names `.mjs` and `.cjs`, and `scripts/mutate-shard.sh` checks file names with no pipe, so `grep` can no longer stop early and hide a bad name in a large folder (`TC-227`, a 1,500-file test). Notes from the `L-050` review, folded in here: the `notNameRune` comment is one sentence, and `E-141` says the memory cap holds the runner only while one capped process per worker fits its memory.
  12. (Later replaced by item 17.) The first Tier 2 on the restored tree failed `TestReadersAreLinear` (`TC-119`): the parallel shards loaded the CPU, and its pair-by-pair ratios read 21 and 34 for a linear reader. Background load only ever adds time, so the test now compares the fastest of 5 runs of each size; a linear reader stays near 6 and a quadratic one near 36 (lesson: time noisy work by its fastest run, never by one sample).
  13. Folded-in notes from the `L-048` review: `writeExec` makes only the folder before it writes, so it never creates an empty file with the wrong mode, and `newHeavyRun` copies the scripts it runs with `writeExec` too.
  14. Round 7 notes folded in: `mutate-shard.sh` now refuses when `grep` itself fails (exit 2), not only on a bad name; the linear test's comments match the fastest-of-5 rule; spec 00 §7 credits the longest-processing-time-first rule (Graham, 1969) used by both shard plans; the manual explains a stamp as a ticket stub.
  15. Canary round 8: the new grep-failure branch had no test. `TestMutateShardRefusesGrepFailure` puts a stand-in `grep` on the PATH: exit 2 is refused with exit 64, and exit 1 (no bad name) passes; `TC-227` and `E-140` name it.
  16. Round 9 notes: the name check now passes only on `grep`'s clean answer (exit 1) and refuses every other status, and the test adds a stand-in that exits 0 and checks that a clean pass still prints the shard's exclude line. One round 9 reviewer ran a stray shell `echo`, which reviewers must never do, so the round was run again.
  17. After the restore on the `L-049` fix, Tier 2 failed `TestReadersAreLinear` again with a ratio of 37.4, though an idle timing showed the TOML reader linear (4.6, 11, 20, 30, and 57 ms for 100 KB to 1.2 MB). The fastest-of-5 rule was not enough: a 4 ms small run often lands in a quiet moment of the busy CPU, a 30 ms large run rarely does, so the luck was lopsided. The test now times 6 small runs back to back (the same bytes as one large run) against one large run, so both timings last as long and the load hits both alike; linear reads about 1, quadratic about 6, and it fails above 3 (`TC-119`). Lesson: when timing for growth rate, compare equal amounts of work, never a short run with a long one.
  18. Restored again after the `L-051` fix for issue #20, with the round 12 notes folded in: `tier2.sh` sets its exit trap before it makes the first temp file, so an interrupted run leaves no stray file; `go-shards.sh` writes its times file through a unique temp name, so two runs at once cannot clash; the `isCodeFile` and `tier2stamp.go` comments are re-wrapped into whole sentences; the output formatting moved from `skill_scope.go` to `skill_format.go`; and the clean-room note gives Graham's full citation. One note stays open on purpose: `lm-gate tier2-stamp write` does not itself prove that Tier 2 ran; the written rule bans a hand-run write, and Baby Step 4b will make it check the run's own evidence.
- Lesson: speed comes from not doing work twice and from not doing work that is out of scope, never from skipping a check. Keep the full suite, but run it in parallel and only once per tree. Wake a reviewer only for what it is meant to judge, and send anything unknown to the safety reviewers.
- Test: `TC-119` (`TestReadersAreLinear` in `internal/gate/authority_test.go`), and `TC-221` to `TC-226` in `internal/gate/tier2_tree_test.go`, `tier2stamp_test.go`, `receipt_a1a6_test.go`, `go_shards_test.go`, `skill_paths_test.go`, `skill_scope_test.go`, and `cmd/lm-gate/needed_test.go`.
- Repeated: `L-028` (keep counts and the gate version in sync), `L-048` (stand-in modes), `L-049` (test against the tool's own rule), `L-004` and `L-023` (a rule change must reach every copy: the rulebooks, spec, manual, and roadmap).
- Escalated: owner order (2026-12-14 chat: "fix our ci/cd and make it at least 2x faster").

## L-053: Watch every background task, run agents through workflows, and never cancel a heavy run

- Date: 2026-12-15.
- Symptom: background work could hang with no one noticing. The `3m`/`6m`/`10m` watchdog covered review and worker subagents only, so a background shell command, a workflow run, or a CI watch had no timer and no hard stop, and a hung test or tool ran until an outer job limit, or for ever on the PC. Agents were still launched one by one by hand, so a wave could miss an agent or start one twice, and the 6-worker cap was slower than the owner wanted. Two process slips happened the same day: an agent cancelled an obsolete heavy run by hand, which failed its unfinished jobs and opened 4 `ci-failure` issues with no repository cause (only the owner can close those); and a drafting agent's test stand-in with `#!/usr/bin/env bash` started the Windows WSL launcher once (it printed "no installed distributions" and ran nothing).
- Cause: (1) the watchdog rule was written for subagents, and no script could put a hard limit and an idle limit on a shell command and stop its whole process tree (GNU `timeout` on Windows kills only the direct child and has no idle rule). (2) No rule said that multi-agent work must go through a workflow. (3) No rule said that an agent must never cancel a heavy run, and spec 00 §3.9.1 counts "a cancel by a person" as a failure with no repository cause. (4) In the agent's shell, `C:\Windows\System32` comes before Git's `usr/bin` on the PATH, so `bash` found through the PATH is the WSL launcher, and `#!/usr/bin/env bash` in a stand-in that is run through the PATH starts it. Hard law 3 bans WSL.
- Fix:
  1. Rule changes (owner orders in chat, 2026-12-15), in `CLAUDE.md`, `AGENTS.md`, and `GEMINI.md` (hard law 7, section 14, and section 14.1), spec 00 (the non-goals, REQ-00-002, §3.9.1, E-110), the ADR-0020 amendment, `docs/agent-watchdog.md`, `ROADMAP.md`, and `docs/user-manual.md`: up to 16 parallel agents (it was 6), whose test runs share the cores by a hand rule (only the commit coordinator runs a full test script, `scripts/tier2.sh` or `scripts/go-shards.sh`, one at a time, because each sizes itself to every core; any other agent caps its test threads at cores divided by the agents running tests, at least 1, with `GOMAXPROCS`, `go test -p`, and `-parallel`); multi-agent work (review waves, parallel coding waves, and drafting with an adversarial check) MUST run through a workflow, never through hand-launched agents; the `3m`/`6m`/`10m` watchdog covers every background task (shell commands, workflow runs, and CI watches).
  2. `scripts/watch-run.sh HARD IDLE LOG -- COMMAND`: past `HARD` seconds it exits 124, and with no log write for `IDLE` seconds it exits 125; either way it freezes and stops the whole process tree (STOP, TERM, then KILL after 5 s) and prints one plain-English `WATCH FAIL` line with the last log line. A separate copier process feeds standard output, so a stuck reader cannot stop the checks. Bad arguments exit 64 before anything runs, a signal to the watchdog stops the tree, and leftovers of a normal exit are stopped. `internal/gate/watch_run_test.go` covers it (`TC-229`, `E-143`, `REQ-00-134`, spec 00 §3.1), including TERM, INT, and HUP, the `WATCH NOTE` for leftovers, a log that already holds text, and no `*.log.watch.*` temp folder left after any run. The draft was 399 lines; it was trimmed to 368 lines (shorter comments and one shared `wait_for` helper) with the same behavior; the round 1 fixes brought it to 383, so later edits fit under the 400-line limit.
  3. `internal/gate/go_shards_test.go` now checks after every run, pass or fail, that no `.cache/go-shards/times.new.*` temp file is left (the round-13 code-review note on A1A7), the same way `tier2_stamp_flow_test.go` checks `stamp-err.*` (`TC-224`). Its two stand-ins (`go`, `nproc`) now start with `#!/bin/bash`, and the stand-in `go` reads its flags in one loop and two comments are shorter, so the file is 397 lines, under the 400-line limit.
  4. Process slip, cancelled heavy run: agents now never cancel a heavy run, nightly or hand-started, even an obsolete one; they let it finish. Only the workflow's own time limit, or the owner, stops a heavy run early. The rule line is in rulebook section 14, spec 00 §3.9.1, the ADR-0020 amendment, and `docs/agent-watchdog.md`. The 4 issues that the cancel opened stay for the owner to close (§3.9.1).
  5. Process slip, WSL launcher: test stand-ins that run through the PATH must start with `#!/bin/bash`, never `#!/usr/bin/env bash`. The TC-229 and `go_shards_test.go` stand-ins already did; this change also switched every other executed stand-in in `internal/gate/`: `cpu_plan_test.go`, `freeze_hook_test.go`, `freeze_pin_test.go`, `heavy_repro_test.go`, `heavy_scripts_test.go`, `hook_bare_e2e_test.go`, `lefthook3_test.go`, `mutate_guard_test.go`, `mutate_shard_test.go`, `tier2_stamp_flow_test.go`, and `tier2_tree_test.go`. The 60 tests in those files passed on Windows 11 Git Bash in a scratch copy. The other hits (`authority_test.go`, `cpu_plan_test.go` 351 to 369, `functions_test.go`, `hookspath_test.go`, `lefthook2_test.go`, `mutation_funcs_test.go`, `mutation_text_test.go`, `text_test.go`, and `tpl_cache_test.go`) are file contents that the gate reads as text and never runs; they stay, because the shebang check (`text.go`) allows both forms.
  6. Round 1 review notes folded in: (B1) the copier kill in the watchdog's cleanup ends with `|| true`, so a race cannot stop cleanup before the temp folder is removed; (B2) the watchdog records the process tree one last time when it first sees the command has ended, before it waits for it, so a command that ends fast still has its leftovers found; this is best effort, because on Git Bash a process started and orphaned between two 2 s tree records can still be missed; (B3) on Linux leftovers are found only through the command's own process group (`setsid`), and the "parent is now PID 1" match is used only on Git Bash, where groups are not available, because on Linux a reused PID of an unrelated daemon could match; (B4) one sizing rule for `HARD` everywhere: about twice the normal time, and always under the outer stop (a hook limit or a workflow `timeout-minutes`), so the watchdog fires first; spec 00 §3.1 owns it, and the rulebook and `docs/agent-watchdog.md` cite it; (B5) `LOG` should sit under `{CACHE_ROOT}` (`.cache/` in development), because the watchdog's temp folder sits next to it and a KILL of the watchdog leaves that folder behind. Also: one timing test in `internal/gate/watch_run_test.go` was too tight and was made looser (its hard limit is now 3 s); a new test checks that a `PATH` that lacks a needed tool exits 64 before any log is made (`TC-229`); the `TC-224` expected result now says no `.cache/go-shards/times.new.*` temp file is left after a pass or a fail; the spec 00 §7 tool list now names `ps`, `kill`, and `setsid` (util-linux) as separate programs the gate invokes, not linked; `docs/user-manual.md` gained the matching watchdog bullets; and the ADR-0020 amendment points to spec 00 §3.1 for these rules.
  7. Round 2 review: the `TC-229` row still said a 1 s hard limit after the test moved to 3 s (fixed). Notes folded in: spec 00 §3.1 now owns the 300 s default `IDLE` and says a Linux host without `setsid` falls back to the Git Bash leftover rule; the manual's 6-minute step says a heavy run is never stopped; one long spec line is re-wrapped.
  8. Round 3 review: on the limit and signal paths the watchdog stopped only the live tree, so an orphan a stuck command made earlier survived (Git Bash) or was left running after TERM (Linux). It now sweeps the recorded leftovers or the saved process group there too, with a TC-229 orphan test.
  9. Round 4 review: the spec said the Git Bash miss window was one 0.5 s poll, but the tree is recorded every 2 s; spec 00 §3.1 and E-143 now say up to 2 s and name the PID-reuse risk with many agents (fixed). Notes folded in: the never-cancel rule is now traced under REQ-00-134; the closed-stdin refusal test checks that no log is made; `scripts/watch-run.sh` is 398 lines, so the next change must first move the process-tree helpers to a sourced file; it must be started with `"$BASH"`, never run directly, because its `#!/usr/bin/env bash` line can reach the WSL launcher on Windows; the ADR heading and a long runbook line are tidied.
- Follow-ups (not done in this change):
  1. Wire `scripts/watch-run.sh` into `scripts/hooks/pre-push.sh` (Tier 2 at 1800/1800, verify-push at 300/300, freeze at 70/70; keep the 124 message and add one for 125). This needs the owner's separate written yes, and both scripts need a vault re-pin, because every `scripts/` path is owner-pinned. Then wrap the long `heavy.yml`, `ci.yml`, and `security.yml` steps, with `HARD` under each step's `timeout-minutes` and `.cache/logs/` uploaded with `if: always()`.
  2. A machine check for core sharing: today the 16-agent test-thread rule is a hand rule, because `scripts/cpu-plan.sh` sizes one run and `scripts/go-shards.sh` sizes itself to every core, and nothing shares the cores between agents. A workflow step or a shared lock that hands each test-running agent its thread budget (and makes extra runs wait) should follow, with a test, so REQ-00-002 can name one. A gate check that refuses `#!/usr/bin/env bash` in an executed test stand-in could follow too.
  3. Possible later changes from the watch-run draft (none is an open question; spec 00 §9 stays "None"): a heartbeat line for the quiet `go test -json` steps, so their `IDLE` can drop to about 5 minutes; `taskkill //T //F` for native trees on Windows before the Job Object supervisor lands; and whether the 5 s grace, the 0.5 s check, the 5 s copier finish, and the 2 s tree record stay fixed.
- Lesson: a watchdog that covers only one kind of task leaves every other kind free to hang. Put a timer on everything that runs in the background, and give each long command a hard limit and an idle limit that stop its whole process tree. A cancel is not a free undo: on a heavy run it creates failures that only the owner can clear, so let an obsolete run finish. And never trust the PATH to find Bash on Windows: name `/bin/bash` or use `"$BASH"`.
- Test: `TC-229` (`internal/gate/watch_run_test.go`), `E-143`, `REQ-00-134`; `TC-224` (`internal/gate/go_shards_test.go`, the new leftover-temp check). Both test files passed 3 runs in a row (`-count=3`) on Windows 11 Git Bash in a scratch copy of the tree; Linux runs in `ci.yml`.
- Repeated: `L-004` and `L-023` (a rule change must reach every copy: the rulebooks, spec, ADR, manual, and roadmap), `L-048` (stand-in programs and how they start), `L-052` (item 8: a worker used a banned tool; here a stand-in reached a banned launcher).
- Escalated: owner orders in chat, 2026-12-15 ("Up to 16, tests share cores"; workflows are mandatory; watch every background task; never cancel a heavy run).

## L-054: bin/ stand-ins written by writeAt could not run on Linux (Fixes #24)

- Date: 2026-12-15.
- Symptom: the Linux CI `test` job failed on `e8eea1e` (gate A1A7) and again on `8ba28c3`. Seven `internal/gate` tests failed: every `TestGoShards*` run test said "go.mod file not found", and `TestTier2StampContextCut` saw the real, short git version. Tier 2 on the Windows developer PC had passed on the same trees.
- Cause: `writeAt` writes every file with mode `0644`. The go-shards tests and the context-cut test used it for their stand-in `bin/go`, `bin/nproc`, and `bin/git`. Linux Bash passes over a PATH file without the run bit and runs the real tool further down the PATH; Windows has no run bit, so the PC run could not show it. This is the `L-048` mistake again, in a helper that `L-048` did not touch.
- Fix: `writeAt` (`internal/gate/checks_test.go`) now hands every file under a top `bin/` folder to `writeExec`, which sets the mode with `os.Chmod` and, on Linux, fails the test at once when the file still cannot run. `TestWriteAtBinIsExecutable` checks a `bin/` file gets the run bit and another file does not.
- Lesson: a stand-in program needs its run bit no matter which helper writes it. Put the rule in the shared helper by path (`bin/`), so a new test cannot forget it, and read the Linux CI result after every push, because the PC cannot catch this.
- Test: `TestWriteAtBinIsExecutable` and the seven failing tests (`TC-224`, `TC-221`) on the Linux CI `test` job.
- Repeated: `L-048` (stand-ins without the run bit), `L-052` (the go-shards tests it added).
- Escalated: none; fix on sight under the owner's standing written yes for `internal/gate/` (2026-12-14).

## L-055: Judge an outside idea by what it can check, then put it where it fits

- Date: 2026-12-15.
- Symptom: the owner asked whether a maths book on tensor geometry could become a mandatory skill and a hard-blocking gate on every commit, push, and release.
- Cause: a gate needs a rule that a machine or a reviewer can test on our files. The book holds theorems and exercises, not code rules. An every-commit gate built from it would wake an out-of-domain reviewer on every change, which is the waste that A1A7 removed (`L-052`). Its licence is also not stated, so it is treated as all rights reserved and gives ideas only.
- Fix: owner decision: no every-commit gate. The graph cut-rank idea goes to `docs/ideas/graph-cut-rank.md` (idea only, not in any spec). A Lean proof-honesty rule (each theorem states what it covers and what it takes on trust) joins spec 00 §3.5.4 (`REQ-00-135`, `TC-230`, `E-144`, `BDD-41`) and the `spec-compliance-review` checklist. It applies only when `proofs/` or a Rust function that a theorem names changes. No new skill is added, so the 44-skill count stays. The Lean bullet in the three rulebooks says the same. A follow-up chat question (could fluid-flow equations or the Riemann hypothesis help the engine) got the same test: neither gives a check or fits our data, so the nearby useful method, graph diffusion (personalized PageRank and heat kernel), went to `docs/ideas/graph-diffusion.md` (owner: "add graph diffusion to the ideas list").
- Lesson: before making something a gate, write the check it would run. If there is no check, it is an idea or a reviewer note, not a gate. Scope any new review to the paths it can judge. Example: a smoke alarm is useful because it tests for smoke; a poster about fire safety is useful too, but it belongs on the wall, not wired to the door lock.
- Test: `TC-230` (Tier 1, planned with `proofs/`: the axiom list a theorem declares must equal what Lean reports) and `TC-231` (Tier 0: `spec-compliance-review` blocks an overclaim or a stale scope line). Round 1 review caught the first draft asking a machine to judge an overclaim in plain words, which only a reviewer can do; that is this lesson applied to itself.
- Repeated: `L-052` (scope each reviewer to its domain); `L-004` and `L-023` checked, not repeated (the rulebooks, spec, and skill carry the same rule).
- Escalated: owner decision in chat, 2026-12-15 ("Ideas list + proofs rule"), which is the written yes for the skill and rulebook edits.

## L-056: Mine an outside repository for ideas, then let the owner settle every open question

- Date: 2026-12-15.
- Symptom: the owner asked for every idea from the public openai/math repository (Apache-2.0; about 750 maths manuscripts and a large Lean proof library) that could help this project. Almost all of it is pure maths with no link to an internal-link engine.
- Cause: a big outside source mixes a few usable ideas with much that does not fit. Reading it by title alone would miss some, and copying its claims without checking would bring in theory-only results that cannot be built.
- Fix: the catalogue titles and summaries were searched for our areas (graphs, random walks, matching, clustering, ranking, duplicates, partitioning), and the Lean set-up was read. Four idea notes went to `docs/ideas/`: `lean-proof-checking.md` (a short trusted statement file plus a machine-checked proof, checked by core Lean's `lake check`), `link-allocation-degree-caps.md` (pick suggested links under per-page caps with min-cost flow), `link-graph-null-model.md` (compare every graph score with degree-keeping random rewires), and `site-connectivity-spectral-gap.md` (a site and cluster health score). Theory-only results (the fast matrix multiplication, edit-distance and k-median bounds, dimension reduction) were left out, and the hardness of sparsest cut is noted as a reason never to promise optimal cluster boundaries. The owner answered all open questions with the question tool; the notes record the answers, and every number stays with the spec that adopts the idea. Two answers clashed and were put back to the owner at once: free per-theorem axiom lists (settled as per-theorem lists that must stay within the owner-approved `proofs/AXIOMS.md` list, so spec 00 §3.5.4 is unchanged), and the compute cost of baselines for every score, Bonferroni, and a check on every batch (the owner kept Bonferroni, no sampling, no time budget, and no time cap on the batch check; the notes record that the rulebook's memory bounds and fixed loop bounds still apply and fail with a clear error, because a note cannot waive a hard law). The small round-2 review notes from the proofs-rule commit (the cut-rank zero-row wording, BDD-41 citing TC-231, and a ROADMAP box for the TC-230 check) are folded in here.
- Lesson: take ideas, not claims. Check each fact against the source, keep the practical part of a theory result, and write down what was left out and why. Ask the owner the open questions while the context is fresh, but leave numbers to the owning spec.
- Test: none; ideas only. Each adopting spec adds its own tests.
- Repeated: `L-055` (judge an outside idea by what it can check).
- Escalated: owner requests in chat, 2026-12-15 ("get all ideas that will be relevant to this project from this repo", "use the question tool for the open questions").

## L-057: Weigh a model request against the hard caps first

- Date: 2026-12-15.
- Symptom: the owner asked three model questions in a row: whether a 763-billion-parameter open-weight chat model (about 510 GB of files) could run in the engine within 4 GB of disk, whether the engine can have a "full blown" multilayer perceptron (MLP), and whether it can have its own version of a search engine's learned query matcher ("RankCerebro").
- Cause: model size, the RAM and VRAM caps (8 GB, 3.8 GB), the banned runtimes, and the rule that the engine never writes are spread across several rulebook sections, so a model idea is easy to judge on features alone.
- Fix: the large model was refused: about 11 times the 45 GB free-disk reference (hard law 9), about 64 times the 8 GB RAM cap, far over the 3.8 GB VRAM cap, no Candle support for its layout (and GGML and llama.cpp bindings are banned, section 4.3), and a writer's job that belongs to Claude. The first answer in chat compared it with a 4 GB figure; that is the cache cap, and model files live in the vault model store, not in the cache (section 4.3), so the review corrected the numbers here. The MLP fits easily (a few megabytes, Candle on the CPU) and was written up as `docs/ideas/mlp-embedding-pair-scorer.md`: a small pair scorer for link relevance and cannibalization that feeds XGBoost and never replaces it, with the owner's four answers recorded. A third request, a site-sized version of a search engine's learned query matcher, became `docs/ideas/rankcerebro-query-page-scorer.md`: our own model, built only from public general methods, that learns which page best answers each query from Search Console and Bing data, with the owner's four answers recorded and a clean-room note that no outside system's design was used or is claimed. The same commit folds in the round-2 review notes of 303b781 (the seating example now allows several tables, two more rules for the null model, and a primary-source and licence check for each adopting spec).
- Lesson: check size, caps, runtime, and role before features, and quote the limit that really applies (the cache cap is not a model budget). A model that breaks any hard law is a no, said with the numbers; a model that fits is an idea note with open questions for the owner.
- Test: none; ideas only. The adopting spec adds its own tests.
- Repeated: `L-056` (outside ideas become notes, numbers stay with the spec).
- Escalated: owner questions in chat, 2026-12-15 ("can we use … open weights into our engine", "can we have a full blown multilayer perceptron (MLP) in our engine?", "Yes, add MLP note", "what about a full blown RankBrain? We would call ours RankMedulla" [later renamed RankCerebro, L-059], "Yes, add note").

## L-058: On Windows a timed-out child looks like a plain "no"

- Date: 2026-12-15.
- Symptom: gate tests failed now and then under heavy load with a bare `git … failed: exit status 1` and no cause (issue #23: `TestVerifyRefRetiredSkillPin`, `TestVerifyRefGateA1A5TreeWave`, and on 2026-12-15 also `TestSignFull` and `TestReplaceRef`), then passed on a retry with no code change.
- Cause: every gate Git call had a 30 s time limit. On a loaded PC some calls ran longer and were stopped. On Windows a child stopped by Go's time limit reports exit status 1 (checked with a small program: `exit status 1` with `context deadline exceeded`). The read helper dropped Git's error text and never said it timed out. Worse, the yes-or-no helper and the comment-setting reader treat exit status 1 as a normal "no" or "not set", so a timeout there could have read as an answer: for example, a URL rewrite the freeze check must refuse would have looked absent.
- Fix: `internal/gate/git_timeout.go` checks the time limit before any exit code, so a stopped call is always a named failure, in every Git helper the gate has (`gitQuiet`, `gitInput`/`git`, `gitCapped`, `gitAtDir`, `Root`, the `cat-file --batch` read, `git stripspace`, and the comment-setting reader; a review round caught that the first draft covered only three of them, against the spec's "every Git call"); failures keep Git's first error line, redacted; the limit is now 60 s per call (100 s cap for a batch read), still a hard stop. Spec 00 §3.11, REQ-00-136, E-145, TC-232, BDD-42. The same commit fixes the round notes of 68f440b: L-057 now quotes the limits that really apply (45 GB free disk, 8 GB RAM, 3.8 GB VRAM; the 4 GB cache cap is not a model budget), and the MLP and RankCerebro notes are corrected.
- Limits: 60 s per call (twice the old 30 s) and 100 s for a batch read (old 90 s), the per-call limit kept below the 70 s freeze stop and the 120 s Tier 1 stop of the hooks, and the batch cap below the Tier 1 stop (in the freeze hook a batch of more than about 20 MB may meet the hook's stop first, which still fails closed); a first draft used 120 s and 240 s, which a review caught: an inner limit above the outer stop can never fire, so its named message never shows.
- Callers: a helper that names its timeout is not enough; callers (`hasCommit`, `legacyCommit`, the heavy-scope base check, the skill-history grafts check) threw the named error away and read it as "no", and `commitID` wrapped it with `%v`, which hides the type. The timeout is now a detectable error type, `commitID` wraps with `%w`, and those callers run their steps through one ordered check (`firstFailure`, `git_checks.go`) that returns a timeout by name; callers that fold any failure into the stricter answer may keep doing so. Lesson: after adding a typed error, grep every wrapper for `%v`. Follow-up commit (round-8 review notes of ca86788): the heavy-scope head lookup, the freeze and push grafts refusals, and the skill-history check now return a timeout by name (`%w`); one helper `retiredRowCounts` decides each pin-history line; the legacy-commit check never answers yes together with an error (`passedAll`, `TestPassedAllFailsClosed`); the go-shards stand-in logs a short key for long patterns in its shared process log; spec 00 §3.11 names every caller and every refuse-only fold (`TestRetiredRowCounts`, a temporary repository instead of the live checkout).
- Lesson: an exit code is only an answer if the process ran to its end. Check the time limit first, and keep the child's error text, so a flaky failure names its cause the first time. An inner time limit must sit below every outer stop, or it is dead code.
- Test: `TC-232` (`git_timeout_test.go`, `git_timeout_more_test.go`, `git_checks_test.go`): a real child stopped after 300 ms is an error, not a no; a plain exit 1 is still a no; exit 2 is an error, not a timeout; a failed read keeps `fatal:`; an expired comment read is an error; an unset key reads as empty and a bad key is an error; every helper names an expired limit as a timeout; a missing object, a size-cap overflow, and a failed bare-folder read stay plain errors; error lines are trimmed and redacted. Same commit: the go-shards stand-in logged each shard's 30,000-character pattern to one shared file, and two shards writing at once on Windows mixed their lines (`TestGoShardsPatternLimit` failed once under load); each shard now writes its own file (`go_shards_log_test.go`).
- Repeated: `L-053` (heavy local load); the freeze check already checked its own deadline first (`freezeFail`), and this applies the same rule everywhere.
- Escalated: the gate edit in `internal/gate/` is covered by the owner's standing written yes (2026-12-15) for agents to edit and re-pin the gate code, and fixes open issue #23, which this commit closes.

## L-059: Record every researched method, but keep one owner per method

- Date: 2026-12-15.
- Symptom: the owner asked to add all researched RankBrain-style ranker methods to RankCerebro, add the spam-fighting methods to a new SpamCerebro note, rename the query-page scorer note, and spec both out for clean-room work without duplicating anything already planned.
- Cause: a method list copied from papers and patents crosses several planned modules and existing notes. Without ownership labels, it duplicates the embedding model, duplicate checks, link graph, and ranking model, and it mixes active patents with adopted papers.
- Fix: `docs/ideas/rankcerebro-query-page-scorer.md` now holds a full method catalog (representation, query understanding, ranking, click and impression learning, evaluation, patents as background with design-arounds), a no-duplication boundary map, and a spec hand-off with requirement checklist, edge cases, and BDD scenarios. `docs/ideas/spamcerebro-spam-detector.md` does the same for spam detection: every researched content, link, cloaking, behaviour, abuse-policy, drift, and review method is recorded with primary sources, patent background and design-arounds, reuse rules for near-duplicate and graph outputs, and a spec hand-off. Methods already owned by other modules are marked reused; excluded methods say why; unverified and patent-risky methods stay `proposed`; every number stays with the adopting specs (14, 15, and 20 (old 04 and 06), with 02, 08 to 10 (old 03), and 23 and 24 (old 08) owning their areas). The rename covers the idea file and every lesson reference.
- Lesson: a method catalog is useful only when each method has one status (adopted, proposed, reused, background) and one owner. Put active patents in a background register with a design-around, not in the adopted list.
- Test: none; ideas and design briefs only. Each adopting spec adds its own tests.
- Repeated: `L-056` and `L-057` (numbers stay with the adopting spec; ideas become notes), `L-004` (a rename must reach every copy).
- Escalated: owner request in chat, 2026-12-15 ("add all of these ideas to RankCerebro, and then for spam stuff add all those to SpamCerebro", "rename everything ... to RankCerebro, spec all things out ... don't cause duplications, regression, conflicts, or overlaps").

## L-060: Agents of several tools share one board and commit their own work

- Date: 2026-12-15.
- Symptom: the owner asked for OpenCode, Gemini (Antigravity), Codex,
  and a DeepSeek harness to work alongside Claude, and chose "Other
  agents commit themselves" over one commit coordinator. The first
  design kept every agent in one shared checkout. Review found that
  it deadlocks: `scripts/tier2.sh` refuses any unstaged or untracked
  file, so two agents with unfinished edits can never commit.
- Cause: a gate that needs the tree to equal the index cannot run in a
  working tree that other writers keep changing; a lock on commits
  alone does not stop their edits.
- Fix: `lm-coord` (spec 00 §3.14, REQ-00-137 to REQ-00-140): a
  loopback-only board with A2A 1.0, board, and MCP fronts and a bearer
  token in the vault; each outside agent works in its own clone
  (`scripts/coord-clone.sh`, owner choice after the review) whose
  `.cache` links to the main checkout's, so one cache root remains;
  claims and locks are leases; a commit lock covers rebase to push;
  a test lock keeps one full test script at a time (agents take it
  themselves, so L-053 follow-up 2 stays open); `lm-coord
  verify-staged` refuses stray changes and a clone behind `main`.
  The board starts itself from an agent's MCP front and stops after
  2 idle hours; the coordinator role passes by itself to the next
  live agent after 20 silent minutes; state lives in the vault and
  the board program is read-only, so the cache prune keeps both.
  The rulebooks, spec 00, ADR-0020, the watchdog runbook, the manual,
  and the roadmap changed together.
- Lesson: when several writers share one working tree, no lock is
  small enough; give each writer its own tree and lock only the
  shared thing (the push to `main`). And a lock held by a crashed
  agent must free itself, while finished work must not.
- Test: `TC-233` to `TC-241` (`internal/coord/*_test.go`, among them
  `TestDoneNeverExpires`, `TestLockTestStretchesLeases`, and
  `board_coord_test.go` for the handover; `cmd/lm-coord/*_test.go`;
  `internal/gate/cache_clone_*_test.go`;
  `internal/gate/coord_clone_test.go`), `TC-242`, `E-146` to `E-156`.
- Also learned: four review rounds each found one more size or
  lifetime hole, so the design was re-specified around one invariant
  (saved state never over 32 MiB; finished tasks and notes drop by
  themselves); state a bound once and test the worst case, rather
  than add limits one by one. Per-clone build folders stay bounded
  per clone until Baby Step 4b (E-155).
- Repeated: `L-053` (core sharing was a hand rule), `L-004` and
  `L-023` (a rule change reaches every copy).
- Escalated: owner orders in chat, 2026-12-15 (the board; one clone
  per agent; automatic coordinator handover and a board that starts
  and stops by itself, so the owner never uses the command line).

## L-061: A path through a file is "missing" on Windows, "not a directory" on Linux

- Date: 2026-12-17.
- Symptom: the nightly heavy run on `main` (b9e81d7) failed the `heavy`
  job and all four `mutation` shards (issues #17 and #20) in one test,
  `TestLoadOrCreateTokenFailures`: "token file …/file/sub/token is
  damaged" where the test wanted "cannot make token folder". The same
  test passed on the developer PC.
- Cause: the board token reader treated only `fs.ErrNotExist` as "no
  token yet". Reading `file/sub/token`, where `file` is a regular file,
  gives "path not found" on Windows, which matches `fs.ErrNotExist`,
  but `ENOTDIR` on Linux, which does not. So on Linux the reader called
  the token damaged instead of trying to make its folder. The PC only
  runs Windows, so only the Linux runners saw it.
- Fix: `internal/coord/token.go` adds `tokenMissing`, which counts both
  `fs.ErrNotExist` and `syscall.ENOTDIR` as missing, and `loadToken`
  returns an error that still matches `fs.ErrNotExist` and keeps the
  path.
- Lesson: an error class from the file system is not the same on both
  platforms. When a check depends on "does not exist", list what each
  platform returns, and test the error values directly so the Windows
  PC exercises the Linux branch too.
- Test: `TestTokenMissingNotDir` (both error values, plus a plain error
  and nil) and `TestLoadTokenMissingKeepsError`
  (`internal/coord/token_test.go`); `TestLoadOrCreateTokenFailures`
  covers the Linux path in the heavy run.
- Repeated: `L-053` (heavy failures only seen on GitHub, because the PC
  runs Windows).
- Same commit: `scripts/tier2.sh` now resolves `.cache` to its real
  folder for test temp files and the Git ceiling. The fix was checked in
  an agent clone, whose `.cache` is a junction that Go cannot resolve
  (`TestRoot` and others failed there). This is not a cause of #17 or
  #20; the owner allowed it in this red-`main` fix (chat, 2026-12-17).
- Escalated: owner yes for the `tier2.sh` change (2026-12-17); this
  commit fixes and closes #17 and #20.

## L-062: A test failure can hide a weak mutation score

- Date: 2026-12-17.
- Symptom: the hand-started heavy run on the L-061 fix (86a904f) passed
  every job except mutation: shards scored 88.8%, 96.1% (mutator cover
  85.6%), and 88.5% (cover 75.3%), all in `internal/coord`, against the
  95% efficacy and 95% cover floors (issue #20).
- Cause: the board package came in with b9e81d7, but every heavy run on
  it stopped at the L-061 test failure before mutation started, so its
  score was never measured. Two kinds of gaps showed: boundary checks
  with no test at the exact limit (title and queue length, claim path
  count, the listed
  path cap, the state size cap, the "~0" and "~9" short names, a
  one-byte path, a reply that starts with a newline, the "required"
  key of a tool with no required argument), and operators in
  package-level values (negative error codes, `15 * time.Minute`,
  joined text), which coverage never reaches.
- Fix: tests at each exact limit; code reshaped where a mutant cannot
  change behaviour (`max(cores, 1)`, `strings.Cut`, `min` for the git
  error cap, `slices.SortFunc` with `strings.Compare`, the slice
  capacity); the server limits moved into `newServer` and the git
  timeout message into `gitTimedOut`, both tested; a `removeFile` seam
  tests a failed removal of a state temp file or token file; error codes are `neg(32700)` and
  so on, pinned by `TestErrorCodeValues`; durations are plain literals
  with a comment, or `time.Minute`, pinned by `TestDurationValues`; the tool tables are built inside functions.
  `TestNoOperatorInPackageInit` now guards `internal/coord` too.
- Lesson: a failing test early in a heavy job hides every later check.
  After fixing one, read the next run in full before calling `main`
  green; and run the package-level operator scan on every Go package,
  not only the gate.
- Test: `TestAddExactLimits`, `TestHandoverTextSameAgent`,
  `TestShortNameDigitEdges`, `TestPathShapeOneByte`,
  `TestFirstLineLeadingNewline`, `TestCheckInsideExactCap`,
  `TestGitTimedOutNamesSeconds`, `TestEncodeStateExactLimit`,
  `TestSaveStateRemoveError`, `TestNewServerLimits`,
  `TestToolListRequired`, `TestErrorCodeValues`, `TestDurationValues`,
  `TestClaimExactMaxPaths`, `TestHeartbeatRenewsOnlyOwnTasks`,
  `TestRetakeTestLockShrinks`, `TestTokenWriteFailKeepsRemoveError`,
  `TestNoOperatorInPackageInit`, `TestInitOperatorsFindsEach`
  (`internal/coord`).
- Follow-up (heavy run on e4e563a): shard 4 scored 100% but one
  mutant timed out, and `--fail-on=timed-out` fails the shard. The
  mutant broke the loopback check in `Serve`, and
  `TestServeRefusesAddr` passed a context that never ends, so the
  mutated server listened on all addresses until the 2-minute limit.
  A test that calls a blocking function now passes a context that has
  already ended or has a deadline, so a mutant fails fast.
- Repeated: `L-051` (operators in package-level values, first fixed
  in the gate, TC-228) and `L-014` (a limit needs edge tests).
- Escalated: none; this commit fixes and closes #20.

## L-063: Test an immutable exported tree in a private Tier 2 run directory

- Date: 2026-12-16.
- Symptom: `race-conditions-review` found that Tier 2 tested the
  mutable checkout. A file edited during tests and restored before the
  final clean check could change the test input while the run signed
  the original tree. The shared `cover.*` cleanup could also delete a
  live file from another run when its timestamp was old. The first
  export had no `.git`, so tests that read the Git index failed or
  found the enclosing main checkout.
- Cause: tests ran directly in the checkout, and every clone shared
  `.cache/cover.*`. A final tree comparison cannot prove which bytes
  tests read during the run, and file age does not prove its owner
  stopped. Tests that read the staged tree also need a repo of their
  own, and an export under the shared cache can find a parent repo.
- Fix: Tier 2 exports `$TREE` with `git archive` into a private
  `mktemp -d` directory under `$CACHE_REAL`, copies `$ROOT/.git` into
  the export so repository tests read its own index for `$TREE`, runs
  `go vet`, the shards, `lm-gate gotest`, and coverage from that
  export, and keeps `COV`, `EVENTS`, and `CHKERR` there. Its exit trap
  removes the run directory. It still checks the original checkout is
  clean and equal to `$TREE` before writing the stamp. The shared
  `cover.*` delete loop is removed.
- Lesson: when a stamp binds tests to a tree, test an immutable export
  of that tree, including a private `.git` copy for repository reads;
  use private run directories so one run never deletes another run's
  files.
- Test: `TestTier2TestsExportedTree` (also checks the export's
  `git write-tree` equals `TREE`) and `TestTier2StaleRunSwept` (a run
  folder a killed run left, with read-only Git objects, is removed) in
  `internal/gate/tier2_run_test.go`; `TestTier2TreeMidRunChange` and the
  stamp tests in `internal/gate/tier2_tree_test.go`; full Tier 2.
- Repeated: `L-052` (Tier 2 stamp and tree hash guard), `L-061` (shared
  cache path).
- Escalated: owner approved more review rounds on 2026-12-16.

## L-064: A pull request must never reach a workflow that can write

- Date: 2026-12-16.
- Symptom: a push workflow with `issues: write` also started on pull
  requests. A fork pull request would then run with a write token.
- Cause: the same file handled pushes and pull requests, and the
  write permission lived at the top of the file.
- Fix: failed push checks report from a new push-only
  `.github/workflows/push-checks.yml` that calls `ci.yml` and
  `security.yml` (spec 00 REQ-00-158). Only its report job holds
  `issues: write`. Pull request runs stay read-only and never report.
- Lesson: a gate rule bans write permissions in any workflow a pull
  request can start. Push-only reporting lives in its own file.
- Test: `TestPushChecksWorkflow` and `TestReportKinds`
  (`internal/gate/ci_report_test.go`; TC-258, E-169).
- Repeated: first time.
- Escalated: none.

## L-065: A trigger that chains runs is banned

- Date: 2026-12-16.
- Symptom: a `workflow_run` trigger could start a run after another
  run, with broad permissions and a confusing audit trail.
- Cause: chaining runs looked like a cheap way to order jobs across
  files.
- Fix: `workflow_run` triggers are banned. `push-checks.yml` runs on
  push and weekly, `heavy.yml` runs on schedule and by hand, and
  `heavy-scans.yml` runs only as a called workflow.
- Lesson: chain workflows by call (`workflow_call`) or by schedule,
  never by watching another run.
- Test: `TestWorkflowsCheckOutSHA256`, `TestCheckWorkflows`,
  and `TestHeavyWorkflowJobs`.
- Repeated: first time.
- Escalated: none.

## L-066: Package-level Go values must hold no operator

- Date: 2026-12-16.
- Symptom: a heavy mutation shard scored 94.52% because 28 of 34
  uncovered mutants were `+` or `*` signs in package-level `const`
  and `var` values. Go coverage never counts such values, so each
  operator there stays uncovered.
- Cause: text was joined with `+` and durations were written as
  `2 * time.Hour` at package level, where no test cover is counted.
- Fix: every package-level value in the gate is written with no
  arithmetic operator: text through the `cat` helper in `names.go`,
  a duration or size as a plain literal with a comment.
  `TestNoOperatorInPackageInit` (`names_init_test.go`, TC-228)
  scans the package so a new one fails Tier 2.
- Lesson: keep operators out of package-level initializers. A value
  that needs math belongs inside a function, where cover counts it.
- Test: `TC-228`, E-142; `names_init_test.go` and the `*_mut2_test.go`
  files.
- Repeated: L-051, L-062 (package-level operators uncovered by Go
  coverage in `internal/gate` and `internal/coord`; also `L-014` and
  `L-027`).
- Escalated: `TestNoOperatorInPackageInit` (`TC-228`) runs in Tier 2
  for both `internal/gate` and `internal/coord`, and every new Go
  package must carry the same package-level operator guard before it
  lands.

## L-067: A quiet test package still needs a live watchdog

- Date: 2026-12-16.
- Symptom: a silent `go test` package wrote nothing for minutes. An
  idle limit below its quiet spell would have killed a healthy run.
- Cause: the watchdog idle limit was picked from chatty steps, not
  from the quietest package.
- Fix: the idle limit must cover a silent `go test` package. Use IDLE
  equal to HARD for quiet steps, as spec 00 E-143 says, and size HARD
  at about twice the normal time and always under the outer stop.
- Lesson: set IDLE from the longest normal silence, not from the
  average log rate. Quiet steps use IDLE equal to HARD.
- Test: `TC-229`, `TC-244`, E-143, REQ-00-134, REQ-00-142;
  `watch_run_test.go` and `watch_extend_test.go`.
- Repeated: first time.
- Escalated: none.

## L-068: A staged copy that drifts from the index fails closed

- Date: 2026-12-16.
- Symptom: the no-compile staged-tree test failed until restaged,
  even though the files looked the same. A staged copy had drifted
  from the index.
- Cause: the check reads the staged index, not the worktree. An edit
  after staging leaves a stale copy behind.
- Fix: restage with `git add -A` and run the check again. No code
  change was needed; the stale copy was the whole fault.
- Lesson: when the no-compile check fails on a clean-looking tree,
  restage first and compare the staged copy with the index before
  changing code.
- Test: `TC-209` (`cmd/lm-gate/untrusted_test.go`).
- Repeated: repeats `L-019` (a scope list must match what tests read)
  in small: check the exact copy the tool reads.
- Escalated: before debugging any clean-looking `--no-compile` or
  index check failure, run `git add -A` and verify the staged tree
  matches the working tree; `TC-209` keeps the check fail-closed on
  index drift.

## L-069: Hand counts of long ID lists drift

- Date: 2026-12-16.
- Symptom: read-only checker agents miscounted long ID lists by hand
  when verifying coverage across areas and specs.
- Cause: a person counting 100 or more IDs in prose misses one and
  trusts the total.
- Fix: verify counts by script under `.cache/tmp` and paste only the
  script output. No Python; use node or Go scratch scripts.
- Lesson: never hand count a long ID list. A script counts, a person
  reviews.
- Test: none; this is a process rule. `lessons-review` checks it.
- Repeated: repeats `L-010` (checked by search, not by eye).
- Escalated: every long ID count (REQ, TC, E, BDD, or skill totals)
  must come from a Bash, Node, or Go scratch script under `.cache/tmp`
  with pasted output, never an eye count; `lessons-review` blocks
  hand-counted totals.

## L-070: Maths-only abstracts need a topic pre-filter

- Date: 2026-12-16.
- Symptom: arXiv screening of pure maths yielded about 1 strong hit
  in 4,600 abstracts, while q-fin and statistics yielded far more.
- Cause: maths-only abstracts rarely touch search, ranking, or code,
  but each one still cost a full screen.
- Fix: pre-filter maths-only abstracts by topic before deep
  screening, and keep full screening for graph, probability,
  numerical, statistics, and spectral maths that map to engine areas.
- Lesson: when one topic yields almost nothing, filter it first and
  spend deep screening where the hits live.
- Test: none; ideas and screening notes only. The register records
  the kept IDs.
- Repeated: first time.
- Escalated: none.

## L-071: A quiet Tier 2 needs a heartbeat for the watchdog

- Date: 2026-12-16.
- Symptom: a manual Tier 2 run was stopped by the watchdog's
  600-second idle limit while the test shards were healthy and still
  running, because `scripts/tier2.sh` prints nothing until the shards
  finish.
- Cause: `go-shards.sh` collects output in `EVENTS`, so the watchdog
  log did not grow during a long test run. The caller used an idle
  limit below the run time instead of IDLE equal to HARD.
- Fix: `scripts/tier2.sh` prints `Tier 2: test shards still running...`
  every 30 seconds while the shards run (a FIFO `read -t` timer, so
  no child process is left behind). `TIER2_HEARTBEAT_SECONDS` (1 to
  3600) overrides the gap for tests. The log now grows during a
  healthy run, so a 300 s or 600 s idle limit no longer kills it.
- Lesson: a long step that buffers its output must write a heartbeat,
  or its caller must set IDLE equal to HARD. Prefer a heartbeat so a
  quiet healthy run is never mistaken for a stall.
- Test: `TestTier2Heartbeat` in `internal/gate/tier2_run_test.go`;
  the watchdog tests and full Tier 2.
- Repeated: `L-067` (a quiet test package still needs a live
  watchdog), `L-042` (Tier 2 temp redirection).
- Escalated: owner asked on 2026-12-16 to fix it so it cannot happen
  again.

## L-072: A progress window must be longer than the gap between writes

- Date: 2026-12-17.
- Symptom: review rounds 1 and 2 of the skills-and-gates commit found
  that `scripts/watch-run.sh` first gave a silent run extra time past
  its hard limit, and then, after a fix, refused it to almost every
  healthy Tier 2 run.
- Cause: round 1: the extension never checked recent progress, and
  the watchdog's own `WATCH EXTEND` line counted as a log write. Round
  2: the fix used a 2-second progress window, but Tier 2 writes only a
  30-second heartbeat, so a healthy run had about one chance in twelve
  to be extended.
- Fix: the extension needs a log write within `WATCH_RECENT` seconds
  (a whole number from 1, 60 by default, above the heartbeat; a bad
  value exits 64), and the watchdog refreshes its mark after its own
  line, so that line never counts as progress.
- Lesson: a progress window must be longer than the longest normal
  gap between writes of its real caller, and a watchdog must never
  count its own output as progress. Test the window with a writer as
  slow as the real one, not only a chatty stub.
- Test: `TestWatchRunExtendsSlowWriter` (writes every 2.5 s with a
  4 s window, extended; bad values refused) and
  `TestWatchRunNoExtendWhenSilent` in
  `internal/gate/watch_extend_test.go`.
- Repeated: `L-067` (a quiet test package still needs a live
  watchdog) and `L-071` (a quiet Tier 2 needs a heartbeat).
- Escalated: any watchdog progress window must stay strictly longer
  than its caller's heartbeat gap (default `WATCH_RECENT` 60 s over
  the 30 s Tier 2 heartbeat), pinned by
  `TestWatchRunExtendsSlowWriter` and
  `TestWatchRunNoExtendWhenSilent` in
  `internal/gate/watch_extend_test.go`.

## L-073: Merging copies must find every copy

- Date: 2026-12-17.
- Symptom: review round 3 merged the spec walkers' fence tests into
  one helper, round 4 found two walkers (`codeRows`, `srcRows`) still
  using their own backtick-only test while the helper closed a
  backtick block on a tilde line, and a follow-up check found two more
  walkers (`reqRows`, `SpecTrace`) still outside `fenceState`.
- Cause: the shared helper was added where the reviewer pointed, not
  after a search for every copy of the same logic, and its rule was
  simpler than the Markdown rule it claimed to follow.
- Fix: one `fenceState` (the CommonMark fenced-block rule, SRC-00-384)
  used by all seven walkers: `parseSpec`, `scanSpecLines`,
  `SpecCutOff`, `codeRows`, `srcRows`, `reqRows`, and `SpecTrace`.
- Lesson: before merging duplicate logic, search the whole package
  for every copy (here, every `"```"` literal and Markdown table
  walker) and give each caller a test case. Follow the cited
  standard's rule, or name the subset.
- Test: `TestSpecWalkersShareFence` and `TestSpecWalkersMixedFence`
  in `internal/gate/spec_fence_test.go`.
- Repeated: `L-023` (a shared rule fixed in name, not in every copy)
  and `L-027` (two parsers shared one missing guard).
- Escalated: before claiming a helper is shared across a package,
  grep the whole package for every copy of the pattern (here every
  fenced-block check and spec line walker) and add every caller to
  `internal/gate/spec_fence_test.go`.

## L-074: Outer hook budgets must cover retries and emit one failure line

- Date: 2026-12-17.
- Symptom: in review rounds 5 and 6, three hook budget and logging
  faults surfaced: `scripts/hooks/pre-push.sh` printed
  `"GATE FAIL: Tier 2 took longer than 1800 seconds"` before a
  passing 2-shard retry (`F37`), `scripts/hooks/post-commit.sh` kept
  a 2300 s push budget that did not cover two 1800 s Tier 2 attempts
  (`F42`), and hitting the 1800 s outer stop on the retry printed two
  `GATE FAIL` lines (`F44`).
- Cause: the 2-shard Tier 2 retry was added inside `pre-push.sh`
  without updating the outer `post-commit.sh` push timeout
  (verify-push 300 s + freeze 70 s + two 1800 s Tier 2 attempts +
  10 s kill-after per stop = 4010 s), and `run_limited` printed a
  `GATE FAIL` line on exit 124 even when the watchdog stopped a run
  that would retry or when the outer stop had already printed its
  failure.
- Fix: `run_tier2` in `scripts/hooks/pre-push.sh` runs Tier 2 under
  the pinned watchdog (`WATCH_MAX=1740`, 1500 s hard/idle) inside the
  1800 s outer stop without printing `GATE FAIL` on a watchdog stop
  (124 or 125); a watchdog stop retries once in 2 shards, an outer
  stop prints one `GATE FAIL` and returns 2 (never retried and no
  second `GATE FAIL` on retry), and `scripts/hooks/post-commit.sh`
  raises the `git push` limit to 4100 s (4010 s worst case plus about
  90 s network margin).
- Lesson: whenever an inner hook step gains a retry or changes its
  time limit, recompute every outer caller's timeout from the sum of
  worst-case stops plus `kill-after` margins, and print `GATE FAIL`
  only when the hook is actually failing, never before a retry or
  twice on the same stop.
- Test: `TestPrePushTier2RetriesOnce` and
  `TestPrePushTier2SecondStopFails` in
  `internal/gate/prepush_tier2_test.go`, and `TestPostCommitBudget`
  in `internal/gate/freeze_hook_test.go`.
- Repeated: `L-067` (a quiet test package still needs a live
  watchdog) and `L-072` (a progress window must be longer than the
  gap between writes).
- Escalated: any change to a hook timeout or retry count must update
  every outer hook's timeout to the full worst-case sum plus
  `kill-after` margin, pin that budget in `TestPostCommitBudget`,
  and assert exact `GATE FAIL` line counts on both passing and
  failing retry paths in `internal/gate/prepush_tier2_test.go`.

## L-075: Skill and canary count bumps must sweep every copy and strong-model list

- Date: 2026-12-17.
- Symptom: raising the gate from 49 to 52 skills (43 to 46 reviewers,
  11 to 14 canaries) left stale 49/43/11 counts and outdated
  strong-model canary lists across the three rulebooks (`AGENTS.md`,
  `CLAUDE.md`, `GEMINI.md`), `specs/00-gates.md`, docs, and tests
  (`F1` to `F6`, `F16`).
- Cause: the new skills and canary list were added to the main
  tables, but sibling counts, follow-on totals, and strong-model
  lists in rulebooks, manuals, ADRs, and test assertions were not
  swept across the whole repository before review.
- Fix: updated every live skill, reviewer, follow-on, and canary
  count and strong-model list across the rulebooks,
  `specs/00-gates.md`, ADRs, manuals, `README.md`, `ROADMAP.md`,
  `scripts/pin-gate.sh`, and `TestLiveSkillCounts` in
  `internal/gate/counts_test.go`.
- Lesson: changing a skill or canary count is never a local edit; it
  touches every rulebook, spec, ADR, manual, script, and test that
  names the total or the strong-model canary set.
- Test: `TestLiveSkillCounts` and `TestLivePinCount` in
  `internal/gate/counts_test.go`.
- Repeated: L-028, L-004, L-023 (a skill count or rule changed in one
  place while stale numbers and strong-model lists stayed in sibling
  copies).
- Escalated: every skill or canary count change must update
  `TestLiveSkillCounts` in `internal/gate/counts_test.go` (adding the
  old numbers to each `bad` list) and grep every rulebook, spec, ADR,
  manual, script, and test file for the old totals and strong-model
  lists before staging.

## L-076: Hook mutation maps and heavy-diff runners must fail closed

- Date: 2026-12-17.
- Symptom: review rounds 7 and 8 found three fail-open script faults
  (scripts that passed even when something broke): the
  `scripts/hookmut.map` regular expression (regex) skipped 11 of 12
  `pre-push.sh` tests (`F45`), `scripts/heavy-diff.sh` swallowed base
  and head run failures with `|| true` and exited 0 when `PASS_BASE`
  was empty (`F49`), and `scripts/hooks/pre-push.sh` treated a slow
  Tier 2 run as an outer timeout from elapsed time without checking
  exit status 124 or 137 (`F50`).
- Cause: each script trusted a loose signal instead of checking the
  real result: a narrow pattern missed most `pre-push.sh` test names,
  `|| true` hid broken runs so an empty pass set looked green, and
  wall-clock time stood in for a timeout exit code without bounds
  checks on the outer-stop override.
- Fix: widened the `scripts/hookmut.map` pattern so every `pre-push.sh`
  test matches, removed fail-open `|| true` masking in
  `scripts/heavy-diff.sh` so base or head failures and an empty
  `PASS_BASE` fail closed, required exit status 124 or 137 in
  `scripts/hooks/pre-push.sh` before treating a stop as an outer
  timeout, kept idle watchdog stops (`125`) retrying once in 2 shards,
  and validated `TIER2_OUTER_SECONDS` as a whole number in `1..1800`
  (no leading zero, failing closed before Tier 2 runs).
- Lesson: a safety script must fail closed on missing data or bad
  override values and check exact exit codes, never guess from elapsed
  time or swallow errors with `|| true`. Every test-filter pattern
  needs a test proving it matches all target tests.
- Test: `TestHookMutMap` (`checkPrePushMap`),
  `TestHeavyDiffAncestorRuns`, `TestHeavyDiffZeroPassFailsClosed`,
  `TestPrePushTier2OuterStop`, `TestPrePushTier2IdleStopRetries`, and
  `TestPrePushTier2BadOuterSeconds`
  (`internal/gate/prepush_tier2_test.go`).
- Repeated: `L-074` (outer stop checks in `scripts/hooks/pre-push.sh`).
- Escalated: every change to `scripts/hookmut.map`,
  `scripts/heavy-diff.sh`, or `scripts/hooks/pre-push.sh` must prove
  full pattern coverage in `TestHookMutMap` (`checkPrePushMap`),
  fail-closed handling on broken or zero-pass base runs in
  `TestHeavyDiffAncestorRuns` and `TestHeavyDiffZeroPassFailsClosed`,
  and exact 124 or 137 outer-stop checks, 125 idle-stop retries, and
  `TIER2_OUTER_SECONDS` (`1..1800`) validation in
  `TestPrePushTier2OuterStop`, `TestPrePushTier2IdleStopRetries`, and
  `TestPrePushTier2BadOuterSeconds`.

## L-077: Gate checks must close padding, `--no-compile`, docs, pin, and drive-path gaps

- Date: 2026-12-17.
- Symptom: review rounds 7 and 8 found five gate bypass and boundary
  gaps: `CODE-` map rows padded spec-depth counts (`F47`),
  `--no-compile` missed empty-tracked and unmapped-code checks
  (`F48`), the docs checker accepted unsafe tree paths, dropped
  findings without a line number (`F51`/`F52`), and passed file names
  to `rumdl` and `vale` without a `--` flag separator, `pinFinding`
  and `ownerPinnedDirs` allowed `.github/` pin drift, and `drivePath`
  missed single-folder Windows drive paths (a drive letter, colon,
  slash or backslash, and one folder name).
- Cause: each gate check handled the common case but missed edge
  inputs: synthetic `CODE-` rows counted toward depth, `--no-compile`
  drifted behind the full check list, docs runners lacked path-escape
  guards, output parsing without a line number, and `--` separators
  against flag injection, pin checks skipped `.github/` and general
  pinned mismatches, and the drive-path pattern required two folder
  levels.
- Fix: stopped `CODE-` rows from deepening spec-depth counts, added
  empty-tracked and unmapped-code checks to `--no-compile`, hardened
  the docs tree writer to refuse unsafe paths, kept findings without
  a line number, placed `--` before file arguments passed to `rumdl`
  and `vale`, checked `pinned && sha != want` in `pinFinding` with
  `.github/` in `ownerPinnedDirs`, and tightened `drivePath` to catch
  single-folder Windows drive paths.
- Lesson: every gate check needs boundary tests for edge inputs:
  leading dashes in file names, tool output without a line number,
  single-level drive paths, `--no-compile` parity, and any pinned
  file hash mismatch.
- Test: `TestCodeMapRowsDoNotDeepen`,
  `TestNoCompileEmptyAndUnmappedCode`,
  `TestWriteDocsTreeRefusesUnsafePaths`,
  `TestDocsFindingsWithoutLineNumber`,
  `TestCheckDocsStyleDashPath` (`internal/gate/docs_tools_test.go`),
  `TestGatePinsGitHub` (`internal/gate/checks_test.go`),
  `TestIsOwnerPinned` (`internal/gate/coverage_test.go`), and
  `TestCheckDrivePath`.
- Repeated: `L-068` (`--no-compile` fail-closed parity) and `L-073`
  (gate rules enforced across every path and edge case).
- Escalated: every new or edited gate check in `internal/gate` must
  ship boundary tests covering `--no-compile` parity, `--` flag
  separators on external tool calls, findings without a line number,
  `.github/` pin mismatches, and single-folder drive paths, pinned by
  the eight tests above.

## L-078: Never mark `[x]` or cite a file or ADR that is not tracked in Git

- Date: 2026-12-17.
- Symptom: review round 8 found uncommitted or missing files marked
  `[x]` or cited as existing across `ROADMAP.md`, the three
  rulebooks (`AGENTS.md`, `CLAUDE.md`, `GEMINI.md`), and ADRs
  (`F79` / `B35`).
- Cause: docs and checklist items described planned or local-only
  work as done without checking that every cited file and ADR was
  actually tracked in Git.
- Fix: checked every `[x]` item and file or ADR citation against
  `git ls-files`, removed or marked planned any unbacked claim, and
  tracked every file that belongs in the commit.
- Lesson: a `[x]` mark or a present-tense citation is a claim about
  the tracked Git tree, not a local scratch file or future plan.
  Verify every path against `git ls-files` before staging.
- Test: `git ls-files` check before staging; enforced by the
  `unfinished-work-review` and `tech-debt-review` review canaries.
- Repeated: L-001 (a rule or checklist promised a file or check that
  did not yet exist in the tracked tree; sixth repeat).
- Escalated: every `[x]` item and every file or ADR citation across
  `ROADMAP.md`, the rulebooks, specs, and ADRs must be cross-checked
  against `git ls-files` before staging, and the
  `unfinished-work-review` and `tech-debt-review` canaries hard-block
  any unbacked claim.

## L-079: Hand-rolled awk JSON parsers lacked written reasons, escape handling, and strict validation

- Date: 2026-12-17.
- Symptom: review round 8 (`F87`) found two weak hand-rolled `awk`
  JSON (JavaScript Object Notation) parsers with no written reason:
  `extract_pass` in `scripts/heavy-diff.sh` stopped at the first `"`
  and truncated subtest names containing escaped quotes (`\"`), and
  `SBOM_LEAVES` in `scripts/heavy-scan.sh` accepted bare garbage words
  and extra or misplaced colons and skipped JSON string unescaping.
  Neither script recorded the written reason required by
  `specs/00-gates.md` §3.12 for standalone `awk` parsing.
- Cause: each parser cut corners on JSON syntax and escape rules
  instead of scanning backslash escapes, checking strict JSON token
  states, and documenting why standalone `awk` parsing is needed where
  `jq` is absent (for example, Windows Git Bash tests).
- Fix: added written-reason comments citing `specs/00-gates.md` §3.12
  above both parsers; updated `extract_pass` in
  `scripts/heavy-diff.sh` to step past backslash escapes (`\"`, `\\`)
  inside JSON strings so subtest names stay intact; and tightened
  `SBOM_LEAVES` in `scripts/heavy-scan.sh` with a strict JSON state
  machine that rejects bare garbage words, bad numbers, extra or
  misplaced colons, trailing commas, trailing tokens, and bad escapes,
  while unescaping valid JSON string escapes and flattening tabs and
  line breaks to spaces in TSV output.
- Lesson: avoid hand-rolled JSON parsers unless a written reason
  justifies standalone `awk` (such as Git Bash without `jq`), and when
  one is kept, enforce strict token grammar, handle every JSON escape
  cleanly, and test malformed input and escaped characters.
- Test: `TestHeavyDiffEscapedQuoteTestName`
  (`internal/gate/heavy_diff_mut_test.go`) and
  `TestHeavyScanLicencesMalformedAndEscapes`
  (`internal/gate/heavy_scan_extra_test.go`).
- Repeated: `L-022` (a script JSON parser cut corners on real JSON
  formatting) and `L-027` (two parsers shared missing input guards).
- Escalated: any hand-rolled parser in `scripts/` must carry a
  written-reason comment citing `specs/00-gates.md` §3.12, reject
  malformed syntax and bad escapes fail-closed, and ship regression
  tests for escaped characters and malformed inputs
  (`TestHeavyDiffEscapedQuoteTestName` and
  `TestHeavyScanLicencesMalformedAndEscapes`); see also `L-080` for
  round 10 and round 11 follow-ups on whole-value licence checks,
  C-locale control-byte guards, and empty-file `awk` diffs.

## L-080: Heavy-script awk parsers and empty-input checks must stay whole-value, C-locale, and fail-closed

- Date: 2026-12-17.
- Symptom: review rounds 10 and 11 found three script defects in the
  heavy-run shell helpers:
  1. Round 10 (`F105`) in `scripts/heavy-scan.sh`: `SBOM_CHECK`
     space-joined licence tokens so malformed values like
     `"MIT Apache-2.0"` or `" MIT "` split into allowed tokens, and
     `read_str` in `SBOM_LEAVES` missed unescaped ASCII control bytes
     and ran `awk` without `LC_ALL=C`.
  2. Round 11 (`F112`) in `scripts/heavy-diff.sh`: the zero-pass check
     only tested `[ ! -s "$PASS_HEAD" ]` when `head_rc != 0`, and the
     diff step used `NR == FNR`, which silently treats `$PASS_BASE` as
     the first file whenever `$PASS_HEAD` has 0 lines.
  3. Round 10 (`F111`) in `scripts/heavy-diff.sh`: `$BASE_DIR` had no
     `EXIT` trap to clean up the archived base tree on early exit or
     failure.
- Cause: `SBOM_CHECK` joined each component's licences into one
  space-separated string instead of indexing each value on its own, and
  `SBOM_LEAVES` relied on the ambient locale without checking
  `ch < " "`. In `scripts/heavy-diff.sh`, the script assumed a zero
  `head_rc` guaranteed passing lines in `$PASS_HEAD`, used `NR == FNR`
  across two files where the first file can be empty, and omitted a
  cleanup trap for `$BASE_DIR`.
- Fix:
  - In `scripts/heavy-scan.sh`, stored each licence whole in indexed
    `lic[c, ++cnt[c]]` entries so spaces or flattened tabs inside a
    licence value are never split into allowed tokens, added
    `if (ch < " ") bad()` inside `read_str`, and ran `SBOM_LEAVES` and
    `SBOM_CHECK` under `LC_ALL=C awk`.
  - In `scripts/heavy-diff.sh`, changed the zero-pass guard to always
    fail closed on `[ ! -s "$PASS_HEAD" ]` regardless of `head_rc`,
    switched the two-file `awk` diff from `NR == FNR` to
    `FILENAME == ARGV[1]`, and added `trap 'rm -rf -- "$BASE_DIR"' EXIT`
    immediately after setting up `$BASE_DIR`.
- Lesson: never join structured tokens with spaces before checking
  membership; run byte-level `awk` checks under `LC_ALL=C`; never use
  `NR == FNR` when the first `awk` input can be empty (always guard
  with `[ ! -s ... ]` and `FILENAME == ARGV[1]`); and register an
  `EXIT` cleanup trap for every temporary folder a script creates.
- Test: regression tests `TestHeavyScanLicencesWholeValueAndControls`
  (`internal/gate/heavy_scan_extra_test.go`) and
  `TestHeavyDiffZeroPassFailsClosed`
  (`internal/gate/heavy_diff_mut_test.go`).
- Repeated: `L-079` (hand-rolled `awk` JSON parser gaps in
  `scripts/heavy-scan.sh` and `scripts/heavy-diff.sh`), `L-022` (script
  parser assumptions that miss real input shapes), `L-027` (sibling
  parsers sharing missing input guards), and `L-042`/`L-052` (script
  temp-folder `EXIT` cleanup traps).
- Escalated: every `awk` helper in `scripts/` must run under `LC_ALL=C`
  for byte or string comparisons, keep structured fields in indexed
  arrays instead of space-joined strings, pair `[ ! -s ... ]` with
  `FILENAME == ARGV[1]` (never `NR == FNR`) for multi-file diffs,
  clean up temporary directories with an `EXIT` trap, and pin these
  guards with `TestHeavyScanLicencesWholeValueAndControls` and
  `TestHeavyDiffZeroPassFailsClosed`.

## L-081: Gate checks must enforce ID-column prefixes and exact lowercase `_test.go` matching

- Date: 2026-12-17.
- Symptom: review round 10 found two boundary gaps in `internal/gate`:
  1. `F106` in `internal/gate/spec_trace.go`: `checkTraceReq` checked
     only `len(tests) == 0` instead of requiring a `TC-` prefix,
     allowing an `E-` ID in the test column to pass with zero test
     cases (and likewise a `TC-` ID in the edge-case column).
  2. `F111` in `internal/gate/sleep_drive.go`: `CheckDrivePath` skipped
     `_test.go` paths case-insensitively instead of matching Go's exact
     lowercase `_test.go` suffix rule.
- Cause: `checkTraceReq` called the shared `traceIDs` parser (which
  extracts both `TC-` and `E-` IDs) and tested only that the slice was
  non-empty, without verifying each column's required prefix.
  `CheckDrivePath` folded path case before checking `_test.go`,
  drifting from Go's test-file rule and sibling `CheckTestSleep`.
- Fix: added the shared `hasIDPrefix` helper in
  `internal/gate/spec_trace.go` so `checkTraceReq` requires a `TC-`
  prefix in the test column and an `E-` prefix in the edge-case column;
  updated `CheckDrivePath` in `internal/gate/sleep_drive.go` to check
  exact `strings.HasSuffix(e.Path, "_test.go")`.
- Lesson: when a shared extractor returns mixed ID kinds, every caller
  must assert the exact kind required for its column rather than only
  checking `len(...) > 0`; and when a gate rule exempts Go test files,
  match Go's exact lowercase `_test.go` suffix across every sibling
  check.
- Test: regression tests `TestSpecTraceWrongColumnKind`
  (`internal/gate/spec_trace_test.go`) and `TestCheckDrivePath`
  (`internal/gate/sleep_drive_test.go`).
- Repeated: `L-073` (shared helpers and sibling checks drifting across
  the same package) and `L-077` (gate checks missing edge-input and
  drive-path boundary cases).
- Escalated: any gate check in `internal/gate` that consumes mixed IDs
  from `traceIDs` must assert each column's expected prefix through
  `hasIDPrefix`, and every `_test.go` exemption must use exact
  lowercase `strings.HasSuffix(path, "_test.go")`, pinned by
  `TestSpecTraceWrongColumnKind` and `TestCheckDrivePath`.

## L-082: Process substitution, find -exec, and discarded fuzz errors hid failures

- Date: 2026-12-17.
- Symptom: round 14 stability review (`F127` to `F130`) found four
  places where a failing command or error return could pass unseen:
  1. In `scripts/docs-tools.sh`, `find ... -exec cp ... \;` ignored the
     exit status of `cp` under `set -euo pipefail`, and copied directly
     into the target folder without staging or failure cleanup.
  2. In `scripts/heavy-hookmut.sh`, `done < <(emit_mutants ...)` hid a
     non-zero exit code from `emit_mutants` under `set -euo pipefail`,
     making a broken scan look like an empty list.
  3. In `scripts/heavy-scan.sh`, `done < <(lockfiles)` hid a non-zero
     exit code from `lockfiles` under `set -euo pipefail`, masking list
     failures before `osv-scanner` ran.
  4. In `internal/coord/fuzz_test.go`, `FuzzServeMCP` ignored the return
     value with `_ = ServeMCP(...)`, silently swallowing unexpected MCP
     encoding errors instead of failing the fuzz test.
- Cause: Bash does not trigger `set -euo pipefail` when a command run
  by `find -exec ... \;` exits non-zero or when the producer of a
  `< <(...)` process substitution fails. In `FuzzServeMCP`, the test
  checked only against panics and discarded `err`.
- Fix:
  - In `scripts/docs-tools.sh`, captured the binary path with
    `find -print -quit`, copied it to a staged file beside the target
    with checked `cp`, `chmod 0555`, and `mv -f`, and cleaned up the
    staged file on failure.
  - In `scripts/heavy-hookmut.sh` and `scripts/heavy-scan.sh`, replaced
    `done < <(emit_mutants ...)` and `done < <(lockfiles)` by writing
    producer output to a checked temp file before the `while` loop.
  - In `internal/coord/fuzz_test.go`, checked `err` from `ServeMCP` in
    `FuzzServeMCP` and failed on any error other than the expected
    `"cannot read MCP input"` scanner limit.
- Lesson: never rely on `set -euo pipefail` to catch failures inside
  `find -exec ... \;` or `< <(...)` process substitutions; run the
  producer into a checked variable or temp file before the `while`
  loop, stage installed binaries beside their target with checked `cp`,
  `chmod 0555`, `mv -f`, and failure cleanup, and check returned errors
  in fuzz tests rather than discarding them.
- Test: regression tests `TestDocsToolsScriptMissingBinary`
  (`internal/gate/docs_tools_script_test.go`),
  `TestHookMutEmitFailureFailsClosed`
  (`internal/gate/heavy_diff_mut_test.go`),
  `TestHeavyScanLockfilesFailure`
  (`internal/gate/heavy_scan_test.go`), and `FuzzServeMCP`
  (`internal/coord/fuzz_test.go`).
- Repeated: `L-027` (fail-closed Bash scripts and sibling missing
  guards) and `L-080` (fail-closed heavy-run shell helpers under
  `scripts/`).
- Escalated: per `L-010`, every script in `scripts/` must avoid
  `find -exec ... \;` for checked installs and avoid `< <(...)` process
  substitution feeding a `while` loop, writing producer output to a
  checked temp file or variable first; binary installs must stage beside
  the target with checked `cp`, `chmod 0555`, `mv -f`, and cleanup on
  failure; and fuzz tests must check returned errors instead of
  discarding them, pinned by `TestDocsToolsScriptMissingBinary`,
  `TestHookMutEmitFailureFailsClosed`,
  `TestHeavyScanLockfilesFailure`, and `FuzzServeMCP`.

## L-083: Concurrent issue creation and missing signal traps broke idempotency and cleanup

- Date: 2026-12-17.
- Symptom: round 15 wave 2 review (`F131` and `F132`) found two race and
  cleanup defects in shell helpers:
  1. `F131` in `scripts/heavy-report.sh`: when two failing workflow runs
     checked for an existing issue at the same time before any issue
     existed, both called `gh issue create`, leaving duplicate
     `ci-failure` issues with the same title that caused future runs to
     fail on the multiple-issue guard.
  2. `F132` in `scripts/tier2.sh`: `trap cleanup EXIT` did not trap
     `INT`, `TERM`, or `HUP`, and `cleanup` ran `kill "$HB"` without
     waiting for `"$HB"` or closing file descriptor `9` before removing
     `"$WORK"`; an interrupted run could orphan the FIFO heartbeat
     process, race with `"$WORK"` deletion on Windows, and overwrite
     `times.txt` non-atomically.
- Cause: `report_job` treated `gh issue list` followed by
  `gh issue create` as atomic even though GitHub provides no unique
  constraint on issue titles across concurrent runs. In
  `scripts/tier2.sh`, `cleanup` relied on a plain `EXIT` trap without
  signal traps, stopped `"$HB"` without `wait "$HB"` or closing FD `9`,
  and copied `times.txt` directly over the shared cache file instead of
  staging it first.
- Fix:
  - In `scripts/heavy-report.sh`, added `create_issue_dedup` to capture
    the newly created issue number, re-list all matching `ci-failure`
    issues with the same title, close a losing higher-numbered duplicate
    when another run won the race, and post the failure report on the
    lowest-numbered winner.
  - In `scripts/tier2.sh`, added `INT`, `TERM`, and `HUP` exit traps,
    updated `cleanup` to stop and `wait "$HB"` and close FD `9` before
    deleting `"$WORK"`, and staged `times.txt` atomically before moving
    it into place.
- Lesson: treat external create-if-missing calls as racy and deduplicate
  after creation by keeping the lowest-numbered winner and closing any
  losing duplicate; and in Bash scripts that hold background helpers,
  FIFOs, or shared cache files, trap `INT`/`TERM`/`HUP` alongside
  `EXIT`, wait on background processes and close open FDs before
  removing the work folder, and stage shared file updates atomically.
- Test: regression tests `TestHeavyReportConcurrentDuplicateIssueDedup`
  (`internal/gate/ci_report_test.go`) and
  `TestTier2SignalStopsHeartbeatAndCleansWork`
  (`internal/gate/tier2_run_test.go`).
- Repeated: `L-042` and `L-052` (missing signal and temp-folder cleanup
  handling in gate shell scripts).
- Escalated: per `L-010`, every script in `scripts/` that creates
  single-instance remote records must re-read and deduplicate after
  create (keeping the lowest-numbered winner and closing losing
  duplicates), and every script that spawns background helpers, opens
  extra file descriptors, or updates shared cache files must trap `INT`,
  `TERM`, and `HUP` alongside `EXIT`, `wait` on background jobs and
  close extra FDs before deleting `"$WORK"`, and stage shared file
  writes atomically, pinned by
  `TestHeavyReportConcurrentDuplicateIssueDedup` and
  `TestTier2SignalStopsHeartbeatAndCleansWork`.

## L-084: Functions called inside if ! disable set -e in Bash

- Date: 2026-12-17.
- Symptom: round 17 stability review (`F136`) found that in
  `scripts/heavy-hookmut.sh`, calling `apply_mutant` inside
  `if ! apply_mutant "$file" "$ln" "$kind" "$occ"` disabled `set -e`
  for the whole function body. An unchecked `awk`, `mutate_line`, or
  `cat` failure inside `apply_mutant` could blank the target line or
  leave a broken write, return `0`, and make the test failure count as
  `KILLED` instead of `UNAPPLIED`.
- Cause: in Bash, `set -e` (`errexit`) is suspended for every command
  inside a function invoked as the condition of `if`, `elif`, `while`,
  `until`, `&&`, or `||`. Because `apply_mutant` relied on `set -e`
  instead of explicit status checks on its read, mutate, and write
  commands, a failing command did not abort the function.
- Fix: in `scripts/heavy-hookmut.sh`, added explicit `|| return 1`
  checks to every read (`awk`), mutate (`mutate_line`), and write
  (`awk ... > "$TMPLINE"` and `cat "$TMPLINE" > "$file"`) step inside
  `apply_mutant` so any failure returns non-zero and marks the mutant
  as `UNAPPLIED`.
- Lesson: never rely on `set -e` inside a Bash function that may be
  called in an `if`, `if !`, `while`, `&&`, or `||` condition; check
  every read, transform, and write step explicitly with `|| return 1`.
- Test: regression test `TestHookMutApplyFailureMarksUnapplied`
  (`internal/gate/heavy_diff_mut_test.go`).
- Repeated: `L-027` (fail-closed Bash scripts and sibling missing
  guards) and `L-082` (Bash constructs that silently defeat
  `set -euo pipefail`).
- Escalated: per `L-010`, every Bash function in `scripts/` that is
  called inside `if`, `if !`, `while`, `&&`, or `||` must check every
  command that reads, transforms, or writes data with an explicit
  `|| return 1` rather than relying on `set -e`, pinned by
  `TestHookMutApplyFailureMarksUnapplied`.

## L-085: Test new error paths and apply escalations to sibling scripts

- Date: 2026-12-17.
- Symptom: round 18 `jit-tests-review` (`F137`, `F138`) found untested
  `times.txt` restore, atomic-save, and failure paths in
  `scripts/tier2.sh` and untested `create_issue_dedup` failure branches
  in `scripts/heavy-report.sh`; `lessons-review` (`F139`, `F140`,
  `F141`) found three sibling scripts breaking the `L-083` escalation:
  `scripts/watch-run.sh` removed `$tmp` before `wait`,
  `scripts/review-sync.sh` created single-instance review issues without
  post-create deduplication, and `scripts/go-shards.sh` omitted `HUP`
  and `wait` before `rm -rf "$work"`.
- Cause: fixes were applied only to the reported script without testing
  every new failure branch or sweeping sibling scripts against the
  escalated `L-083` rule.
- Fix: added `TestTier2TimesRoundTripAndFailure` and
  `TestTier2HeartbeatUpperLimit`
  (`internal/gate/tier2_stamp_flow_test.go`),
  `TestHeavyReportDedupFailures` (`internal/gate/ci_report_test.go`),
  `wait` before `rm -rf` in `scripts/watch-run.sh` (with temp-folder
  cleanup checked in `TestWatchRunStopsOnSignal`),
  `create_review_dedup` and signal traps in `scripts/review-sync.sh`
  (`TestReviewSyncConcurrentDuplicateIssueDedup` in
  `internal/gate/review_sync_test.go`), and unified
  `EXIT`/`INT`/`TERM`/`HUP` `cleanup()` with `wait` in
  `scripts/go-shards.sh` (`HUP` case in `TestGoShardsKillStopsShards`).
- Lesson: every new Bash branch (including `cp`/`mv` and `gh` failure
  paths) needs a failing-path test before review, and every escalated
  rule in `docs/lessons.md` must be swept across every sibling script in
  `scripts/` in the same commit.
- Test: regression tests `TestTier2TimesRoundTripAndFailure` and
  `TestTier2HeartbeatUpperLimit`
  (`internal/gate/tier2_stamp_flow_test.go`),
  `TestHeavyReportDedupFailures` (`internal/gate/ci_report_test.go`),
  `TestReviewSyncConcurrentDuplicateIssueDedup`
  (`internal/gate/review_sync_test.go`), `TestGoShardsKillStopsShards`
  (`internal/gate/go_shards_test.go`), and `TestWatchRunStopsOnSignal`
  (`internal/gate/watch_run_test.go`).
- Repeated: `L-027` (sibling scripts missing a fix applied to one
  script) and `L-083` (post-create deduplication and signal/wait cleanup
  in `scripts/`).
- Escalated: per `L-010`, whenever a lesson adds an escalated rule for
  `scripts/`, the author sweeps all sibling scripts under `scripts/` in
  the same fix batch and adds failing-path tests for every new branch,
  pinned by `TestTier2TimesRoundTripAndFailure`,
  `TestHeavyReportDedupFailures`,
  `TestReviewSyncConcurrentDuplicateIssueDedup`,
  `TestGoShardsKillStopsShards`, and `TestWatchRunStopsOnSignal`.

## L-086: Fail closed on bad CLI output, bound signal waits, and trap signals across changed scripts

- Date: 2026-12-17.
- Symptom: round 19 (`F142`–`F148`) found five gaps: `scripts/review-sync.sh`
  exited `0` on empty or non-numeric `gh issue create` output, skipping
  deduplication and `status=verified` closing; `scripts/watch-run.sh` used
  bare unbounded `wait` in `cleanup()` and `on_signal()` instead of bounded
  `wait_gone`; `scripts/docs-tools.sh` staged to a fixed `.part` name without
  `$$` and lacked `INT`/`TERM`/`HUP` traps; `scripts/heavy-hookmut.sh` and
  `scripts/heavy-diff.sh` trapped only `EXIT`; and `internal/gate/spec_tree.go`
  lacked a test for an unreadable tracked spec blob.
- Cause: round 18 copied `scripts/heavy-report.sh`'s empty-URL fallback into
  `scripts/review-sync.sh`, used bare `wait` instead of `wait_gone`, left three
  scripts out of the signal sweep, and skipped the missing-blob error test.
- Fix: failed closed on empty or non-numeric `gh issue create` output in
  `scripts/review-sync.sh` (updating `specs/00-gates.md` `TC-281`/`E-189`);
  switched `scripts/watch-run.sh` `cleanup()` and `on_signal()` to
  `wait_gone || true`; switched `scripts/docs-tools.sh` to `.$$.part` staging
  and `EXIT`/`INT`/`TERM`/`HUP` `cleanup()`; added `INT`/`TERM`/`HUP` traps to
  `scripts/heavy-hookmut.sh` (`LC_ALL=C`) and `scripts/heavy-diff.sh`
  (`-timeout=20m`); and added the missing tracked spec blob test.
- Lesson: fail closed on bad CLI output in sync scripts, use bounded wait
  helpers in watchdogs, add a per-PID suffix to shared-cache staging files, and
  trap `INT`/`TERM`/`HUP` beside `EXIT` on every changed script with temp
  folders, staging files, or in-place edits.
- Test: `TestReviewSyncConcurrentDuplicateIssueDedup`,
  `TestReviewSyncVerifiedAndBadURL`, and `TestReviewSyncSignalCleanup`
  (`internal/gate/review_sync_test.go`), `TestDocsToolsSignalCleanup`
  (`internal/gate/docs_tools_test.go`), `TestHeavySignalCleanup`
  (`internal/gate/heavy_diff_mut_test.go`), `TestWatchRunStopsOnSignal`
  (`internal/gate/watch_run_test.go`), and
  `TestLoadSpecsAndCheckTrackedSpecsBadBlob`
  (`internal/gate/spec_fence_test.go`).
- Repeated: `L-027` (sibling scripts missing a guard), `L-083` (signal traps
  and atomic shared-cache staging), and `L-085` (untested failure and signal
  branches).
- Escalated: per `L-010`, every changed script in `scripts/` that stages
  shared-cache files, creates temp folders, or edits files in place must use
  per-PID staging names, trap `INT`/`TERM`/`HUP` into `EXIT` cleanup, bound
  waits on children, fail closed on bad CLI output, and carry signal and
  failure tests, pinned by `TestReviewSyncVerifiedAndBadURL`,
  `TestReviewSyncSignalCleanup`, `TestDocsToolsSignalCleanup`,
  `TestHeavySignalCleanup`, and `TestLoadSpecsAndCheckTrackedSpecsBadBlob`.

## L-087: Keep doc paths, spec claims, shared test drivers, and boundary tests in sync

- Date: 2026-12-17.
- Symptom: round 20 found stale `review_pack_test.go` paths in `L-085`
  (`F149`), a `TMP` env collision in `scripts/review-sync.sh` and an unbounded
  `finish_copier` wait in `scripts/watch-run.sh` (`F150`), three duplicated
  signal drivers and `TERM`-only coverage in `TestHeavySignalCleanup` and
  `TestTier2SignalStopsHeartbeatAndCleansWork` (`F151`), false heavy-scan
  signal text in `TC-253` and missing `§3.4`/`§3.12` prose in
  `specs/00-gates.md` (`F152`), missing exact boundary tests for spec word and
  cell limits (`F153`), and untested URL normalization in
  `scripts/review-sync.sh` (`F154`).
- Cause: doc paths and spec prose drifted during earlier fixes;
  `scripts/review-sync.sh` shadowed `TMP`; `scripts/watch-run.sh` left
  `finish_copier` on bare `wait`; each signal test copied its own driver; and
  new limit rules and URL cleanup lacked exact boundary cases.
- Fix: fixed the `L-085` paths in `docs/lessons.md`; renamed the temp folder
  variable to `SYNC_DIR` in `scripts/review-sync.sh` and bounded
  `finish_copier` with `wait_for "$GRACE" "$copier"` in `scripts/watch-run.sh`;
  extracted shared `runSignalDriver` and expanded `TestHeavySignalCleanup` and
  `TestTier2SignalStopsHeartbeatAndCleansWork` to `INT`/`TERM`/`HUP`; aligned
  `TC-253` and `§3.4`/`§3.12` in `specs/00-gates.md`; and added exact spec
  boundary and URL-normalization cases.
- Lesson: check every doc path and spec claim against live files, never shadow
  `TMP`, bound every watchdog wait, share one signal driver covering
  `INT`/`TERM`/`HUP`, and test exact off-by-one limits and URL normalization.
- Test: `runSignalDriver` and `TestReviewSyncVerifiedAndBadURL`
  (`internal/gate/review_sync_test.go`), `TestHeavySignalCleanup`
  (`internal/gate/heavy_diff_mut_test.go`),
  `TestTier2SignalStopsHeartbeatAndCleansWork`
  (`internal/gate/tier2_run_test.go`), `TestCodeMapRowFaults`
  (`internal/gate/spec_codemap_test.go`), `TestSpecSourcesRowFaults`
  (`internal/gate/spec_sources_test.go`), and `TestSpecDepthExactBoundaries`
  (`internal/gate/spec_fence_test.go`).
- Repeated: `L-027` (stale doc references and sibling gaps), `L-085` (untested
  branches), and `L-086` (unbounded waits and partial signal coverage).
- Escalated: per `L-010`, every cleanup edit must keep every `wait` bounded,
  avoid shadowing `TMP`, test `INT`/`TERM`/`HUP` with `runSignalDriver`, add
  exact boundary tests for limit rules, and verify doc paths and spec claims
  against the tree, pinned by `TestHeavySignalCleanup`,
  `TestTier2SignalStopsHeartbeatAndCleansWork`, `TestCodeMapRowFaults`,
  `TestSpecSourcesRowFaults`, `TestSpecDepthExactBoundaries`, and
  `TestReviewSyncVerifiedAndBadURL`.

## L-088: Fail closed on partial test exits and trap signals on every changed script

- Date: 2026-12-18.
- Symptom: round 21 found `scripts/heavy-diff.sh` ignoring non-zero `base_rc`
  or `head_rc` when some tests passed (`F155`, `adversarial-review`),
  `CODE-00-331` saying `"sets hooksPath"` instead of `"unsets core.hooksPath"`
  (`F156`, `consistency-review`), untested existing-issue and update error
  paths in `scripts/review-sync.sh` and untested `CheckMarkdownDuplicates` and
  `CheckDocsSuppressions` wiring in `internal/gate/nocompile.go`
  (`F157`–`F158`, `jit-tests-review`), missing `L-087` (`F159`,
  `lessons-review`), and missing `INT`/`TERM`/`HUP` traps on
  `scripts/hooks/pre-push.sh`, `scripts/hooks/post-commit.sh`,
  `scripts/hooks/commit-msg.sh`, and `scripts/pin-gate.sh` (`F160`,
  `lessons-review`).
- Cause: `scripts/heavy-diff.sh` checked only whether pass lists had entries
  instead of checking `base_rc` and `head_rc`; `CODE-00-331` reversed what the
  Git config call does; round 20 notes were folded into `L-086` instead of
  `L-087`; and hook scripts and `scripts/pin-gate.sh` trapped only `EXIT` while
  error and wiring paths lacked direct tests.
- Fix: failed closed in `scripts/heavy-diff.sh` on any non-zero `base_rc` or
  `head_rc`; fixed `CODE-00-331` in `specs/00-gates.md` to
  `"unsets core.hooksPath"`; added `INT`/`TERM`/`HUP` traps for temp-file
  cleanup on `scripts/hooks/pre-push.sh`, `scripts/hooks/post-commit.sh`,
  `scripts/hooks/commit-msg.sh`, and `scripts/pin-gate.sh`; split round 20 into
  `L-087` and logged round 21 in `L-088`; and added tests for every missing
  error and wiring path.
- Lesson: never treat partial passes as a clean `go test` exit, check every
  `CODE-*` summary against the code it names, log each review round in its own
  lesson entry, test every error and wiring branch, and trap `INT`/`TERM`/`HUP`
  on every hook and helper script that creates temp files.
- Test: `TestHeavyDiffPartialFailureFailsClosed`
  (`internal/gate/heavy_scan_extra_test.go`),
  `TestHookAndPinScriptsSignalCleanup`
  (`internal/gate/commitmsg_hook_test.go`),
  `TestReviewSyncExistingAndUpdateFailures`
  (`internal/gate/review_sync_test.go`), and
  `TestNoCompileMarkdownDupAndDocsSuppress`
  (`internal/gate/nocompile_test.go`).
- Repeated: `L-010` (missing round lesson entry), `L-027` (stale spec text and
  sibling scripts missing a guard), `L-083` (missing `INT`/`TERM`/`HUP` traps),
  and `L-086` (signal traps and fail-closed exit checks across `scripts/`).
- Escalated: per `L-010`, every diff-test script must fail closed on any
  non-zero test exit code even with partial passes, every hook and helper
  script in `scripts/` and `scripts/hooks/` that creates temp files must trap
  `INT`/`TERM`/`HUP` beside `EXIT`, and every review round must get its own
  `docs/lessons.md` entry, pinned by `TestHeavyDiffPartialFailureFailsClosed`,
  `TestHookAndPinScriptsSignalCleanup`,
  `TestReviewSyncExistingAndUpdateFailures`, and
  `TestNoCompileMarkdownDupAndDocsSuppress`.

## L-089: Sweep every sibling script for signal traps, ban generic tmp/TMP names, and test exact range limits

- Date: 2026-12-18.
- Symptom: round 22 found a generic `tmp` variable in `scripts/watch-run.sh`
  (`F161`), hook scripts (`scripts/hooks/pre-push.sh`,
  `scripts/hooks/post-commit.sh`, `scripts/hooks/commit-msg.sh`, and
  `scripts/hooks/pre-commit.sh`) shadowing Windows `TMP` and
  `scripts/hooks/stubs.sh` using generic `tmp` (`F162`), untested exact
  range-cap (`toNum-from == 200` and `201`) and kind-mismatch limits in
  `internal/gate/spec_trace.go` (`F163`–`F164`), five sibling scripts
  (`scripts/hooks/pre-commit.sh`, `scripts/hooks/stubs.sh`,
  `scripts/gate.sh`, `scripts/ci-check.sh`, and `scripts/heavy-repro.sh`)
  missing `INT`/`TERM`/`HUP` cleanup traps (`F165`–`F169`), and an
  overlapping leftover-file helper (`assertNoHeavyDiffDirs`) beside
  `assertNoGlobMatches` (`F170`).
- Cause: round 21 added signal traps only to the four scripts flagged in
  that round instead of sweeping every sibling script; hook scripts kept the
  short `TMP` and `tmp` variable names; range parsing in `spec_trace.go`
  lacked exact off-by-one and kind-mismatch cases; and test cleanup helpers
  grew separately instead of sharing one helper.
- Fix: renamed `tmp` to `watch_dir` in `scripts/watch-run.sh`, renamed `TMP`
  to `HOOK_TMP_DIR` in `scripts/hooks/pre-push.sh`,
  `scripts/hooks/post-commit.sh`, `scripts/hooks/commit-msg.sh`, and
  `scripts/hooks/pre-commit.sh`, and renamed `tmp` to `hook_stage` in
  `scripts/hooks/stubs.sh`; added `toNum-from == 200`/`201` and
  kind-mismatch cases to `TestSpecTraceIDsPrefixed`; added an idempotent
  `cleanup()` function and `INT`/`TERM`/`HUP` traps to
  `scripts/hooks/pre-commit.sh`, `scripts/hooks/stubs.sh`,
  `scripts/gate.sh`, `scripts/ci-check.sh`, and `scripts/heavy-repro.sh`;
  and replaced `assertNoHeavyDiffDirs` with shared `assertNoGlobMatches` and
  `signalExitCases`.
- Lesson: whenever one script needs a signal trap or safe variable name,
  sweep every sibling script in `scripts/` and `scripts/hooks/` in the same
  edit; never use generic `tmp` or shadow `TMP` on Windows; test exact
  off-by-one and kind-mismatch limits; and merge overlapping test helpers
  instead of adding a second copy.
- Test: `TestSpecTraceIDsPrefixed` (`internal/gate/spec_trace_test.go`),
  `TestHookAndPinScriptsSignalCleanup`
  (`internal/gate/commitmsg_hook_test.go`), and
  `TestHeavyReproSignalCleanup` (`internal/gate/heavy_scan_extra_test.go`).
- Repeated: `L-027` (sibling scripts missed in an earlier sweep), `L-085`
  (untested boundary paths), `L-087` (shadowing `TMP` and missing exact
  boundary tests), and `L-088` (missing `INT`/`TERM`/`HUP` traps on scripts
  that create temp files).
- Escalated: per `L-010`, every script in `scripts/` and `scripts/hooks/`
  that creates temp files must trap `INT`/`TERM`/`HUP` beside `EXIT` and
  avoid generic `tmp` or shadowing `TMP`, every range-cap rule must test its
  exact limit and one past it, and signal-cleanup tests must share
  `assertNoGlobMatches` and `signalExitCases`, pinned by
  `TestSpecTraceIDsPrefixed`, `TestHookAndPinScriptsSignalCleanup`, and
  `TestHeavyReproSignalCleanup`.

## L-090: Keep hook mutation maps, atomic staging, spec tags, and test helpers in sync

- Date: 2026-12-18.
- Symptom: round 23 found `scripts/hookmut.map` pre-commit matching missed
  `TestHookAndPinScriptsSignalCleanup` and round 22 scripts lacked the
  uniform `cleaned=0` + `trap '' INT TERM HUP` + `trap 'exit 130/143/129'`
  cleanup pattern with zero mutable operators in `cleanup()` (`F171`);
  `TestHeavyReproSignalCleanup` and `specs/00-gates.md` §3.12 mis-tagged
  `scripts/heavy-repro.sh` under `REQ-00-153`/`TC-254` and named one work
  folder instead of `REQ-00-116`/`TC-175` and its four `.cache/repro-*`
  build files and cache folders (`F172`);
  `TestHookAndPinScriptsSignalCleanup` comment omitted 4 of its 8
  requirements and §4 `TC-` rows lacked its signal-cleanup entries (`F173`);
  `internal/gate/spec_sources.go` (`len(s.reqs) == 0` with `none` cell) and
  `internal/gate/spec_codemap.go` (tracked non-code path `README.md`) lacked
  branch tests (`F174`–`F175`); `scripts/coord-clone.sh` kept generic `tmp`
  and lacked `EXIT`/`INT`/`TERM`/`HUP` cleanup for `staged_bin`
  (`F176`–`F177`); `scripts/review-pack.sh` wrote directly into
  `.cache/review-pack-<tree8>` without atomic staging, up-front tier-file
  checks, or `EXIT`/`INT`/`TERM`/`HUP` cleanup (`F178`); and
  `TestHeavyReproSignalCleanup` and `TestDocsToolsSignalCleanup` duplicated
  `fakeSleepBin`, while `checkHookMutSignal` and
  `TestTier2SignalStopsHeartbeatAndCleansWork` inlined `filepath.Glob` and
  signal tables instead of reusing `assertNoGlobMatches` and
  `signalExitCases` (`F179`–`F180`).
- Cause: adding a hook signal test without updating `scripts/hookmut.map` let
  `cleanup()` mutants survive; spec tags and prose were copied from a nearby
  script instead of checked against `specs/00-gates.md` and
  `scripts/heavy-repro.sh`; two row-fault branches stayed uncovered;
  `scripts/coord-clone.sh` and `scripts/review-pack.sh` were missed in the
  round 22 sweep; and new signal tests copied helper code instead of sharing
  one helper.
- Fix: updated `scripts/hookmut.map` to run
  `TestHookAndPinScriptsSignalCleanup` and standardized round 22 scripts on
  `cleaned=0` + `trap '' INT TERM HUP` + `trap 'exit 130/143/129'` with zero
  mutable operators in `cleanup()`; re-tagged `TestHeavyReproSignalCleanup`
  and `specs/00-gates.md` §3.12 to `REQ-00-116`/`TC-175` with the four
  `.cache/repro-*` build files and cache folders; completed all 8 requirement
  tags on `TestHookAndPinScriptsSignalCleanup` and its §4 `TC-` rows; added
  the missing branch cases to `TestSpecSourcesRowFaults` and
  `TestCodeMapRowFaults`; renamed `tmp` and added `EXIT`/`INT`/`TERM`/`HUP`
  `staged_bin` cleanup in `scripts/coord-clone.sh`
  (`TestCoordCloneSignalCleanup`); switched `scripts/review-pack.sh` to
  atomic staging, up-front tier-file checks, and `EXIT`/`INT`/`TERM`/`HUP`
  cleanup (`TestReviewPackPartialFailureAndSignalCleanup`); and deduplicated
  `fakeSleepBin`, `assertNoGlobMatches`, and `signalExitCases` across
  `TestHeavyReproSignalCleanup`, `TestDocsToolsSignalCleanup`,
  `checkHookMutSignal`, and `TestTier2SignalStopsHeartbeatAndCleansWork`.
- Lesson: update `scripts/hookmut.map` whenever a hook test is added and keep
  `cleanup()` free of mutable operators; verify every `REQ-`/`TC-` tag and
  spec claim against the real script; sweep every script in `scripts/` for
  atomic staging, safe variable names, and `EXIT`/`INT`/`TERM`/`HUP` traps;
  cover every guard branch; and reuse shared test helpers instead of copying
  them.
- Test: `TestHookAndPinScriptsSignalCleanup`
  (`internal/gate/commitmsg_hook_test.go`), `TestHeavyReproSignalCleanup`
  (`internal/gate/heavy_scan_extra_test.go`), `TestSpecSourcesRowFaults`
  (`internal/gate/spec_sources_test.go`), `TestCodeMapRowFaults`
  (`internal/gate/spec_codemap_test.go`), `TestDocsToolsSignalCleanup`
  (`internal/gate/docs_tools_test.go`),
  `TestTier2SignalStopsHeartbeatAndCleansWork`
  (`internal/gate/tier2_run_test.go`), `TestCoordCloneSignalCleanup`
  (`internal/gate/coord_clone_test.go`), and
  `TestReviewPackPartialFailureAndSignalCleanup`
  (`internal/gate/review_pack_test.go`).
- Repeated: `L-027` (stale spec text and missed sibling scripts), `L-085`
  (untested guard branches), `L-086` (missing atomic staging and signal
  traps), `L-087` (spec drift and duplicated signal helpers), and `L-089`
  (generic `tmp`, missing `INT`/`TERM`/`HUP` cleanup, and overlapping
  helpers).
- Escalated: per `L-010`, every hook test change must update
  `scripts/hookmut.map` and use the uniform `cleaned=0` +
  `trap '' INT TERM HUP` + `trap 'exit 130/143/129'` cleanup pattern, every
  script in `scripts/` that writes shared-cache output must stage atomically
  and trap `EXIT`/`INT`/`TERM`/`HUP`, every `REQ-`/`TC-` tag must match
  `specs/00-gates.md`, and signal tests must share `fakeSleepBin`,
  `assertNoGlobMatches`, and `signalExitCases`, pinned by
  `TestHookAndPinScriptsSignalCleanup`, `TestHeavyReproSignalCleanup`,
  `TestSpecSourcesRowFaults`, `TestCodeMapRowFaults`,
  `TestCoordCloneSignalCleanup`,
  `TestReviewPackPartialFailureAndSignalCleanup`,
  `TestDocsToolsSignalCleanup`, and
  `TestTier2SignalStopsHeartbeatAndCleansWork`.

## L-091: Wire full-tree checks to runIdx, publish packs with mv -T, and track every build dependency with per-PID staging

- Date: 2026-12-18.
- Symptom: round 24 found four gaps: `internal/gate/checks.go:82` passed `idx`
  instead of `runIdx` to `CheckMarkdownDuplicates`, bypassing CI and full-tree
  checks when `idx.Entries` is empty (`F181`); `scripts/review-pack.sh` used
  `[ -d "$out" ]` and `mv "$stage" "$out"` without `-T`, risking silent
  nesting on concurrent races and missing existing non-directory files or
  symlinks (`F182`); `scripts/coord-clone.sh` used a fixed `lm-coord-new$exe`
  path in shared `.cache/bin/` instead of per-PID `lm-coord-new.$$$exe`
  (`F183`); and `scripts/coord-clone.sh` (`board_stale` and `check_committed`)
  omitted `internal/gate` after `cmd/lm-coord/proof.go` imported it (`F184`).
- Cause: `CheckMarkdownDuplicates` was wired to the staged index `idx` instead
  of the active mode index `runIdx`; atomic staging in `scripts/review-pack.sh`
  skipped `-T` and non-directory checks; `scripts/coord-clone.sh` kept a fixed
  staging filename instead of a per-PID suffix; and adding a new local package
  import in `cmd/lm-coord/proof.go` did not update the build-dependency lists
  in `scripts/coord-clone.sh`.
- Fix: switched `internal/gate/checks.go:82` to pass `runIdx` to
  `CheckMarkdownDuplicates`; updated `scripts/review-pack.sh` to check
  `[ -e "$out" ] || [ -L "$out" ]` and publish with `mv -T "$stage" "$out"`;
  switched `scripts/coord-clone.sh` to per-PID `lm-coord-new.$$$exe` staging;
  and added `internal/gate` to both `board_stale` and `check_committed` in
  `scripts/coord-clone.sh`.
- Lesson: pass `runIdx` to every gate check that runs in staged, CI, and
  full-tree modes; guard atomic directory publishes with
  `[ -e "$out" ] || [ -L "$out" ]` and `mv -T`; give every shared-cache staging
  file a `$$` per-PID suffix; and update every build wrapper's staleness and
  clean-tree checks whenever a command imports a new local package.
- Test: `TestMarkdownDuplicatesCIAndFull` (`internal/gate/md_dup_test.go`),
  `TestReviewPackPartialFailureAndSignalCleanup`
  (`internal/gate/review_pack_test.go`), `TestReviewPackRefusesExistingFile`
  (`internal/gate/review_pack_test.go`), `TestReviewPackRefusesDanglingLink`
  (`internal/gate/review_pack_test.go`), `TestReviewPackConcurrentCreateRace`
  (`internal/gate/review_pack_test.go`), `TestCoordCloneSignalCleanup`
  (`internal/gate/coord_clone_test.go`), `TestCoordCloneBuildMode`
  (`internal/gate/coord_build_test.go`), and `TestCoordCloneBuildDirty`
  (`internal/gate/coord_build_test.go`).
- Repeated: `L-027` (build dependency list missed after a code change),
  `L-086` (fixed shared-cache staging filename without `$$`), `L-088`
  (untested `CheckMarkdownDuplicates` mode wiring), and `L-090` (atomic
  staging and `scripts/coord-clone.sh` cleanup gaps).
- Escalated: per `L-010`, every full-tree/CI gate check in
  `internal/gate/checks.go` must receive `runIdx`, every atomic directory
  publish in `scripts/` must guard with `[ -e "$out" ] || [ -L "$out" ]` and
  use `mv -T`, every shared-cache staging file must include `$$`, and every
  local package imported by `cmd/lm-coord/` must be tracked in `board_stale`
  and `check_committed` in `scripts/coord-clone.sh`, pinned by
  `TestMarkdownDuplicatesCIAndFull`,
  `TestReviewPackPartialFailureAndSignalCleanup`,
  `TestReviewPackRefusesExistingFile`, `TestReviewPackRefusesDanglingLink`,
  `TestReviewPackConcurrentCreateRace`, `TestCoordCloneSignalCleanup`,
  `TestCoordCloneBuildMode`, and `TestCoordCloneBuildDirty`.

## L-092: Keep staleness inputs, symlink/pin refusal tests, and spec citations in lockstep

- Date: 2026-12-18.
- Symptom: round 25 found four gaps (`F185`–`F188`): `board_stale()` in
  `scripts/coord-clone.sh` omitted `go.mod` and `go.sum` while
  `check_committed()` and `specs/00-gates.md` §3.14/`TC-239` watched all five
  build inputs (`F185`); `specs/00-gates.md` (§3.2, `CODE-00-226`, `TC-181`)
  and `L-091` omitted `TestReviewPackRefusesExistingFile` and
  `TestReviewPackConcurrentCreateRace` and lacked a dangling-link test for
  `[ -L "$out" ]` in `scripts/review-pack.sh` (`F186`);
  `scripts/hooks/pre-commit.sh` pin-mismatch and timeout paths lacked tests
  under `^TestPreCommit` (`F187`); and `scripts/hooks/pre-push.sh`
  pin-mismatch, `run_limited` timeout, and post-Tier-2 checkout/HEAD checks
  lacked tests under `^TestPrePush` (`F188`).
- Cause: `board_stale()` drifted from `check_committed()` and dropped
  `go.mod`/`go.sum`; round 24 added refusal tests in
  `internal/gate/review_pack_test.go` without testing dangling links or naming
  every test in `specs/00-gates.md` and `L-091`; and refusal, timeout, and
  post-Tier-2 checkout/HEAD branches in both Git hooks lacked tests matching
  the `scripts/hookmut.map` prefixes (`^TestPreCommit`, `^TestPrePush`).
- Fix: added `go.mod` and `go.sum` checks to `board_stale()` in
  `scripts/coord-clone.sh` and covered both in `TestCoordCloneBuildMode`
  (`internal/gate/coord_build_test.go`); added
  `TestReviewPackRefusesDanglingLink` (`internal/gate/review_pack_test.go`)
  and listed all five exact `review-pack.sh` test names in `specs/00-gates.md`
  (§3.2, `CODE-00-226`, `TC-181`) plus the four `F182` regression tests in
  `L-091`; added `TestPreCommitPinAndTimeoutRefusals`
  (`internal/gate/hook_test.go`) for `scripts/hooks/pre-commit.sh`; and added
  `TestPrePushRefusalsAndTimeouts` (`internal/gate/prepush_tier2_test.go`) for
  `scripts/hooks/pre-push.sh`.
- Lesson: keep `board_stale()` and `check_committed()` watching the exact same
  build-input list (including `go.mod` and `go.sum`); test every refusal path
  (dangling symlinks, pin mismatches, timeouts, and post-Tier-2 checkout/HEAD
  checks) under the exact hook test prefix (`^TestPreCommit`, `^TestPrePush`);
  and cite every exact test name verbatim in both `specs/00-gates.md` and
  `docs/lessons.md`.
- Test: `TestCoordCloneBuildMode` (`internal/gate/coord_build_test.go`),
  `TestReviewPackRefusesExistingFile` (`internal/gate/review_pack_test.go`),
  `TestReviewPackRefusesDanglingLink` (`internal/gate/review_pack_test.go`),
  `TestReviewPackConcurrentCreateRace` (`internal/gate/review_pack_test.go`),
  `TestPreCommitPinAndTimeoutRefusals` (`internal/gate/hook_test.go`), and
  `TestPrePushRefusalsAndTimeouts` (`internal/gate/prepush_tier2_test.go`).
- Repeated: `L-027` (stale spec citations and sibling check lists drifting),
  `L-076` (hook refusal/timeout paths missing tests under `scripts/hookmut.map`
  filters), `L-085` (untested refusal and error branches), and `L-091`
  (`scripts/coord-clone.sh` build-input checks and `scripts/review-pack.sh`
  refusal coverage).
- Escalated: per `L-010`, `board_stale()` and `check_committed()` in
  `scripts/coord-clone.sh` must watch the same full build-input list
  (including `go.mod` and `go.sum`), every `[ -L ... ]` guard must ship a
  dangling-link test, every pin-mismatch, timeout, and post-Tier-2
  checkout/HEAD guard in `scripts/hooks/pre-commit.sh` and
  `scripts/hooks/pre-push.sh` must be tested under `^TestPreCommit` and
  `^TestPrePush`, and every regression test name must be listed verbatim in
  `specs/00-gates.md` and `docs/lessons.md`, pinned by
  `TestCoordCloneBuildMode` (`internal/gate/coord_build_test.go`),
  `TestReviewPackRefusesExistingFile` (`internal/gate/review_pack_test.go`),
  `TestReviewPackRefusesDanglingLink` (`internal/gate/review_pack_test.go`),
  `TestReviewPackConcurrentCreateRace` (`internal/gate/review_pack_test.go`),
  `TestPreCommitPinAndTimeoutRefusals` (`internal/gate/hook_test.go`), and
  `TestPrePushRefusalsAndTimeouts` (`internal/gate/prepush_tier2_test.go`).

## L-093: Reuse new test helpers in sibling tests and kill every hook-mutation operator

- Date: 2026-12-18.
- Symptom: round 26 found four gaps (`F189`–`F192`):
  `TestPrePushWatchNotPinned` (`internal/gate/prepush_tier2_test.go`)
  duplicated `corruptPin` and `assertPrePushFail`
  (`internal/gate/prepush_tier2_test.go`), `TestPrePushTier2BadOuterSeconds`
  (`internal/gate/prepush_tier2_test.go`) duplicated `assertPrePushFail`, and
  `TestCommitMsgHookTimeout` (`internal/gate/freeze_hook_test.go`),
  `TestPreCommitPinAndTimeoutRefusals` (`internal/gate/hook_test.go`), and
  `TestPrePushRefusalsAndTimeouts` (`internal/gate/prepush_tier2_test.go`)
  repeated the same fake GNU `timeout` stub (`F189`);
  `scripts/hooks/pre-commit.sh` exit-0 and non-timeout exit-code propagation
  (lines 82-87) lacked tests under `^TestPreCommit` (`F190`);
  `scripts/tier2.sh:11` WSL env refusal (`WSL_DISTRO_NAME`, `WSL_INTEROP`)
  lacked tests under `^TestTier2` (`F191`); and `scripts/tier2.sh:24`
  empty-stdout `realpath` handling plus `scripts/tier2.sh:171` `STAMP_OUT=x`
  `"below the floor"` checks left surviving `||`/`&&` mutants (`F192`).
- Cause: new test helpers were added without sweeping sibling tests in the
  same file; hook and Tier-2 test suites omitted happy-path exit propagation
  and WSL refusal checks under `scripts/hookmut.map` prefixes
  (`^TestPreCommit`, `^TestTier2`); and compound `||`/`&&` guards only
  exercised one side of each boolean operator.
- Fix: refactored `TestPrePushWatchNotPinned` to call `corruptPin` and
  `assertPrePushFail` (`internal/gate/prepush_tier2_test.go`), refactored
  `TestPrePushTier2BadOuterSeconds` to call `assertPrePushFail`
  (`internal/gate/prepush_tier2_test.go`), and shared `fakeGNUTimeout`
  (`internal/gate/freeze_hook_test.go`) across `TestCommitMsgHookTimeout`
  (`internal/gate/freeze_hook_test.go`), `TestPreCommitPinAndTimeoutRefusals`
  (`internal/gate/hook_test.go`), and `TestPrePushRefusalsAndTimeouts`
  (`internal/gate/prepush_tier2_test.go`); added
  `TestPreCommitPassAndExitCode` (`internal/gate/hook_test.go`) for
  `scripts/hooks/pre-commit.sh` lines 82-87; added `TestTier2RefusesWSL`
  (`internal/gate/tier2_stamp_flow_test.go`) for `scripts/tier2.sh:11`; and
  strengthened `TestTier2CacheRealPathFailure`
  (`internal/gate/tier2_run_test.go`) and `TestTier2StampSkipsAndWrites`
  (`internal/gate/tier2_tree_test.go`) to kill the `||`/`&&` mutants at
  `scripts/tier2.sh:24` and `scripts/tier2.sh:171`.
- Lesson: when adding a shared test helper, refactor sibling tests in the
  same change so copies never linger; test every exit-code, WSL refusal, and
  compound `||`/`&&` branch under its `scripts/hookmut.map` prefix
  (`^TestPreCommit`, `^TestTier2`) so no hook mutant survives.
- Test: `TestPrePushWatchNotPinned` (`internal/gate/prepush_tier2_test.go`),
  `TestPrePushTier2BadOuterSeconds` (`internal/gate/prepush_tier2_test.go`),
  `TestCommitMsgHookTimeout` (`internal/gate/freeze_hook_test.go`),
  `TestPreCommitPinAndTimeoutRefusals` (`internal/gate/hook_test.go`),
  `TestPrePushRefusalsAndTimeouts` (`internal/gate/prepush_tier2_test.go`),
  `TestPreCommitPassAndExitCode` (`internal/gate/hook_test.go`),
  `TestTier2RefusesWSL` (`internal/gate/tier2_stamp_flow_test.go`),
  `TestTier2CacheRealPathFailure` (`internal/gate/tier2_run_test.go`), and
  `TestTier2StampSkipsAndWrites` (`internal/gate/tier2_tree_test.go`).
- Repeated: `L-076` (hook paths missing tests under `scripts/hookmut.map`
  filters), `L-085` (untested refusal and error branches), and `L-092`
  (missing hook tests under `^TestPreCommit` and `^TestPrePush`).
- Escalated: per `L-010`, adding a test helper must include a sibling-test
  reuse pass, and every exit-code, WSL refusal, and compound `||`/`&&` guard
  in `scripts/hooks/pre-commit.sh` and `scripts/tier2.sh` must be covered
  under `^TestPreCommit` and `^TestTier2`, pinned by
  `TestPrePushWatchNotPinned` (`internal/gate/prepush_tier2_test.go`),
  `TestPrePushTier2BadOuterSeconds` (`internal/gate/prepush_tier2_test.go`),
  `TestCommitMsgHookTimeout` (`internal/gate/freeze_hook_test.go`),
  `TestPreCommitPinAndTimeoutRefusals` (`internal/gate/hook_test.go`),
  `TestPrePushRefusalsAndTimeouts` (`internal/gate/prepush_tier2_test.go`),
  `TestPreCommitPassAndExitCode` (`internal/gate/hook_test.go`),
  `TestTier2RefusesWSL` (`internal/gate/tier2_stamp_flow_test.go`),
  `TestTier2CacheRealPathFailure` (`internal/gate/tier2_run_test.go`), and
  `TestTier2StampSkipsAndWrites` (`internal/gate/tier2_tree_test.go`).

## L-094: Check every helper path and caller name in lesson entries against the code

- Date: 2026-12-18.
- Symptom: round 27 found `L-093` (`docs/lessons.md`) conflating the callers
  and file locations of `corruptPin`, `assertPrePushFail`, and
  `fakeGNUTimeout` (`F193`, `consistency-review` and `tech-debt-review`).
- Cause: two separate test-helper cleanups in round 26 were merged into one
  sentence in `L-093` without checking each helper's exact file and callers.
- Fix: split `L-093` so `TestPrePushWatchNotPinned` calls `corruptPin` and
  `assertPrePushFail` (`internal/gate/prepush_tier2_test.go`),
  `TestPrePushTier2BadOuterSeconds` calls `assertPrePushFail`
  (`internal/gate/prepush_tier2_test.go`), and `fakeGNUTimeout`
  (`internal/gate/freeze_hook_test.go`) lists its three callers
  `TestCommitMsgHookTimeout` (`internal/gate/freeze_hook_test.go`),
  `TestPreCommitPinAndTimeoutRefusals` (`internal/gate/hook_test.go`), and
  `TestPrePushRefusalsAndTimeouts` (`internal/gate/prepush_tier2_test.go`).
- Lesson: verify every helper name, defining file, and calling test in
  `docs/lessons.md` directly against the changed files before freezing a tree.
- Test: `TestPrePushWatchNotPinned` (`internal/gate/prepush_tier2_test.go`),
  `TestPrePushTier2BadOuterSeconds` (`internal/gate/prepush_tier2_test.go`),
  `TestCommitMsgHookTimeout` (`internal/gate/freeze_hook_test.go`),
  `TestPreCommitPinAndTimeoutRefusals` (`internal/gate/hook_test.go`), and
  `TestPrePushRefusalsAndTimeouts` (`internal/gate/prepush_tier2_test.go`).
- Repeated: `L-027` (stale or inaccurate doc reference) and `L-092`
  (imprecise test citations in `docs/lessons.md`).
- Escalated: per `L-010`, every new `docs/lessons.md` entry must name each
  helper's exact defining file and exact calling test functions, pinned by
  `TestPrePushWatchNotPinned` (`internal/gate/prepush_tier2_test.go`),
  `TestPrePushTier2BadOuterSeconds` (`internal/gate/prepush_tier2_test.go`),
  `TestCommitMsgHookTimeout` (`internal/gate/freeze_hook_test.go`),
  `TestPreCommitPinAndTimeoutRefusals` (`internal/gate/hook_test.go`), and
  `TestPrePushRefusalsAndTimeouts` (`internal/gate/prepush_tier2_test.go`).

## L-095: Test every guard disjunct, self-cited trace row, and Entries spec-path fallback

- Date: 2026-12-18.
- Symptom: round 28 found three untested branches (`F194`–`F196`):
  `internal/gate/docs_run.go:138` (`docsSafe`) only had tests for
  `r.Sensitive`, leaving the `secretText(s)` branch untested when
  `r.Sensitive` is `nil` (`F194`); `internal/gate/spec_trace.go:130`
  (`uncitedTests`) skipped uncited `TC-` rows naming `REQ-`, while existing
  fixtures only used `TC-` rows already cited in §8 (`F195`); and
  `internal/gate/skill_scope.go:267` (`specReadPaths`) left its `idx.Entries`
  spec-path loop and empty known-change `[]string{}` return untested
  (`F196`).
- Cause: tests only drove the non-`nil` `r.Sensitive` side of `docsSafe`,
  trace fixtures always cited every `TC-` row in §8 instead of using a
  self-cited row naming `REQ-`, and spec-depth tests never hit the
  `idx.Entries` fallback loop or the empty known-change return.
- Fix: added a `nil`-`Sensitive` `secretText` case in
  `TestDocsOutputRedacted` (`internal/gate/checks_docs_test.go`) for `F194`;
  added `TestSpecTraceSelfCitedTC` (`internal/gate/spec_trace_test.go`) for
  `F195`; and added both the `idx.Entries` spec-path loop case and the empty
  known-change `[]string{}` case to `TestNeededPathsSpecDepth`
  (`internal/gate/skill_paths_test.go`) for `F196`.
- Lesson: test each side of a compound guard on its own (including when the
  first check is `nil`), include trace fixtures with uncited `TC-` rows
  naming `REQ-`, and cover fallback loops (`idx.Entries`) plus empty-slice
  (`[]string{}`) returns in path resolvers.
- Test: `TestDocsOutputRedacted` (`internal/gate/checks_docs_test.go`),
  `TestSpecTraceSelfCitedTC` (`internal/gate/spec_trace_test.go`), and
  `TestNeededPathsSpecDepth` (`internal/gate/skill_paths_test.go`).
- Repeated: `L-085` (untested refusal and error branches) and `L-093`
  (compound guards exercised on only one side).
- Escalated: per `L-010`, every compound safety guard (including `docsSafe`
  when `r.Sensitive` is `nil`), every uncited `TC-` trace row naming `REQ-`
  (`uncitedTests`), and every fallback loop and empty-slice return in
  `specReadPaths` (`idx.Entries` and `[]string{}`) must carry a direct unit
  test, pinned by `TestDocsOutputRedacted`
  (`internal/gate/checks_docs_test.go`), `TestSpecTraceSelfCitedTC`
  (`internal/gate/spec_trace_test.go`), and `TestNeededPathsSpecDepth`
  (`internal/gate/skill_paths_test.go`).

## L-096: Filter equivalent and OS-unreachable shell mutants and close Tier 2/watchdog test gaps

- Date: 2026-12-18.
- Symptom: round 29 found two gaps (`F197`–`F198`). First,
  `TestTier2SignalStopsHeartbeatAndCleansWork`
  (`internal/gate/tier2_run_test.go`) did not verify that `$SHARDS` stopped
  on `INT`/`TERM`/`HUP`, and `^TestTier2` never reached `scripts/tier2.sh`
  `gotest` failure or empty `go tool cover` output (`F197`). Second,
  `scripts/heavy-hookmut.sh` emitted equivalent `|| true`/`|| :` guards,
  inline `|| exit 0|1` exit-flips, and Linux-unreachable `cygpath` mutants,
  while `scripts/watch-run.sh` lacked a Linux non-`own_group` test, stderr
  self-feed check, and `stopping=1` signal test (`F198`).
- Cause: the signal test only checked heartbeat and cleanup, leaving child
  `$SHARD_PID` termination unverified, and `^TestTier2` missed error exits in
  `scripts/tier2.sh`. In addition, the shell mutation tool changed harmless
  fallback guards (equivalent mutants, like changing a backup latch that has
  the same result) and Windows-only `cygpath` lines unreachable on Linux,
  while watchdog tests omitted non-`own_group`, stderr, and `stopping=1`
  signal paths.
- Fix: updated `TestTier2SignalStopsHeartbeatAndCleansWork`
  (`internal/gate/tier2_run_test.go`) to check `$SHARD_PID` stopped, and
  added `TestTier2GotestEmptyCoverAndStampFail`
  (`internal/gate/tier2_stamp_flow_test.go`) for `F197`. Added
  equivalent/OS-unreachable filtering in `scripts/heavy-hookmut.sh`,
  `TestHookMutSkipsEquivalentMutants`
  (`internal/gate/heavy_scan_extra_test.go`), a stderr check in
  `TestWatchRunRefusesSelfFeedAndClosedInput`
  (`internal/gate/watch_run_test.go`), plus `TestWatchRunNoSetsidFallback`
  (`internal/gate/watch_extend_test.go`) and
  `TestWatchRunSignalDuringGiveUp` (`internal/gate/watch_extend_test.go`)
  for `F198`.
- Lesson: test every child-process stop, error exit, stderr check, and
  signal guard directly, and skip equivalent or OS-unreachable mutants so
  test noise does not hide real gaps. For example, changing a Windows-only
  `cygpath` check during a Linux test run is like testing a snowplow in
  summer: it can never trigger there.
- Test: `TestTier2SignalStopsHeartbeatAndCleansWork`
  (`internal/gate/tier2_run_test.go`),
  `TestTier2GotestEmptyCoverAndStampFail`
  (`internal/gate/tier2_stamp_flow_test.go`),
  `TestHookMutSkipsEquivalentMutants`
  (`internal/gate/heavy_scan_extra_test.go`),
  `TestWatchRunRefusesSelfFeedAndClosedInput`
  (`internal/gate/watch_run_test.go`), `TestWatchRunNoSetsidFallback`
  (`internal/gate/watch_extend_test.go`), and
  `TestWatchRunSignalDuringGiveUp` (`internal/gate/watch_extend_test.go`).
- Repeated: `L-085` (untested refusal and error branches).
- Escalated: per `L-010`, every Tier 2 stop/error path (`$SHARD_PID` on
  `INT`/`TERM`/`HUP`, `gotest` failure, empty `go tool cover`), every
  `scripts/heavy-hookmut.sh` equivalent/OS-unreachable mutant filter, and
  every `scripts/watch-run.sh` fallback/stderr/`stopping=1` branch must have
  a direct test, pinned by `TestTier2SignalStopsHeartbeatAndCleansWork`
  (`internal/gate/tier2_run_test.go`),
  `TestTier2GotestEmptyCoverAndStampFail`
  (`internal/gate/tier2_stamp_flow_test.go`),
  `TestHookMutSkipsEquivalentMutants`
  (`internal/gate/heavy_scan_extra_test.go`),
  `TestWatchRunRefusesSelfFeedAndClosedInput`
  (`internal/gate/watch_run_test.go`), `TestWatchRunNoSetsidFallback`
  (`internal/gate/watch_extend_test.go`), and
  `TestWatchRunSignalDuringGiveUp` (`internal/gate/watch_extend_test.go`).

## L-097: Use #!/bin/bash on PATH test stand-ins and kill Tier 2/watchdog cleanup mutants

- Date: 2026-12-18.
- Symptom: round 30 found three gaps (`F199`–`F201`). First,
  `scripts/watch-run.sh` left surviving mutants on lines 142, 147, 169,
  211, 260, and 327 under `^TestWatchRun` (`F199`). Second,
  `scripts/tier2.sh:74` `[ -n "$TSTAGE" ]` cleanup guard was never
  exercised non-empty under `^TestTier2` (`F200`). Third, `fakePinGit` and
  `fakeSleepBinBody` (`internal/gate/commitmsg_hook_test.go`),
  `fakeGhSyncScript` and `goStub` (`internal/gate/review_sync_test.go`),
  and `testReviewPackFailingGo` and `TestReviewPackConcurrentCreateRace`
  (`internal/gate/review_pack_test.go`) used `#!/usr/bin/env bash` on
  `PATH` test stand-ins (`F201`).
- Cause: `scripts/watch-run.sh` held dead compound guards at lines 142,
  211, and 260 alongside untested freeze-tree growth, self-PID guard, and
  early-orphan poll paths. In `scripts/tier2.sh`, tests never interrupted
  a run while `$TSTAGE` was non-empty. The test stand-ins repeated `L-053`
  by looking up `bash` on a custom `PATH` via `#!/usr/bin/env bash`.
- Fix: converted dead compound guards at lines 142, 211, and 260 in
  `scripts/watch-run.sh` to nested or plain `if` checks and added
  `TestWatchRunFreezeTreeGrowthAndSelfGuard` and
  `TestWatchRunPoll1RecordsEarlyOrphan` in
  `internal/gate/watch_extend_test.go` (`F199`). Added
  `TestTier2TimesStageSignalCleanup` in
  `internal/gate/tier2_stamp_flow_test.go` (`F200`). Switched all listed
  `PATH` test stand-ins in `internal/gate/commitmsg_hook_test.go`,
  `internal/gate/review_sync_test.go`, and
  `internal/gate/review_pack_test.go` from `#!/usr/bin/env bash` to
  `#!/bin/bash` (`F201`).
- Lesson: always start `PATH` test stand-ins with `#!/bin/bash`, test
  cleanup guards while temp stage files exist, and split or test every
  branch of a compound shell guard. For example, using
  `#!/usr/bin/env bash` in a fake `PATH` test is like asking a borrowed
  directory for directions to itself: it fails when `PATH` is narrowed.
- Test: `TestWatchRunFreezeTreeGrowthAndSelfGuard` and
  `TestWatchRunPoll1RecordsEarlyOrphan`
  (`internal/gate/watch_extend_test.go`),
  `TestTier2TimesStageSignalCleanup`
  (`internal/gate/tier2_stamp_flow_test.go`),
  `TestHookAndPinScriptsSignalCleanup`
  (`internal/gate/commitmsg_hook_test.go`, `commit-msg` subtest),
  `TestReviewSyncSignalCleanup` (`internal/gate/review_sync_test.go`),
  and `TestReviewPackPartialFailureAndSignalCleanup` and
  `TestReviewPackConcurrentCreateRace`
  (`internal/gate/review_pack_test.go`).
- Repeated: `L-053` (`#!/usr/bin/env bash` on `PATH` stand-ins) and
  `L-085` (untested cleanup and branch guards).
- Escalated: per `L-010`, every `PATH` test stand-in must use
  `#!/bin/bash`, and every watchdog/Tier 2 cleanup and guard branch must
  carry a direct unit test, pinned by
  `TestWatchRunFreezeTreeGrowthAndSelfGuard`,
  `TestWatchRunPoll1RecordsEarlyOrphan`,
  `TestTier2TimesStageSignalCleanup`,
  `TestHookAndPinScriptsSignalCleanup` (`commit-msg` subtest),
  `TestReviewSyncSignalCleanup`,
  `TestReviewPackPartialFailureAndSignalCleanup`, and
  `TestReviewPackConcurrentCreateRace`.

## L-098: Verify stuck-copier kill before closing the pipe and check every lesson test name

- Date: 2026-12-18.
- Symptom: round 31 found two gaps (`F202`–`F203`). First,
  `TestWatchRunStuckReaderKeepsLimits` (`internal/gate/watch_run_test.go`)
  killed the sleeping pipe reader before checking whether
  `scripts/watch-run.sh` `finish_copier` (`scripts/watch-run.sh:210`)
  killed the stuck `tail` copier (`F202`). Second, `L-097` in
  `docs/lessons.md` cited nonexistent `TestCommitMsgHookSignalCleanup` and
  omitted `TestReviewPackPartialFailureAndSignalCleanup` (`F203`).
- Cause: closing the sleeping reader early hid whether `finish_copier`
  actually stopped the stuck `tail` copier PID on its own. For `L-097`,
  the lesson recorded a guessed test name without checking the exact
  top-level `Test...` identifier in the source file.
- Fix: added a `bin/tail` (`#!/bin/bash`) PID check in
  `TestWatchRunStuckReaderKeepsLimits` (`internal/gate/watch_run_test.go`)
  asserting `! kill -0 "$tp"` before killing the reader (`124 0`) (`F202`).
  In `L-097`, replaced `TestCommitMsgHookSignalCleanup` with
  `TestHookAndPinScriptsSignalCleanup`
  (`internal/gate/commitmsg_hook_test.go`, `commit-msg` subtest) and added
  `TestReviewPackPartialFailureAndSignalCleanup`
  (`internal/gate/review_pack_test.go`) (`F203`).
- Lesson: verify a stuck helper process is dead before tearing down the
  pipe that holds it, and check every test name verbatim in its file
  before citing it in a lesson. For example, assuming a valve shut off
  only after you cut the pipe tells you nothing about the valve: you have
  to check while the pipe is still connected.
- Test: `TestWatchRunStuckReaderKeepsLimits`
  (`internal/gate/watch_run_test.go`) and
  `TestHookAndPinScriptsSignalCleanup`
  (`internal/gate/commitmsg_hook_test.go`).
- Repeated: `L-085` (untested failure path) and `L-094` (wrong test/caller
  name in lessons).
- Escalated: per `L-010`, every stuck-copier kill must be verified before
  closing its pipe, and every lesson test name must be verified verbatim
  in its file, pinned by `TestWatchRunStuckReaderKeepsLimits`
  (`internal/gate/watch_run_test.go`) and
  `TestHookAndPinScriptsSignalCleanup`
  (`internal/gate/commitmsg_hook_test.go`).

## L-099: Reuse gate helpers, test mixed-case branches, and pair spec prose

- Date: 2026-12-18.
- Symptom: round 32 canary reviews found missing branch tests for
  `scripts/review-pack.sh:74-82` (`jit-tests-review`), duplicate helpers
  including `watchRunSource`, inline repo reads/script paths, and duplicated
  predicates (`reuse-before-build`), plus missing §3.4/§3.12 design blocks
  and `REQ-00-141`..`163` BDD scenarios in `specs/00-gates.md`
  (`spec-depth-review`).
- Cause: fix commits added a mixed-case `SPECS/` branch and helper
  predicates (`review-pack.sh`, `workflows.go`, `workflow_rules.go`) while
  leaving single-line test wrappers and local file reads behind, and
  expanded §8 and TC tables ahead of §3.4, §3.12, and §6 prose.
- Fix: added `TestReviewPackMixedCaseSpecsManifest` and
  `TestReviewPackMissingExtractedSpecFails` in
  `internal/gate/review_pack_specs_test.go` (mapped as `CODE-00-354`);
  removed `watchRunSource` (`watch_extend_test.go`) and `readLive`
  (`counts_test.go`); reused `IsShell`, `compactYAML`, `isWorkflowPath`,
  `isHex64`, `repoScript`, and `readRepoFile` across `internal/gate`;
  added §3.4/§3.12 design blocks, `CODE-00-354`, and `BDD-54`..`BDD-66` in
  `specs/00-gates.md`; and updated `tree_of()` in `scripts/watch-run.sh`
  to exclude `self` (`$$`) children (`if ($2 != self)`) so
  `watch-run.sh` never stops its own `<(tree_of ...)` subshell on
  `SIGSTOP`.
- Lesson: reuse existing helpers instead of wrapping `readRepoFile` or
  joining `../..`, test mixed-case and missing-output shell branches with
  NTFS-safe fixtures, and pair every `REQ-00-*` row with §3 design detail
  and §6 BDD scenarios. For example, wrapping `readRepoFile` in a new
  one-line helper is like taping a second handle onto a hammer that already
  has one.
- Test: `TestReviewPackMixedCaseSpecsManifest`,
  `TestReviewPackMissingExtractedSpecFails`
  (`internal/gate/review_pack_specs_test.go`), and
  `TestWatchRunFreezeTreeGrowthAndSelfGuard`
  (`internal/gate/watch_extend_test.go`).
- Repeated: `L-085` (untested shell failure/branch paths) and `L-097`
  (missed helper reuse and sibling cleanup across files).
- Escalated: per `L-010`, every new `REQ-00-*` rule must ship with §3
  design blocks and §6 BDD scenarios, every mixed-case and missing-output
  shell branch must be tested with NTFS-safe fixtures, and every caller
  must reuse `IsShell`, `compactYAML`, `isWorkflowPath`, `isHex64`,
  `repoScript`, and `readRepoFile`, pinned by
  `TestReviewPackMixedCaseSpecsManifest`
  (`internal/gate/review_pack_specs_test.go`) and
  `TestReviewPackMissingExtractedSpecFails`
  (`internal/gate/review_pack_specs_test.go`).

## L-100: Keep helper literals single-source and pair every REQ with §3 depth

- Date: 2026-12-18.
- Symptom: round 33 canary reviews flagged variable name `tmp` in
  `writeAtomic` (`internal/gate/receipt.go:241`, `best-practices-review`),
  stale A1A9 unconditional skill wording in `specs/00-gates.md:988`
  (`documentation-review`), missing §3.4 design block for `REQ-00-148`
  (`spec-depth-review`), and duplicated 6-file repo setup between
  `reviewPackRepo` (`internal/gate/review_pack_test.go`) and
  `TestReviewPackMixedCaseSpecsManifest`
  (`internal/gate/review_pack_specs_test.go`, `tech-debt-review`).
- Cause: adding a new test file copied an existing setup helper rather than
  parameterizing `reviewPackRepoWithSpecs`, and earlier doc updates left
  one A1A9 sentence and `REQ-00-148` §3 prose unexpanded.
- Fix: renamed `tmp` to `stagePath` in `internal/gate/receipt.go`;
  parameterized `reviewPackRepoWithSpecs` using `stubGateMain` across
  `internal/gate/review_pack_test.go` and
  `internal/gate/review_pack_specs_test.go`; updated `specs/00-gates.md`
  lines 988-993 for the 6 builders, 14 canaries, and scoped reviewers;
  and added **Local workflow use (REQ-00-148)** plus Repair messages and
  examples in §3.4.
- Lesson: share setup fixtures across sibling test files instead of
  copying them, avoid generic `tmp` variable names, and check every
  `REQ-00-*` row has its own §3 design block. For example, keeping two
  copies of a test setup means fixing a stub bug twice instead of once.
- Test: `TestReviewPackMixedCaseSpecsManifest` and
  `TestReviewPackMissingExtractedSpecFails`
  (`internal/gate/review_pack_specs_test.go`).
- Repeated: `L-097` (generic variable naming and duplicated helper
  patterns) and `L-099` (missing §3 design block for an existing
  `REQ-00-*` row).
- Escalated: per `L-010`, sibling test files in package `gate` must share
  parameterized repo builders (`reviewPackRepoWithSpecs`) and keep `tmp`
  out of local variable names, pinned by
  `TestReviewPackMixedCaseSpecsManifest`
  (`internal/gate/review_pack_specs_test.go`).

## L-101: Sweep siblings for naming, shared helpers, live guards, and §3

- Date: 2026-12-18.
- Symptom: round 34 canary reviews flagged remaining `tmp` variables across
  `internal/coord/store.go`, `internal/gate/objects.go`,
  `internal/gate/tree.go`, `freeze_hook_test.go`,
  `gatesh_nocompile_test.go`, and `hook_bare_e2e_test.go`, inline
  `filepath.Abs` in `hook_bare_e2e_test.go`, `treeRE` duplicating
  `validToken` in `internal/coord`, duplicate `makeCloneLink` helpers
  alongside `makeDirLink` (`review_pack_test.go`, `cache_clone_*_test.go`,
  `cache_audit_test.go`), missing live sentinel survival check for `tree_of`
  `if ($2 != self)` (`scripts/watch-run.sh:108`), and missing
  §3.2/§3.4/§3.8/§3.12 design detail for `REQ-00-164`, `REQ-00-147`,
  `REQ-00-157`, and `REQ-00-151` in `specs/00-gates.md`.
- Cause: prior cleanups fixed one file at a time without sweeping sibling
  files for `tmp` names, duplicated link/hex/path helpers, or matching §3
  design blocks, and the `tree_of` self-guard lacked a live child check.
- Fix: renamed all remaining `tmp` variables to descriptive names (`stagePath`,
  `headIdx`, `fullIdx`, `blobIdx`, `scratchDir`, `cacheTmpDir`, `sandboxDir`),
  reused `repoScript` in `hook_bare_e2e_test.go`, consolidated `isHex64` in
  `internal/coord`, consolidated `makeDirLink` and removed
  `cache_clone_linux_test.go` / `cache_clone_windows_test.go` plus
  `CODE-00-070`/`072`, added a live `sleep 300` sentinel survival check under
  `wpid` in `TestWatchRunFreezeTreeGrowthAndSelfGuard`, and expanded
  §3.2/§3.4/§3.8/§3.12 plus `SRC-00-386` in `specs/00-gates.md`.
- Lesson: sweep the whole package for variable naming, shared helpers, and
  missing §3 prose in one pass, and verify process-tree guards against a live
  child sentinel instead of static matching alone. For example, checking only
  one door lock while leaving the side gate unlatched still lets the same
  problem walk back in.
- Test: `TestWatchRunFreezeTreeGrowthAndSelfGuard`,
  `TestPrePushFreezeTimeoutArgs`, `TestGateShRefusesTrackedCache`,
  `TestReviewPackRefusesDanglingLink`, `TestCacheDirCloneLink`, and
  `TestCacheCountsBuckOutAndNodeModules`.
- Repeated: `L-099` (missing §3 design detail for existing `REQ-00-*` rules
  and missed helper reuse) and `L-100` (remaining `tmp` local variable names
  and duplicated test helpers across sibling files).
- Escalated: per `L-010`, sweep every file in `internal/coord` and
  `internal/gate` for `tmp` variables and duplicate helpers (`makeDirLink`,
  `isHex64`, `repoScript`) before review, back shell process-tree guards
  with live sentinel checks, and pair every `REQ-00-*` rule with §3 design
  prose, pinned by `TestWatchRunFreezeTreeGrowthAndSelfGuard`,
  `TestPrePushFreezeTimeoutArgs`, `TestGateShRefusesTrackedCache`,
  `TestReviewPackRefusesDanglingLink`, `TestCacheDirCloneLink`, and
  `TestCacheCountsBuckOutAndNodeModules`.

## L-102: Quote exact gate messages, align protection rules, reuse readRepoFile, and fail closed

- Date: 2026-12-18.
- Symptom: round 35 canary reviews found four gaps: `specs/00-gates.md`
  paraphrased `SpecDepth` (`internal/gate/spec_depth.go`) and
  `checkDocsBinary` (`internal/gate/docs_tools.go`) error and Repair strings
  instead of quoting them word for word; `specs/00-gates.md` and
  `internal/coord/types.go` (`Protected`) blurred rulebook-protected rules
  with coordinator-protected (`internal/coord/`, `cmd/lm-coord/`)
  attribution; six `internal/gate/*_test.go` files (`heavy_e88_test.go`,
  `round4_test.go`, `checkout_test.go`, `freeze_more_test.go`,
  `lefthook2_test.go`, `lefthook_test.go`) still called
  `os.ReadFile(filepath.Join("..", "..", ...))` instead of `readRepoFile`;
  and the CI report fallback issue reopen in
  `.github/workflows/push-checks.yml` and `.github/workflows/heavy.yml` used
  `|| true` and `| head -1`, hiding failures instead of stopping on error.
- Cause: spec messages and protection labels drifted from the Go code,
  earlier helper sweeps missed six sibling `os.ReadFile(filepath.Join("..",
  "..", ...))` callers in `internal/gate/*_test.go`, and the workflow
  fallback steps ignored nonzero exit codes and truncated query output.
- Fix: quoted the exact `SpecDepth` (`internal/gate/spec_depth.go`) and
  `checkDocsBinary` (`internal/gate/docs_tools.go`) error and Repair strings
  in `specs/00-gates.md`; aligned rulebook-protected vs
  coordinator-protected (`internal/coord/`, `cmd/lm-coord/`) attribution in
  `specs/00-gates.md` and `internal/coord/types.go` (`Protected`); replaced
  all 6 remaining `os.ReadFile(filepath.Join("..", "..", ...))` callers in
  `heavy_e88_test.go`, `round4_test.go`, `checkout_test.go`,
  `freeze_more_test.go`, `lefthook2_test.go`, and `lefthook_test.go` with
  `readRepoFile`; and updated the CI report fallback issue reopen in
  `.github/workflows/push-checks.yml` and `.github/workflows/heavy.yml` to
  fail closed (stop with an error on failure) without `|| true` or
  `| head -1`.
- Lesson: quote gate error and Repair strings word for word from code, keep
  rulebook-protected and coordinator-protected ownership distinct, reuse
  `readRepoFile` across all gate tests, and fail closed in CI fallback
  steps. For example, adding `|| true` to a broken check is like pulling
  the battery out of a smoke alarm so it stays quiet when smoke fills the
  room.
- Test: `TestHeavyWorkflowFallbacks`, `TestPushReportFallback`,
  `TestHeavyReportCheckoutFullHistory`, `TestBDDMessagesMatchTheGate`,
  `TestHooksDropGoDebug`, and `TestLefthookShippedPasses`.
- Repeated: `L-099` (calling `os.ReadFile(filepath.Join("..", "..", ...))`
  instead of reusing `readRepoFile`) and `L-101` (incomplete sibling sweeps
  for shared helpers and `specs/00-gates.md` alignment).
- Escalated: per `L-010`, sweep every `internal/gate/*_test.go` file for
  `os.ReadFile(filepath.Join("..", "..", ...))` so every caller uses
  `readRepoFile`, check `SpecDepth` and `checkDocsBinary` messages plus
  rulebook-vs-coordinator `Protected` attribution in `specs/00-gates.md`,
  and keep CI fallback issue-reopen steps free of `|| true` and `| head -1`,
  pinned by `TestHeavyWorkflowFallbacks`, `TestPushReportFallback`,
  `TestHeavyReportCheckoutFullHistory`, `TestBDDMessagesMatchTheGate`,
  `TestHooksDropGoDebug`, and `TestLefthookShippedPasses`.

## L-103: Deduplicate inline CI fallback issues and propagate `--vault` to Tier 2 stamp proofs

- Date: 2026-12-18.
- Symptom: two gaps remained across sibling workflows and board proof
  wiring: (a) the inline CI report fallback blocks in
  `.github/workflows/heavy.yml` and `.github/workflows/push-checks.yml`
  could leave duplicate open `ci-failure` issues when two runs raced past
  the empty `gh issue list` check before creating the fallback issue; and
  (b) `lm-coord serve` accepted `--vault` for its token and state, yet
  `stampProof` (`cmd/lm-coord/proof.go`) still called
  `gate.VerifyTier2Tree`, which hardcoded the sibling `vaultPath(root)`
  instead of checking the custom vault.
- Cause: `scripts/heavy-report.sh` already had post-create lowest-issue
  deduplication (keeping only the lowest-numbered issue when two runs
  create duplicates at the same time), while the inline workflow fallback
  steps in `.github/workflows/heavy.yml` and
  `.github/workflows/push-checks.yml` did not repeat that check after
  `gh issue create`. Separately, `stampProof` and
  `internal/gate/tier2stamp.go` had no `*Vault` entry points accepting an
  explicit `vault` folder, so `--vault` was dropped between `lm-coord serve`
  and `gate.VerifyTier2Tree`.
- Fix:
  1. Added post-create lowest-issue deduplication to the inline fallback
     steps in `.github/workflows/heavy.yml` and
     `.github/workflows/push-checks.yml`: after `gh issue create`, extract
     the created issue number, re-list `ci-failure` issues sorted by
     number (`sort_by(.number)`), and if a lower-numbered issue exists,
     close the higher duplicate with
     `Duplicate of #$low (created concurrently).`, remove its `ci-failure`
     label (`--remove-label ci-failure`), and comment on the lowest issue.
  2. Added `VerifyTier2TreeVault` and `WriteTier2StampVault` in
     `internal/gate/tier2stamp.go` (leaving `VerifyTier2Tree` and
     `WriteTier2Stamp` calling them with `vaultPath(root)`), passed
     `o.vault` from `lm-coord serve` (`cmd/lm-coord/main.go`) through
     `stampProof` (`cmd/lm-coord/proof.go`) to `gate.VerifyTier2TreeVault`,
     and updated `specs/00-gates.md` (§3.14 and `TC-276`).
- Lesson: when fixing a race or wiring a path flag, update every inline
  fallback copy and every helper boundary from CLI flag to check function,
  and test the custom path without a default sibling folder present. For
  example, changing a lock on the front door while leaving the side gate on
  an old hardcoded key still fails when a visitor uses the side gate.
- Test: `TestHeavyWorkflowFallbacks` (`internal/gate/heavy_workflow_test.go`),
  `TestPushReportFallback` (`internal/gate/ci_report_test.go`), and
  `TestServeDoneProofCustomVault` (`cmd/lm-coord/proof_test.go`).
- Repeated: `L-102` (inline CI fallback steps in
  `.github/workflows/heavy.yml` and `.github/workflows/push-checks.yml`
  drifting from `scripts/heavy-report.sh`) and `L-013` / `L-101`
  (leaving a sibling path or wrapper on a hardcoded default when
  propagating a shared setting).
- Escalated: per `L-010`, every inline CI fallback block must match
  post-create lowest-issue deduplication, and every `lm-coord` flag
  (`--vault`) must propagate end-to-end (`lm-coord serve` -> `stampProof`
  -> `VerifyTier2TreeVault` / `WriteTier2StampVault`) with a non-default
  custom-path test, pinned by `TestHeavyWorkflowFallbacks`,
  `TestPushReportFallback`, and `TestServeDoneProofCustomVault`.

## L-104: Run inline CI fallback scripts in bash tests and reopen closed deduplication winners

- Date: 2026-12-18.
- Symptom: Round 37 found two gaps in the inline CI fallback issue logic for
  `.github/workflows/heavy.yml` and `.github/workflows/push-checks.yml`:
  (a) `TestHeavyWorkflowFallbacks` and `TestPushReportFallback` only checked
  the workflow YAML text with substring checks instead of running the
  fallback scripts; and (b) during concurrent duplicate cleanup, if the
  lowest-numbered `ci-failure` issue had already closed, the fallback did not
  query `.state` and reopen that closed winner.
- Cause: Workflow fallback tests relied on static YAML string matching, which
  could not verify runtime shell behavior against `gh` responses, and the
  concurrent duplicate cleanup query did not inspect `.state` to check
  whether the lower-numbered winning issue was closed before commenting on it.
- Fix:
  1. Added shared bash execution tests (`extractFallbackScript`,
     `runFallbackScript`, `checkWorkflowFallback`) against a fake `gh`
     binary to run the inline fallback blocks in
     `.github/workflows/heavy.yml` and `.github/workflows/push-checks.yml`,
     covering both closed (`12 CLOSED`) and already-open (`12 OPEN`)
     lower-numbered winners plus fail-closed reopen, close, and edit errors.
  2. Updated the inline fallback concurrent duplicate cleanup in
     `.github/workflows/heavy.yml` and `.github/workflows/push-checks.yml` to
     query `.state` and reopen a closed lower-numbered winning issue.
- Lesson: Static YAML substring checks do not prove an inline shell fallback
  works at runtime, and concurrent issue cleanup must verify `.state` so a
  closed winning issue is reopened instead of staying closed. For example,
  reading a recipe on paper does not catch a broken stove, and forwarding
  mail to an inbox without checking whether the door is unlocked leaves
  letters outside.
- Test: `TestHeavyWorkflowFallbacks` and `TestPushReportFallback`.
- Repeated: `L-102` and `L-103` (inline CI fallback steps in
  `.github/workflows/heavy.yml` and `.github/workflows/push-checks.yml`).
- Escalated: per `L-010`, test inline CI fallback scripts by running them in
  bash (`extractFallbackScript`, `runFallbackScript`, `checkWorkflowFallback`)
  against a fake `gh` binary rather than YAML substring checks alone, and
  query `.state` to reopen any closed lower-numbered winner during
  concurrent duplicate cleanup, pinned by `TestHeavyWorkflowFallbacks` and
  `TestPushReportFallback`.

## L-105: Cap Windows default Go shards, keep commits small, and verify spec limits, sources, Repair lines, and shared helpers before Round 3

- Date: 2026-12-18 (updated 2026-12-19 for Rounds 5 and 6).
- Symptom: On 12-core Windows machines, default Go shards (`5` gate shards with `2` threads and `-parallel=4`) spawned up to `20` concurrent gate tests with child `git` and `bash` processes, risking heavy contention; the combined change (`3a-1a` plus `3a-1b`, four slices total) also grew too large and hit the 3-round canary limit (`TC-180`). After splitting `3a-1a-1` (`ADR-0027`), Wave 1 Round 2 (`a1882e9b`) blocked on `F1`-`F10` (spec `TIMEOUT` wording "1 to 999999 digits", missing Inputs/Outputs, missing `fix:` lines, conflated Shard knobs table, `user-manual.md` core cap wording, unmeasured wall-time claim in `ADR-0027`, weak `code == 0` check in `TestGoShardsUnameFailure`, unnamed literal `3`, missing `uname` doc sources, and `Linux` vs `non-Windows` drift), Wave 1 Round 3 (`8569580d`) blocked on 5 gaps (`user-manual.md` "default of `3`", unlogged lesson entry, `SRC-00-389` URL, incomplete failure-mode Repair messages, and missing 6-digit overflow guard on `SHARDS`), Wave 1 Round 4 (`d7dad0ab`) caught untested F3 error branches, a missing-`cov0` Repair message, sibling spec-row drift (`TC-224`, `E-139`, `REQ-00-131`), historical slice-count phrasing, and UTC midnight rollover on the Round-4 waiver, Wave 1 Round 5 (`90be2089`) caught `R5-1` (conflating Bash `$1:?`/`$3:?` errors with `SHARD FAIL:`/`fix:` lines in `TC-224` and `L-105`), `R5-2` (duplicate `runShardsStub` helper in `internal/gate/go_shards_win_test.go` omitting the `times.new.*` leftover check), and `R5-3` (`TC-224` calling `999999s` "the largest good one" instead of `999999m`, and `go_shards_win_test.go:19` saying "12 checkout lanes shrink to 3"), and Wave 1 Round 6 (`d4d04242`, `13/14` PASS) caught that `L-105` omitted the Round 5 findings and their repeat note.
- Cause: One oversized change mixed four unrelated concerns, docs paraphrased code instead of reading and checking every limit and URL directly, `TestGoShardsUnameFailure` checked `code == 0` instead of `code != 1`, `SHARDS` skipped the same 6-digit guard already used by `TIMEOUT`, `R5-2` copied `runShards` into a second helper `runShardsStub` instead of extending the existing runner, and Round 6 updated `L-105`'s Round-6 waiver link without logging Round 5's `R5-1`-`R5-3` root causes.
- Fix:
  1. Split the work into four small commits (`3a-1a-1`, `3a-1a-2`, `3a-1a-3`, `3a-1b`) recorded in `docs/adr/0027-scoped-workflow-windows-caps-and-clone-ban.md`.
  2. Added `WIN_DEFAULT_SHARD_CAP=3`, unconditional `-parallel=$threads` on Windows, fail-closed `uname -s`, 6-digit `SHARDS` overflow guard (`1..999999`), distinct missing-`cov0` check, and explicit `SHARD FAIL:` + `fix:` Repair lines on every non-`:?` failure branch (leaving `$1:?` and `$3:?` as Bash `:?` errors, documented in §3.1.1) in `scripts/go-shards.sh`.
  3. Tightened `TestGoShardsWindowsCap` and `TestGoShardsUnameFailure`, added `TestGoShardsBoundsAndOverflow`, `TestGoShardsFailureMessages`, and `TestGoShardsMergeFailures` in `internal/gate/go_shards_win_test.go` (using `LONG_TESTS=12 LONG_W=4` for `mingw_12_over` because `runShards` lists only 7 default tests), merged `runShardsStub` into shared `runShardsIn` in `internal/gate/go_shards_test.go` (preserving the `times.new.*` leftover check, `R5-2`), and fixed the `go_shards_win_test.go:19` example (`on 12 cores, 5 default gate lanes shrink to 3 on Windows`, `R5-3`).
  4. Aligned `specs/00-gates.md` (including `TC-224` non-`:?` and `largest good seconds value, 999999s` wording, `E-139`, `REQ-00-131`, and `CODE-00-355`), `docs/user-manual.md`, `docs/adr/0027-scoped-workflow-windows-caps-and-clone-ban.md`, and official upstream sources (`SRC-00-388`, `SRC-00-389` Cygwin `winsup/cygwin/uname.cc`, `SRC-00-390` MSYS2 `msys2-runtime` `winsup/cygwin/uname.cc`), with owner waivers (`docs/waivers/2026-12-18-c3a1a1-canary-waiver.md`, explicit UTC expiry `2026-12-20T00:00Z`).
- Lesson: Split big changes early, put the same digit-length overflow guard on every numeric shell input before `10#` arithmetic, test every newly added error branch and `fix:` line (Go coverage skips Bash), extend existing test helpers instead of copying them into sibling files, log every prior round's findings whenever updating a lesson entry, verify every external URL actually states what its `SRC-` row claims, use explicit UTC timestamps in waivers, and never claim a speedup without before/after timings in the pack. Example: copying a warehouse checklist onto a sticky note without the last safety step—or forgetting to write down what yesterday's inspector caught—lets the same miss come right back.
- Test: `TestGoShardsWindowsCap`, `TestGoShardsUnameFailure`, `TestGoShardsBoundsAndOverflow`, `TestGoShardsFailureMessages`, `TestGoShardsMergeFailures`, `TestGoShardsNoOvercommit`.
- Repeated: `L-001` (unmeasured wall-time claim in `ADR-0027`), `L-004` and `L-023` (docs and copy drift vs code), `L-014` and `L-024` (weak `code == 0` exit-code check instead of `code != 1`), and `L-093`, `L-099`, `L-100`, and `L-101` (`R5-2`, duplicated test helper `runShardsStub` across sibling files instead of reusing `runShardsIn`).
- Escalated: per `L-010`, `scripts/go-shards.sh` failure paths, bounds, and shared test helper `runShardsIn` (closing `R5-2`, repeated from `L-093`/`L-099`/`L-100`/`L-101`) are pinned by `TestGoShardsWindowsCap`, `TestGoShardsUnameFailure`, `TestGoShardsBoundsAndOverflow`, `TestGoShardsFailureMessages`, `TestGoShardsMergeFailures`, and `TestGoShardsNoOvercommit`, with the Windows shard-cap and commit-split policy recorded in `ADR-0027` and `docs/waivers/2026-12-18-c3a1a1-canary-waiver.md`; every future review round logs all prior-round findings in `docs/lessons.md` before re-running Wave 1.

## L-106: Match real `lm-gate` exit codes and stderr in stubs, block grafts in `--ref` mode, and keep parity scanners truthful

- Date: 2026-12-19.
- Symptom: Wave 1 Round 1 of Commit `3a-1a-2` (`b9a793ce`, `1/14` PASS) caught three real defects plus spec/ADR drift: (1) `stamp_ok()` in `scripts/tier2.sh` treated only exit-0 below-floor stdout as `STAMP_LOW=1`, whereas real `cmd/lm-gate/stamp.go` exits `1` with empty stdout and stderr `"Tier 2 runs in full: <reason>."`, so below-floor, forged, mismatched, and unreadable `TREE` stamps silently entered the docs-only fast path (and `TestTier2ScopedLowStampNeverSkips` masked the bug with `"echo 50.0; exit 0"`); (2) `--ref` mode in `changed_paths()` did not unset `GIT_GRAFT_FILE`/`GIT_SHALLOW_FILE`/`GIT_REPLACE_REF_BASE`/`GIT_CONFIG*`, pass `-c core.commitGraph=false`, or refuse `info/grafts` and `shallow` (`E-103`); (3) `TestTier2ScopedDocsOnlyParity` claimed to glob `internal/gate/*_test.go` for `readRepoFile` literals while reading only two hardcoded files and omitting `CHANGELOG.md`; and (4) `ADR-0027`, `docs/review-protocol.md`, and `specs/00-gates.md` (`§3.2`, `§3.4`, `§3.12`, `§3.14`, `E-149`, and `§3.1.1` protected-doc list and decline reasons) lagged behind the code.
- Cause: Test stubs invented ideal output instead of matching `cmd/lm-gate/stamp.go`, `changed_paths()` omitted the graft/shallow guards already used in `internal/gate/tree.go`, and the parity test doc comment outran the implementation.
- Fix:
  1. Updated `stamp_ok()` in `scripts/tier2.sh` to allow the docs-only fast path only on exact stderr `"Tier 2 runs in full: no Tier 2 stamp for this tree."`, setting `FORCE_FULL=1` on every other failure or non-numeric/below-floor result; updated `fakeTier2Go` and `TestTier2ScopedLowStampNeverSkips` to match real `cmd/lm-gate/stamp.go`.
  2. Unset graft/shallow/replace/config env vars, passed `-c core.commitGraph=false` on `rev-list` and `diff-tree`, and refused `info/grafts` and `shallow` in `--ref` mode (`scripts/tier2.sh`); R1 tested only `info/grafts` (see `L-107` for the `git_ng` and `.git/shallow` completion).
  3. Updated `TestTier2ScopedDocsOnlyParity` to glob `*_test.go` for `readRepoFile` doc literals (plus `counts_test.go`, `lefthook3_test.go`, and `CHANGELOG.md`), and added `internal/gate/tier2_scoped_more_test.go` (`M`/`D` allowed/protected docs, empty diff, `--ref HEAD` ignoring hidden flags, 1-parent graft).
  4. Amended `docs/adr/0027-scoped-workflow-windows-caps-and-clone-ban.md` and synced `docs/review-protocol.md` and `specs/00-gates.md` (`§3.1.1`, `§3.2`, `§3.4`, `§3.12`, `§3.14`, `E-149`, `CODE-00-357`, `CODE-00-359`, `TC-140`).
- Lesson: Always copy exact stderr and exit codes from the real binary into shell tests, guard every Git history read against grafts/shallow/commit-graph, and make test doc comments describe only what the test actually executes. Example: testing a smoke detector with a recorded beep hides a dead speaker, and listing only two rooms on a fire-check sheet misses the attic.
- Test: `TestTier2ScopedLowStampNeverSkips`, `TestTier2ScopedDocsOnlyParity`, `TestTier2ScopedModDelAndEmpty`, `TestTier2ScopedRefIgnoresHiddenFlags`, `TestTier2ScopedGraftedMergeRunsFull`.
- Repeated: `L-001`, `L-004`, `L-023`, and `L-042` (docs, ADR, and sibling spec sections lagging behind code edits).
- Escalated: per `L-010`, `scripts/tier2.sh` real-stderr `FORCE_FULL=1`, graft/shallow refusal, and `*_test.go` `readRepoFile` parity are pinned by `TestTier2ScopedLowStampNeverSkips`, `TestTier2ScopedGraftedMergeRunsFull`, and `TestTier2ScopedDocsOnlyParity`, with sibling spec sections synced in the same commit.

## L-107: Distinguish `fs.ErrNotExist` from unreadable stamps and route every Git lookup through `git_ng`

- Date: 2026-12-19.
- Symptom: Wave 1 Round 2 of Commit `3a-1a-2` (`323e87f3`, `3/14` PASS) found that: (1) `checkTier2StampVault` and `VerifyTier2TreeVault` in `internal/gate/tier2stamp.go` collapsed every `os.ReadFile` error (such as `EISDIR` or `EACCES`) into `"no Tier 2 stamp for this tree"`, letting unreadable `TREE` stamps keep `FORCE_FULL=0`; (2) `scripts/tier2.sh` omitted `-c core.commitGraph=false` on `rev-parse` and `diff --cached`, checked only `[ "$rc" -ne 0 ]` plus `grep -qx` in `stamp_ok()` instead of `rc == 1` and exact single-line stderr, swallowed every `rev-parse --verify HEAD` failure as `unborn HEAD`, and omitted `fix:` Repair lines on five error paths (plus two in `scripts/review-pack.sh`); (3) `.git/shallow`, `GIT_*` env unsets, repeated `--full`/`--ref`, `missing_key`, `unreadable`, `exit_two`, and `miss_plus_extra` were untested; and (4) `CODE-00-359` / `tier2_scoped_more_test.go` said `"stamped HEAD"` on an unstamped `empty diff`, `E-77` kept `"or a dirty working tree"`, `REQ-00-114` omitted `REF_COMMIT^{tree}`, and `§3.1.1` lacked its knob table, full Repair list, and `SRC-00-391..398` rows.
- Cause: R1 fixes patched only `scripts/tier2.sh`'s `stamp_ok()` and `rev-list`/`diff-tree` without tracing upstream into `internal/gate/tier2stamp.go` or every `rev-parse` call, and test doc comments slightly overstated what the tests exercised.
- Fix:
  1. Checked `errors.Is(err, fs.ErrNotExist)` in `checkTier2StampVault` and `VerifyTier2TreeVault` (`internal/gate/tier2stamp.go`), returning `"the Tier 2 stamp cannot be read: ..."` on all other read errors, tested with a real directory at `<TREE>.stamp` in `internal/gate/tier2stamp_test.go`.
  2. Added `git_ng` (`git -c core.commitGraph=false`) across every commit/tree `rev-parse`, `rev-list`, `diff-tree`, and `diff --cached` call in `scripts/tier2.sh`; tightened `stamp_ok()` to require `rc == 1` and exact single-line `$miss` equality; verified real unborn `HEAD` (`fatal: Needed a single revision`, `symbolic-ref`, `show-ref` exit `1`); added `fix:` Repair lines in `scripts/tier2.sh` and `scripts/review-pack.sh`.
  3. Added `missing_key`, `unreadable`, `exit_two`, `miss_plus_extra` (`TestTier2ScopedLowStampNeverSkips`), `shallow` (`TestTier2ScopedGraftedMergeRunsFull`), `TestTier2ScopedEnvAndRepeatFlags` (2-parent `GIT_GRAFT_FILE`, `GIT_REPLACE_REF_BASE`, `GIT_CONFIG_*`, `core.commitGraph=false`, repeated `--full`/`--ref`), and `fix:` assertions in `TestReviewPackCheckHiddenErrors`; corrected `"unstamped HEAD"` in `tier2_scoped_more_test.go` and `CODE-00-359`.
  4. Added `§3.1.1` Inputs/Outputs/Limits, exact Repair list, and Knob table; synced `E-77`, `REQ-00-114`, `TC-140`, and `SRC-00-391..398`.
- Lesson: Never collapse all `os.ReadFile` errors into "missing", verify every single call site when disabling a Git cache like `commit-graph`, and audit every `L-` and test comment line by line against the actual test inputs. Example: treating a jammed locker door as an empty locker skips the check, and turning off one security camera bypass only works if you turn off the backup lens too.
- Test: `TestTier2StampRoundTripAndRefusals`, `TestVerifyTier2Tree`, `TestTier2ScopedLowStampNeverSkips`, `TestTier2ScopedGraftedMergeRunsFull`, `TestTier2ScopedEnvAndRepeatFlags`, `TestTier2ScopedUnbornRootMergeRunFull`, `TestReviewPackCheckHiddenErrors`.
- Repeated: `L-004`, `L-023`, and `L-106` (incomplete fix across sibling call sites and overstated test/lesson comments).
- Escalated: per `L-010`, `fs.ErrNotExist`, `git_ng`, strict `stamp_ok()`, real unborn `HEAD`, `.git/shallow`, and `safeEnv()` unsets are pinned directly by tests listed above (see `L-108` for the R3 completion).

## L-108: Mirror all of `safeEnv()` in Bash scripts and make every guard test fail closed

- Date: 2026-12-19.
- Symptom: Wave 1 Round 3 of Commit `3a-1a-2` (`27ec980c`, `4/14` PASS: `code-review`, `documentation-review`, `lessons-review`, `reuse-before-build` PASS) caught: (1) `scripts/tier2.sh` and `scripts/review-pack.sh` omitted `safeEnv()` variables such as `GIT_ATTR_SOURCE` and `GIT_EXTERNAL_DIFF` (and `review-pack.sh` omitted `--no-ext-diff`, `GIT_CONFIG*`, `GIT_GRAFT_FILE`, `GIT_SHALLOW_FILE`, `GIT_REPLACE_REF_BASE`, and the rest of `internal/gate/tree.go:safeEnv()`); (2) no test covered `changed_paths()` fail-closed exits (non-unborn `rev-parse --verify HEAD`, detached `symbolic-ref`, `show-ref` exit `0`/`2`, failing `--ref rev-list`); (3) `TestTier2ScopedUnbornRootMergeRunFull` dropped `scripts/go-shards.sh` (asserting exit-127 failure instead of exit `0`), and `TestTier2ScopedEnvAndRepeatFlags` had vacuous `GIT_REPLACE_REF_BASE`/`GIT_CONFIG_*`/unstamped `--full --full` assertions; and (4) `ADR-0027` lacked inline historical markers, `§3.1.1` had `(got ...).` and a non-numeric Cache cap row, and `§3.1.1`, `BDD-37`, `docs/user-manual.md`, `internal/gate/tier2stamp.go`, and `TestTier2ScopedGraftedMergeRunsFull` had stale wording.
- Cause: Expanding `unset` piecemeal instead of copying `internal/gate/tree.go:safeEnv()` wholesale left real bypass paths, and splitting tests left stale comments and vacuous setups.
- Fix:
  1. Mirrored all of `internal/gate/tree.go:safeEnv()` in both `scripts/tier2.sh` and `scripts/review-pack.sh` (plus `--no-ext-diff` in `review-pack.sh`); R4 added case-insensitive matching and full 16-variable test injection in `L-109` below.
  2. Added `TestTier2ScopedChangedPathsFailClosed` (five fail-closed `changed_paths()` subtests), retained `scripts/go-shards.sh` in `TestTier2ScopedUnbornRootMergeRunFull` (asserting exit `0`, exact decline reasons, and stamp write), and made repeated `--full --full` stamp the staged tree and forbid `tier2-stamp check`.
  3. Updated `ADR-0027` inline historical notes, `§3.1.1` (`safeEnv()` list, `(got ${COPY_TREE:-nothing}).`, numeric Cache cap row, qualified `any edit`), `CODE-00-358`, `CODE-00-359`, `TC-140`, `BDD-37`, `docs/user-manual.md`, `internal/gate/tier2stamp.go`, and `L-106`/`L-107`, with owner Round-4 waiver (superseded by the latest grant in `docs/waivers/2026-12-19-c3a1a2-canary-waiver.md`, expires `2026-12-20T00:00Z`).
- Lesson: Always copy the full `safeEnv()` block from `internal/gate/tree.go` rather than unsetting one variable at a time, test every unset inside the child wrapper so no deletion survives, and keep a real `go-shards.sh` in any passing Tier 2 fixture. Example: blocking only one back door while leaving the side window open lets the same leak back in, and testing a smoke alarm with no battery tests only the crash.
- Test: `TestReviewPackIgnoresSafeEnvVars`, `TestTier2ScopedEnvAndRepeatFlags`, `TestTier2ScopedRepeatedFullStamps`, `TestTier2ScopedChangedPathsFailClosed`, `TestTier2ScopedUnbornRootMergeRunFull`, `TestTier2ScopedGraftedMergeRunsFull`.
- Repeated: `L-004`, `L-023`, `L-106`, and `L-107` (partial env lists, hollow test setups, and stale sibling wording).
- Escalated: per `L-010`, both scripts mirror `internal/gate/tree.go:safeEnv()` case-insensitively; see `L-109` for the R4 test completion.

## L-109: Drop `safeEnv()` variables case-insensitively and inject all 16 names in both leak tests

- Date: 2026-12-19.
- Symptom: Wave 1 Round 4 of Commit `3a-1a-2` (`493dec25`, `8/14` PASS: `code-review`, `documentation-review`, `jit-tests-review`, `lessons-review`, `reuse-before-build`, `spec-compliance-review`, `stability-review`, `worked-example-review` PASS) found: (1) both `scripts/tier2.sh` and `scripts/review-pack.sh` used case-sensitive `unset` instead of upper-casing keys like `internal/gate/tree.go:safeEnv()`, letting lowercase/mixed-case variants survive on Windows Git Bash; (2) `safeEnvGitWrap` omitted `GODEBUG`, `TestTier2ScopedEnvAndRepeatFlags` injected only 10 of 16 named vars, and `TestReviewPackIgnoresSafeEnvVars` injected only 2 of 16 with no wrapper or repo-local `diff.external`; and (3) `specs/00-gates.md` `§3.2` lacked `scripts/review-pack.sh`'s full exact failure-modes list.
- Cause: Bash `unset` is case-sensitive even on Windows, and the R4 tests did not share one full 16-variable poison helper matching `safeEnv()`.
- Fix:
  1. Switched both `scripts/tier2.sh` and `scripts/review-pack.sh` to loop over `compgen -e` under `LC_ALL=C` and `unset -v` any key matching the 16 `safeEnv()` names or `GIT_CONFIG_*` via `${_k^^}`.
  2. Added `safeEnvPoisonVars` (all 16 named vars with lowercase/mixed-case variants plus `GIT_CONFIG_*`) and upgraded `safeEnvGitWrap` to check all 16 plus `GIT_CONFIG_*` case-insensitively; wired both into `TestTier2ScopedEnvAndRepeatFlags` and `TestReviewPackIgnoresSafeEnvVars` (which also sets repo-local `diff.external` to prove `--no-ext-diff`).
  3. Updated `specs/00-gates.md` (`§3.1.1` case-insensitive note, `§3.2` exact `review-pack.sh` failure-modes list, `CODE-00-358`, `CODE-00-359`) and `L-108`. Round 5 on `b340a0ae` passed `13/14`; `unfinished-work-review` caught `R5-1` (line 27 of the Round-5 waiver cited a pre-renewal hash absent from the pack). Rewrote the waiver wording without the missing hash and renewed as Round-6 waiver (superseded by the latest grant in `docs/waivers/2026-12-19-c3a1a2-canary-waiver.md`, expires `2026-12-20T00:00Z`).
- Lesson: Match Windows case-insensitivity when unsetting env vars in Bash, inject every single listed variable through one shared helper so no unset deletion can pass silently, and never cite a pre-renewal tree hash inside a waiver file unless that hash is evidenced in the pack. Example: checking only a locked uppercase tag misses the lowercase spare key sitting on the same hook, and stamping a permit with an old ticket number confuses the inspector.
- Test: `TestTier2ScopedEnvAndRepeatFlags`, `TestReviewPackIgnoresSafeEnvVars`.
- Repeated: `L-106`, `L-107`, and `L-108` (test claims slightly ahead of injected variables).
- Escalated: per `L-010`, both scripts drop all 16 `safeEnv()` names and `GIT_CONFIG_*` case-insensitively, verified directly by `safeEnvPoisonVars` and `safeEnvGitWrap`.

## L-110: Refuse symlinked `.git` and `gitdir:` pointer files before private `.git` copy

- Date: 2026-12-19.
- Symptom: Wave 1 Round 6 of Commit `3a-1a-2` (`89f4a268`) passed `14/14` and Wave 2 passed `11/12` (`25/26` total). Only `security-review` blocked, catching that `scripts/tier2.sh` copied `$ROOT/.git` into `$WORK/src/.git` and ran `git -C "$WORK/src" read-tree "$TREE"` (plus `chmod -R u+w` and `rm -f` on locks) without verifying `$ROOT/.git` was a real directory rather than a symlink/junction or `gitdir:` pointer file, which could overwrite a live repository index.
- Cause: `cp -a "$ROOT/.git"` preserves symlinks and `gitdir:` pointer files, so Git commands on `$WORK/src` follow them back to the live repository metadata.
- Fix:
  1. Added `if [ -L "$ROOT/.git" ] || [ ! -d "$ROOT/.git" ]; then die ".git must be a real directory, not a link or pointer file." "run Tier 2 from a normal checkout with a .git directory."; fi` before `cp -a "$ROOT/.git"` in `scripts/tier2.sh`.
  2. Added `TestTier2ScopedRejectsGitDirAndSymlink` (`gitdir_file` and `linked_dir` via shared `makeDirLink`) in `internal/gate/tier2_scoped_more_test.go`, asserting exit `1`, untouched live `index`, no `go test`, and no stamp write.
  3. Added the exact failure line to `specs/00-gates.md` `§3.1.1`, updated `CODE-00-359` and `TC-140`, and renewed `docs/waivers/2026-12-19-c3a1a2-canary-waiver.md` as Round 7 (superseded by the latest grant in that file, expires `2026-12-20T00:00Z`).
- Lesson: Never copy `.git` and mutate it without first proving `.git` is a real directory (`[ ! -L ] && [ -d ]`), because `gitdir:` files and directory links redirect mutations straight back to the live repo. Example: photocopying a map folder only isolates your notes if the folder is not actually a forwarding address to the master archive.
- Test: `TestTier2ScopedRejectsGitDirAndSymlink`.
- Repeated: `L-004` and `L-108` (missing boundary guard before operating on a path).
- Escalated: per `L-010`, `scripts/tier2.sh` refuses symlinked, junctioned, and `gitdir:` `.git` entries, pinned directly by `TestTier2ScopedRejectsGitDirAndSymlink`.

## L-111: Capture `compgen -e` in a checked variable instead of `< <(compgen -e)` (`L-082`)

- Date: 2026-12-19.
- Symptom: Wave 1 Round 7 of Commit `3a-1a-2` (`a08e0071`, `11/14` PASS) flagged two items: (1) `lessons-review` caught `done < <(compgen -e)` in `scripts/tier2.sh` and `scripts/review-pack.sh`, violating `L-082` because a failing subshell would silently skip env dropping; and (2) `best-practices-review` and `unfinished-work-review` caught the stale `"Round-6 grant"` label in `L-108`.
- Cause: Writing `< <(compgen -e)` directly after `done` bypassed `L-082`, and renewing the waiver left a round number hardcoded in `L-108`.
- Fix:
  1. Replaced `done < <(compgen -e)` in both `scripts/tier2.sh` and `scripts/review-pack.sh` with `_erc=0; _ek="$(compgen -e)" || _erc=$?; [ "$_erc" -le 1 ] || ...`, skipping empty lines inside `while` fed by `done <<< "$_ek"`.
  2. Added `TestSafeEnvNoProcSubAndCompgenFail` in `internal/gate/review_pack_full_test.go`, verifying no `< <(` appears in either script, failing `compgen` (`2`) exits `1` with real `die()` output (`TIER2 FAIL: cannot read env.` / `cannot read env` and `"  fix: "`), and `compgen` exit `1` succeeds (see `L-112` below).
  3. Replaced hardcoded round labels in `L-108`, `L-109`, and `L-110` with `"the latest grant"`, updated `specs/00-gates.md` (`§3.1.1`, `§3.2`, `CODE-00-358`), and renewed `docs/waivers/2026-12-19-c3a1a2-canary-waiver.md` (superseded by the latest grant in that file, expires `2026-12-20T00:00Z`).
- Lesson: Never feed `while` from `< <(...)` even for builtins like `compgen`, and refer to `"the latest grant"` in older lesson lines so waiver renewals never turn old entries stale. Example: reading a checklist out of a broken chute drops items silently; copying it onto a clipboard first catches any tear before you start.
- Test: `TestSafeEnvNoProcSubAndCompgenFail`.
- Repeated: `L-082` (process substitution feeding `while` hiding producer failure) and `L-023` (stale hardcoded round label across sibling entries).
- Escalated: per `L-010`, both `scripts/tier2.sh` and `scripts/review-pack.sh` capture `compgen -e` into a checked variable with `done <<< "$_ek"`, pinned directly by `TestSafeEnvNoProcSubAndCompgenFail`.

## L-112: Assert exact exit codes, real `die()`, and parent stamps in scoped tests

- Date: 2026-12-19.
- Symptom: Wave 1 Round 8 of Commit `3a-1a-2` (`61e38384`, `10/14` PASS) flagged two test-only items: (1) `TestSafeEnvNoProcSubAndCompgenFail` checked `err == nil` instead of exact exit code `1`, stubbed `die()` instead of running `scripts/tier2.sh`'s real `die()`, used `set -u` instead of `set -euo pipefail` for `review-pack.sh`, and omitted the `compgen` return-`1` empty-env boundary; and (2) `TestTier2ScopedMixedDiffRunsFull`, `TestTier2ScopedMoveCodeDocRunsFull`, and `TestTier2ScopedUnstampedParentRunsFull` omitted `STAMP_OUT`/`STAMP_TREE` and exact decline-reason assertions, so `fakeTier2Go` exited `1` with empty stderr (`FORCE_FULL=1`) before reaching `is_docs_only`.
- Cause: Writing quick negative checks with `err == nil` and omitting `STAMP_OUT`/`STAMP_TREE` let tests pass via an earlier branch instead of the branch named in their doc comment.
- Fix:
  1. Updated `TestSafeEnvNoProcSubAndCompgenFail` to extract `scripts/tier2.sh`'s real `die()`, run `review-pack.sh` with `set -euo pipefail`, assert exact `ExitCode() == 1` with `TIER2 FAIL: cannot read env.` / `cannot read env` and `"  fix: "`, and verify `compgen() { return 1; }` exits `0` without `"cannot read env"`.
  2. Passed `STAMP_OUT=98.0` and `STAMP_TREE=parent` (or `deadbeef` for unstamped parent) in `TestTier2ScopedMixedDiffRunsFull`, `TestTier2ScopedMoveCodeDocRunsFull`, and `TestTier2ScopedUnstampedParentRunsFull`, asserting `"non-doc path"`, `"protected doc"`, and `"no valid parent stamp"`.
  3. Renewed `docs/waivers/2026-12-19-c3a1a2-canary-waiver.md` (latest grant `2026-12-19T07:21:19Z`, expires `2026-12-20T00:00Z`).
- Lesson: Always assert the exact exit code and exact decline reason (never just `err == nil` or `code == 0`), and seed a missing-stamp stderr (`STAMP_OUT`/`STAMP_TREE`) in any test meant to reach `changed_paths()` or `is_docs_only()`. Example: checking only that an alarm "made a sound" misses the wrong siren, and testing a side door when the front gate is locked never proves the side latch works.
- Test: `TestSafeEnvNoProcSubAndCompgenFail`, `TestTier2ScopedMixedDiffRunsFull`, `TestTier2ScopedMoveCodeDocRunsFull`, `TestTier2ScopedUnstampedParentRunsFull`.
- Repeated: `L-014`, `L-024` (weak `err == nil` exit check), and `L-023` (test setup exiting before the claimed branch).
- Escalated: per `L-010`, all four tests assert exact exit codes and exact branch reasons listed above.
