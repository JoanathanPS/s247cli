---
description: Scheduled maintenance windows: read, and dry-run-first writes.
---

# Maintenance

## Scope

Windows during which monitors are in maintenance. Coverage group: Schedule Maintenances.
Reads, plus `create`, `update` and `delete` as guarded writes.

## Commands

```sh
s247cli maintenance list --status in_progress [--monitor <id>] [--name <part>]
s247cli maintenance get <maintenance_id>
s247cli maintenance create --name "DB patch" --monitor <id> --type once --start-date 2026-12-20 --start-time 22:00 --end-date 2026-12-20 --end-time 23:00
s247cli maintenance update <maintenance_id> --end-time 23:30
s247cli maintenance delete <maintenance_id> --confirm-name "DB patch"
s247cli apply <plan.json>
```

## Key concepts

- `s247cli explain scheduled_maintenance`, `s247cli explain maintenance_mode`,
  `s247cli explain maintenance_time`, `s247cli explain maintenance_type_code`.
- Writes: dry run prints `diff` and `plan_hash` (exit 6); apply with `--yes --expect <plan_hash>`.
  Needs `s247cli auth login --write`. Delete also needs `--confirm-name`. At most 5 changes.
- `--plan-out plan.json` saves a plan for `apply`.

## Pitfalls

- `--monitor` on `list` matches windows naming the monitor directly, not through a group or tag.
- Never `--yes` without approval of that plan. Exit 6 `plan_changed`: re-show and ask again.
- Maintenance time is excluded from availability unless `--maintenance-as-up`.

## API-only or blocked

None for windows. Other changes (monitors, profiles, groups) are not available.
