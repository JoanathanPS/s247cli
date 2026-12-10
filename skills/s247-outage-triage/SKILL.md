---
name: s247-outage-triage
description: Triage what is down in Site24x7 right now and what happened recently, using s247cli status, outages, alarms and poll logs. Use when the user asks "what is down", "what alerted today", or wants outage history. Read-only.
---

# Outage triage

## When to use

- "What is down right now?" or "What alarmed today?"
- Outage history of one monitor, or a failing-poll check.

## Steps

1. Down now: `s247cli status` (counts plus problem monitors, worst first).
   - Narrow: `--status down,critical`, `--type URL`, `--group <group_id>`.
   - One monitor by location: `s247cli status <monitor_id>`.
   - Group tree: `s247cli monitors groups view <group_id>`.
2. Alarms across the account: `s247cli reports alarms --period today`
   (or `--from 24h`; add a monitor ID for one monitor).
3. Outages of one monitor: `s247cli reports outages <monitor_id> --from 7d`.
4. Failed polls: `s247cli logs monitor <monitor_id> --down` (last 30 days only; add
   `--by-location` for per-location results).
5. Pick the worst monitor and run `s247cli investigate <monitor_id>` (see s247-investigate).
6. Rule out noise: `s247cli maintenance list --status in_progress`.

## What to check in the output

- `meta.truncated: true` means more rows exist; filter, do not just raise `--limit`.
- Status is the last poll's result; state (active, suspended) is whether it is polled.
- Outages include maintenance and are per monitor. Alarms are down, trouble and critical only.
- Check `reason` or the down reason and the duration before you call it an incident.

## Anti-patterns

- Do not use `--period 7d` for outages up to now; use `--from 7d`.
- Do not run `investigate` over every down monitor; triage first, investigate one.
- Do not claim "nothing happened" before checking for a `window_ends_before_now` warning.
- Do not treat a maintenance outage as downtime.

## Example

```sh
s247cli status --status down,critical
s247cli reports outages 100000000000001 --from 3d
```

Answer: "2 monitors down: api (down 14 min, reason: connection timeout) and cdn (trouble)."
