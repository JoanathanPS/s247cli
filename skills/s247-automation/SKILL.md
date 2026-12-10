---
name: s247-automation
description: Inspect IT automations in Site24x7 and their run logs, and (with approval) create or update a webhook-style automation with s247cli. Use when the user asks if an automation ran or failed, or wants one created or changed. Writes are dry runs first; mapping an automation to a monitor is disabled.
---

# IT automations

## When to use

- "Did the automation run?" "Which ones failed today?"
- Create or change an automation that calls a URL when a monitor changes state.

## Read

1. `s247cli automations list` (filter `--name`, `--type invoke_url`).
2. `s247cli automations get <action_id>`. Secrets and tokens in URLs are never printed.
3. Runs: `s247cli automations logs --failed` (one day; `--date YYYY-MM-DD`, `--action <action_id>`).
4. Context for a monitor: `s247cli investigate <monitor_id> --sections automation`.

## Write (create, update)

1. User runs `s247cli auth login --write` once.
2. Dry run: `s247cli automations create --name "Notify ops" --url https://hooks.example.com/site24x7`.
   It sends nothing, prints `diff` and `plan_hash`, exit 6.
3. Show the `diff` and get approval for that plan.
4. Apply: same command plus `--yes --expect <plan_hash>`.
5. Update: `s247cli automations update <action_id> --timeout 30`, same dry-run, then `--yes --expect`.
6. Methods: POST (default), GET, PUT, DELETE, PATCH, HEAD. Timeout 1 to 90 seconds.

## What to check

- `automations logs` status: failed runs and their response; one day per call.
- After a write, the CLI reads the object back; exit 1 `verify_failed` means a mismatch.

## Anti-patterns

- The automations map to monitors is disabled (exit 2, `not_enabled`). Do not try to
  attach an automation to a monitor with the CLI or `api`; tell the user to do it in the
  Site24x7 console.
- Never pass `--yes` without approval of the exact plan; never skip `--expect`.
- Do not paste a webhook URL that carries a token; use example hosts when explaining.
- Do not create an automation that calls an internal URL the user did not give you.

## Example

```sh
s247cli automations logs --failed --date 2026-12-08
s247cli automations update 100000000000040 --timeout 30
# exit 6 -> user approves -> same command with --yes --expect <plan_hash>
```
