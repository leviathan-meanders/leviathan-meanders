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
  spec 10 (spec 00 §3.9.2 delegates it), and the Job Object rule moved
  to §3.1 (E-90, TC-151).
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
  stays a no-repository-cause failure that the owner closes (E-97,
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
- Repeated: 2026-12-10, sixteenth review: spec 10's plan row did not
  list the release packaging steps spec 00 §3.9.2 delegates to it.
  Fixed: `docs/spec-rewrite-plan.md` row 10. Escalated: the author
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
- Open owner decision, 2026-12-11: the owner must accept the manual
  line-count guard or fund a baseline check. Until the owner decides,
  this stays open and no agent closes it.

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
  `object ` or `tagger `.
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
  after Specs `00` to `10`), and test-only fixture template caching
  (`internal/gate/tpl_cache_test.go`) eliminating redundant `git.exe`
  spawns so Windows Tier 2 finishes well under timeout. Owner order
  (`2026-12-13`) authorizes edits to `.github/workflows/`,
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
- Fix: `docs/ideas/rankcerebro-query-page-scorer.md` now holds a full method catalog (representation, query understanding, ranking, click and impression learning, evaluation, patents as background with design-arounds), a no-duplication boundary map, and a spec hand-off with requirement checklist, edge cases, and BDD scenarios. `docs/ideas/spamcerebro-spam-detector.md` does the same for spam detection: every researched content, link, cloaking, behaviour, abuse-policy, drift, and review method is recorded with primary sources, patent background and design-arounds, reuse rules for near-duplicate and graph outputs, and a spec hand-off. Methods already owned by other modules are marked reused; excluded methods say why; unverified and patent-risky methods stay `proposed`; every number stays with the adopting specs (04, 06, with 02, 03, and 08 owning their areas). The rename covers the idea file and every lesson reference.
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
