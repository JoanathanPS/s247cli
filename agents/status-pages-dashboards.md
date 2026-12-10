---
description: Public status pages, their announcements, and Operations Dashboards.
---

# Status pages and dashboards

## Scope

Coverage groups: Status Pages, Operations Dashboards. Read-only.

## Commands

```sh
s247cli status-pages list [--name <part>]
s247cli status-pages get <status_page_id>
s247cli status-pages announcements <status_page_id> [--title <part>]
s247cli dashboards list [--name <part>]
s247cli dashboards get <dashboard_id>
s247cli status --group <group_id>            # live status behind a dashboard
```

## Key concepts

- `s247cli explain status_page`, `s247cli explain status_announcement`,
  `s247cli explain operations_dashboard`, `s247cli explain dashboard_selection`.
- A dashboard shows monitors or groups; use its group IDs with `status --group`.

## Pitfalls

- Share links and permalinks are left out on purpose; `--full` includes them. Never paste them
  publicly: anyone with the link can view.
- An unknown status page ID is exit 4; an empty announcement list for a real page is normal.
- `expiry_time` has an undocumented unit.

## API-only or blocked

Uptime Buttons: `s247cli api <path>`. Creating or editing pages, announcements or dashboards is not available.
