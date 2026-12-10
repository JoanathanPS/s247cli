---
description: AI-detected anomalies in monitors and groups.
---

# Anomalies

## Scope

Unusual behaviour flagged by Site24x7. Coverage group: Anomaly. Read-only.

## Commands

```sh
s247cli anomalies list --from 7d [--type URL]
s247cli anomalies monitor <monitor_id> [--severity <level>]
s247cli anomalies group <group_id>
```

## Key concepts

- `s247cli explain anomaly`, `s247cli explain anomaly_severity`.
- `anomalies list` is a dashboard, `{monitors, groups, truncated}`, not a flat list, so there is no `meta.count`.

## Pitfalls

- Default window is 24 hours; use `--from`, not `--period Nd`, for "up to now".
- An anomaly is a hint, not an outage. Confirm with `reports outages` or `reports performance`.

## API-only or blocked

Anomaly settings and confirmation writes are not available.
