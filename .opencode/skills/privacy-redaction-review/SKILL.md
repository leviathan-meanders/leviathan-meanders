---
name: privacy-redaction-review
description: Use before every commit to prove no real site names, domains, account IDs, keys, or personal data appear in the diff. Checks placeholders and redaction.
---

# Privacy and redaction review

The repo is public. The owner's real life is not.

## Checklist

- No real site names, domains, or subdomains.
- No hosting provider, account ID, bucket name, or region that points
  at the owner.
- No audience country, language, or real forum topic list.
- No email, name, IP, or user ID in code, tests, fixtures, or logs.
- No API keys, tokens, cookies, or connection strings.
- No machine path such as `{USER_HOME}\Documents`.
- Examples use neutral topics and `{SITE_DOMAIN}`, `{FORUM_ROOT}`,
  `{DATA_ROOT}`, `{VAULT}`.
- Logs redact personal data before writing.
- Test fixtures are synthetic, not copied from a real site.
- Secrets live only in `../leviathan-meanders-vault/.env`.
- The diff passes the forbidden-string scan.

## What blocks

A change blocks on any real identifier, secret, or unredacted personal
data, even in a comment or a test name.

## Output

Report each finding as: file, line, problem, fix. End with one line:
`PASS` or `FAIL`.
