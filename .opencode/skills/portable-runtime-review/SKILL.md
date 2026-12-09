---
name: portable-runtime-review
description: Use when a change touches packaging, runtime binaries, startup, shutdown, or upgrades. Checks the portable no-installer design, on-demand start, and clean close. Replaces the container deployment review.
---

# Portable runtime review

We ship a folder, not an installer. We ship one binary per runtime, not
a container.

## Checklist

- No container runtime. No image. No compose file.
- No installer, no service, no registry entry, no scheduled task.
- Every runtime is a portable binary under `runtime/`.
- Every runtime is pinned and checksummed.
- Nothing starts until the user asks for it.
- The app owns one Windows Job Object with kill-on-close.
- Every child process is in the job and dies with the app.
- Start is under 3 seconds on a warm cache.
- Close releases RAM, VRAM, ports, and files.
- Nothing listens on a public interface. Bind `127.0.0.1` only.
- Port 7777 is checked before use.
- An upgrade keeps the vault and never deletes user data.
- A failed upgrade rolls back to the previous folder.
- A first run creates the vault and the cache safely.
- A second instance refuses to start or joins the first.

## What blocks

A change blocks on a background service, a public bind, a child
process that survives close, or an upgrade that can lose the vault.

## Output

Report each finding as: file, line, problem, fix. End with one line:
`PASS` or `FAIL`.
