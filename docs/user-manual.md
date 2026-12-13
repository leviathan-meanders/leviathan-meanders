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
in spec 04, which owns the exact numbers.

- No cross-linking between WordPress and XenForo. A WordPress page
  links only to WordPress pages, and forum content links only to forum
  content. Inside XenForo, links between threads and resources are
  fine. The app still reads both platforms, so it can spot duplicate
  or competing content across them.
- One contextual link per target per page.
- A soft cap of 3 to 5 new contextual links per 1,000 words.
- Early, relevant placement is preferred. This is modelled on the
  expired "reasonable surfer" patent US 7,716,225, where a link's
  position is one feature; it is not a claim about how any search
  engine ranks today.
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

Planned (specs 07, 08, and 10): the app ships the Claude plugin.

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
a pool of 38 reviewer skills (44 skills in all, with 6 builder skills)
before it is saved. Six core canary reviewers start first: spec
compliance, code quality, tests, lessons, documentation, and one that
tries to break the change. If any canary fails, the change is fixed and
the canary restarts; the other 32 wait. If all six pass, only the domain
reviewers for the files that changed start on the same frozen tree (for
example WordPress, XenForo, database, or screen checks; routine
checklists use a fast model, while code, adversarial, security, and spec
checks use the strong model). Each one looks at one thing. Reviewers only
read; they never run tests. Saves and uploads refuse until every needed
skill says PASS, naming the missing skill; the release check
(`lm-gate release`, planned, Baby Step 4b; until it exists, no release
can be made) will enforce all 44 skills: all 38 reviewers (the 12 core
reviewers, 2 process skills, and 24 skills for special areas) plus 6
builder skills (`lm-gate needed --full` prints that full list now).

- Example: a one-word typo fix in this manual checks 14 skills (6 builder
  skills, 6 core reviewers, documentation, and user-screen clarity), while
  a full release checks all 44 skills.
- A change to graphics-card (CUDA) code, a changed shortcut link or
  submodule, or a file name the gate cannot trust (for example a Windows
  short name like `ENGINE~1`) fails closed and checks all 44 skills plus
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
  unit tests.
- Every upload runs the unit tests and coverage on your PC. Today they
  take a few minutes, under the 15-minute limit (spec 00 3.1).
- Every night, GitHub runs everything heavy (a few hours, inside the
  4-hour limit, spec 00 3.1):
  mutation tests, fuzzing, race tests, benchmarks, integration, E2E
  once the screens exist, and, once the engine exists, Kani (which
  proves the key parts of the
  Rust engine cannot crash on bad input) and Lean 4 proofs (which prove
  the maths behind the scores is right).
- After every upload, GitHub runs the heavy tests too, but only on the
  parts of the code changed since the last heavy run that passed, plus
  every part that uses them. A docs-only upload outside the gate spec
  skips them; the unit tests still run on Linux and Windows. An upload
  that changes the gate, the workflows, the scripts, the hooks, the
  skills, the rulebooks, the gate spec, `go.mod`, `go.sum`, `go.work`,
  `lefthook.yml`, `.githooks/`, or `cmd/lm-gate/` tests everything. E2E
  is the exception: once the screens exist, it runs on every upload. A
  package folder the workflow cannot pass safely, or a Go file whose
  imports cannot be read, fails the scope instead of running less. For
  example, fixing a typo in a spec other than the gate spec takes
  minutes, not half an hour.
- An official release needs a full nightly run, or one you start by
  hand, on that exact version. A push run does not count.
- If a heavy job fails, it opens one issue for that job, naming the
  version, run, scope, and changed files when known. If the scope job
  itself failed, the issue says to read its log.
- Heavy tests never run on your PC. The one exception is the graphics
  card (GPU) work: GPU tests, GPU memory checks, and GPU speed tests
  need your RTX 3050, so an agent tells you before one starts (what,
  why, how long, how much video memory) and tells you the result
  after. It does not wait for your yes.
- The next change waits until GitHub's heavy run on the last one has
  passed. If it fails, nothing else is saved until it is fixed.
- An official release is blocked until every single check and
  reviewer has passed on that exact version.

Example: a restaurant tastes every changed dish before the next one is
cooked, tastes every dish at the nightly inspection, and opens a new
branch only after a full inspection.

## When the project is "red"

If a heavy test fails on GitHub, each failed job opens its own issue
labelled `ci-failure`. Work stops: the agents save nothing except the
fix, and wait until GitHub's heavy run on the fix has passed. Fix and
close every open issue; `main` stays red while any is open, apart from
an issue held for you and labelled `held-for-owner` after a green run,
which blocks only releases.
Then work carries on. No official release is made while an issue is open, so a
broken version never reaches your install. The README shows the
number of open failures.

Sometimes a heavy-test failure is not the project's fault: GitHub
lost its test machine, GitHub had an outage, or someone cancelled the
run. Then the agent re-runs that job once, notes the error on the
issue, tells you, and waits; work carries on once the re-run
passes and you mark the issue `held-for-owner` (open the issue, click
Labels, type `held-for-owner`, and click it; or close it). A lost
machine can hide a project bug (a job that uses up all
the memory), so if the machine is lost again on the re-run or within
30 days, or the log shows the job ran out of memory, CPU, or disk,
the agent looks for the bug and fixes it. If it finds none, it tells
you, and work stays stopped until a heavy run passes and you mark the
issue `held-for-owner` (the same Labels steps; or close it): you decide
whether to start a new heavy run on GitHub or wait for the nightly
one. To start one, open the repository on GitHub, click Actions,
choose Heavy, and click Run workflow, or ask the agent to run
`gh workflow run heavy.yml --ref main` for you. If
not-our-fault failures are the only kind on the issue since it last
opened, only you can close it, and no release is made until you do.
Example: if the oven breaks during an inspection, the chef re-runs
the test on another oven, but the manager signs off the report.

Every heavy run, the nightly one included, counts as "not passed"
until it finishes, so work also pauses for a few hours each night
while the nightly run checks the newest version, inside the 4-hour
limit (spec 00 3.1).

Three more cases come to you while work is stopped:

- GitHub never starts the heavy run for an upload. The agent starts
  one by hand, once, and tells you; if that one does not appear
  either, it tells you again and waits for you.
- The heavy run sits in GitHub's queue for hours. The agent tells you
  once, names the run, and keeps waiting.
- A saved change could not be uploaded because a check refused it,
  or the project turned red first. The agent keeps the work, saves nothing
  new, and asks you what to do with it.

## Troubleshooting

- The app does not start: run `lm status`, then `lm logs`.
- A connector fails: check the address, the read-only key, and the
  network. The app never writes to the site.
- A job is stuck: `lm jobs` shows the state. `lm stop` drains and saves.
- The cache is full: in the installed app (planned, spec 10),
  `lm cache prune` keeps the one cache folder under
  4,000,000,000 bytes (4 GB) and prunes files older than 7 days. The
  cache folder is `%LOCALAPPDATA%\Leviathan Meanders\cache\` on Windows
  and `~/.cache/leviathan-meanders/` on Linux. Deleting it is always
  safe; it only costs a slower next run.
  The 4 GB covers everything the app and its build tools leave behind:
  caches, build output, test files, and temporary files. Today the
  clean-up deletes single old files and never touches Go's own caches.
  From Baby Step 4b (planned) it removes whole items, such as one
  toolchain, never half of one, and warns when the cache passes 80%
  (3.2 GB).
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
  test pins the mutation step of the Heavy workflow word for word, so
  a fixed worker count cannot slip in. To change that step, change
  the same text in `internal/gate/cpu_plan_test.go` in the same
  commit.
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
