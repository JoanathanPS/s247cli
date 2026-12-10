# Write endpoints

Checked 2026-12-10 against the API reference (https://www.site24x7.com/help/api/),
section by section, using the copy of each section fetched from that page on
2026-12-09 (the crawl knowledge base, file names below). None of these were called
live: s247cli never sends a write to a real account in tests, and no write test
account exists yet. Live checks are listed under "Not verified live".

| Command | Method and path | Version | Scope | Docs section (crawl file) |
|---|---|---|---|---|
| `maintenance create` | `POST /maintenance` | 2.0 | `Site24x7.Operations.Create` | Schedule Maintenances > Create Maintenance (`api/53-schedule-maintenances/001`) |
| `maintenance update` | `PUT /maintenance/{maintenance_id}` | 2.0 | `Site24x7.Operations.Update` | Update Maintenance (`003`) |
| `maintenance delete` | `DELETE /maintenance/{maintenance_id}` | 2.0 | `Site24x7.Operations.Delete` | Delete Maintenance (`004`) |
| read-back | `GET /maintenance/{maintenance_id}`, `GET /maintenance` | 2.0 | `Site24x7.Operations.Read` | Retrieve / List Maintenance (`002`, `005`) |
| `automations create` | `POST /it_automation` | 2.0 | `Site24x7.Operations.Create` | IT Automation > Create Automation (`api/47-it-automation/001`), parameters from IT Automation Parameters > Invoke URL (`api/46-it-automation-parameters/001`) |
| `automations update` | `PUT /it_automation/{action_id}` | 2.0 | `Site24x7.Operations.Update` | Update Automation (`003`) |
| read-back | `GET /it_automation/{action_id}`, `GET /it_automation` | 2.0 | `Site24x7.Operations.Read` | Retrive Automation (sic, `002`), List Automations (`005`) |
| `automations map` | `PUT /monitors/{monitor_id}` | **2.1** | `Site24x7.Admin.Update` | Monitors > Update Monitor (`api/04-monitors/004`): "API Version has to be passed as 2.1" |
| read-back | `GET /monitors/{monitor_id}` | 2.1 | `Site24x7.Admin.Read` | Retrieve Monitor |

Every write sends `Content-Type: application/json;charset=UTF-8` (except DELETE,
which has no body) and `Accept: application/json; version=<v>`, as in the docs'
curl examples. Responses use the usual `{"code":0,"message":"success","data":{...}}`.

## Request bodies

Maintenance (Create and Update take the same parameters; Update needs the full body):
- Always: `display_name`, `maintenance_type`, `start_time` (hh:mm), `end_time` (hh:mm),
  `selection_type` plus the matching list (`monitors`, `monitor_groups` or `tags`).
  The docs list `end_time` as mandatory for every type, but the weekly-by-day example
  (type 8) has `duration` instead; s247cli sends `duration` for weekly.
- Once (3): `start_date`, `end_date` (yyyy-mm-dd).
- Weekly by day (8): `week_days` (0 Sunday .. 6 Saturday), `duration` (minutes; the
  Create table says up to 1400, the response table says less than 1440; s247cli caps at 1400).
- Optional: `timezone` (default: account time zone), `description`, `perform_monitoring`,
  `subgroup_monitors`, `maintenance_start_on`, `maintenance_end_*`.
- `selection_type` 0 (All Monitors) is "not supported" by the API; s247cli also
  refuses it locally.
- Read-only keys in a GET record that s247cli drops before a PUT: `maintenance_id`,
  `maintenance_status`, `maintenance_start_time`, `zuid`, `pre_action_id`,
  `post_action_id`, `system_generated`.
- Delete returns `{"data":{"resource_name":...}}` (the docs example is missing a comma).

Invoke URL automation (`action_type` 1):
- Mandatory: `action_name`, `action_url`, `action_timeout` (1 to 90), `action_type`,
  `action_method` (HTTP Methods constants: P, G, U, D, A, H, ...).
- Optional and sent: `send_incident_parameters`, `send_in_json_format`, `suppress_alert`,
  `send_custom_parameters`, `custom_parameters`, `user_agent`.
- Never taken or sent: `auth_method`, `username`, `password`, `oauth2_provider`.
  `automations update` refuses an automation that has any of them, because a masked
  value read back could overwrite the real one.
- The Retrieve Automation docs example has no `action_type`; s247cli then reads it
  from the list.

Update Monitor (`automations map`, NOT ENABLED): the command is hidden and refuses to
run (`not_enabled`, exit 2, before any request), as does `apply` for a plan with a map
change, until it has been run against a test monitor. The code stays behind the
`automationsMapEnabled` guard in `internal/cli/automations_write.go`, and the
`UpdateMonitorEP` entry stays in the apiwrite allowlist so enabling it is one line.
`investigate` still recommends mapping, as advice to use the console.
- The docs show a full monitor body; `action_ids` is a list of
  `{"action_id","alert_type"}` with the Action Rule constants (0 down, 1 up, 2 trouble,
  -1 any status change, 20 attribute change).
- s247cli sends the Retrieve Monitor (2.1) record back with only `action_ids` changed,
  minus `monitor_id`, `state`, `is_upgrade_available`, `status`, `created_time`,
  `modified_time`. The docs sample record names the type `monitor_type`; live and the
  Update body use `type`, so `monitor_type` is renamed.
- Refused when the record holds a secret-looking key (`auth_pass`, `password`, ...).

## Dry-run output

A create prints only `after`; an update prints only `diff` (one entry per changed
path, nested maps as dotted paths, unchanged keys omitted) and no before, after or
payload; a delete prints `before` and its diff entry. `--full` prints everything. The
payload is never printed by default, but `plan_hash` is computed from it (with the
endpoint, target and before) before the output is trimmed, so `--expect` and plan
files are unaffected.

## Time zones

The reference (Create/Update Maintenance, `timezone`: "Time zone for your scheduled
maintenance") and Getting Started > Constants have no list of accepted values. Examples
elsewhere use `IST`, `Asia/Calcutta`, `Asia/Kolkata`, `Etc/GMT+12`, `US/Samoa` and
`Pacific/Tahiti`. `--tz` is therefore checked against the IANA zone names
(`internal/tzname`, generated by `go run ./tools/gentz` from the Go toolchain's
zoneinfo), plus abbreviations mapped to one IANA name each. This is NOT verified
against the API. Abbreviations are ambiguous (IST: India, Ireland, Israel). A zone the
API rejects would still fail at apply time. Unknown values exit 2 `bad_timezone`
before any request.

## Plan hash is stable

`plan_hash` covers the endpoint, target, payload and `before` of each change, and
nothing generated: no timestamp, request ID or other clock value. The default
maintenance description is the fixed text `created by s247cli` (it once held a
timestamp, which made every dry run's hash differ from the apply run's, so
`--yes --expect` could never match). A change to any user-given value or to live
state still changes the hash and gives `plan_changed`. Plan files store the
resolved spec, so `apply plan.json` is stable the same way.

## Docs vs plan

- `investigate-plan.md` proposed `--on down,trouble,critical,up`. The Action Rule
  constants have no "critical" rule, so `--on` takes down, up, trouble, any.
- Delete Automation (`DELETE /it_automation/{id}`) and Execute Automation are not offered.

## Not verified live (needs a throwaway write test account)

1. Whether `PUT /monitors/{id}` accepts a partial body (only `action_ids`). Until then
   the full body is sent.
2. Which read-only keys Retrieve Monitor 2.1 returns that Update Monitor rejects.
3. Whether Retrieve Automation returns `password` masked or in clear.
4. The exact error for a token without the needed write scope (mapped to exit 3 via
   HTTP 401/403).
5. Whether Create Maintenance echoes `timezone` when it was not sent (read-back only
   compares the fields s247cli set).
