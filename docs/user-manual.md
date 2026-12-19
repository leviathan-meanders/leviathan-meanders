# User manual

Status: draft. There is no installer yet. This page is updated with every
change that touches a screen, setting, button, error, or workflow.

## What Leviathan Meanders is

A local web app for content teams. It reads a WordPress site and a
XenForo forum, finds content opportunities, duplicates, cannibalization,
and internal-link ideas, and builds a plain-English blueprint for
Claude. Claude writes the article. A human publishes it.

The app runs on your computer. It opens in your browser at
`127.0.0.1:7777`. No article content is sent to a cloud service.

## What it does not do

- It does not write articles. Claude writes.
- It does not publish. A human publishes.
- It does not change your site or forum. Connectors are read only.
- It does not decide what is true. It shows evidence and scores.

## Install

Not available yet. The Windows installer and the Linux packages are a
later step. The source build is in `README.md`.

## Start and stop

- Windows: the tray app, or `lm start` and `lm stop`.
- Linux: `lm start` and `lm stop`, or the systemd user unit.
- Stopped means 0% CPU, RAM, and VRAM. Background jobs are drained,
  checkpoints are saved, and every helper process (database, message
  bus, engine, GPU work, and any build daemon) is stopped.

## Connect a site and a forum

1. Open Settings.
2. Add the WordPress address and a read-only application password.
3. Add the XenForo root and a read-only API key.
4. Test the connection. The app stores the real values only in the
   vault, never in Git.
5. (Planned, spec 02.) Connect Search Console, GA4, and Bing
   Webmaster with read-only access. The app uses them for rankings
   and its search model.

## The dashboard

- Opportunities: pages and topics worth writing or linking.
- Duplicates: pages that compete for the same search intent.
- Cannibalization: pages that take traffic from each other.
- Internal links: source page, target page, anchor text, and a safety
  check.
- Rankings: the measured position over time.
- Outcomes: what happened after a human published.

## Approve a link

1. Open a suggestion.
2. Read the source, the target, the anchor, and the safety notes.
3. Accept, reject, or edit the anchor.
4. The WordPress plugin or XenForo add-on places only the accepted link,
   with a reversible edit record.

### Link guardrails

These rules make every link suggestion safe to trust. They are planned
in spec 17, which owns the exact numbers.

- No cross-linking between WordPress and XenForo. A WordPress page
  links only to WordPress pages, and forum content links only to forum
  content. Inside XenForo, links between threads and resources are
  fine. The app still reads both platforms, so it can spot duplicate
  or competing content across them.
- One contextual link per target per page.
- A soft cap of 3 to 5 new contextual links per 1,000 words.
- Early, relevant placement is preferred. This cites the link-placement
  patent set in ADR-0024 (`docs/adr/0024-google-parity-decisions.md`,
  decision C10) as evidence only, not a single expired patent and not a
  claim about how any search engine ranks today.
- No link inside a heading, an image caption, or a navigation block.
- No link to a page that is noindex, redirected, missing (404),
  private, or in the wrong language.
- No exact-match anchors at all. An anchor never repeats the target
  page's main search phrase word for word. It uses natural words from
  the source sentence instead.
- No link between two pages that compete for the same search. The app
  suggests merging them or a canonical page instead.
- Every suggestion shows its evidence: the source sentence, the target
  section, the anchor choices, the link-graph reason, the safety
  result, and a confidence score.
- You accept, reject, or edit each one. The app never publishes.
- The WordPress plugin or XenForo add-on places only the link you
  approved, with an edit record you can undo.

Example: a link is like a road sign. One clear sign, early on the
road, to a place that is open, beats ten signs to a closed shop.

## The Claude blueprint

The app produces a blueprint and a prompt for Claude. Claude writes the
draft. The check skills review the draft. The human approves it. The app
never publishes.

Planned (specs 23, 25, and 28): the app ships the Claude plugin.

1. Install the plugin in Claude.
2. Inside Claude, connect Windsor.ai (Search Console, GA4, and Bing)
   and DataForSEO. These connect in Claude, never in the app.
3. Connect the plugin to the app's MCP server. Claude can then read
   what it needs to judge well: the ledger, published pages,
   duplicates, links, rankings, and outcomes. Every tool is read-only
   and never shows a key or password.
4. Use the reserved words in Claude's chat: "autopilot" (or "daily
   run", "continue autopilot", "use fallback", "fallback mode"), or
   paste a pillar URL, then "go" and "next".

## Clean-room methods

Every method in the app is a clean-room implementation. The team read
the published idea in a paper or a patent, wrote it in their own words,
and wrote their own code. Nothing is copied: no code, formulas, tables,
patent claim text, or sentences.

- Each method names its source: the paper, or the patent number, owner,
  status, and expiry date.
- Each method is "modelled on" its source. The app never claims that
  Google or any search engine uses a patent.
- Clean-room protects against copying, not against a patent. For a
  patent that is still active, the method avoids each patented step,
  and the owner approves it before it is built.
- Where a check shows a score, its help text names the source it is
  modelled on.

Example: a cook may make a dish they read about with their own recipe.
They may not photocopy the cookbook.

## Settings

Every setting has a plain-English tooltip. Settings that change a score
show the safe range and the effect of the change.

## Backups and updates

The vault is the permanent data folder. The installer never deletes it.
An update keeps the vault and cache and rolls back on failure.

## How changes are checked

Every change to the project is checked by independent AI reviewers from
a pool of 46 reviewer skills (52 skills in all, with 6 builder skills)
before it is saved. Fourteen canary reviewers start first: spec
compliance, code quality, tests, lessons, documentation, one that
tries to break the change, and eight that every change must pass: best
practices, tech debt, stability (errors, crashes, and slow spikes),
"reuse before build" (use what already exists instead of writing it
again), spec depth (`spec-depth-review`), consistency (the same fact
never stated two ways), worked examples (every example recomputed by
hand), and unfinished work (no half-done part and no claim without
proof). Two machine checks back them up: an empty or cut-off spec or code
file blocks every commit, and an agent can mark a board task done only
after the full test run has passed on its exact files. Spec depth reads every
file in `specs/` in full, changed or not; the review pack always
includes all of them. A thin spec, or one with steps left out, blocks.
Code must follow a new or deeper requirement, or the build plan must
name the step that writes it; a draft spec enters `specs/` only through
a commit that passes.
If any canary fails, the change is fixed and the canary restarts; the
other 32 wait. If all fourteen pass, only the domain reviewers for the
files that changed start on the same frozen tree (for example
WordPress, XenForo, database, or screen checks; routine checklists use
a fast model, while code, adversarial, security, spec, the eight new
canary checks, and the MISRA review use the strong model). Each one
looks at one thing.
Reviewers only read; they never run tests. Saves and uploads refuse
until every needed skill says PASS, naming the missing skill; the
release check (`lm-gate release`, planned, Baby Step 4b; until it
exists, no release can be made) will enforce all 52 skills: all 46
reviewers (the 12 core reviewers, 2 process skills, 24 skills for
special areas, and the 8 newer canary skills) plus 6 builder skills
(`lm-gate needed --full` prints that full list now).

- Example: a one-word typo fix in this manual checks 22 skills (6 builder
  skills, 14 canary reviewers, documentation, and user-screen clarity),
  while a full release checks all 52 skills.
- Each reviewer reads only the changed files in its own area (gate
  A1A9, since 2026-12-16; path scoping since gate A1A7, 2026-12-14),
  except `spec-depth-review`: it wakes on every change and reads every
  tracked `specs/` file in full, changed or not (owner, 2026-12-16).
  A change to the checking tool itself no
  longer wakes the screen, API, or database reviewers, and a change to
  an ordinary doc wakes no code reviewer (the rulebooks and specs also
  go to the security reviewer). A file in no known area, and any code
  or settings file outside the security reviewer's areas, goes to the
  security and bug-hunting reviewers, so nothing goes unchecked.
- The tests run in parallel groups, and a passed test run leaves a
  signed stamp. `scripts/tier2.sh` exports and tests the staged index
  (refusing hidden index flags in index mode only) or `--ref REF`,
  ignoring unrelated dirty or untracked worktree files. Without
  `--full`, a single-parent docs-only diff over a validly stamped
  parent skips Go tests and writes no stamp (specs, rulebooks, the 11
  docs read by Go tests, and non-`100644` modes always run in full).
  On Windows, the test runner (`scripts/go-shards.sh`)
  starts at most `3` parallel test groups for the gate package by
  default so Windows does not spawn too many helper programs at once.
  Each group on Windows runs one test per CPU thread (half of the
  non-Windows rate, such as Linux, of two per thread), whether you use
  the default or pick a group count yourself. Passing a non-empty
  fourth group-count argument overrides the default (at most `3`,
  REQ-00-131) up to your CPU core count minus one when other packages
  exist (leaving one slot for those packages, at least `1`). An empty
  fourth argument keeps the default (at most `3`). When the same
  version is pushed minutes
  later, the push reads the stamp instead of running the same test
  suite again. A stamp works like a ticket stub: same version, same
  stub, no need to queue twice.
  Any edit (except the allowed docs-only fast path above when `--full`
  is omitted, the current tree has no bad stamp, and the parent tree
  holds a valid stamp), another Go, git, or Bash version, another
  platform, or a bad stamp runs the full suite.
- A change to graphics-card (CUDA) code, a changed shortcut link or
  submodule, or a file name the gate cannot trust (for example a Windows
  short name like `ENGINE~1`) fails closed and checks all 52 skills plus
  the MISRA safety reviewer, in its own session.
- When the owner approves a new version of a skill, the old version
  is kept in a history list, with the newest commit at that moment.
  That commit and older ones still pass with the version they were
  reviewed with, so making a release tag keeps working. Every later
  change must be reviewed with the newest version, so a change saved
  after the approval but reviewed with the old version is reviewed
  again. So is a change not yet uploaded to GitHub that `git pull --rebase`
  rewrote after the approval, because rewriting gives it a new
  commit ID.

The project checks every change at its tier before the next one starts:

- Every save runs the quick checks: file rules, encoding, size,
  secrets, pins, the signed review receipt, and the red-`main` freeze
  check (`main` is the project's one branch; red means the newest heavy
  run has not passed, or a blocking `ci-failure` issue is open; it
  reads GitHub with `gh` and refuses offline saves). It does not run
  unit tests. See Commit checks and Docs checks at commit below for
  the message, drive path, sleep, encoded privacy, Vale, and rumdl
  rules that also run on save.
- Every upload runs the unit tests and coverage on your PC. Today they
  take a few minutes, inside the 15-minute target and the 30-minute
  per-attempt limit (60 minutes at most with one 2-shard retry after a
  watchdog stop, spec 00 §3.1), or a moment when a signed stamp shows
  the same version already passed.
- Every normal upload runs fast checks on GitHub (`push-checks.yml`
  runs `ci.yml` and `security.yml`): format, vet, build, unit tests on
  Linux and Windows, and CodeQL + `govulncheck`. A failed check opens
  a `ci-failure` issue and pauses new work until it is fixed, the same
  as a failed heavy job. Routine uploads do not wait 30 minutes
  for heavy jobs.
- Every night (`schedule`) and on demand/release (`workflow_dispatch`,
  ADR-0020), GitHub runs all Tier 3 heavy checks (a few hours, inside
  the 4-hour limit, spec 00 3.1): mutation testing (95% across Go, Rust,
  and TypeScript once their packages/screens exist), race tests,
  fuzzing, integration tests, benchmarks, E2E once screens exist, and
  Kani + Lean 4 once the engine exists.
- An official release needs a full nightly run, or one you start by
  hand, on that exact version.
- If a heavy job fails, it opens one issue for that job, naming the
  version, run, scope, and changed files when known.
- Heavy tests never run on your PC. The one exception is the graphics
  card (GPU) work: GPU tests, GPU memory checks, and GPU speed tests
  need your RTX 3050, so an agent tells you before one starts (what,
  why, how long, how much video memory) and tells you the result
  after. It does not wait for your yes.
- Normal work proceeds as long as the latest heavy run on `main` passed
  and no blocking `ci-failure` issue is open. If the nightly or manual
  heavy run fails, `main` freezes and nothing else is saved until it is
  fixed.
- An official release is blocked until every single check and
  reviewer has passed on that exact version, including the read-only
  GitHub settings check (`lm-gate github-settings`): `main` blocks
  force-push and deletion, auto-merge is off, no self-hosted runner is
  registered, the five workflows are present (`ci.yml`, `security.yml`,
  `heavy.yml`, `push-checks.yml`, and `heavy-scans.yml`), and no
  CODEOWNERS file exists. A failed read blocks the release.

Example: fast metal detectors check every bag going through security
(every upload), while the full X-ray and audit sweep checks the whole
building overnight and before launch (nightly and release).

How the AI helpers stay on time (since 2026-12-15):

- **Agent limit.** Up to 8 AI agents may work at once (the harness's
  active cap; 32 when the harness supports 32; owner 2026-12-16), each
  on its own files. Their test runs share your
  PC's cores (the parts of the processor that each run one job at a
  time). Only one full test run runs at a time. Every other agent keeps
  to its share of the cores. A small local program, `lm-coord`, keeps
  track of this (see below).
- **One shared board.** AI agents from different tools (Claude Code,
  OpenCode, Gemini, Codex, a DeepSeek harness) can work at the same
  time. You never start or stop the board: the first agent that
  needs it starts it in the background, and it stops by itself after
  2 hours with nothing to do. Claude leads; if Claude goes quiet for
  20 minutes (for example, its usage limit runs out), OpenCode, then
  Codex, then Gemini, then DeepSeek takes over by itself, and Claude
  takes back over when it returns. It listens only on your own PC
  (`127.0.0.1:7790`), so
  only programs on this PC can reach it, and no web page can. Its
  password-like token stays in the vault (`{VAULT}/coord/token`).
  Give each other agent tool its own copy of the project with
  `"$BASH" scripts/coord-clone.sh opencode` (or `gemini`, `codex`,
  `deepseek`); it also builds the board program and prints the one
  MCP line to add to that tool's settings. Your main project folder
  must be named `leviathan-meanders`; the copies sit beside it. To
  remove a copy, delete its folder; the shared cache stays. If the
  board will not start, read `{CACHE_ROOT}/coord/serve.log`, which
  holds the latest start.
  Each agent puts its name on the files it will
  change before it edits, so two agents never change the same file.
  Each agent commits its own work, one at a time, through the same
  checks and reviews.
  Example: a kitchen order board where each cook writes their name
  on a ticket, and one cook at a time uses the serving hatch.
- **Workflow rule.** Agents always start through a workflow (a script
  that lists every agent and its job). They are never started one by
  one by hand, with one exception: you may open each outside agent
  tool (OpenCode, Codex, Gemini, DeepSeek) yourself in its own copy,
  and the shared board then gives it its jobs.
- **3, 6, and 10 minute steps.** Every task left running in the
  background has a watchdog (a timer that checks the task is still
  alive). Examples are a long test run or a watch on GitHub. At 3
  minutes of silence, the agent looks at the task's log. At 6 minutes
  with no new log output, it stops the task and tries once more (never
  a heavy run on GitHub; see below). At
  10 minutes, it tells you.
- **`scripts/watch-run.sh`.** Long commands run through this script.
  It stops a command that runs past its time limit, or that prints
  nothing for too long. Then it says so in one plain line
  (`WATCH FAIL`). A stopped run always counts as failed. A run that is
  still making progress can get more time under `WATCH_MAX` (see
  "Jobs always finish" below).
- **Never cancel a heavy run.** An agent never cancels a nightly or
  hand-started heavy run. It lets an out-of-date run finish.

Example: a kitchen timer takes the pot off after 30 minutes, and also
as soon as it stops bubbling for 5 minutes.

### Nightly heavy scans

The nightly and hand-started heavy run also calls
`.github/workflows/heavy-scans.yml` as one job (see the heavy checks
above). It runs six pinned scans:

- **Secrets (`gitleaks`).** Scans the Git history for keys, tokens,
  and passwords. A found secret is redacted in the log, the scan
  fails, and the job opens the normal heavy-failure issue.
- **Vulnerabilities (`osv-scanner`).** Checks every supported lockfile
  (`go.mod`, `Cargo.lock`, `pnpm-lock.yaml`, and `composer.lock`) for
  known vulnerable packages. A known vulnerability fails. Lean
  (`proofs/lake-manifest.json`) is not read by `osv-scanner` and is
  pinned by hand instead.
- **SBOM and licences.** Writes a CycloneDX software bill of
  materials (a list of every part in the build) and keeps it as a
  `.cache/sbom.cdx.json` artifact. Every component must have an
  allowed licence: Apache-2.0, MIT, BSD-2-Clause, BSD-3-Clause, ISC,
  Zlib, or Unicode-3.0. A missing or other licence fails.
- **Links (`lychee`).** Checks every Markdown link and fails on a
  broken one. Placeholders such as `{SITE_DOMAIN}` and local test
  addresses are skipped.
- **Hook mutation.** `scripts/heavy-hookmut.sh` runs in four shards.
  Using `scripts/hookmut.map`, it flips one operator at a time in the
  hook scripts, `scripts/watch-run.sh`, and `scripts/tier2.sh`, runs
  the matching gate tests, and requires 95% of changes to be caught.
  A score below 95% fails the job (and lists every surviving change).
- **Base-vs-candidate diff.** `scripts/heavy-diff.sh` compares the
  last passed heavy commit on `main` with the candidate. A test that
  passed on the base and now fails, disappears, or is renamed is
  listed as a regression and fails the job. With no tested base, the
  scan prints a skip line and passes.

Example: a building gets a deep night inspection. It checks the
wiring for hidden keys, the locks against known bad parts, the parts
list, every door sign, and whether yesterday's repairs still pass.

### Jobs always finish

Every job the engine or the dev tooling runs always finishes. A job
that keeps making progress gets more time, and a stopped job resumes
from its last checkpoint in smaller batches (fewer shards or less
parallel work). Only a job that cannot succeed, such as bad input or
a full disk, stops with a plain Repair message.

Long steps pass `WATCH_MAX=M` to `scripts/watch-run.sh`, where `M` is
at least `HARD` and below the outer job limit. A run that reaches
`HARD` while its log is still growing (written in the last
`WATCH_RECENT` seconds, 60 by default) gets more time, up to `M`
seconds in all, and the watchdog logs one `WATCH EXTEND` line. If the log stops
growing for `IDLE` seconds, the idle limit still stops the run. A run
that hits a limit exits 124 or 125 and counts as a failure, never a
pass. A `WATCH_MAX` below `HARD` is refused with exit 64.

Example: a delivery van gets more time while it keeps moving, up to
a set curfew, but not if it stops moving. If the curfew is reached,
the driver carries on from the last depot with a smaller load.

## When the project is "red"

If a heavy test fails on GitHub, each failed job opens its own issue
labelled `ci-failure`. Work stops: the agents save nothing except the
fix, and wait until a nightly or hand-started heavy run on or after the
fix has passed. Fix and
close every open issue; `main` stays red while any is open, apart from
an issue held for you and labelled `held-for-owner` after a green run,
which blocks only releases.
If an old run fails after the fix has already closed an issue, the
issue stays closed and gets a comment instead, because that run tested
code from before the fix. Example: a test of yesterday's code cannot
prove today's fix is broken.
Then work carries on. No official release is made while an issue is open, so a
broken version never reaches your install. The README shows the
number of open failures.

Sometimes a heavy-test failure has no repository cause: GitHub lost
its test machine, GitHub had an outage, or someone cancelled the run.
Then the agent notes the log line on the issue, re-runs that job once
on the same commit, tells you, and waits while `main` stays red. A
lost machine can hide a project bug (a job that uses up all the
memory), so if the machine is lost again on the re-run or another
time within 30 days, or the log shows the job ran out of memory, CPU,
or disk, the agent looks for a repository cause and fixes it with a
`Fixes #N` commit and a regression test. If it finds no cause, it
records that search on the issue and the failure stays one with no
repository cause; `main` stays red until a nightly or hand-started
heavy run on `main` passes (you may wait for the nightly run, start
one on GitHub under Actions -> Heavy -> Run workflow, or ask the
agent to run `gh workflow run heavy.yml --ref main`). Once a nightly
or hand-started heavy run on `main` has passed, an agent closes an
issue whose failures since it last opened all had no repository cause
on your behalf, with a comment naming the passing run and the
evidence that no repository cause exists. Agents never ask you to
label or close such an issue, and no release is made while it stays
open or without a passing heavy run on the exact commit. Example: if
the oven breaks during an inspection, the baker re-runs the batch in
a working oven and files the passing log in the book once the full
inspection passes.

Every heavy run, the nightly one included, counts as "not passed"
until it finishes, inside the 4-hour limit (spec 00 3.1). While a
nightly or manual heavy run is running or failed, commits wait until it
passes (or is fixed).

Three more cases come to you while work is stopped:

- No heavy run exists on `main`, or a nightly or hand-started heavy run
  does not appear within 15 minutes. The agent starts one by hand,
  once, and tells you; if that one does not appear either, it tells you
  again and waits for you.
- The heavy run sits in GitHub's queue for hours. The agent tells you
  once, names the run, and keeps waiting.
- A saved change could not be uploaded because a check refused it,
  or the project turned red first. The agent keeps the work, saves nothing
  new, and asks you what to do with it.

## Git hooks (for contributors)

The project checks every commit and every push on your own machine.
Lefthook, a small program, runs these checks. Think of it as one
alarm clock with four alarms: before a commit, on the commit message,
after a commit, and before a push.

- `lefthook.yml` lists the four alarms (`pre-commit`, `commit-msg`,
  `post-commit`, and `pre-push`, with `no_auto_install: true`). Each
  one runs one Bash script in `scripts/hooks/`: `pre-commit.sh` runs
  the commit check, `commit-msg.sh` checks the commit message format
  and runs the red-`main` freeze check, `post-commit.sh` checks the
  review receipt and pushes `main`, and `pre-push.sh` checks every
  pushed commit, repeats the freeze check, and runs the push tests.
- Set it up once per clone. Put the pinned Lefthook file
  (`lefthook_2.3.2_Windows_x86_64.exe` on Windows or
  `lefthook_2.3.2_Linux_x86_64` on Linux) in
  `.cache/tools/lefthook-2.3.2/` (download it only from the official
  Lefthook v2.3.2 release), then run `"$BASH" scripts/hooks/install.sh`
  in Git Bash on Windows or in a Linux terminal. The script checks the
  file's SHA-256 fingerprint against the pin in ADR-0005 and stops if
  it differs. Example: a file that was changed by one byte is refused,
  and no hook is set up.
- The install makes the Lefthook file read-only (`chmod 0555`), so the
  7-day whole-unit cache clean-up keeps it. It also resets any old
  `core.hooksPath` and writes four small hook files into Git's own
  folder (`scripts/hooks/stubs.sh`). Each one runs only the pinned
  Lefthook file, checks its SHA-256 fingerprint every time, passes
  Git's positional arguments safely through `LM_HOOK_ARG*` environment
  variables, and stops with `"HOOK FAIL"` if anything is wrong. A hook
  never passes silently.
- Moving an old clone: if your clone used `.githooks/` before, run
  `"$BASH" scripts/hooks/install.sh` right after you pull the change
  that deletes that folder, before your next commit. Until you do, Git
  still looks in the old folder and runs no hook at all.
- Never set `core.hooksPath` yourself. Only
  `scripts/hooks/install.sh` may change it. The commit check refuses
  any other file that sets it: a `git config` line, `git -c`, a
  `GIT_CONFIG_*` variable, or a `[core]` section in a config file.
  Example: a script that commits with that setting pointed at
  `/dev/null` is refused, because that commit would run no hook.
- Never turn the hooks off. Setting the `LEFTHOOK` switch to any value,
  `LEFTHOOK_EXCLUDE`, `LEFTHOOK_CONFIG`, `LEFTHOOK_BIN`, a `skip` or
  `only` key, and a `lefthook-local.yml` file are all hook bypasses,
  like `--no-verify`. The commit check refuses them in any file it
  reads, and the hook files refuse to start while one of those
  switches is set in your terminal. If a hook is skipped anyway, your
  commit stays on your machine: the next push is refused because the
  commit has no review receipt.
- Do not run `lefthook self-update` or install another `lefthook` on
  your `PATH`. `scripts/hooks/install.sh` refuses to run while an
  unpinned `lefthook` is on `PATH` (because running `lefthook install`
  with it would overwrite the fail-closed hook files), and `lefthook
  self-update` would alter the pinned file so the SHA-256 check stops
  the hooks with `"HOOK FAIL"`.

### Commit checks

Each commit also passes these checks (since 2026-12-15):

- **No absolute drive paths.** Code, scripts, and configs may not name
  a path that starts with a drive letter and a folder, such as
  `C:\work\file`. Use `{CACHE_ROOT}` or a setting instead. Tests and
  Markdown may mention one for their own purpose, but a personal
  machine path is refused everywhere as a private value.
- **No fixed sleep in a Go test.** A test may not call `time.Sleep`
  outside a loop; instead, wait for a condition in a loop with a
  deadline. For example, poll for the output file until it appears
  instead of sleeping a fixed 50 ms.
- **No private name hidden by one encoding layer.** The check decodes
  one layer of URL encoding, HTML entities, JavaScript escapes,
  base64, or punycode before it matches the private deny-list. A
  match is refused and the private name is never printed. Remove the
  encoded name; do not hide it again.
- **Commit message format.** The first line must be a Conventional
  Commit: a known type (`feat`, `fix`, `docs`, `style`, `refactor`,
  `perf`, `test`, `build`, `ci`, `chore`, or `revert`), an optional
  lowercase scope in parentheses, an optional `!`, a colon, one
  space, and a subject of at most 72 characters. The message must
  also have a `Signed-off-by:` line, which `git commit -s` adds. For
  example, `fix(gate): name Git timeouts` passes; `Update files` is
  refused.

Example: a commit message is like a parcel label. It needs the right
kind of label, a short clear title, and the sender's signature. A
blank or scribbled label comes back.

### Docs checks at commit

The commit check runs two pinned tools on every staged Markdown file:

- **Vale** checks plain-English word choices with `.vale.ini` and the
  house rules in `.vale/styles/LM/PlainWords.yml`. It prefers
  everyday words such as use, help, and before. Spelling and code
  terms are off because docs name tools, paths, and commands.
- **rumdl** checks Markdown layout with `.rumdl.toml`. The line-length
  rule `MD013` is off because docs have no line limit; the other
  default rules apply.

Set up both tools once per clone: run `"$BASH" scripts/docs-tools.sh`
in Git Bash or a Linux terminal. It downloads pinned Vale v3.30.0 and
rumdl v0.4.2 into `.cache/tools/`, checks each SHA-256 fingerprint,
and makes the files read-only. The commit check fails closed when a
tool is missing, so run that setup before your first commit on a new
clone.

When either tool reports a finding, fix the word or Markdown at the
file and line it names. For Vale, use the plain word in the message.
For rumdl, fix the spacing, list, heading, or other Markdown rule it
names. Do not turn off a rule; fix the text. To check this manual
yourself, run (without `.exe` on Linux)
`.cache/tools/rumdl-0.4.2/rumdl.exe check --config .rumdl.toml -- docs/user-manual.md`
and
`.cache/tools/vale-3.30.0/vale.exe --config .vale.ini --output=line -- docs/user-manual.md`.

Example: a copy editor and a typesetter read the same page. The editor
fixes a hard word; the typesetter fixes a broken list. Both must be
happy before the page goes to print.

Troubleshooting:

- `"lefthook skip and only keys are hook bypasses"`: remove the key from
  `lefthook.yml`. Every hook runs every time.
- `"a lefthook local or second config is a hook bypass"`, or `"... sits
  in the worktree"`: delete that file. `lefthook.yml` is the only hook
  config.
- `"lefthook.yml uses YAML the gate cannot read"`: write plain
  `key: value` lines with two-space indents, no quotes, no tabs, and no
  comment at the end of a line.
- `"the .githooks folder is retired; lefthook.yml owns the hooks"`:
  delete `.githooks/`. If an old clone still points `core.hooksPath` at
  `.githooks`, run `"$BASH" scripts/hooks/install.sh`; it resets that
  setting.
- `"only scripts/hooks/install.sh may set core.hooksPath"`: remove the
  line that sets it. Git runs the hooks from the folder that setting
  names, so setting it anywhere else turns every hook off. Reading it
  with `git config --get` is fine.
- `"the pinned Lefthook is missing"` or `"does not match its SHA-256
  pin"`: download the file again from the official release into
  `.cache/tools/lefthook-2.3.2/`, then run the install again.
- `"HOOK FAIL: ... is missing or differs from its pin"`: the Lefthook
  file was deleted or changed, for example because `./.cache` was
  deleted. Download it again into `.cache/tools/lefthook-2.3.2/`, then
  run the install again.
- `"HOOK FAIL: a Lefthook switch is set"`: run `unset LEFTHOOK
  LEFTHOOK_EXCLUDE LEFTHOOK_CONFIG LEFTHOOK_BIN`, then retry. Also
  remove the line that sets it from your shell profile.
- If no hook output appears when you commit, run the install again.
- During a commit, Lefthook briefly hides the changes you did not
  stage in a file you staged only in part, then puts them back. If a
  commit is stopped by force, look for them with `git stash list`: the
  entry is named `"lefthook auto backup"`.
- An empty commit (`git commit --allow-empty`) skips `pre-commit`,
  because no file changed. `commit-msg`, `post-commit`, and `pre-push`
  still run, and the push check still checks its receipt.

## Fork pull requests and new libraries (untrusted input)

A pull request from someone else's fork, or a change that adds a new
third-party library, is "untrusted input". Its code could run hidden
programs the moment it is built or tested. So none of it runs on your
PC until all 52 skills have reviewed it and you have said yes in
writing.

Everyday example: a parcel from a stranger stays in a locked box in
the garage. Inspectors X-ray it there. It comes into the kitchen only
after every inspector signs and you agree.

What works today:

- `lm-gate check --no-compile` (through `"$BASH" scripts/gate.sh check
  --no-compile`) checks a candidate straight from Git objects. It runs
  only the file, pin, and deny-list checks, and never `go`, `cargo`,
  `lake`, `pnpm`, or a hook. Exit 0 means "clean enough to review", not
  "passed". It never makes a receipt.
- A fork may never change a gate file, such as `scripts/` or
  `lefthook.yml`. If you want such a change, write it yourself.

What is not built yet:

- Taking a fork pull request (fetch, review pack, adopt, close). Until
  it lands, fork pull requests are closed with a short note.
- Adding a new library (the GitHub `dep-probe` job and the library pin
  list). Until it lands, an agent that needs a library stops and asks
  you.

The step-by-step guide is `docs/runbooks/untrusted-input.md`. The rules
are in spec 00 §3.2.1 and ADR-0021.

## Troubleshooting

- The app does not start: run `lm status`, then `lm logs`.
- A connector fails: check the address, the read-only key, and the
  network. The app never writes to the site.
- A job is stuck: `lm jobs` shows the state. `lm stop` drains and saves.
- The cache is full: in the installed app (planned, spec 28),
  `lm cache prune` keeps the one cache folder under
  4,000,000,000 bytes (4 GB) and prunes files older than 7 days. The
  cache folder is `%LOCALAPPDATA%\Leviathan Meanders\cache\` on Windows
  and `~/.cache/leviathan-meanders/` on Linux. Deleting it is always
  safe; it only costs a slower next run.
  The 4 GB covers everything the app and its build tools leave behind:
  caches, build output, test files, and temporary files. The clean-up
  removes whole items, such as one toolchain or run unit, never half of
  one (skipping while a build holds the cache lock and leaving Go's own
  build and module caches intact unless cleaned as a whole unit), and
  warns when the cache passes 80% (3.2 GB).
- If the gate says the cache is too big, delete the whole `.cache`
  folder. It is always safe; the next build is just slower.
- If the gate says "the vault key is readable by other users", the
  brackets say why: the file mode on Linux, or who can read it on
  Windows. Make the key readable by you only:
  `chmod 600` on Linux; on Windows, remove every other user from the
  file's Security tab. `LA` is accepted only when you sign in as the
  built-in Administrator account.
- Where models come from: the app downloads each AI model file itself
  and checks it against a pinned fingerprint (SHA-256). You never
  convert or install a model by hand. Model files and the search index
  live in your data folder (the vault), not in the cache, so the cache
  clean-up never deletes them.
- If a push check says "a Go test was skipped in the official run", a
  test called a skip function. Make the test run and pass instead; a
  skipped test never counts as a pass. A test meant for one system
  goes in a file named `_windows_test.go` or `_linux_test.go`, not
  behind a build line. The one allowed build line is exactly
  `//go:build integration`; the Heavy job runs those tests on
  Linux.
- Mutation testing never asks for more threads than the machine has.
  `scripts/cpu-plan.sh 2` prints how many jobs of 2 threads fit the
  cores, and the run uses that number. For example, a 4-core machine
  runs 2 jobs of 2 threads, never 4 jobs of 4. An overloaded machine
  makes tests queue and time out, which looks like a real hang. A
  test pins the mutation step of the Heavy workflow word for word,
  and `scripts/heavy-mutate.sh` by its checksum, so a fixed worker
  count cannot slip in. To change either, change the pin in
  `internal/gate/cpu_plan_test.go` in the same commit.
- Mutation testing runs on 4 GitHub machines at once. Each machine
  tests about a quarter of the files (`scripts/mutate-shard.sh`), and
  every file is tested by exactly one machine. Example: like 4
  checkout lanes, each with its own queue, instead of one long queue.
  Each machine still needs 95%, and a failed machine opens the
  `mutation` issue.
- The word `NOLINT` is refused anywhere in a line of code or config,
  not only right after `//`. For example, `// reason NOLINT(x)` is
  blocked, and so is `// xNOLINT`, with a letter glued in front,
  because the CUDA linter still reads it there. Fix the lint finding
  instead of silencing it.
- The same rule runs on Go, Rust, TypeScript, PHP, shell, and config
  files, so an upper-case name such as `MY_NOLINT_FLAG` is refused
  there too. Rename it, for example to `MY_LINT_OFF_FLAG`. Longer
  words such as `NOLINTS` and lower-case names such as `x_nolint`
  pass. Markdown pages may name the word.
- If a push check says "package ... ran no tests in the official run",
  the package passed without running a single test. Every Go package
  needs at least one `Test` function, even a small one. Make
  `TestMain` end with `os.Exit(m.Run())`.
  If it says "has no final result", a test printed text that looks
  like a go test result line; remove that text.
- If a push check says "test ... never ran in the official run",
  the gate found a `Test` function in a committed test file that
  `go test` never ran. Look for an `ignore` line in `go.mod`, a
  `package documentation` line, a build line, or an odd file name,
  and remove it so the test runs.
- If the commit check says "go test ./... never builds a Go file
  here", move the file out of `testdata/`, `vendor/`, or a folder
  whose name starts with `_` or `.`. Keep one `go.mod`, at the top of
  the repository, in lower case.
- On Windows, if a push check stops at its time limit, a test program
  (`go.exe`) can keep running for a short while. Wait a minute, or end
  it in Task Manager, before you try again.

## Getting help

Open a GitHub issue with the app version, the step, the expected result,
and the actual result. Remove site names, domains, keys, and personal
data before posting.
