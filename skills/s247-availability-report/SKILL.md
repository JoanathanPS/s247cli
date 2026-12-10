---
name: s247-availability-report
description: Produce uptime, response-time and SLA numbers for Site24x7 monitors or groups with s247cli reports. Use when the user asks for availability, "how much downtime", performance trends, or whether the SLA was met. Read-only.
---

# Availability and SLA report

## When to use

- "Uptime of X over the last 7 days", "which locations fail most".
- Response-time trend. SLA met or missed for a group or monitor.

## Steps

1. Get the ID: `s247cli monitors list --name <part>`.
2. Availability up to now: `s247cli reports availability <monitor_id> --from 7d`.
   - Per location: add `--locations`.
   - Count maintenance as up: `--maintenance-as-up`.
   - Fixed calendar window: `--period last-month`, or `--from 2026-12-01 --to 2026-12-07`.
3. Response time: `s247cli reports performance <monitor_id> --from 7d --granularity daily`
   (`raw`, `hourly`, `daily`, `weekly`, `monthly`; `--points` adds series; `--location <id>`).
4. SLA: `s247cli reports sla availability --from 30d --failed`,
   `s247cli reports sla summary <group_id>`; also `reports sla response` and `reports sla composite`.
5. Define terms before quoting: `s247cli explain availability_pct`, `s247cli explain mttr`.

## What to check in the output

- `summary.availability_pct` is a share of `summary.monitored`, not of the whole window.
  If `summary.note` exists (monitor created or suspended inside the window), say so and quote
  `monitored` beside the percentage.
- Durations are to the minute; 3-decimal percentages are only as exact as that.
- Location `"0"` means all locations combined.
- SLA rows: `expected_pct` vs `achieved_pct`, and `result` (Success or the missed target).
- A stderr warning `window_ends_before_now` means the window stopped before now; re-run with `--from`.

## Anti-patterns

- `--period 7d` ends at midnight, so today is missing. For "last 7 days" use `--from 7d`.
- Do not average percentages across monitors yourself; use the group SLA summary.
- Do not report availability for a monitor with no data; check `status` and `state` first.
- Do not dump `--points` series into the answer; quote min, avg, max.

## Example

```sh
s247cli reports availability 100000000000001 --from 7d --locations
s247cli reports sla availability --from 7d --failed
```

Answer: "99.870% over 6d 23h monitored; Frankfurt had 3 failed polls; the SLA target of
99.9% was missed."
