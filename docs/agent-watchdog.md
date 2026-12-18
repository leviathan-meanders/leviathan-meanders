# Agent watchdog

Purpose: no review or parallel coding subagent, and no background task
(shell command, workflow run, or CI watch), hangs silently.

Example: a kitchen timer rings every 3 minutes so a cook never forgets
a pot on the stove. If nothing changes after 6 minutes, you swap the
pot. If the backup stalls too at 10 minutes, you call the head chef.

## Rules

- Arm a live coordinator timer (`schedule`, `DurationSeconds: 180`,
  `TimerCondition: "any"`) when launching every review wave (Wave 1
  canary and Wave 2 follow-on) and every parallel coding wave.
- A completion notification is healthy. Re-arm the `180s` timer for the
  agents still running.
- **3 minutes (`180s`) silent:** check subagent states, send one status
  nudge via `send_message` to every still-running or waiting agent, and
  re-arm the `180s` timer.
- **6 minutes (`360s`) silent:** kill the stalled subagent, log it in
  review notes and a GitHub issue labelled `stalled`
  (`[WATCH] <run> <skill> stalled`), and respawn a fresh session on the
  same frozen pack (or disjoint file lease) with a fresh `180s` timer.
- **10 minutes (`600s`) wave cap:** if a replacement also stalls, stop
  and escalate to the owner.
- **Read-only tool rule for reviewers:** Reviewers use `read_file` only
  on the review pack and MUST NOT run shell commands (`run_command`).
  Tier 1 already runs mechanical checks (`400/60/80` limits), so
  blocking shell calls avoids shell-quoting stalls like issue `#19`.
- Never skip a mandatory review. Wait, nudge, respawn, or switch
  models. Never mark a missing review as PASS.
- Record a stalled subagent as a GitHub issue labelled `stalled`, with
  the skill, session ID, start time, last output, and the action taken.
- The parent records the final session ID and review run ID for
  every skill the change needs in the receipt: the path-scoped required
  skills (up to all 52 skills on a release or fail-closed tree), plus
  `misra-safety-rules/review` when spec 00 §3.2 asks for it. Only
  Claude-check sessions and stalled or replacement sessions go in the
  review notes.
- The 14 canary reviewers start first (Wave 1). After all fourteen PASS, the
  needed subset of the other 32 starts at once on the same tree
  (Wave 2). Reviewers only read: they run no tests, no builds, and no
  shell commands, so a quiet reviewer is reading, never waiting for a
  test machine or stuck in shell quoting.

## Every background task, not only subagents

Owner order, 2026-12-15 (spec 00 REQ-00-134, E-143, L-053). The same
3, 6, and 10 minute rule covers every task an agent starts and does
not watch line by line: a background shell command, a workflow run,
and a CI watch such as `gh run watch`.

Example: you put bread in the oven and a load in the washer. You set
one timer for each, not one timer for the bread only.

- Start every long shell command through the watchdog script:
  `"$BASH" scripts/watch-run.sh HARD IDLE LOG -- COMMAND ARGS`.
  `HARD` is about twice the normal time. It is always under the outer
  stop (a hook limit or a workflow `timeout-minutes`), so the
  watchdog fires first and the log is saved. Spec 00 §3.1 owns this
  sizing rule. `IDLE` is 300, or equal to `HARD` when the step is
  quiet on purpose (spec 00 E-143).
- `LOG` must sit under `{CACHE_ROOT}` (`.cache/` in development, for
  example `.cache/logs/`). The watchdog keeps a temp folder next to
  the log. A hard kill (SIGKILL) can leave that folder behind, and
  under `{CACHE_ROOT}` the 7-day prune clears it. Make the log's
  folder first, and give each run its own log.
- The script stops the whole process tree and exits 124 (hard limit)
  or 125 (idle limit) with one plain-English `WATCH FAIL` line and
  the last log line. Treat 124 and 125 as a failure, never as a pass.
  A command can exit 124 or 125 by itself, so trust the `WATCH FAIL`
  line, not the code alone.
- Jobs always finish (owner, 2026-12-15). Set `WATCH_MAX` to a cap
  under the outer stop, and a run that wrote to its log in the last
  `WATCH_RECENT` seconds (60 by default) when it reaches `HARD` gets
  more time, up to that cap. A stall still stops
  it at `IDLE`. If a step is stopped, resume it from its last
  checkpoint in smaller batches (fewer shards, less parallel work);
  never call it a pass. Example: a slow oven gets ten more minutes
  while the bread is still rising, but not if the oven went cold.
- Arm the same `180s` coordinator timer when a background task
  starts.
- **3 minutes silent:** read the task's log tail (for a CI run,
  `gh run view RUN`), and re-arm the `180s` timer. One look, no
  restart.
- **6 minutes silent:** with no log growth, stop the task (never a
  heavy run on GitHub) with the agent's own task stop.
  Note it in a GitHub issue labelled `stalled` titled
  `[WATCH] <task> stalled`, and start it once more with a fresh timer.
  Never cancel a heavy run (`heavy.yml`), even an obsolete one: let it
  finish, because a cancel opens `ci-failure` issues with no
  repository cause (spec 00 §3.9.1). Stop only the local watch.
- **10 minutes cap:** if the second try also stalls, stop and tell
  the owner in plain English: what ran, the last log line, and what
  was tried.
- A step whose own limit is longer (Tier 2, a mutation shard) is
  still checked at 3 and 6 minutes by reading its log. "Silent" means
  the log did not grow, not that the task is still running. A step
  that is quiet on purpose is judged by its own limits and its
  process, not by its log alone. Tier 2 prints its own heartbeat
  while its shards run (spec 00 §3.4), so its log grows during a
  healthy run.
- Never wait on a background task with a bare sleep loop or with no
  timer. Never re-run a stalled task more than once without telling
  the owner.
- Multi-agent work (review waves, parallel coding waves, and drafting
  with an adversarial check) runs through a workflow, never through
  hand-launched agents (the owner may start each outside agent by
  hand in its own clone; the board gives it its work), with up to the
  harness's active subagent cap: 8 active agents at once today, and 32
  when the harness supports 32 (owner, 2026-12-16; never more than 32),
  whose test runs
  share the cores through `lm-coord` (rulebook section 14, spec 00
  §3.14): one full test script at a time under the test lock, which
  each agent takes itself; other
  agents cap their test threads at the core share the board
  reports. A claim or lock whose agent goes silent past its lease is
  freed by the board with a note naming that agent.
- Known limit: on Windows, Git Bash cannot see a native grandchild (a
  test binary started by `go.exe`); it ends at its own inner limit,
  such as `go test -timeout`, until the Job Object supervisor lands.

## Why 3m, 6m, and 10m

A read-only reviewer or disjoint worker that stays silent for 3 minutes
is either reading a large pack or stuck on a tool call. One `send_message`
nudge checks liveness without wasting 15 minutes. If a session stays
silent at 6 minutes, killing and respawning it recovers the wave, and
the 10-minute wave cap escalates repeated stalls to the owner.

## What is not allowed

- Launching a review wave or parallel coding wave without arming the
  `180s` watchdog timer.
- Reviewers running `run_command` or any shell, build, or test command.
- Killing a subagent without recording it.
- Reusing a stalled session's partial answer as PASS.
- Dropping a reviewer from the review to hide a hang.
- A reviewer running `git push`, `git commit`, or any remote write.
  Reviewers are read-only.
- Starting a long background command, workflow run, or CI watch
  without the watchdog script and a `180s` timer.
- Reporting a run stopped at exit 124 or 125 as passed.
- Cancelling a heavy run (`heavy.yml`), even an obsolete one.
- Launching a multi-agent wave by hand instead of through a workflow
  (outside agents the owner starts in their own clones are not a wave).

## Stalled issue format

Title: `[WATCH] <run> <skill> stalled`

Body:

- Review run ID (or wave ID) and session ID
- Start time and last output time
- Last line of output
- Action: nudged, respawned, or stopped
- Replacement session ID, if any
