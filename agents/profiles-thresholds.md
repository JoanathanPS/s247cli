---
description: Threshold, notification and location profiles and related alerting settings.
---

# Profiles and thresholds

## Scope

The rules that decide when a monitor changes status, who is told, and where it is polled from.
Coverage groups: Location Profiles, Threshold Profiles, Time-based Threshold Profiles, Enhanced
Notification Profiles. Read-only.

## Commands

```sh
s247cli monitor-profiles threshold list --type URL
s247cli monitor-profiles threshold get <profile_id>
s247cli monitor-profiles notification list --name <part>
s247cli monitor-profiles notification get <profile_id>
s247cli monitor-profiles location list
s247cli monitor-profiles location get <profile_id>
s247cli monitors get <monitor_id>            # which profiles it uses
```

## Key concepts

- `s247cli explain threshold_profile`, `s247cli explain threshold_rule`,
  `s247cli explain notification_profile`, `s247cli explain location_profile`,
  `s247cli explain comparison_operator`.
- Threshold profile type 3 is time based; `s247cli explain threshold_profile_type_code`.
- Threshold rules can have several shapes; the compact output normalises them.

## Pitfalls

- `--type` filters by monitor type, not profile type.
- A monitor with no notification profile alerts no one; check with `s247cli investigate <id> --sections alerting`.

## API-only or blocked

Resource Checks Profiles, Business Hours, Configuration Rules and Attribute Alert Groups:
`s247cli api <path>`. Profile writes and the parameter reference groups (no endpoints) are not available.
