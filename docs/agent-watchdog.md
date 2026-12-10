# Agent watchdog

Purpose: no review or worker subagent hangs.

## Rules

- Poll each running subagent at most 5 minutes apart (300 seconds).
  Never wait 15 minutes.
- A completion notification is healthy. Re-arm the timer for the next
  wave.
- After 5 minutes with no result, send one status prompt to the same
  session.
- After 10 minutes with no result, stop the subagent and respawn it with
  the same brief and the findings so far.
- Never skip a mandatory review. Wait, nudge, or switch models. Never
  mark a missing review as PASS.
- Record a stalled subagent as a GitHub issue labelled `stalled`, with
  the wave, session ID, start time, last output, and the action taken.
- The parent records the final reviewer session ID and wave for each of
  the 18 gate skills in the receipt. Process-skill, Claude-check, and
  stalled or replacement sessions go in the review report.
- At most 4 reviewers run at once: 12 reviewers in waves of 4, 4, and 4.

## Why 5 minutes

Meanders used 300-second liveness polls. A review that has produced no
token in 5 minutes is either stuck or reading a very large file. One
nudge resolves the ambiguity. Waiting 15 minutes wastes a whole wave.

## What is not allowed

- Killing a subagent without recording it.
- Reusing a stalled session's partial answer as PASS.
- Shrinking a wave to hide a hang.
- A reviewer running `git push`, `git commit`, or any remote write.
  Reviewers are read-only.

## Stalled issue format

Title: `[WATCH] <wave> <skill> stalled`

Body:

- Wave and session ID
- Start time and last output time
- Last line of output
- Action: nudged, respawned, or stopped
- Replacement session ID, if any
