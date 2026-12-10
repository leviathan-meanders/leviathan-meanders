# ADR-0010: WSL is banned

Status: Accepted
Date: 2026-12-10
Decided by: Owner
Replaces: nothing. It sharpens `AGENTS.md` hard law 3 (Bash only) and
hard law 9 (platforms).

## Owner decision

The owner wrote, in chat on 2026-12-10:

> ban wsl and building things in wsl

## Context

On Windows, "Bash" can mean two different programs: Git Bash (a
native Windows program) or WSL (the Windows Subsystem for Linux, a
Linux virtual machine inside Windows). Our targets are native Windows
11 and native Linux. A build or test run inside WSL is neither, so its
result proves nothing about either platform.

This was a live bug, found on 2026-12-10. On the development machine,
`C:\Windows\System32\bash.exe` (the WSL launcher) comes before Git
Bash on the `PATH`. A bare `bash scripts/tier2.sh` started WSL, which
had no Linux installed, printed a help message, and returned. The
calling script read that as a pass. The hooks had the same risk,
because they ran `timeout ... bash "$SCRIPT"`.

Example: testing a car for the UK by driving it in a simulator set to
Germany. It drives, but it tells you nothing about UK roads.

## Decision

1. WSL is banned for building, testing, running the gate, and running
   the app. On Windows, Bash means Git Bash. On Linux, it means the
   system Bash.
2. No tracked file calls `wsl`, `wsl.exe`, or the WSL `bash.exe`
   launcher, and no doc tells a reader to use WSL.
3. Scripts and hooks never start a bare `bash`. They run child scripts
   with `"$BASH"`, the Bash that is already running, so `PATH` order
   cannot swap in WSL.
4. `scripts/gate.sh`, `scripts/tier2.sh`, and `scripts/ci-check.sh`
   refuse to run inside WSL:
   they check `WSL_DISTRO_NAME`, `WSL_INTEROP`, and the kernel release
   name, and fail with a plain-English reason.
5. The Windows targets stay native Windows 11 x64. The Linux targets
   stay native Ubuntu 24.04 and Debian 12 x64, never a WSL
   distribution.

## Cost

- Nothing to install. Git Bash is already required.
- A gate scan for `wsl` tokens in tracked scripts is planned in Baby
  Step 4b. Until it exists, reviewers check by hand.

## Alternatives considered

- **Allow WSL for Linux testing on a Windows machine.** Rejected by the
  owner. It is not a real Linux target, and it hides `PATH` mistakes.
- **Fix only the `PATH`.** Rejected. A `PATH` is per-machine and
  per-shell; `"$BASH"` and the refusal check work everywhere.

## Consequences

- Linux testing runs on GitHub's Ubuntu runners or a native Linux
  machine.
- The first Baby Step 4a `tier2.sh` and `gate.sh` runs of 2026-12-10,
  which a bare `bash` sent to WSL, are void. They were re-run in Git
  Bash.

## Rollback

Write a new ADR, remove the refusal check, and say which WSL uses are
allowed. Keep `"$BASH"`; it is correct either way.
