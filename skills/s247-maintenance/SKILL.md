---
name: s247-maintenance
description: List, check and (with approval) create, update or delete Site24x7 maintenance windows with s247cli. Use when the user asks whether a monitor is in maintenance, or wants a window scheduled, changed or removed. Writes are dry runs first and need --yes --expect.
---

# Maintenance windows

## When to use

- "Is X in maintenance?" or "What is scheduled this week?" (read).
- "Schedule a window for the DB patch" (write).

## Read

1. `s247cli maintenance list --status in_progress` (also `scheduled`, `completed`).
2. One monitor: `s247cli maintenance list --monitor <monitor_id>`. This matches only windows that
   list the monitor directly, not through a group or tag; check `--name` and the group/tag too.
3. Details: `s247cli maintenance get <maintenance_id>`.

## Write (create, update, delete)

1. Needs the write login: `s247cli auth login --write` (the user runs it). Exit 3 with
   `write_login_required` or `missing_write_scope` means this is missing.
2. Dry run, no `--yes`:
   `s247cli maintenance create --name "DB patch" --monitor <id> --type once --start-date 2026-12-20 --start-time 22:00 --end-date 2026-12-20 --end-time 23:00`
   It sends nothing, prints `diff`, `notes` and `plan_hash`, and exits 6 (`needs_confirmation`).
3. Show the `diff` to the user and get a clear yes for that plan.
4. Apply: repeat the same command with `--yes --expect <plan_hash>`.
5. Exit 6 `plan_changed`: live state moved. Show the new plan and ask again.
6. Delete needs the exact name: `s247cli maintenance delete <id> --confirm-name "DB patch"`, then
   `--yes --expect <plan_hash>`.
7. The result is read back. Exit 1 `verify_failed` means it was sent but did not match; tell the user.

Types: `once` (dates and times), `daily` (times), `weekly` (`--days`, `--duration` minutes).
Target with `--monitor`, `--group` or `--tag` (repeatable). At most 5 changes per apply.

## What to check

- Window times are in the account time zone unless `--tz` is given.
- `--perform-monitoring` (default true) keeps polling during the window.

## Anti-patterns

- Never pass `--yes` without approval of that exact plan in this conversation.
- Never skip `--expect`; a stale plan must be refused.
- Do not create a window to hide a real outage; check `s247cli status` first.
- Do not retry a failed write blindly; read the window back with `maintenance get`.

## Example

```sh
s247cli maintenance create --name "Nightly backup" --group 100000000000030 --type daily --start-time 01:00 --end-time 01:30
# exit 6, plan_hash abc123 -> user approves
s247cli maintenance create --name "Nightly backup" --group 100000000000030 --type daily --start-time 01:00 --end-time 01:30 --yes --expect abc123
```
