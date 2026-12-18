# ADR-0006: GoReleaser packages releases under Buck2

Status: Accepted
Date: 2026-12-10
Decided by: Owner
Replaces: nothing. It adds a release packager below the Buck2 build
graph (ADR-0002).

## Owner decision

The owner wrote, in chat on 2026-12-10:

> also wire lefthook plus GoReleaser plus dagger

Asked what role GoReleaser should have, the owner chose: "Release
packager under Buck2" — Buck2 builds, and GoReleaser only packages and
signs releases.

## Context

A release needs archives, Linux `.deb` and `.rpm` packages, checksums,
and an SBOM (software bill of materials: the list of every component
inside the release). GoReleaser (open-source edition, MIT licence)
does this for Go programs and has built-in `nfpm` support for Linux
packages. Buck2 already owns building (ADR-0002), so two build graphs
must not compete.

Example: Buck2 bakes the cake. GoReleaser boxes it, labels it, and
writes the ingredient list.

## Decision

1. GoReleaser is the release packager. It runs only at release time,
   after Buck2 has built every binary.
2. GoReleaser does not compile. Its `builds` use prebuilt binaries
   produced by Buck2 (the `prebuilt` builder), so Buck2 stays the one
   build graph.
3. It produces archives, `.deb` and `.rpm` packages, checksums, and an
   SBOM. The Windows installer is owned by
   `specs/28-install-and-lifecycle.md` (old spec 10); GoReleaser only
   boxes its output.
4. These GoReleaser features are off: Docker images, Docker manifests,
   Ko, Snapcraft, publishers, announcers, blob uploads, and any cloud
   upload. Releases are local. Uploading a release is a separate human
   step.
5. GoReleaser is pinned by release and SHA-256 and installed only from
   the official release page. Its files live under `{CACHE_ROOT}`
   (ADR-0003).
6. `.goreleaser.yaml` follows the 400/80 config law and joins the gate
   pins.

### The pin

Release `v2.20.5` (stable) from the official `goreleaser/goreleaser`
GitHub releases, as published by GitHub:

| Asset | Compressed size (bytes) | SHA-256 of the asset |
|---|---:|---|
| `goreleaser_Windows_x86_64.zip` | 30,119,958 | `0fc5d2d9b4d4fb28c624a6f3b046b56c452506338ba2db5f616ce839994c9fb8` |
| `goreleaser_Linux_x86_64.tar.gz` | 29,330,627 | `ec0820f23721d75a7ab89286ef21d5bcc4693c499c8a4e2872de34bc7289fa7f` |

Nightly builds are never used. The unpacked binary size is measured on
the first pinned fetch and added here in the same commit.

## Cost

- One more pinned tool, about 30 MB compressed per platform.
- A `prebuilt` build setup: GoReleaser must be told where Buck2 put
  each binary. A wrong path fails the release, not silently.
- The `prebuilt` builder must be available in the open-source edition
  at the pinned version. If it is not, Baby Step 6 stops and asks the
  owner rather than letting GoReleaser compile.

## Alternatives considered

- **GoReleaser as the builder.** Rejected. It would be a second build
  graph beside Buck2.
- **nfpm alone plus Bash.** Smaller, but checksums, SBOM, and archives
  would be hand-written.
- **No packager until spec 28 (old 10).** Offered and not chosen.

## Consequences

- Easier: one command boxes a release for both platforms.
- Harder: one more config file to keep in step with Buck2 output paths.
- The Tier 1 `CheckBuildTools` (`checkGoReleaserConfig`) packaging-only
  guard (`builder: prebuilt`, `release.disable: true`) is live today,
  while no release is claimed until spec 28 (old 10) and the release
  job exist.

## Rollback

Delete `.goreleaser.yaml` and the pin, and write the packaging steps in
Bash. Buck2 output is unchanged.

## Amendment 2026-12-15: automatic release upload

The owner changed decision 4 on 2026-12-15. After `lm-gate release`
passes on the exact release commit, the release files and their
SHA-256 checksums upload to GitHub Releases automatically, with no
separate human step. GoReleaser still never uploads: its publishers,
announcers, and cloud uploads stay off. A separate step, written by
spec 28 (old 10), uploads the boxed files with `gh release` after the
gate passes, and refuses when the gate has not passed on that commit.
Spec 28 (old 10) owns the step, its time limit, and its failure
message; spec 00 §3.9.2 owns the gate it waits for.
