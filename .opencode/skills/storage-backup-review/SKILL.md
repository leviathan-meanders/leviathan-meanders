---
name: storage-backup-review
description: Use when a change touches disk paths, caches, the vault, backups, or upgrades. Checks the 4 GB one-root cache cap, 7-day prune, vault placement, and restore safety.
---

# Storage and backup review

Two places, two jobs: a small cache we can wipe, and a vault we must
never lose.

## Checklist

- Build and package caches live only under `./.cache/`.
- The one cache root has a hard cap of 4,000,000,000 bytes.
- Files older than 7 days are pruned on start.
- A full cache never blocks the app. It is wiped and rebuilt.
- Permanent data lives only in `../leviathan-meanders-vault/`.
- Models, database files, keys, logs, and backups are in the vault.
- No drive letter is hardcoded. Paths come from settings.
- A full disk pauses the job safely with no partial write.
- A database migration takes a backup first.
- A restore was tested, not just written down.
- Backups are outside the repo and outside the cache.
- Disk use is shown in the UI with a plain warning.
- Deleting a model frees disk only after its lease is released.

## What blocks

A change blocks when permanent data can land in the cache or the repo,
when the cache can exceed 4 GB or a tool writes a cache outside
the one root, or when a restore path is untested.

## Output

Report each finding as: file, line, problem, fix. End with one line:
`PASS` or `FAIL`.
