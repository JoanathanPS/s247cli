---
description: APM Insight applications and instances, and Real User Monitoring applications.
---

# APM and RUM

## Scope

Application performance and real user experience. Coverage groups: APM Insight Applications and
Instances, RUM Applications. Read-only.

## Commands

```sh
s247cli apm apps [--name <part>] [--window D]
s247cli apm app <application_id>
s247cli apm instances --app <application_id>
s247cli rum apps [--type web]
s247cli rum app <application_id> --date 2026-12-01
```

## Key concepts

- `s247cli explain apm_application`, `s247cli explain apm_time_window`, `s247cli explain rum_application`.
- Window: `--window` H (default), H3, H6, hD or D; or `--date YYYY-MM-DD` (wins over `--window`).
- Apdex is 0 to 1. RUM splits users into satisfied, tolerated and frustrated.

## Pitfalls

- Keys, license keys and report URLs are never printed; `--full` redacts them.
- The API does not document the unit of RUM `response_ms`; do not state one.

## API-only or blocked

APM Metrics, Traces, Reports, JVM and IIS, Agent Configurations, and the RUM metrics, top N, graph,
transaction, JS error and resource reports: `s247cli api <path>`. APM and agent-config writes are not available.
