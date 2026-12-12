---
name: supply-chain-license-review
description: Use when a change adds a dependency, build file, runtime binary, or release config. Checks Apache-2.0 compatibility, pinned versions, SBOM, and known CVEs.
---

# Supply-chain and license review

Every box we bring into the kitchen must be allowed and inspected.

## Checklist

- Every dependency is compatible with Apache-2.0.
- No GPL, AGPL, or unknown-license code is copied in.
- No third-party code is pasted without its license and notice.
- Dependencies are pinned to an exact version and locked.
- Go uses `go.sum`. Node uses a lockfile.
- Portable runtime binaries have a pinned version, a checksum, and a
  source URL.
- A CycloneDX SBOM is generated for each release.
- No known critical or high CVE is introduced.
- The build is reproducible from a clean clone.
- No package manager from a banned runtime is used.
- A license change needs the owner's written approval.
- Release notes say what changed and what to do about it.

## What blocks

A change blocks on a GPL or unknown license, an unpinned dependency, a
critical CVE, or a binary with no checksum.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
