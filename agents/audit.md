---
description: Account audit log and AppLogs search.
---

# Audit and logs

## Scope

Who changed what, and experimental log search. Coverage group: Audit Logs (AppLog groups are api only).
Read-only.

## Commands

```sh
s247cli audit list --from 7d [--resource-type monitors] [--resource <id>]
s247cli logs search --query 'logtype="Infrastructure Events"' --from 7d
```

## Key concepts

- `s247cli explain audit_log`, `s247cli explain applog`, `s247cli explain applog_query`.
- `audit list` is the evidence for "did a change come before the incident".

## Pitfalls

- `audit list` defaults to 24 hours; pass `--from`.
- `logs search` is EXPERIMENTAL: the endpoint is not in the API reference. Say so when you use it.
  It returns at most 1000 entries; `--limit` is 1 to 1000.

## API-only or blocked

AppLog Log Types and Log Profiles: `s247cli api <path>`. Turning audit logging on or off is not available.
