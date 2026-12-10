# Endpoints used by `investigate`

Checked 2026-12-09 against the API reference (https://www.site24x7.com/help/api/,
crawled copy in the ontology workspace, `crawl/api/`) and live on the IN data center
with the default read scopes: two monitors (DNS), every call below answered,
0 errors. Live responses were not recorded; tests use the docs samples in
`testdata/fixtures/docs/` (file named in the last column).

| Endpoint | Version | Scope | Docs section | Fixture |
|---|---|---|---|---|
| `GET /monitors/{id}`, `/monitors/name/{name}` | 2.1 | Admin.Read | Monitors > Retrieve Monitor | `monitor.json` |
| `GET /monitors` | 2.0 | Admin.Read | Monitors > List Monitors | `monitors.json` |
| `GET /monitor_groups` | 2.1 | Admin.Read | Monitor Groups > List | `monitor_groups.json` |
| `GET /current_status` | 2.0 | Reports.Read | Current Status | `current_status.json` |
| `GET /reports/outage/{id}?period=50&start_date&end_date` | 2.0 | Reports.Read | Outage and Alarms > Get Outage Details of Monitor | `report_outage.json` |
| `GET /threshold_profiles/{id}` | 2.1 | Admin.Read | Threshold Profiles > Retrieve | `threshold_profile.json` |
| `GET /notification_profiles/{id}` | 2.0 | Admin.Read | Enhanced Notification Profiles > Retrieve | `notification_profile.json` (docs JSON had missing commas and `{}...` elisions; fixed) |
| `GET /user_groups/{id}` | 2.0 | Admin.Read | User Groups > Retrieve | `user_group.json` |
| `GET /third_party_services` | 2.0 | Admin.Read | Third Party Integrations > List | `third_party_services.json` (`{..}` elisions removed, `service_key` redacted) |
| `GET /mute_alerts` | 2.0 | Operations.Read | Monitors > Mute Monitor Alerts | `mute_alerts.json` |
| `GET /audit_logs?time_greater_than&time_less_than` | 2.0 | Operations.Read | Audit Logs > Retrieve Action | `audit_logs.json` |
| `GET /it_automation` | 2.0 | Operations.Read | IT Automation > List | `it_automation.json` (username and password redacted) |
| `GET /it_automation/log_report?date=yyyy-mm-dd` | 2.0 | Operations.Read | IT Automation Logs > Retrieve Action | `it_automation_log_report.json` |
| `GET /maintenance` | 2.0 | Operations.Read | Schedule Maintenances > List | `maintenance.json` |

## Notes and differences

- IT automation log `date` (fixed): the docs mark `date` (yyyy-mm-dd) as mandatory on
  `/it_automation/log_report`; earlier versions of `investigate` called it without.
  Now the activity and automation sections send one call per calendar day of their
  window, at most the 7 most recent days (for a longer window the report lists the gap
  `automation_log_older_days`), then merge the days and drop repeated runs (same action, time,
  monitor and reason). A day that fails is reported as a gap naming the day; the
  other days still count. Timezone: the docs do not say which zone `date` is read in,
  and the account zone is not known without another call. Days are taken in the zone
  of the run's `Now` (local time), the same rule as `automations logs`. Run times in
  the response carry the account offset (for example `+0530`) and the window check
  on `executed_time` still decides what is kept, so a zone mismatch can only move a
  run near midnight to the neighbouring day's call. Not yet checked live.

- Open outage (inferred): `/reports/outage/{id}` has no field saying an outage is still
  in progress. Live (IN, 2026-12-09), an outage in progress came back with `end_time`
  equal to the request's `end_date`, not empty. `investigate` treats an outage as open
  when the monitor is not up now and its end is missing or within 15 minutes of now;
  only then does it count locations down from `/current_status`. Ontology term
  `open_outage` (flag `inferred`).
- `/it_automation` list records carry `password`, `username` and `action_url`;
  `/third_party_services` carries `service_key`. The report never copies them.
- `/audit_logs` `modified_by` is a person's name. The report leaves it out.
- Audit `params`/`previous_params` are `k=v, k=v` strings; the report lists changed
  keys only, not values.
- Threshold `comparison_operator`: the constant table is not in the API reference,
  and the UI crawl (`crawl/ui/admin-configuration-profiles-threshold-and-availability.md`)
  only captured the profile list, not the form with the operator choice.
  Checked 2026-12-09 against all 72 threshold profiles of the live account
  (`GET /threshold_profiles`, read-only, not recorded):
  - 1 with `response_time_threshold_exceeds` 2000, `sku_util_high` 80,
    `hb_availability*` 5 to 60: only sensible as ">";
  - 2 with `DAYS_TO_EXPIRE` 30 and `apdex_threshold` 0.5: only sensible as "<";
  - 3 with `no_of_critical` / `no_of_trouble` 1: ">=" (at least one).

  So 1 = ">", 2 = "<", 3 = ">=" is consistent with every live value, but remains
  an inference. `investigate` keeps marking these findings "inferred".
- Maintenance status `I`/`C`/`V`, maintenance types and action rule constants come
  from Getting Started > Constants. IT automation action types come from
  IT Automation Parameters (1 Invoke URL, 2 Server Script, ... 48 Rotate Secret).
- Side-effect GETs are never called: `monitor/poll_now` (starts a poll) and
  `aws/external_id` (generates an ID) are refused by `s247cli api` too, and so is
  `device_key` (returns the account's secret device key).

## No public API (reported in `gaps`)

Dependency tree view, APM service maps, Layer 2 maps, ADDM, alert logs,
infrastructure events (stored in AppLogs per the help page), Azure activity logs
(AppLogs). See `docs/investigate-plan.md`.
