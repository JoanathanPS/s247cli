---
description: SLA results per monitor and group.
---

# SLA

## Scope

Whether SLA targets were met. Coverage group: SLA Reports (settings are api only). Read-only.

## Commands

```sh
s247cli reports sla availability --from 30d --failed
s247cli reports sla response --monitor <monitor_id>
s247cli reports sla composite --result Success
s247cli reports sla summary <group_id>
```

## Key concepts

- `s247cli explain sla_report`, `s247cli explain sla_summary`.
- Each row has `expected_pct`, `achieved_pct` and a `result`: Success, or the name of the missed target.
- `--failed` keeps rows whose result is not Success. Default window is 30 days.

## Pitfalls

- Response-time SLA rows have no `expected_pct`; read their `targets`.
- Use `--from 30d` for "up to now"; `--period 30d` ends at midnight.
- Do not average percentages across monitors; use `sla summary` for a group.

## API-only or blocked

SLA Settings (the definitions): `s247cli api <path>`. Creating or editing an SLA is not available.
