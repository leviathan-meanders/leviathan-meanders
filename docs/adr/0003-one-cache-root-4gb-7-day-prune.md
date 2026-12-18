# ADR-0003: One cache root, 4 GB, 7-day prune

Status: Accepted
Date: 2026-12-10
Decided by: Owner
Replaces: the 2 GB cache cap in `AGENTS.md` hard law 8, section 9.1,
and section 11.3, and REQ-00-013 as first written in
`specs/00-gates.md`.

## Owner decision

The owner wrote, in chat on 2026-12-10:

> ONE BUILD-CACHE ROOT, 4 GB, 7-DAY PRUNE.
>
> - All build caches live under one logical cache root:
>   `{CACHE_ROOT}`.
> - Development: `./.cache/`.
> - Installed: the user cache folder.
> - Hard cap: 4,000,000,000 bytes (4 GB decimal).
> - Prune files older than 7 days automatically.
> - Go, Cargo, rustup, Buck2, pnpm, npm, Gremlins, cargo-mutants, and
>   every other tool write under this root. No scattered caches in home
>   directories.
> - The cache must be one place, not two. The gate and the installed
>   app must measure and prune the same root.
> - The old 2 GB rule is superseded.

Later the same day, the owner added:

> we should also keep build caches and tests, artefacts under tight
> control also add a skill for build caches so that we never blow past
> 4 gig disk storage.

and then:

> make the build-cache-budget skill mandatory too

## Context

The old rule capped `./.cache/` at 2 GB. Rust, Buck2, and the Angular
toolchain each keep large caches. A Rust target folder alone can pass
2 GB. Worse, most tools write to the home folder by default, so the
real disk use was spread over many places that no check measured.

Example: one cupboard with a size label is easy to keep tidy. Ten
drawers in ten rooms are not, even if each drawer is small.

## Decision

1. There is one logical build-cache root, written `{CACHE_ROOT}`.
2. In development, `{CACHE_ROOT}` is `./.cache/` in the checkout.
3. In an installed app, `{CACHE_ROOT}` is the user cache folder:
   `%LOCALAPPDATA%\Leviathan Meanders\cache\` on Windows and
   `~/.cache/leviathan-meanders/` on Linux.
4. The hard cap is 4,000,000,000 bytes (4 GB decimal). The entry cap
   stays as owned by REQ-00-013 in `specs/00-gates.md`.
5. Files older than 7 days are pruned automatically.
6. Every tool writes its cache under `{CACHE_ROOT}`: Go build and
   module caches, Cargo home and target folders, rustup, Buck2 caches
   (its output folder and daemon home follow item 11), pnpm store,
   npm cache, Gremlins, cargo-mutants,
   cargo-fuzz corpora, and any later tool. The environment variable
   list is owned by `specs/01-architecture.md`.
7. The gate and the installed app measure and prune the same root with
   the same values. The scheduled cache-prune workflow uses the same
   4 GB and 7-day values.
8. A second tracked cache root is a gate failure.

### Tight control (added 2026-12-10)

9. The 4 GB budget covers everything a build or a test leaves on disk:
   caches, build outputs, test temp files, coverage files, benchmark
   reports, fuzz corpora and crash files, mutation output, and tool
   state. Each one lives under `{CACHE_ROOT}`, or it is on the short
   list in item 11 and counted against the same cap.
10. Every build and test script points the temp folder into the
    cache: `TMPDIR`, `TMP`, `TEMP`, and `GOTMPDIR` all name
    `{CACHE_ROOT}/tmp`. On Windows, native tools get the Windows form
    of the path.
11. Three folders cannot be moved by any supported setting. They stay
    in place, count against the cap, and are bounded:
    - `buck-out/` at the repository root (the name is hard-coded in
      Buck2). Buck2's own stale clean removes outputs unused for 7
      days.
    - `ui/node_modules/` must sit next to `package.json`. It holds
      only links; the package bytes live in the pnpm store under
      `{CACHE_ROOT}`.
    - The Buck2 daemon home folder. Spec 01 redirects it or records
      it as an owner-approved exception.
12. Each tool's own limit is switched on where one exists: Go's build
    cache trim, Cargo's automatic cache clean, Buck2's stale clean,
    the CUDA compute-cache size cap, `pnpm store prune`, and npm's log
    cap. Spec 01 owns the exact variables and values. Parallel
    mutation testing runs few enough jobs that its peak disk use stays
    under the cap.
13. Pruning is safe. It removes whole units, never half of one: a
    toolchain, a module version, a crate's sources, a tool's run
    folder. The order is: each tool's own clean, then whole units
    unused for 7 days, then the oldest units until the total is under
    the cap. Nothing is pruned while a build or test holds the cache
    lock.
14. The gate warns at 80% of the cap (3,200,000,000 bytes), so a full
    disk never comes as a surprise.
15. On GitHub, each job caches one folder that mirrors `{CACHE_ROOT}`;
    `setup-go`'s own cache is off (applies as workflows add multi-tool
    caches; see Consequences). Test reports and coverage are
    written to `{CACHE_ROOT}/artifacts/` and uploaded from there only,
    with a 7-day retention. GoReleaser's `dist` folder lives in the
    cache.
16. A build output is never committed. The gate already blocks
    binaries; `.gitignore` lists every output folder.
17. The `build-cache-budget` skill is a mandatory reviewer on every
    commit. It lands in the skills step after Baby Step 4a.

Example: one cupboard with a size label, a tidy-up rota, and a rule
that nobody leaves boxes in the hall.

The vault is not a cache. It holds permanent data and is never pruned.

## Cost

- Disk: up to 4 GB instead of 2 GB. The reference machine has 45 GB
  free, so this is about 9% of the free space.
- Rebuild time: a 7-day prune means a cold build after a week away.
- Setup: every tool needs its cache variable set. A missed variable
  writes to the home folder. A cache audit test must catch that.
- Some tools (for example rustup or the Buck2 daemon) keep small state
  files outside their cache by default. Spec 01 must redirect each one
  or record it as an owner-approved exception.

## Alternatives considered

- **Keep 2 GB.** Rejected by the owner. A Rust and Buck2 build does not
  fit.
- **No cap.** Rejected. The disk on the reference machine is shared
  with OBS recordings.
- **Separate caps per tool.** Rejected. Many small caps are hard to
  reason about, and the total is what fills a disk.
- **Two roots, one for development and one for install, both always
  measured.** Rejected. The owner asked for one place.

## Consequences

- Easier: one number, one folder, one prune rule, one check.
- Harder: every new tool must be wired to the root before it is used.
- The gate value changes from the old Bash gate default of
  2,097,152 KB (2 GiB) to 4,000,000,000 bytes in
  the same baby step as this ADR, so the code and the rule agree.
- The second-root check, stray-output check (a `target/`, `dist/`, or
  other build folder outside `{CACHE_ROOT}` and the item 11 list
  fails), counting `buck-out/` and `ui/node_modules/` in the cap,
  whole-unit pruning with the cache lock, the 80% warning
  (3,200,000,000 bytes), `TMPDIR`/`TMP`/`TEMP`/`GOTMPDIR` redirection
  to `{CACHE_ROOT}/tmp`, and the home-write unit audit test
  (`TestCacheAuditNoHomeWrites`) are live in the gate (Tier 1 and Tier 2).
- Automated Tier 3 CI build-leak auditing (`Cache audit`) and the
  installed user-folder cache check (`specs/28-install-and-lifecycle.md`,
  old spec 10) remain Tier 3 / future checks; CI cache and artifact
  settings also apply as workflows add those build tools.
- Whole-unit pruning removes whole old units (skipping while a build or
  test holds the cache lock) while never deleting a read-only file
  (Go makes its extracted toolchain and module folders read-only) and
  never removing files inside `.cache/go-build` or `.cache/go-mod`. Go
  trims its build cache itself, and a lost `.ziphash` or `.mod` file
  makes Go treat a module as half-downloaded; with `GOPROXY=off` the
  gate build could not fetch it again. The module cache is cleaned only
  as a whole unit (`go clean -modcache`).
- Model files and the search index are not cache. They live in the
  vault (ADR-0011), so the prune never deletes them.
- The 200,000-entry cap (REQ-00-013) was set before Rust, pnpm, and
  Buck2 caches joined the root. Baby Step 4b / spec 01 re-measures a
  full cache once those tools are wired and either keeps the cap with a
  recorded basis or changes the one owning value in spec 00.

## Rollback

Write a new ADR, change REQ-00-013, the gate constant, the cache-prune
workflow, and the user manual in one commit. Lowering the cap may force
a prune of a warm cache; that only costs a rebuild.

## Amendment (2026-12-15): agent clones share the one root

Decided by: Owner, in chat on 2026-12-15 (one clone per outside agent;
spec 00 §3.14). Each outside coding agent works in its own clone
`leviathan-meanders-<agent>` beside the main checkout. Its `.cache` is
a link (a junction on Windows, a symlink on Linux) to the main
checkout's `.cache`, so every clone writes into the same single cache
root under the same 4,000,000,000-byte cap and 7-day prune. The gate
accepts that one link only in a folder named `leviathan-meanders-*`,
only when it resolves to `../leviathan-meanders/.cache`, and only when
that target is a real folder; every other link at or in the cache is
still refused (spec 00 TC-238, E-152).
The shared cap covers the shared `.cache`; output folders beside it
in a checkout (`buck-out/`, `ui/node_modules/`, both planned) are
counted per checkout until they move under the shared root (spec 00
E-155).

Example: four cooks in four kitchens still share one pantry, and the
pantry has one size limit.
