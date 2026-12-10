# T8 endpoints: the read commands added with the API coverage map

These endpoints were checked against https://www.site24x7.com/help/api/ (path, version header, scope and response shape), using the crawl of the reference from 2026-12-09 and 2026-12-10. The base URL is `https://www.site24x7.<dc>/api`.

**Not yet checked live.** No login was available, so every command below was built from the docs samples in `testdata/fixtures/docs` and tested against them. Where the real response differs, the compact output may miss a field. Re-record with a login before relying on the shapes.

| Command | Endpoint | Version | Scope | Docs section | Fixture |
|---|---|---|---|---|---|
| tags list | GET `/tags` | 2.0 | Site24x7.Admin.Read | List of all Tags | `testdata/fixtures/docs/tags.json` |
| tags get | GET `/tags/{id}` | 2.0 | Site24x7.Admin.Read | Retrieve Tag | `testdata/fixtures/docs/tag.json` |
| tags monitors | GET `/tags/{id}/monitors` | 2.0 | Site24x7.Admin.Read | Retrieve Monitor IDs Associated with the Tag | `testdata/fixtures/docs/tag_monitors.json` |
| monitor-profiles threshold list | GET `/threshold_profiles` | 2.1 | Site24x7.Admin.Read | List Threshold Profiles | `testdata/fixtures/docs/threshold_profiles.json` |
| monitor-profiles threshold get | GET `/threshold_profiles/{id}` | 2.1 | Site24x7.Admin.Read | Retrieve Threshold Profile | `testdata/fixtures/docs/threshold_profile.json` |
| monitor-profiles notification list | GET `/notification_profiles` | 2.0 | Site24x7.Admin.Read | List Notification Profiles | `testdata/fixtures/docs/notification_profiles.json` |
| monitor-profiles notification get | GET `/notification_profiles/{id}` | 2.0 | Site24x7.Admin.Read | Retrieve Notification Profile | `testdata/fixtures/docs/notification_profile.json` |
| monitor-profiles location list | GET `/location_profiles` | 2.0 | Site24x7.Admin.Read | List of all Location Profiles | `testdata/fixtures/docs/location_profiles.json` |
| monitor-profiles location get | GET `/location_profiles/{id}` | 2.0 | Site24x7.Admin.Read | Retrieve Location Profile | `testdata/fixtures/docs/location_profile.json` |
| users list | GET `/users` | 2.0 | Site24x7.Account.Read | List of all Users | `testdata/fixtures/docs/users.json` |
| users get | GET `/users/{id}` | 2.0 | Site24x7.Account.Read | Retrieve User | `testdata/fixtures/docs/user.json` |
| users groups list | GET `/user_groups` | 2.0 | Site24x7.Admin.Read | List of all User Groups | `testdata/fixtures/docs/user_groups.json` |
| users groups get | GET `/user_groups/{id}` | 2.0 | Site24x7.Admin.Read | Retrieve User Group | `testdata/fixtures/docs/user_group.json` |
| maintenance list | GET `/maintenance` | 2.0 | Site24x7.Operations.Read | List Maintenance | `testdata/fixtures/docs/maintenance.json` |
| maintenance get | GET `/maintenance/{id}` | 2.0 | Site24x7.Operations.Read | Retrieve Maintenance | `testdata/fixtures/docs/maintenance_one.json` |
| automations list | GET `/it_automation` | 2.0 | Site24x7.Operations.Read | List Automations | `testdata/fixtures/docs/it_automation.json` |
| automations get | GET `/it_automation/{id}` | 2.0 | Site24x7.Operations.Read | Retrive Automation | `testdata/fixtures/docs/it_automation_one.json` |
| automations logs | GET `/it_automation/log_report` | 2.0 | Site24x7.Operations.Read | Retrieve Action | `testdata/fixtures/docs/it_automation_log_report.json` |
| audit list | GET `/audit_logs` | 2.0 | Site24x7.Operations.Read | Retrieve Action | `testdata/fixtures/docs/audit_logs.json` |
| oncall list | GET `/on_call_schedules` | 2.0 | Site24x7.Admin.Read | List of all On-Call Schedules | `testdata/fixtures/docs/on_call_schedules.json` |
| oncall get | GET `/on_call_schedules/{id}` | 2.0 | Site24x7.Admin.Read | Retrieve On-Call Schedule | `testdata/fixtures/docs/on_call_schedule.json` |
| status-pages list | GET `/status_dashboards` | 2.0 | Site24x7.Reports.Read | List of Status Pages | `testdata/fixtures/docs/status_dashboards.json` |
| status-pages get | GET `/status_dashboards/{id}` | 2.0 | Site24x7.Reports.Read | Retrieve a Status Page | `testdata/fixtures/docs/status_dashboard.json` |
| status-pages announcements | GET `/announcement/{status_viewid}` | 2.0 | Site24x7.Operations.Read | Retrieve Announcements Using Auth-token | `testdata/fixtures/docs/announcements.json` |
| monitors groups view | GET `/monitor_group_view/{id}` | 2.0 | Site24x7.Admin.Read | Retrieve Business View | `testdata/fixtures/docs/monitor_group_view.json` |
| reports sla availability | GET `/reports/sla_reports/availability` | 2.0 | Site24x7.Reports.Read | Availability SLA | `testdata/fixtures/docs/sla_availability.json` |
| reports sla response | GET `/reports/sla_reports/response` | 2.0 | Site24x7.Reports.Read | Response SLA | `testdata/fixtures/docs/sla_response.json` |
| reports sla composite | GET `/reports/sla_reports/composite` | 2.0 | Site24x7.Reports.Read | Composite SLA | `testdata/fixtures/docs/sla_composite.json` |
| reports sla summary | GET `/reports/sla_reports/executive_summary/{group_id}` | 2.0 | Site24x7.Reports.Read | Executive Summary SLA | `testdata/fixtures/docs/sla_executive_summary.json` |
| anomalies list | GET `/reports/anomaly` | 2.0 | Site24x7.Reports.Read | Anomaly Dashboard | `testdata/fixtures/docs/anomaly_dashboard.json` |
| anomalies monitor | GET `/reports/anomaly/monitors/type` | 2.0 | Site24x7.Reports.Read | Anomaly Report by Monitor | `testdata/fixtures/docs/anomaly_monitor.json` |
| anomalies group | GET `/reports/anomaly/monitor_groups` | 2.0 | Site24x7.Reports.Read | Anomaly Report by Monitor Group | `testdata/fixtures/docs/anomaly_group.json` |
| apm apps | GET `/apminsight/app/{time_window}` | 2.0 | Site24x7.Reports.Read | List all APM Applications | `testdata/fixtures/docs/apm_apps.json` |
| apm app | GET `/apminsight/app/{id}/{time_window}` | 2.0 | Site24x7.Reports.Read | Single Application details | `testdata/fixtures/docs/apm_app.json` |
| apm instances | GET `/apminsight/ins/{time_window}` | 2.0 | Site24x7.Reports.Read | List all APM instances | `testdata/fixtures/docs/apm_instances.json` |
| rum apps | GET `/rum/web/view/userapps/{time_window}` | 2.0 | Site24x7.Reports.Read | List all RUM applications | `testdata/fixtures/docs/rum_apps.json` |
| rum app | GET `/rum/web/view/{id}/{time_window}` | 2.0 | Site24x7.Reports.Read | Single RUM application details | `testdata/fixtures/docs/rum_app.json` |
| msp customers | GET `/short/msp/customers` | 2.0 | Site24x7.Msp.Read | MSP API | `testdata/fixtures/docs/msp_customers.json` |
| msp monitors | GET `/msp/monitors/status` | 2.0 | Site24x7.Msp.Read | Global Monitor Status | `testdata/fixtures/docs/msp_monitors_status.json` |
| msp status | GET `/msp/customers/monitors/status` | 2.0 | Site24x7.Msp.Read | Customer Wise Monitor Status | `testdata/fixtures/docs/msp_customers_status.json` |
| msp counts | GET `/msp/customers/monitors/status/count` | 2.1 | Site24x7.Msp.Read | Customer Wise Monitor Count Based on Status | `testdata/fixtures/docs/msp_customers_count.json` |

The docs list POST, PUT and DELETE on most of these paths. s247cli does not use them here; the write commands are in `testdata/docs/write_endpoints.md`.

## Notes and differences

### IT automation log: `date` is mandatory in the docs
`GET /it_automation/log_report` documents `date` (yyyy-mm-dd) as a mandatory query parameter. `automations logs` always sends it (default today, `--date` to change). The investigate report (`internal/investigate`) now sends it too: one call per calendar day of its window, at most the last 7 days, merged and de-duplicated, days taken in local time like `automations logs` (fixed; see `investigate_endpoints.md`). Not yet checked live.

### Scopes
- The MSP commands need `Site24x7.Msp.Read`. The default login does not request it: log in with `auth login --scopes Site24x7.Account.Read,Site24x7.Admin.Read,Site24x7.Reports.Read,Site24x7.Operations.Read,Site24x7.Msp.Read`. The default scopes are unchanged.
- `GET /short/msp/customers` lists no scope in the reference. `Site24x7.Msp.Read` is assumed and unchecked.
- `GET /users` uses `Site24x7.Account.Read` (in the default login), not `Admin.Read`.
- Status pages are read with `Site24x7.Reports.Read`, but their announcements with `Site24x7.Operations.Read`. The public form `GET /announcement?id={public_viewid}` needs no login and is not used.
- Threshold profiles are version 2.1; the other profile endpoints are version 2.0. `msp counts` is version 2.1.

### Threshold profiles
- Comparison operators come from Getting Started > Constants > Threshold Condition Constants: 1 greater than, 2 less than, 3 greater than or equal to, 4 less than or equal to. The investigate ontology no longer marks them as inferred.
- Severities (trouble, critical, down) come from the same constants. The "Info" severity of anomalies is a separate table (Anomaly Severity Constants: 1 CONFIRMED, 2 LIKELY, 3 INFO).
- Rule shapes in `GET /threshold_profiles/{id}` (checked 2026-12-10 against 72 live profiles, read-only): a plain list of rules as the attribute value (33 rules), state limits `{severity, value}` and `{polls_check, severity, strategy, value}` with no `comparison_operator` (80), the older `{comparison_operator, polls_check, strategy, trouble}` (3; the reference says `trouble` is supported until version 2.0, so it is a trouble-severity rule whose value is in `trouble`), a list with `text_attribute: true` (2 rules, text conditions: 1 equals), and the `primary`/`secondary` lists of the docs sample (none live). `{notify: "true"}` (HEALTHCHECK) is a setting, not a rule, and is skipped. The reference gives state limits no operator, so the compact rule leaves `operator` empty. 35 of the 72 profiles have rules; the others hold none.
- `investigate` reads thresholds with the same parser (`site24x7.ThresholdRules`); its percent check looks only at rules with operator `>` or `>=`.
- `profile_type` 1 is static, 2 Zia based (the docs say Zia, not AI) and 3 time based.
- `secondary_check_frequency` is returned as the API sends it; its unit is not documented.

### Anomalies
- The anomaly request needs `severity` (documented as mandatory). The default `confirmed,likely` is sent as `CONFIRMED,LIKELY`.
- The documented example asks for `CONFIRMED,LIKELY` and still shows an `Info` row, so a result can hold more than asked.
- `occurred_time` is epoch milliseconds in a string; `anomaly_comment` is HTML.

### Units the docs do not give
- RUM `total_response_time`, the APM `throughput` and `expiry_time` of a status page announcement have no documented unit.
- On-call shift `duration` is read as hours from the examples.
- The executive summary SLA `best_response_time` is `{time, colour}`; the time is read as milliseconds (it sits beside `response_time`) and is returned as `summary.best_response_time_ms`. The four colours are display data and are dropped.

### Executive summary SLA (`reports sla summary`): documented vs live
Checked live (read-only) on 2026-12-10 against a group with no SLA configured.

| Part | Documented | Live |
|---|---|---|
| `summary` | `sla_availability_percentage`, `sla_response_time_percentage`, `best_response_time` | `best_response_time` only; the two percentages are absent |
| `sla_details[].availability` | `sla_id`, `sla_name`, `sla_achieved`, `sla_expected`, `sla_targetname`, `sla_colour`, `overalltargets`, `availability` | `availability` only |
| `sla_details[].response_time` | `sla_id`, `sla_name`, `overalltargets`, `response_time` | `response_time` only, or `{}` when the monitor has no response time |
| `info` | listed in the sample, not described | `period`, `period_name`, `report_name`, `resource_id`, `resource_name`, `resource_type(_name)`, `start_time`, `end_time`, `generated_time`, formatted copies, `status`, `report_type` |

Why the SLA fields differ: the SLA names, targets and achieved values exist only when an SLA applies to the monitor. With none, the API sends the bare numbers. An earlier compact shape was `{monitors:[{id,name,availability_pct,...}]}` and dropped the report header and the best response time.

The compact shape follows the documented layout, with every SLA field optional, so both responses parse:
`{info:{report,period,period_name,resource_id,resource_name,resource_type,start_time,end_time,generated_time}, summary:{availability_pct,response_time_pct,best_response_time_ms}, sla_details:[{id,name,availability_pct,availability_sla,availability_expected_pct,availability_sla_achieved_pct,availability_result,response_time_ms,response_sla,response_targets:[{name,achieved_pct}]}]}`.
Empty fields are left out. Colours, operators, target thresholds, `t0..t3` keys, formatted times and SLA IDs are dropped (`--full` has them). Fixtures: `sla_executive_summary.json` (the docs sample) and `sla_executive_summary_live.json` (made-up values in the live shape).

### Secret and personal fields
These fields are never in compact output, and `--full` redacts them (`REDACTED`) where noted:

| Where | Field | Compact | `--full` |
|---|---|---|---|
| users | `email_address` | only with `--email` | kept |
| users | `mobile_settings.mobile_number` | never | redacted |
| automations | `username`, `password` | never | redacted |
| automations | `action_url` | never | kept (may carry tokens in the URL; review before sharing) |
| status pages | `permalink`, `embed_code` | never | kept (public share links) |
| status pages | `domain_verification.key` | never | redacted |
| APM | `rum_info.rumAppKey` | never | redacted |
| RUM | `application_key`, `license_key`, `rum_config` | never | redacted |

The redaction is `site24x7.Redact`. Tests assert that compact output never contains `dv.do`, `REDACTED`, `password`, `email_address`, `mobile_number`, `application_key`, `license_key` or `rumAppKey`.

`s247cli api` refuses GETs that return secrets: `oauth2_providers`, `jwt`, `integration`, `msp/integration` and `device_key` (code `secret_get`).

### Unknown IDs: live behaviour and mapping (read-only smoke test, 2026-12-10)
Every command that takes an ID was run live with a small fake ID (`1`) and with an ID that has the account's own prefix but a made-up tail. Error bodies name the code `error_code` (not `code`); the client reads both. Fake IDs with another account's prefix (for example the docs samples) come back as `401`, `error_code` 1100, "You are not authorized to perform this operation." on every endpoint. That cannot be told from a missing scope, so it stays exit 3. It is now `access_denied` (hint: wrong account, wrong data center or missing scope), and the client refreshes the token at most once per process for it.

| Command | Live answer for an unknown ID | Before | Now |
|---|---|---|---|
| automations get | HTTP 500, `error_code` 1000, "Invalid data provided for the resource - /api/it_automation/{id}." | exit 5 `temporary`, after two retries | exit 4 `not_found`, no retry |
| users get | the same HTTP 500 / 1000 | exit 5 | exit 4 |
| logs monitor | small ID: HTTP 400, `error_code` 2009, "Invalid Monitor ID."; own-prefix ID: 404 | exit 1 `api_error` | exit 4 |
| status-pages announcements | small ID: HTTP 200 with an empty `announcements` list; own-prefix ID: 404 | exit 0, empty list | exit 4 (one extra `GET /status_dashboards/{id}` when the list is empty) |
| anomalies monitor, anomalies group | small ID: HTTP 200 with an empty `anomaly_table_data`; own-prefix ID: 404 | exit 0, empty list | exit 4 (one extra `GET /monitors/{id}` or `GET /monitor_groups/{id}` when the list is empty) |
| tags monitors | HTTP 200 with `data: []` (an object for a real tag) | exit 1 `bad_response` | exit 4 (one extra `GET /tags/{id}` when the answer is an empty list) |
| rum app | HTTP 200 with `data: {}` | exit 0, empty record | exit 4 (an empty object is never a record) |
| status --group | small ID: HTTP 200 with no `group_id`; own-prefix ID: 200 with no monitors | exit 0, empty group | exit 4 (a real group has `group_id`) |
| tags get, monitors get, monitors groups get and view, dashboards get, maintenance get, oncall get, users groups get, monitor-profiles threshold, notification and location get, reports availability, performance, outages, reports sla summary, status-pages get, investigate, status | HTTP 404, `error_code` 1001, "Resource not found." | exit 4 | unchanged |
| apm app | HTTP 404, `error_code` 6000, "invalid apminsight monitor id" | exit 4 | unchanged |

How the mapping works:
- HTTP 500 with `error_code` 1000 becomes `not_found` only inside a command that takes an ID (`get` and the ID sub-lists). The same answer from a list call, and any other 5xx, stays exit 5. The client does not retry the 1000 answer: it is final.
- HTTP 400 with `error_code` 2009 becomes `not_found` everywhere. The message is "Invalid Monitor ID.".
- The extra existence call runs only when the list or record comes back empty. A real record with no rows (a status page with no announcements, a monitor with no anomalies) still exits 0. If the extra call fails for another reason, such as a missing scope, the empty result is returned as it came.
- Not changed, because an empty list is a legitimate answer for a filter: `users list --group`, `maintenance list --monitor`, `reports sla availability|response|composite --monitor`, `audit list --resource`. They return an empty list for an unknown ID.
- Tests: `internal/cli/notfound_test.go` (fake server, one case per live answer above) and `TestErrorCodeAndInvalidDataNotRetried` in `internal/api`.
- The account had no tags and no RUM applications, so the shapes of a real `tags monitors` record and a real `rum app` record were not seen live.

### Gaps
- Calls made on behalf of one MSP customer (the `customerZaaid` request header) are not supported: `api.Client` sends no custom headers.
- `maintenance list --monitor` matches only monitors listed directly in the window, not those covered through a group or tag.
- Docs JSON samples had typos (missing commas, elisions). They were fixed with a script; lists with fewer than two records got a synthetic second record. See `testdata/fixtures/docs/README.md`.
