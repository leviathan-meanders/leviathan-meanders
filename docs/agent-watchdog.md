# Agent watchdog

Purpose: no review or parallel coding subagent hangs silently.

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
  skills (up to all 44 skills on a release or fail-closed tree), plus
  `misra-safety-rules/review` when spec 00 §3.2 asks for it. Only
  Claude-check sessions and stalled or replacement sessions go in the
  review notes.
- The 6 canary reviewers start first (Wave 1). After all six PASS, the
  needed subset of the other 32 starts at once on the same tree
  (Wave 2). Reviewers only read: they run no tests, no builds, and no
  shell commands, so a quiet reviewer is reading, never waiting for a
  test machine or stuck in shell quoting.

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

## Stalled issue format

Title: `[WATCH] <run> <skill> stalled`

Body:

- Review run ID (or wave ID) and session ID
- Start time and last output time
- Last line of output
- Action: nudged, respawned, or stopped
- Replacement session ID, if any
