# Agent watchdog

Purpose: no review or worker subagent hangs.

## Rules

- Poll each running subagent at most 5 minutes apart (300 seconds).
  Never wait 15 minutes.
- A completion notification is healthy. Re-arm the timer for the
  reviewers still running.
- After 5 minutes with no result, send one status prompt to the same
  session.
- After 10 minutes with no result, stop the subagent and respawn it with
  the same brief and the findings so far.
- Never skip a mandatory review. Wait, nudge, or switch models. Never
  mark a missing review as PASS.
- Record a stalled subagent as a GitHub issue labelled `stalled`, with
  the skill, session ID, start time, last output, and the action taken.
- The parent records the final session ID and review run ID for
  every skill the change needs in the receipt: the path-scoped required
  skills (up to all 44 skills on a release or fail-closed tree), plus
  `misra-safety-rules/review` when spec 00 §3.2 asks for it. Only
  Claude-check sessions and stalled or replacement sessions go in the
  review notes.
- The 6 canary reviewers start first. After all six PASS, the needed
  subset of the other 32 starts at once on the same tree. Reviewers only
  read: they run no tests and no builds, so a quiet reviewer is reading,
  never waiting for a test machine.

## Why 5 minutes

Meanders used 300-second liveness polls. A review that has produced no
token in 5 minutes is either stuck or reading a very large file. One
nudge resolves the ambiguity. Waiting 15 minutes holds up the whole
review.

## What is not allowed

- Killing a subagent without recording it.
- Reusing a stalled session's partial answer as PASS.
- Dropping a reviewer from the review to hide a hang.
- A reviewer running `git push`, `git commit`, or any remote write.
  Reviewers are read-only.

## Stalled issue format

Title: `[WATCH] <review run> <skill> stalled`

Body:

- Review run ID and session ID
- Start time and last output time
- Last line of output
- Action: nudged, respawned, or stopped
- Replacement session ID, if any
