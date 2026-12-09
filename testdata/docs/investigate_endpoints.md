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
| `GET /it_automation/log_report` | 2.0 | Operations.Read | IT Automation Logs > Retrieve Action | `it_automation_log_report.json` |
| `GET /maintenance` | 2.0 | Operations.Read | Schedule Maintenances > List | `maintenance.json` |

## Notes and differences

- `/it_automation` list records carry `password`, `username` and `action_url`;
  `/third_party_services` carries `service_key`. The report never copies them.
- `/audit_logs` `modified_by` is a person's name. The report leaves it out.
- Audit `params`/`previous_params` are `k=v, k=v` strings; the report lists changed
  keys only, not values.
- Threshold `comparison_operator`: the constant table is not in the API reference.
  1 is read as ">" and 3 as ">=" from the docs examples (response time 1000 ms with
  operator 1). Inferred.
- Maintenance status `I`/`C`/`V`, maintenance types and action rule constants come
  from Getting Started > Constants. IT automation action types come from
  IT Automation Parameters (1 Invoke URL, 2 Server Script, ... 48 Rotate Secret).
- Side-effect GETs are never called: `monitor/poll_now` (starts a poll) and
  `aws/external_id` (generates an ID) are refused by `s247cli api` too.

## No public API (reported in `gaps`)

Dependency tree view, APM service maps, Layer 2 maps, ADDM, alert logs,
infrastructure events (stored in AppLogs per the help page), Azure activity logs
(AppLogs). See `docs/investigate-plan.md`.
