---
name: web-app-runtime-review
description: Use when a change touches packaging, install, uninstall, start, stop, update, or runtime binaries. Checks the installed local web app on Windows and Linux.
---

# Web app runtime and lifecycle review

We ship an installed local web app, not a portable folder and not a
container. It must install, start, stop, update, and uninstall cleanly
on Windows and Linux.

## Checklist

- A signed Windows installer exists and uses Add/Remove Programs.
- Linux `.deb` and `.rpm` packages exist, plus a tarball with
  `install.sh`.
- The installer never needs Docker, Java, Python, or system PostgreSQL.
- Bundled runtimes are PostgreSQL 19 + AGE + pgvector, NATS, Temporal,
  the Rust engine, and the CUDA kernels.
- Program files go to the correct platform folder.
- Data goes to the vault folder outside the program files.
- The cache goes to the user cache folder, the one root, at most
  4,000,000,000 bytes, 7-day prune.
- Start works from the tray on Windows and `lm start` or a systemd user
  unit on Linux.
- Stop drains jobs, checkpoints, stops the child processes, and
  releases RAM and VRAM.
- Stopped means 0% CPU, RAM, and VRAM. No child process survives.
- Uninstall removes program files and shortcuts, and asks before
  deleting the vault.
- Update is in place, keeps the vault and cache, and rolls back on
  failure.
- No background service runs when the app is stopped.
- No public network listener. Bind `127.0.0.1` only.
- A second instance refuses to start or joins the first.
- The version and build are visible in the UI and the CLI.

## What blocks

A change blocks on a hidden background service, a public bind, a child
process that survives stop, an uninstall that can delete the vault
without asking, or an update that can lose data.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
