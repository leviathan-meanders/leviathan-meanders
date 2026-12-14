# ADR-0005: Lefthook replaces the `.githooks/` folder

Status: Accepted (live; Brick E1, 2026-12-14)
Date: 2026-12-10
Decided by: Owner
Replaces: the `.githooks/` Bash hooks and the manual hook-folder setting
step in `AGENTS.md` section 13.

## Owner decision

The owner wrote, in chat on 2026-12-10:

> also wire lefthook plus GoReleaser plus dagger

Asked how lefthook should fit beside the existing Bash hooks, the owner
chose: "Replace .githooks" — move the hook logic into `lefthook.yml`
and delete `.githooks/`.

## Context

Before Baby Step 4b (Brick E1), four Bash files in `.githooks/` ran the
gate: `pre-commit` ran Tier 1, `commit-msg` ran the red-`main` freeze
check before the commit was made, `post-commit` verified the receipt
and auto-pushed `main`, and `pre-push` verified every commit in the
push range and ran the freeze check and Tier 2. Each clone had to set
`core.hooksPath` by hand. Lefthook is a small, single-binary Git hook
manager (MIT licence) that runs the hooks from one checked-in config
file, `lefthook.yml`.

Example: earlier each hook was a separate alarm clock you wound by hand.
Lefthook is one clock radio with every alarm on one panel.

## Decision

1. `lefthook.yml` at the repository root is the one owner of the four
   Git hooks: `pre-commit`, `commit-msg`, `post-commit`, and `pre-push`.
   It includes `no_auto_install: true` so Lefthook never overwrites the
   fail-closed hook files.
2. `.githooks/` is deleted in the same commit that adds `lefthook.yml`
   and `scripts/hooks/`. There is never a second hook set.
3. Every hook command stays Bash. Logic lives in `scripts/hooks/*.sh`
   under the 400/60/80 law, and `lefthook.yml` calls each script by its
   path (so its `#!/usr/bin/env bash` starts Bash even when `sh` is
   `dash`), starting child scripts with `"$BASH"`. Git hook positional
   arguments (`commit-msg` message file, `pre-push` remote name and URL)
   pass through `LM_HOOK_ARGC`, `LM_HOOK_ARG1`, and `LM_HOOK_ARG2`
   environment variables exported by the hook stubs instead of Lefthook
   `{1}`/`{2}` placeholders (avoiding unquoted `sh -c` word-splitting
   and shell injection). No PowerShell, no other shell.
4. The hook commands keep the same behaviour: Tier 1 with the GNU
   `timeout` guard at `pre-commit`, the red-`main` freeze check at
   `commit-msg`, receipt check and auto-push at `post-commit`, and
   receipt check of the whole push range, freeze check, and Tier 2 tests
   and coverage at `pre-push`.
5. Lefthook is pinned by release and SHA-256 and downloaded only from
   the official release page into `{CACHE_ROOT}/tools/lefthook-2.3.2/`
   (`./.cache/tools/lefthook-2.3.2/` in development, ADR-0003).
   `scripts/hooks/install.sh` checks the SHA-256 pin, makes the binary
   read-only (`chmod 0555`) so the 7-day whole-unit cache prune keeps
   it, refuses an unpinned `lefthook` on `PATH`, runs
   `lefthook install --reset-hooks-path`, and verifies `core.hooksPath`
   is unset.
6. `scripts/hooks/stubs.sh` replaces the four hook files Lefthook wrote
   with fail-closed files that refuse any `LEFTHOOK*` bypass switch in
   the environment, verify the pinned binary's SHA-256 on every run
   (ignoring `PATH`), export `LM_HOOK_ARG*`, and `exec` only the pinned
   binary.
7. `lefthook.yml`, `scripts/hooks/*.sh`, and the lefthook pin are in the
   vault gate pins. Agents need the owner's written yes to edit them.
8. Bypass guards: the gate rejects any `skip` or `only` key in
   `lefthook.yml` (via a strict line reader), any second or local
   Lefthook config (tracked or on disk), any `.githooks/` file, any
   `LEFTHOOK*` bypass token in scanned files, and any `core.hooksPath`
   write outside `scripts/hooks/install.sh`.

### The pin

Release `v2.3.2` from the official `evilmartians/lefthook` GitHub
releases, as published by GitHub:

| Asset | Size (bytes) | SHA-256 |
|---|---:|---|
| `lefthook_2.3.2_Windows_x86_64.exe` | 15,517,696 | `8d32b83d93abf30d89de7d45151ab4311cf97c187d7e7db8ddec9549d4517558` |
| `lefthook_2.3.2_Linux_x86_64` | 15,032,480 | `1e3fa8e82f7088a3a80811d32c2aeab3867b010c0fc184ef29cea8973a2caab4` |

These are uncompressed binaries, so the size above is the exact binary
size.

## Cost

- One more pinned binary, about 15 MB per platform.
- Landed in Baby Step 4b (Brick E1) with tests, pins, and review.
- `LEFTHOOK=0` or other `LEFTHOOK*` environment switches are stopped
  fail-closed by the `stubs.sh` hook files (`HOOK FAIL`). If hooks are
  skipped completely (`--no-verify` or a missing install), a local commit
  is caught by the next hooked push, and remote branch protection on
  GitHub remains the final backstop (TC-22 and TC-64 in
  `specs/00-gates.md`).

## Alternatives considered

- **Keep `.githooks/` with `core.hooksPath`.** Simple and working, but
  the owner chose lefthook.
- **Lefthook as a thin runner over `.githooks/`.** Offered and not
  chosen. It would have kept two places that describe hooks.
- **pre-commit (the Python framework).** Banned. It needs Python.
- **Husky.** Needs Node.js at the repository root and a `package.json`
  just for hooks.
- **Lefthook `{1}`/`{2}` placeholders.** Rejected because Lefthook
  interpolates them unquoted into `sh -c`; `LM_HOOK_ARG*` env vars from
  `stubs.sh` pass positional arguments safely.

## Consequences

- Easier: one config file, `"$BASH" scripts/hooks/install.sh` sets up
  a clone and resets any old `core.hooksPath`.
- Harder: the gate enforces `CheckBuildTools` (`REQ-00-093`, `TC-99`),
  `CheckHooks` and `CheckLefthookDisk` (`internal/gate/lefthook.go`,
  `lefthook_read.go`), and `CheckHooksPath` (`internal/gate/hookspath.go`).
- `AGENTS.md` section 13 now points to `"$BASH" scripts/hooks/install.sh`
  and bans setting `core.hooksPath` anywhere else.

## Rollback

Restore `.githooks/` from Git history, delete `lefthook.yml` and
`scripts/hooks/`, re-pin, and point `core.hooksPath` at `.githooks/`
again. The Bash logic is unchanged, so the rollback is a file move.
