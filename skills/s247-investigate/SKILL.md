---
name: s247-investigate
description: Explain why one Site24x7 monitor went down and what else is affected, using s247cli investigate. Use when the user asks "why did X go down", wants a root-cause style report for one monitor, or needs an incident write-up. Read-only; causes are inferred, never certain.
---

# Investigate one monitor

## When to use

- One monitor, one question: why did it fail, what is related, was anything changed first.
- An incident write-up for a person (`-o markdown`).

Not for listing many monitors or reporting on a fleet. Use `s247cli status` and
`s247cli reports alarms` for that, then investigate the one or two worst monitors.

## Steps

1. Find the monitor ID: `s247cli monitors list --name <part of name>`.
2. Confirm it is a real problem now: `s247cli status <monitor_id>`.
3. Run the report: `s247cli investigate <monitor_id>`.
   - Other window: `--days 90` (1 to 90), `--at <time>` (incident time),
     `--lookback 6h` (how far before the incident to look for changes).
   - One part only: `--sections deps,history` (also `alerting`, `activity`,
     `maintenance`, `automation`).
   - For sharing: `-o markdown > incident.md`.
4. Need exact values behind a claim: `s247cli reports outages <monitor_id> --from 7d`,
   `s247cli logs monitor <monitor_id> --down`.

## What to check in the output

- Lead with `data.conclusion` (first line of `data.summary`). Say "probably": causes are
  `likely` or `possible`.
- `dependencies.affected` are related monitors not up now. `dependencies.peers` is the whole
  group; do not list it.
- `activity.verdict`: did a Site24x7 change come before the incident? Events with
  `relevant: false` came after it and are not causes.
- `alerting.gaps` with high severity: nobody would have been told.
- `maintenance`: was the outage inside a window? Maintenance is not a failure.
- A section with status `partial` or `failed` has `errors`. Say that part is incomplete.
- `gaps` list what the API cannot show (external events, service map); give their `console_path`.

## Anti-patterns

- Do not use `investigate` for bulk listing; it makes several API calls per monitor.
- Do not present a cause as certain, or recommendations as applied. Nothing is changed.
- Do not paste the whole JSON; quote conclusion, times and counts.
- Unknown ID gives exit 4 (`not_found`); check it with `monitors list`.

## Example

```sh
s247cli monitors list --name checkout
s247cli investigate 100000000000001 --days 14 -o markdown
```

Answer: "Probably a failed health check on location X; no Site24x7 change before it; the
monitor is in no maintenance window; one alerting gap (no notification profile on the
group)."
