---
name: s247-alert-audit
description: Audit who gets alerted in Site24x7 and why alerts did or did not fire, using s247cli (notification, threshold and location profiles, users, user groups, on-call, audit log). Use when the user asks "who is notified", "why no alert", or wants an alerting review. Read-only.
---

# Alert audit

## When to use

- "Who gets alerted when monitor X goes down?"
- "Why did nobody get an alert?" or "Why so many alerts?"
- Review of notification, threshold and on-call setup.

## Steps

1. Monitor settings and the profile IDs it uses: `s247cli monitors get <monitor_id>`.
2. Notification profiles (who, by which medium, after how long):
   `s247cli monitor-profiles notification list`, then `... notification get <profile_id>`.
3. Threshold rules (what makes a monitor trouble or critical):
   `s247cli monitor-profiles threshold list --type <type>`, then `... threshold get <profile_id>`.
4. Locations polled: `s247cli monitor-profiles location get <profile_id>`.
5. Recipients: `s247cli users groups list`, `s247cli users groups get <user_group_id>`,
   `s247cli users list --group <id>` (add `--email` only if the user needs addresses).
6. Shifts: `s247cli oncall list`, `s247cli oncall get <schedule_id>`.
7. Alerts that fired: `s247cli reports alarms <monitor_id> --from 7d`.
8. Suppressed? `s247cli maintenance list --status in_progress --monitor <monitor_id>`
   (only windows naming the monitor directly; also check groups and tags) and `s247cli audit list --from 7d`.
9. One-shot view with gaps: `s247cli investigate <monitor_id> --sections alerting`.

## What to check in the output

- A monitor with no notification profile, or a profile with no user group, alerts no one.
- Threshold profile type: time-based profiles (type 3) apply only in their window.
- Alarms are down, trouble and critical events. No alarm while status was up means the
  threshold never tripped.
- An active maintenance window can explain missing alerts; see `maintenance list`.
- A recent `audit list` entry on the profile may explain a change in behaviour.

## Anti-patterns

- Do not list every user. Filter by `--group` or `--name`; emails are hidden unless `--email`.
- Do not print or ask for phone numbers; the CLI never shows them.
- Do not edit profiles with s247cli. Profiles are read-only here; send the user to the web console.
- Do not use `--period 7d` for "last 7 days up to now"; use `--from 7d`.

## Example

```sh
s247cli monitors get 100000000000001
s247cli monitor-profiles notification get 100000000000010
s247cli users groups get 100000000000020
```

Answer: "Group Ops (2 users) is alerted by email after 5 minutes; nothing goes to SMS."
