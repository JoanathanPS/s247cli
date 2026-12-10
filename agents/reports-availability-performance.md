---
description: Availability and response-time reports for monitors, plus per-poll logs.
---

# Availability and performance reports

## Scope

Uptime percentages and response-time statistics for one monitor, and the poll log behind them.
Coverage groups: Availability Summary Reports, Performance Reports, Log Report. Read-only.

## Commands

```sh
s247cli reports availability <monitor_id> --from 7d [--locations] [--maintenance-as-up]
s247cli reports availability <monitor_id> --period last-month
s247cli reports performance <monitor_id> --from 7d --granularity daily [--points] [--location <id>]
s247cli logs monitor <monitor_id> --down            # last 30 days only
s247cli logs monitor <monitor_id> --from 6h --by-location
```

## Key concepts

- `s247cli explain availability_pct`, `s247cli explain monitored_time`, `s247cli explain granularity`,
  `s247cli explain perf_p95`.
- Availability is a share of monitored time (up + down + maintenance), not of the window.
  `summary.note` says when the monitor existed for only part of it.
- Location `"0"` means all locations combined.

## Pitfalls

- `--period 7d` ends at midnight, so today is missing. For "last 7 days up to now" use `--from 7d`.
  A `window_ends_before_now` warning on stderr says this happened.
- Durations are to the minute, so percentages are only that exact.
- `--points` and `--metrics` are large; summarise instead of pasting.

## API-only or blocked

Group, type, tag and all-monitor forms of these reports, plus Basic Availability, Summary, Step
Summary, Busy Hours, Health Trend, Forecast, Top N, Bottom N, FQDN, Security and RCA reports: use
`s247cli api <path> -q key=value`. Basic Availability is wrong while an outage is open, so the
CLI uses the summary endpoint. Custom Reports are write-only and not available.
