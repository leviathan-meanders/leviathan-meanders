# ADR-0007: Dagger stays banned

Status: Accepted
Date: 2026-12-10
Decided by: Owner
Replaces: nothing. It confirms the container ban in `AGENTS.md` hard
law 4 and supersedes the old Meanders Dagger pipeline decision.

## Owner decision

The owner wrote, in chat on 2026-12-10:

> also wire lefthook plus GoReleaser plus dagger

Told that Dagger runs every pipeline inside a container engine, the
owner chose: "Keep it banned" — record Dagger as rejected, because it
needs a container runtime and Buck2 already owns the build graph.

The owner's take-over brief of the same day also said to supersede
Dagger material from the old repositories and not bring it forward.

## Context

Dagger is a pipeline tool. Every Dagger pipeline runs inside the Dagger
engine, which is a container (BuildKit). The rulebook bans container
runtimes. Buck2 is already the top-level build graph (ADR-0002), and
GitHub Actions runs the non-secret checks.

Example: Dagger is a removal van that only drives on a road we closed.
We already have a van (Buck2) that uses the open road.

## Decision

1. Dagger is not used. No `dagger.json`, no Dagger module, and no
   Dagger SDK code enter the repository.
2. The old Meanders Dagger pipeline material is superseded, not copied.
   `docs/merge-inventory.md` (planned, Baby Step 4c) will mark it superseded with this ADR.
3. The container ban stays in force.

## Cost

None beyond what Buck2 and GitHub Actions already cost. We give up
Dagger's identical local and CI runs; Buck2 local builds and pinned
GitHub Actions cover that need without containers.

## Alternatives considered

- **Allow Dagger and lift the container ban for it.** Offered and not
  chosen. It would add a container engine to a 16 GB machine, more
  disk under the cache cap, and a second build graph.
- **Wrap Dagger behind Buck2.** Still needs the container engine.

## Consequences

- One build graph (Buck2), no container engine to install, stop, or
  update.
- The gate's container check keeps rejecting container files, and the
  Tier 1 `CheckBuildTools` gate check (`internal/gate/build_tools.go`,
  `REQ-00-089`, `TC-94`) now blocks `dagger.json`, `dagger.cue`, and
  `.dagger/`.

## Rollback

Write a new ADR that lifts the container ban for Dagger. That needs
changes to hard law 4, `specs/00-gates.md`, the gate, and the install
spec, because the app would then need a container engine.
