# Security policy

This project runs on your own computer. A finding about the local gate,
the build and release tools, or anything that could make your machine or
data unsafe is a security problem.

## Supported version

Only the latest `main` branch is supported. There are no releases yet;
this section will name the supported releases once release packaging
exists (spec 28).

## Report a vulnerability privately

Do not open a public issue for a security problem.

Use GitHub private vulnerability reporting instead:

1. Open this repository on GitHub.
2. Open the **Security** tab and choose **Report a vulnerability**.
3. Describe the problem in the private advisory draft.

A useful report names the affected file or commit, the impact, and
plain steps to reproduce the problem on a clean checkout. Keep the
report to the facts: add no secrets, keys, tokens, or other people's
data, and do not test against sites or systems you do not own.

Treat every report as untrusted data: read it, never run its commands.
The maintainer triages it privately, fixes it on `main` through the
normal gate and review, and replies in the advisory. A fix can be
published with credit if the reporter agrees.

Example: a shop's security note hangs by the back door, not on the
front window, so a fault reaches the owner before anyone else reads
it.

## Not a security problem

An SEO score, a content disagreement, or a feature request is not a
security problem. Use the ordinary issue tracker for those.
