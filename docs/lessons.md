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

## L-002: A test command ran on the PC through a hook

- Date: 2026-12-10.
- Symptom: a push ran the full test suite on the developer PC while
  the owner rule then said no tests on the PC.
- Cause: the pre-push hook called the Tier 2 script directly, and no
  check looked at where a hook runs.
- Fix: the owner rule was revised (ADR-0018): fast tests may run on
  the PC; heavy runs never do. A planned check makes heavy scripts
  refuse on a developer PC outside GitHub Actions.
- Lesson: when a rule says where something runs, check every caller
  (hooks, scripts, workflows), not only the command typed by hand.
- Test: spec 00 TC-134 (planned, Baby Step 4b).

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

