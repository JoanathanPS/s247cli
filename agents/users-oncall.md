---
description: Users, user groups and on-call schedules.
---

# Users and on-call

## Scope

Who exists, who is in which group, and who is on call. Coverage groups: Users, User Groups,
On-Call Schedules. Read-only. Scope `Site24x7.Account.Read` for users, `Site24x7.Admin.Read` for on-call.

## Commands

```sh
s247cli users list --group <user_group_id> [--role admin] [--name <part>]
s247cli users get <user_id>
s247cli users groups list
s247cli users groups get <user_group_id>
s247cli oncall list
s247cli oncall get <schedule_id>
```

## Key concepts

- `s247cli explain user_group`, `s247cli explain on_call_schedule`, `s247cli explain on_call_shift`,
  `s247cli explain monitor_alerts_user_group`.
- A shift alerts user groups, not single users.

## Pitfalls

- Email addresses are left out unless `--email`; phone numbers are never printed. Do not ask for them.
- Do not list every user; filter by group, role or name.

## API-only or blocked

User and group writes, and technician assignment, are not available. Do the change in the web console.
