---
description: IT automations and their run logs; guarded create and update.
---

# Automation

## Scope

Actions that run when a monitor changes state. Coverage groups: IT Automation, IT Automation Logs.
Reads, plus `create` and `update` as guarded writes.

## Commands

```sh
s247cli automations list [--type invoke_url] [--name <part>]
s247cli automations get <action_id>
s247cli automations logs --failed [--date YYYY-MM-DD] [--action <action_id>]
s247cli automations create --name "Notify ops" --url https://hooks.example.com/site24x7
s247cli automations update <action_id> --timeout 30
```

## Key concepts

- `s247cli explain it_automation`, `s247cli explain automation_log`,
  `s247cli explain automation_action_type_code`, `s247cli explain automation_log_status_code`.
- Writes follow the same flow as maintenance: dry run, exit 6, then `--yes --expect <plan_hash>`.
  Needs `s247cli auth login --write`.

## Pitfalls

- Logs cover one day per call.
- Secrets and tokenised URLs are never printed; `--full` redacts them.
- The automations map (attach an automation to a monitor) is disabled: exit 2 `not_enabled`.
  Send the user to the Site24x7 console.

## API-only or blocked

The parameter reference has no endpoints. Delete and mapping are not available.
