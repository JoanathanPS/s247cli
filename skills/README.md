# Task skills

Short, task-shaped playbooks for agents that use s247cli. Each folder holds one `SKILL.md`
with when to use it, the commands, what to check, and what to avoid. Read the root
[SKILL.md](../SKILL.md) first for output format, exit codes and the write flow.

| Skill | Use it for | Writes |
|---|---|---|
| [s247-investigate](s247-investigate/SKILL.md) | Why one monitor went down and what else is affected | no |
| [s247-alert-audit](s247-alert-audit/SKILL.md) | Who is alerted, and why an alert did or did not fire | no |
| [s247-maintenance](s247-maintenance/SKILL.md) | Check, schedule, change or remove maintenance windows | dry run, then `--yes --expect` |
| [s247-availability-report](s247-availability-report/SKILL.md) | Uptime, response time and SLA numbers | no |
| [s247-outage-triage](s247-outage-triage/SKILL.md) | What is down now, and recent outages and alarms | no |
| [s247-automation](s247-automation/SKILL.md) | IT automations, their runs, and guarded create or update | dry run, then `--yes --expect` |

Per-area guides (scope, concepts, pitfalls, api-only commands) are in [../agents](../agents/README.md).

A test (`TestDocsCommandsExist`) checks that every `s247cli ...` command and flag written in
these files exists, so the docs fail CI when a command is renamed.
