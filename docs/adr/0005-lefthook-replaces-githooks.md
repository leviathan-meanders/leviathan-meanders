# ADR-0005: Lefthook replaces the `.githooks/` folder

Status: Accepted
Date: 2026-12-10
Decided by: Owner
Replaces: the `.githooks/` Bash hooks and the
`git config core.hooksPath .githooks` step in `AGENTS.md` section 13.

## Owner decision

The owner wrote, in chat on 2026-12-10:

> also wire lefthook plus GoReleaser plus dagger

Asked how lefthook should fit beside the existing Bash hooks, the owner
chose: "Replace .githooks" — move the hook logic into `lefthook.yml`
and delete `.githooks/`.

## Context

Today four Bash files in `.githooks/` run the gate: `pre-commit` runs
Tier 1, `post-commit` verifies the receipt and auto-pushes `main`,
`pre-push` verifies every commit in the push range and runs the freeze
check and Tier 2, and `commit-msg` runs the red-`main` freeze check
before the commit is made. Each clone
must set `core.hooksPath` by hand. Lefthook is a small, single-binary
Git hook manager (MIT licence) that installs the hooks from one
checked-in config file, `lefthook.yml`.

Example: today each hook is a separate alarm clock you wind by hand.
Lefthook is one clock radio with every alarm on one panel.

## Decision

1. `lefthook.yml` at the repository root is the one owner of the Git
   hooks: `pre-commit`, `post-commit`, `pre-push`, and `commit-msg`.
2. `.githooks/` is deleted in the same commit that adds
   `lefthook.yml`. There is never a second hook set.
3. Every hook command stays Bash. Logic longer than a few lines lives
   in `scripts/hooks/*.sh` under the 400/60/80 law, and `lefthook.yml`
   only calls it. No PowerShell, no other shell.
4. The hook commands keep today's behaviour exactly: Tier 1 with the
   GNU `timeout` guard at commit, the red-`main` freeze check in
   `commit-msg`, receipt check and auto-push after commit, receipt
   check of the whole push range, the freeze check, and the Tier 2
   tests and coverage at push.
5. Lefthook is pinned by release and SHA-256 and installed only from
   the official release page. Its files live under `{CACHE_ROOT}`
   (ADR-0003).
6. `lefthook.yml`, `scripts/hooks/*.sh`, and the lefthook pin join the
   vault gate pins. Agents need the owner's written yes to edit them,
   as for `.githooks/` today.
7. The lefthook skip switches (the `LEFTHOOK=0` environment variable,
   `skip` and `only` options, and a local override file) are hook
   bypasses. The gate rejects a tracked `lefthook-local.yml` and any
   `skip` or `only` key in `lefthook.yml`.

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
- The move is gate code. It is done in Baby Step 4b, with tests, new
  pins, and a fresh review. Until it lands, `.githooks/` stays live and
  `AGENTS.md` says so.
- A new bypass to guard: `LEFTHOOK=0` skips every hook, the same as
  `--no-verify`. The local backstop is unchanged and still weak: a
  skipped hook is caught only by the next hooked push, and only remote
  branch protection can block a push that skips every hook (TC-22 and
  TC-64 in `specs/00-gates.md`).

## Alternatives considered

- **Keep `.githooks/` with `core.hooksPath`.** Simple and working, but
  the owner chose lefthook.
- **Lefthook as a thin runner over `.githooks/`.** Offered and not
  chosen. It would have kept two places that describe hooks.
- **pre-commit (the Python framework).** Banned. It needs Python.
- **Husky.** Needs Node.js at the repository root and a `package.json`
  just for hooks.

## Consequences

- Easier: one config file, `lefthook install` sets up a clone.
- Harder: `CheckBuildTools` (`internal/gate/build_tools_cfg.go`,
  `REQ-00-093`, `TC-99`) is now live at Tier 1 to enforce `lefthook`
  bypass and pin checks, while moving `.githooks/` to `lefthook.yml`
  and `scripts/hooks/` remains planned in Baby Step 4b.
- `AGENTS.md` section 13 changes from `core.hooksPath` to
  `lefthook install` when the move lands in Baby Step 4b.

## Rollback

Restore `.githooks/` from Git history, delete `lefthook.yml`, re-pin,
and set `core.hooksPath` again. The Bash logic is unchanged, so the
rollback is a file move.
