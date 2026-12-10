---
description: Outage and alarm history, and failed polls.
---

# Outages and alarms

## Scope

What failed, when and for how long. Coverage groups: Outage and Alarms, Log Report. Read-only.

## Commands

```sh
s247cli reports outages <monitor_id> --from 7d
s247cli reports alarms --period today
s247cli reports alarms <monitor_id> --from 30d
s247cli logs monitor <monitor_id> --date 2026-12-07 --down
s247cli investigate <monitor_id>                # cause, impact, changes (see s247-investigate)
```

## Key concepts

- `s247cli explain outage`, `s247cli explain alarm`, `s247cli explain outage_type`,
  `s247cli explain down_reason`.
- Outages belong to one monitor and include maintenance. Alarms are down, trouble and critical
  events only. Not every outage is downtime.
- An open outage has no end time yet.

## Pitfalls

- Default windows differ: outages cover 7 days up to now, alarms 24 hours. Set `--from` explicitly.
- `--period Nd` stops at midnight; use `--from Nd` for "up to now".
- `logs monitor` covers 30 days and gives one row per poll time unless `--by-location`.

## API-only or blocked

Acknowledging or commenting on alarms, and other outage writes, are not available. RCA reports:
`s247cli api <path>`.
