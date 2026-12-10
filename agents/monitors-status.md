---
description: Read monitors, their configuration and their current status, and tags.
---

# Monitors and status

## Scope

Monitor configuration (`monitors`), what is up or down now (`status`, `watch`) and tags.
Coverage groups: Monitors, Current Status, Tags. Read-only.

## Commands

```sh
s247cli status                              # counts plus problem monitors, worst first
s247cli status --status down,critical --type URL
s247cli status <monitor_id>                 # one monitor, per location
s247cli status --group <group_id>
s247cli monitors list --name <part> --type URL --state active
s247cli monitors get <monitor_id | exact name>
s247cli tags list --name <part>
s247cli tags monitors <tag_id>
s247cli watch --interval 30                 # interactive terminal only
```

## Key concepts

- `s247cli explain monitor_status`, `s247cli explain monitor_state`, `s247cli explain monitor_type`.
- Status is the last poll's result (up, down, trouble, critical, ...). State is whether the
  monitor is polled (active, suspended).
- IDs are long numeric strings; pass them exactly as listed. `monitors get` also takes an exact name.

## Pitfalls

- Lists stop at 100. Check `meta.truncated`, then filter (`--name`, `--type`, `--status`).
- `--full` returns raw records and is much larger; use it only when the compact fields lack something.
- `watch` needs a terminal; agents use `status` in a loop.

## API-only or blocked

- `monitors/{id}/monitor_groups`, `mute_alerts`, `monitors/steps/{id}` and group or type counts:
  `s247cli api <path>`.
- `monitor/poll_now` and `aws/external_id` are refused (side effects). Monitor writes are not available.
