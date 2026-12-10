# Site24x7 ontology catalog

Generated from the s247cli ontology v0.1.0 with `s247cli explain --export catalog`. Do not edit it by hand. The same catalog, with a search box, is [catalog.html](catalog.html) (download it and open it in a browser; it works offline).

**210 concepts, 449 mappings (234 read, 215 write), 15 metrics, 16 pitfalls, 104 inferred facts, 421 gaps.**

Every element is `draft`: no person has checked it yet. Gaps are console features with no API plus endpoints s247cli has no command for.

| Stat | Value |
|---|---|
| Concepts | 210 (41 console-only, no API) |
| Mappings | 449: 234 read, 215 write |
| Reached by an s247cli command | 69 |
| Reads with no command (s247cli api) | 142 |
| Reads refused by s247cli api | 29 |
| Writes not implemented | 209 |
| Metrics | 15 |
| Pitfalls | 16 |
| Code tables | 25 |
| Relationships | 34 |
| Inferred facts | 104 |
| Gaps | 421 (41 console-only features, 380 endpoints with no command) |
| API reference groups | 86: 29 command, 48 api only, 2 refused, 7 skipped |
| Lineage sources | 302 |
| Certification | 733 of 733 elements draft |

## Contents

- [Coverage of the API reference](#coverage-of-the-api-reference)
- [Terms by area](#terms-by-area)
- [Metrics](#metrics)
- [Mappings by area](#mappings-by-area)
- [Relationships](#relationships)
- [Lineage](#lineage)
- [Flags and certification](#flags-and-certification)

## Coverage of the API reference

The 86 groups of https://www.site24x7.com/help/api/. Status: command (an s247cli command), api only (`s247cli api <path>`), refused (`s247cli api` refuses it), skipped (no GET).

| # | Group | Status | Command(s) or reason | Read | Write | Concepts |
|---|---|---|---|---|---|---|
| 1 | Introduction | skipped | No endpoints. | 0 | 0 | `api_version`, `data_center` |
| 2 | Getting Started | command | `auth login`, `auth status`, `auth refresh` and `auth logout`. `device_key` is refused (secret). `monitor_type_constants` via `api`. | 3 | 0 | `oauth_flow`, `oauth_scope`, `api_version`, `device_key`, `monitor_type`, `msp_customer` |
| 3 | Monitor Parameters | api only | Request-body reference for creating and updating monitors. One GET, `monitors/steps/{monitor_id}` (transaction monitor steps), via `api`. | 1 | 0 | `monitor_parameters`, `transaction_step` |
| 4 | Monitors | command | `monitors list`, `monitors get`. `mute_alerts`, `monitors/{id}/monitor_groups` and `status_poll_now` via `api`. `monitor/poll_now` and `aws/external_id` are refused (side effects). | 8 | 22 | `alert_mute`, `aws_external_id`, `aws_management_action`, `it_automation`, `monitor`, `monitor_group`, `poll_now` |
| 5 | VMware ESX/ESXi Server Metric Details | api only | Per-server metric details. | 1 | 0 | `esx_server_metrics` |
| 6 | Current Status | command | `status`. Group and type counts via `api`. | 7 | 0 | `current_status`, `status_count` |
| 7 | Basic Availability | api only | Wrong while an outage is open and the window ends before now, so `reports availability` uses the summary endpoint instead. | 5 | 0 | `basic_availability` |
| 8 | MSP | command | `msp customers`, `msp monitors`, `msp status` and `msp counts` (scope `Site24x7.Msp.Read`). Per-MSP profiles, templates and audit via `api`. `msp/integration` is refused (secrets). Assign technician is a write. | 23 | 32 | `alarm_technician`, `audit_log`, `msp_integration`, `msp_monitor_status`, `msp_profile`, `msp_status_count`, `msp_subscription` |
| 9 | Business Units | api only | `Bu.Read`, niche. | 1 | 1 | `business_unit` |
| 10 | Summary Reports | api only | Summary reports. | 4 | 0 | `summary_report` |
| 11 | Availability Summary Reports | command | `reports availability <monitor_id>`. Group, type and tag forms via `api`. | 5 | 0 | `availability_report` |
| 12 | Step Summary Reports | api only | Step summary reports. | 2 | 0 | `step_summary_report` |
| 13 | Busy Hours Report | api only | Busy hours report. | 1 | 0 | `busy_hours_report` |
| 14 | Health Trend Report | api only | Health trend report. | 4 | 0 | `health_trend_report` |
| 15 | Forecast Reports | api only | Forecast reports. | 2 | 0 | `forecast_report` |
| 16 | Top N Reports | api only | Top N reports. | 2 | 0 | `top_n_report` |
| 17 | Top N Availability Reports | api only | Top N availability reports. | 3 | 0 | `top_n_availability_report` |
| 18 | Bottom N Reports | api only | Bottom N reports. | 2 | 0 | `bottom_n_report` |
| 19 | Performance Reports | command | `reports performance <monitor_id>`. Group, type and all-monitor forms via `api`. | 4 | 0 | `performance_report` |
| 20 | Custom Reports | skipped | Write only: create, modify and delete custom and global benchmark reports. No GET. | 0 | 5 | `custom_report` |
| 21 | FQDN Report | api only | FQDN report. | 1 | 0 | `fqdn_report` |
| 22 | Outage and Alarms | command | `reports outages`, `reports alarms`. | 11 | 10 | `alarm`, `alarm_technician`, `outage`, `outage_comment` |
| 23 | SLA Reports | command | `reports sla availability`, `reports sla response`, `reports sla composite` and `reports sla summary`. | 4 | 0 | `sla_report`, `sla_summary` |
| 24 | Security Reports | api only | Security reports. | 5 | 0 | `security_report` |
| 25 | Log Report | command | `logs monitor`. | 1 | 0 | `poll` |
| 26 | RCA Report | api only | RCA report. | 1 | 0 | `rca` |
| 27 | Monitor Groups | command | `monitors groups list` and `monitors groups get`. | 2 | 5 | `monitor_group` |
| 28 | Subgroups | api only | Subgroups. `monitors groups list --subgroups` lists them. | 1 | 3 | `subgroup` |
| 29 | Business View | command | `monitors groups view <group_id>`. | 1 | 0 | `monitor_group` |
| 30 | Users | command | `users list` and `users get`. Scope `Site24x7.Account.Read`. Email only with `--email`. | 2 | 3 | `user` |
| 31 | User Groups | command | `users groups list` and `users groups get`. | 2 | 3 | `user_group` |
| 32 | Attribute Alert Groups | api only | Attribute alert groups. | 2 | 3 | `attribute_alert_group` |
| 33 | On-Call Schedules | command | `oncall list` and `oncall get`. | 2 | 3 | `on_call_schedule` |
| 34 | Location Profiles | command | `monitor-profiles location list` and `monitor-profiles location get`. | 3 | 3 | `location`, `location_profile` |
| 35 | Threshold Parameters | skipped | Request-body reference only, no endpoints. | 0 | 0 | `threshold_parameters` |
| 36 | Threshold Profiles | command | `monitor-profiles threshold list` and `monitor-profiles threshold get`. | 2 | 3 | `threshold_profile` |
| 37 | Time-based Threshold Profiles | command | `monitor-profiles threshold list` and `monitor-profiles threshold get`. Same endpoint as 36; `profile_type` 3 is time based. | 1 | 3 | `threshold_profile`, `time_based_threshold` |
| 38 | Enhanced Notification Profiles | command | `monitor-profiles notification list` and `monitor-profiles notification get`. | 2 | 3 | `notification_profile` |
| 39 | Resource Checks Profiles | api only | Get by ID only. | 1 | 2 | `resource_check_profile` |
| 40 | Resource Checks Parameters | skipped | Request-body reference only, no endpoints. | 0 | 0 | `resource_check_parameters` |
| 41 | OAuth Providers | refused | `oauth2_providers` returns client secrets. | 2 | 3 | `oauth_provider` |
| 42 | Web Tokens | refused | `jwt` returns web tokens and credentials. | 1 | 3 | `web_token` |
| 43 | Email Templates | api only | Email templates. | 2 | 3 | `email_template` |
| 44 | Global Parameters | api only | Global parameters. | 1 | 3 | `global_parameter` |
| 45 | Audit Logs | command | `audit list`. | 1 | 0 | `audit_log` |
| 46 | IT Automation Parameters | skipped | Request-body reference only, no endpoints. | 0 | 0 | `it_automation_parameters` |
| 47 | IT Automation | command | `automations list` and `automations get`. Writes: `automations create` and `automations update`. `automations map` exists but is disabled (hidden, not_enabled) until it is live-tested on a test monitor. | 2 | 4 | `it_automation` |
| 48 | IT Automation Logs | command | `automations logs`. | 1 | 0 | `automation_log` |
| 49 | Third-Party Integrations | api only | Third-party integrations. `integration/*` is refused (service keys and tokens). | 15 | 31 | `third_party_integration` |
| 50 | Tags | command | `tags list`, `tags get` and `tags monitors`. | 3 | 3 | `tag` |
| 51 | Configuration Rules | api only | Configuration rules. | 2 | 2 | `configuration_rule` |
| 52 | Bulk Action | api only | Bulk action. | 1 | 1 | `bulk_action` |
| 53 | Schedule Maintenances | command | `maintenance list` and `maintenance get`. Writes: `maintenance create`, `maintenance update` and `maintenance delete`. | 2 | 7 | `scheduled_maintenance` |
| 54 | Business Hours | api only | Business hours. | 2 | 3 | `business_hours` |
| 55 | Scheduled Reports | api only | Scheduled reports. | 2 | 3 | `scheduled_report` |
| 56 | Milestone Markers | api only | Milestone markers. | 1 | 3 | `milestone_marker` |
| 57 | SLA Settings | api only | SLA settings. | 2 | 3 | `sla_setting` |
| 58 | Status Pages | command | `status-pages list`, `status-pages get` and `status-pages announcements`. | 4 | 6 | `status_announcement`, `status_page` |
| 59 | Operations Dashboards | command | `dashboards list` and `dashboards get`. | 2 | 3 | `operations_dashboard` |
| 60 | Uptime Buttons | api only | Uptime buttons. | 2 | 3 | `uptime_button` |
| 61 | Subscriptions | api only | Subscriptions. | 1 | 0 | `subscription` |
| 62 | Anomaly | command | `anomalies list`, `anomalies monitor` and `anomalies group`. | 5 | 1 | `anomaly`, `anomaly_setting` |
| 63 | APM Insight Applications | command | `apm apps` and `apm app`. | 2 | 3 | `apm_application` |
| 64 | APM Insight Instances | command | `apm instances`. | 3 | 3 | `apm_instance` |
| 65 | APM Insight Metrics | api only | APM Insight metrics. | 7 | 0 | `apm_database_operation`, `apm_error`, `apm_transaction` |
| 66 | APM Insight Traces | api only | APM Insight traces. | 2 | 2 | `apm_trace` |
| 67 | APM Insight Reports | api only | APM Insight reports. | 3 | 0 | `apm_graph` |
| 68 | APM Insight JVM and IIS Metrics | api only | APM Insight JVM and IIS metrics. | 5 | 0 | `apm_runtime_metrics` |
| 69 | APM Insight Agent Configurations | api only | APM Insight agent configurations. | 3 | 3 | `apm_agent_config_profile` |
| 70 | RUM Applications | command | `rum apps` and `rum app`. | 2 | 0 | `rum_application` |
| 71 | RUM Application Metrics | api only | RUM application metrics. | 4 | 0 | `rum_metrics` |
| 72 | RUM Application Filterable Performance | api only | RUM filterable performance. | 1 | 0 | `rum_filterable_performance` |
| 73 | RUM Application Top 10 Report | api only | RUM top 10 report. | 3 | 0 | `rum_top_report` |
| 74 | RUM Application Top N Report | api only | RUM top N report. | 3 | 0 | `rum_top_report` |
| 75 | RUM Application Graph Data | api only | RUM graph data. | 3 | 0 | `rum_graph` |
| 76 | RUM Individual Transaction Details | api only | RUM individual transaction details. | 1 | 0 | `rum_transaction` |
| 77 | RUM Individual Transaction Graphs | api only | RUM individual transaction graphs. | 4 | 0 | `rum_transaction_graph` |
| 78 | RUM JS Errors | api only | RUM JS errors. | 2 | 0 | `rum_js_error` |
| 79 | RUM Resources | api only | RUM resources. | 2 | 0 | `rum_resource` |
| 80 | Azure | api only | Azure inventory. | 1 | 0 | `azure_inventory` |
| 81 | Note | api only | Note. | 1 | 2 | `monitor_note` |
| 82 | AppLog Log Types | api only | AppLog log types. | 2 | 3 | `log_type` |
| 83 | AppLog Log Profiles | api only | AppLog log profiles. | 2 | 3 | `log_profile` |
| 84 | Credential Profiles | api only | Credential profiles. | 1 | 3 | `credential_profile` |
| 85 | On-Premise Poller | skipped | Write only, no GET. | 0 | 1 | `on_premise_poller` |
| 86 | On-Premise Poller Group | skipped | Write only, no GET. | 0 | 3 | `on_premise_poller_group` |

## Terms by area

### Account configuration

Account configuration: email templates, global parameters, configuration rules, bulk actions, business hours, milestone markers, SLA settings, uptime buttons, subscriptions, credential profiles and on-premise pollers.

| Term | Definition | Flags |
|---|---|---|
| **Bulk action** (`bulk_action`) | One change applied to many monitors at once (profiles, poll interval, alerting and so on), with a status of how many succeeded or failed. Also: bulk actions, bulk update. |  |
| **Business hours** (`business_hours`) | Days and times that count as business hours. Reports, SLAs and notification profiles can be limited to them through business_hours_id. Also: business hour, business_hours_id. |  |
| **Configuration rule** (`configuration_rule`) | A rule that applies settings (profiles, groups, tags) to monitors that match its criteria, when they are added or when the rule is run. Also: configuration rules, rules. |  |
| **Credential profile** (`credential_profile`) | Stored credentials that monitors use to log in to a target. The list endpoint returns names and types, not passwords. Also: credential profiles, credentials. |  |
| **Email template** (`email_template`) | A custom email layout for alert emails, created and read through the Email Templates endpoints. Also: email templates. |  |
| **Global parameter** (`global_parameter`) | A named value (static or computed by a function) that monitors can reference, for example in REST API requests. Also: global parameters. |  |
| **Milestone marker** (`milestone_marker`) | A marker at a point in time on a monitor (a release, a change) shown on its graphs. Also: milestone, markers. |  |
| **On-premise poller** (`on_premise_poller`) | A Site24x7 poller installed in a private network to monitor resources the cloud locations cannot reach. The API only configures a standby (failover) poller. Also: poller, on-prem poller, standby poller. |  |
| **On-premise poller group** (`on_premise_poller_group`) | A set of on-premise pollers that share monitors, with primary and standby pollers. The API creates groups, changes members and redistributes monitors; it has no read. Also: poller group. |  |
| **SLA setting** (`sla_setting`) | An SLA definition: the availability and response time objectives for a set of monitors, which the SLA reports measure. Also: sla settings, sla definition. |  |
| **Subscription** (`subscription`) | The plan of the account: monitor, add-on and alert credit limits and how much of each is used. Also: subscriptions, license, plan usage. |  |
| **Uptime button** (`uptime_button`) | An embeddable badge that shows the uptime of a monitor on a website. Its embed code is a share link; s247cli does not print share links. Also: uptime buttons, uptime badge. |  |

### Anomalies

AI-detected anomalies in monitors and monitor groups.

| Term | Definition | Flags |
|---|---|---|
| **Anomaly** (`anomaly`) | An unusual reading Site24x7's baseline model detected for a monitor at a location: the attribute (such as Response Time), the value, the baseline it was compared with and a severity. The baseline is the 95th percentile of the same hour over the past four weeks. Also: anomalies, anomaly detection, anomaly report, AI anomaly, Zia anomaly. | inferred |
| **Anomaly setting** (`anomaly_setting`) | Whether anomaly detection is on, and its scoring, per attribute group. Read with GET /anomaly_settings and changed with a PUT. Also: anomaly settings. |  |
| **Anomaly severity** (`anomaly_severity`) | How sure Site24x7 is that a reading is anomalous: confirmed, likely or info. The dashboard shows the highest severity of a monitor or group. Also: anomaly severity, anomaly_severity_types. |  |

Code tables: `anomaly_severity_code` (3 values). Run `s247cli explain <table> <code>` for one value.

### APM Insight

APM Insight applications and instances.

| Term | Definition | Flags |
|---|---|---|
| **APM agent configuration profile** (`apm_agent_config_profile`) | Settings pushed to APM Insight agents of one agent type, with one default profile per type. Also: agent configuration, agent config profile. |  |
| **APM Insight application** (`apm_application`) | An application (for example a Java or .NET service) monitored by Site24x7 APM Insight through an agent, with its response time, throughput, errors and Apdex over a time window. It groups instances. Also: apm, apm insight, apm application, apminsight. |  |
| **APM database operation** (`apm_database_operation`) | A database call made by an APM Insight application, with its count and response time. Also: db operation, database operations. |  |
| **APM error** (`apm_error`) | An error or exception recorded by an APM Insight agent. Also: apm errors, exceptions. |  |
| **APM graph data** (`apm_graph`) | Time series behind the APM Insight graphs: response time, throughput and Apdex of an application, instance, transaction or database operation. Also: apm reports, apm graph. |  |
| **APM Insight instance** (`apm_instance`) | One agent (host and port) of an APM Insight application, with its type (java, dotnet, ...), agent version and performance. Also: instance, apm instance, ins, instance_id. |  |
| **JVM and IIS metrics** (`apm_runtime_metrics`) | Runtime metrics of an APM Insight Java instance (JVM summary, garbage collection, threads, configuration) or an IIS application. Also: jvm metrics, iis metrics, garbage collector. |  |
| **APM and RUM time window** (`apm_time_window`) | The time_window path segment of APM Insight and RUM requests: H (last hour), H3, H6, hD (12 hours) or D (1 day), or SD/dd.mm.yyyy for one day. Also: time_window, time window. |  |
| **APM trace** (`apm_trace`) | A recorded slow or failed transaction with its component break-up, kept by APM Insight. Also: traces, transaction trace. |  |
| **APM transaction** (`apm_transaction`) | A web or background transaction of an APM Insight application or instance, with its response time, throughput, Apdex and errors. Also: web transaction, background transaction, txn. |  |

Code tables: `apm_time_window_code` (5 values). Run `s247cli explain <table> <code>` for one value.

### Audit log

The account audit log.

| Term | Definition | Flags |
|---|---|---|
| **Audit log entry** (`audit_log`) | A record of a change or login in the Site24x7 account: when it happened, what kind of resource it touched, its ID and name, the action (remarks) and the parameters before and after. Also: audit logs, audit trail, change log, audit_logs. |  |

### IT automation

IT automations and how they are mapped to monitors.

| Term | Definition | Flags |
|---|---|---|
| **Automation log** (`automation_log`) | One run of an IT automation: when it ran, which automation and monitor, why it ran (incident_reason, such as "Execute on Down"), whether it succeeded (action_status 1) or failed (0), and what it returned (action_reason). Also: automation run, action log, log_report, it_automation log. |  |
| **IT automation** (`it_automation`) | An action Site24x7 runs when a mapped monitor changes state, such as calling a URL (Invoke URL, action_type 1), running a server script or restarting a service. A monitor lists its automations in action_ids, each with an alert_type (0 down, 1 up, 2 trouble, -1 any status change, 20 attribute change). Also: automation, action, action_id, action_ids. |  |
| **IT automation parameters** (`it_automation_parameters`) | The request-body reference of an IT automation, one table per action type (URL, email, script, AWS, server commands and so on). It has no endpoints of its own. Also: automation parameters. |  |

Code tables: `automation_action_type_code` (39 values), `automation_log_status_code` (2 values). Run `s247cli explain <table> <code>` for one value.

### Cloud and virtualisation

VMware ESX/ESXi server metrics and Azure inventory, read from their own API sections.

| Term | Definition | Flags |
|---|---|---|
| **Azure inventory** (`azure_inventory`) | Inventory details of Azure resources discovered by an Azure monitor, by monitor type and optionally by monitor ID. Also: azure, inventory details. |  |
| **VMware ESX/ESXi server metrics** (`esx_server_metrics`) | Metric details of one VMware ESX or ESXi server monitor, read by its server ID. Also: esx server details, esxi metrics, vmware host metrics. |  |

### Core: data centers, auth and output

Accounts, data centers, OAuth, request conventions, report periods and the CLI contract.

| Term | Definition | Flags |
|---|---|---|
| **Access token** (`access_token`) | Short-lived Zoho OAuth token sent as "Authorization: Zoho-oauthtoken <token>". s247cli refreshes it with the refresh token when it expires. Also: token, oauthtoken, bearer token. |  |
| **Plan without API access** (`api_plan_access`) | Site24x7 answers "API is not supported for this pack..." when the account's plan has no API access. s247cli maps it to error code plan_no_api and exit 3. Also: plan_no_api, pack not supported. |  |
| **API version header** (`api_version`) | The version requested in "Accept: application/json; version=2.0". Some endpoints need 2.1: Retrieve Monitor and the monitor groups endpoints. The response shape can differ by version. Also: version header, Accept header. |  |
| **s247cli output envelope** (`cli_envelope`) | s247cli prints {"data":...,"meta":{"count","truncated"}} on stdout (meta only for lists) and {"error":{"code","message","hint"}} on stderr. Lists default to --limit 100; --full returns the raw API records. Also: output contract, json output, meta, truncated. |  |
| **Data center** (`data_center`) | The Site24x7/Zoho region that holds an account. It fixes both the Zoho Accounts (OAuth) host and the Site24x7 API host. A token from one data center does not work against another. Also: DC, region, dc code. |  |
| **Site24x7 date format** (`date_format`) | Timestamps in requests and responses use yyyy-MM-dd'T'HH:mm:ssZ, for example 2026-12-08T19:27:50+0530, in the account's time zone offset. Responses also carry formatted_* variants meant for display. Also: timestamp format, date time format. |  |
| **Device key** (`device_key`) | A secret key of the account that agents (server, APM, poller) use to register with Site24x7. The API reference documents a GET that returns it; s247cli api refuses that path and never prints it. Also: device_key. |  |
| **Duration text** (`duration_text`) | Site24x7 reports durations as text such as "3 days 0 Hrs 0 Mins", "21 Hrs 53 Mins" or "0 Mins 23 Secs". Values over a minute are given to the minute (seconds dropped), so sums of durations can be a few minutes short of the window. Also: duration, Hrs Mins. | inferred |
| **Network timeout** (`network_timeout`) | A connection to the Site24x7 API that times out. s247cli reports error code network_timeout with exit 5 (retry later). Also: timeout, WSAETIMEDOUT. |  |
| **OAuth client** (`oauth_client`) | A client registered in the Zoho API Console. s247cli uses a Mobile-based client with PKCE and no secret for browser login. A Non-browser client (with a secret) is needed for the device flow. Also: client id, Zoho API console client, self client. | inferred |
| **Login flow** (`oauth_flow`) | How s247cli gets a token. "browser": authorization code with PKCE (S256) and a loopback redirect to http://127.0.0.1:8765/callback. "device": the OAuth device flow for machines without a browser. "env": an access token given in S247_ACCESS_TOKEN, used as-is with no refresh. Also: auth flow, login, PKCE, device flow, loopback. | inferred |
| **OAuth scope** (`oauth_scope`) | A permission requested at login. s247cli asks for four read scopes only. Each command's scope is listed by "s247cli schema". Also: scope, permission. |  |
| **Refresh token** (`refresh_token`) | Long-lived token used to get new access tokens. "auth logout" revokes it with POST /oauth/v2/revoke/token on the Accounts host, using a Basic header of base64("<client_id>:"). Also: offline token. | docs_vs_live |
| **Report period** (`report_period`) | The time window a report covers, sent as period=<constant>. Period 50 is a custom window that needs start_date and end_date. Also: period, window, time range, timeframe. |  |

Code tables: `data_center_code` (10 values), `exit_code` (6 values), `oauth_scope_value` (5 values), `report_period_id` (18 values). Run `s247cli explain <table> <code>` for one value.

### Operations dashboards

Operations dashboards.

| Term | Definition | Flags |
|---|---|---|
| **Dashboard selection type** (`dashboard_selection`) | Which monitors a dashboard shows: 0 all monitors, 1 monitor groups, 2 chosen monitors. With 0, the live response had no monitors, monitor_groups or subgroup_monitors keys. Also: selection_type. |  |
| **Operations dashboard** (`operations_dashboard`) | A saved dashboard view of monitor status, scoped to all monitors, some monitor groups, or some monitors (selection_type). There is no endpoint for its widgets. Also: dashboard, dashboard view, dashboard_viewid, NOC view. |  |

Code tables: `dashboard_selection_code` (3 values). Run `s247cli explain <table> <code>` for one value.

### Monitor groups

Monitor groups, subgroups and group status.

| Term | Definition | Flags |
|---|---|---|
| **Group status** (`group_status`) | A status value for a whole monitor group, using the monitor status constants. How Site24x7 derives it from member statuses (see health_threshold_count) is not documented here. Also: group health. | inferred |
| **Group health threshold** (`health_threshold_count`) | A per-group number that appears to set how many member monitors must fail before the group's status changes. Meaning not yet sourced from the docs. Also: health_threshold_count. | inferred |
| **Monitor group** (`monitor_group`) | A named set of monitors, used to organise them, to scope dashboards and status views, and to compute a group status. A monitor can be in several groups. Also: group, monitor groups, group_id. |  |
| **Subgroup** (`subgroup`) | A monitor group nested inside another. GET /monitor_groups returns subgroups only with subgroup_required=true (s247cli --subgroups). Also: nested group, child group, subgroup_required. | not_recorded |

### Integrations and secrets

OAuth providers, web tokens and third-party alert integrations. Their settings hold secrets, so s247cli api refuses most of their GETs.

| Term | Definition | Flags |
|---|---|---|
| **OAuth provider** (`oauth_provider`) | An OAuth 2.0 provider configured so that REST API monitors can fetch tokens (client credentials or password grant). Its settings include client secrets, so s247cli api refuses oauth2_providers. Also: oauth providers, oauth2 provider. |  |
| **Third-party integration** (`third_party_integration`) | An alert integration with another service (webhook, PagerDuty, Slack, OpsGenie, ServiceNow, ConnectWise, EventBridge, Zendesk and others). GET /third_party_services lists them; the per-service GETs return keys and tokens and are refused by s247cli api. Also: integrations, third party services, webhook, pagerduty, slack. |  |
| **Web token** (`web_token`) | A token definition (JWT or similar) that REST API monitors fetch and send. It holds credentials, so s247cli api refuses jwt. Also: jwt, web tokens. |  |

### Investigate report

Terms of the investigate report (s247cli investigate), a read-only incident report on one monitor. Terms for what the report reads, such as outage, threshold_profile or alarm, are in their own domains.

| Term | Definition | Flags |
|---|---|---|
| **Threshold comparison operator** (`comparison_operator`) | How a threshold profile compares a polled value with its limit (comparison_operator). The codes are listed in the API reference under Threshold Condition Constants. Also: comparison_operator, operator. |  |
| **Dependency** (`dependency`) | A monitor this one depends on (dependency_resource_ids). While it is down, alerts of this monitor are suppressed. A group can have its own dependency, which covers every monitor in the group. Also: dependency_resource_ids, upstream, parent monitor, dependent monitor, downstream. |  |
| **Gap** (`investigate_gap`) | Two different things the report calls gaps. An API gap (the "gaps" list) is a question the public API cannot answer, with what the report does instead and the console path to check by hand. An alerting gap (section alerting, "gaps") is a rule hit: a setting that could stop alerts from reaching anyone, with a severity of high, medium, low or info. Also: gaps, api gap, alerting gap, finding. |  |
| **Investigate report** (`investigate_report`) | The output of "s247cli investigate <monitor>": six sections about one monitor, a conclusion, recommendations and the gaps the public API cannot answer. Read-only; it never changes Site24x7. Also: incident report, investigation. |  |
| **Report section** (`investigate_section`) | One of the six parts of the report, picked with --sections: deps (what this monitor depends on and what depends on it), history (outages and patterns), alerting (who is told and why alerts may not have come), activity (recent changes), maintenance (windows that hide or stop alerts) and automation (IT automations that could react). Also: section, sections, --sections. |  |
| **Peer** (`peer`) | Another monitor in a group that the target belongs to. Peers are given as counts by monitor type; the list of peers is only in JSON with --full. Also: peers, group peer, same group. |  |
| **Possible missed alert** (`possible_missed_alert`) | An outage for which no notification may have been sent, inferred from the alarms and the notification setup (mute, maintenance, dependency suppression, notification delay). Alert logs would show it, but they have no API. Also: missed alert, possible_missed_alerts. | inferred |
| **Probable cause** (`probable_cause`) | A cause the report proposes for an incident, with a confidence of likely or possible and the evidence for it. Always inferred: s247cli applies rules to outage reasons, related outages and locations. It is not a Site24x7 root cause analysis. Also: probable causes, conclusion, root cause guess. | inferred |
| **Recommendation** (`recommendation`) | A suggested change from the report (action, object, why, how). Text only in v1: s247cli investigate does not change Site24x7. Actions are create, modify, delete or reuse, on an object such as a maintenance window or an IT automation. Also: recommendations, suggested fix. | inferred |
| **Relevant peer** (`relevant_peer`) | A related monitor worth looking at first: an upstream or downstream dependency, or a monitor of the same host or domain (DNS, SSL certificate, domain expiry). Each has a one-line reason why it matters. Also: relevant, relevant monitors, same_host. | inferred |

Code tables: `api_gap_code` (7 values), `comparison_operator_code` (6 values), `investigate_section_code` (6 values). Run `s247cli explain <table> <code>` for one value.

### Poll logs and AppLogs

Monitor poll logs (log reports) and AppLogs search.

| Term | Definition | Flags |
|---|---|---|
| **AppLogs entry** (`applog`) | One log line stored in Site24x7 AppLogs (log management), with a log type, severity, timestamp, message and type-specific fields. Searched with GET /applog/search/... and the AppLogs query language. Also: log, log entry, AppLogs, log management. | undocumented |
| **AppLogs ErrorCode** (`applog_error_code`) | Status code inside an AppLogs search response: "0" ok. "1701" was seen for windows with no matching logs, and s247cli treats it as zero results. That meaning is inferred, not documented. Also: ErrorCode, 1701. | inferred, undocumented |
| **AppLogs query** (`applog_query`) | A query in the AppLogs query language, e.g. logtype="Infrastructure Events" and severity="Critical". Path times are read in the account's time zone; results are fetched 1-based, at most 1000 per call. Also: query, query language, log search. | undocumented |
| **Collection time** (`collection_time`) | When a poll ran (collection_time; the docs spell it collectiontime). Also: collectiontime, poll time, time. | docs_vs_live |
| **Log profile** (`log_profile`) | An AppLogs profile: which files of which log type the agents collect, and from which monitors. Also: log profiles, applog profile. |  |
| **Log type** (`log_type`) | The kind of AppLogs data, e.g. "Infrastructure Events", used in queries as logtype="...". An unknown log type returns an API error. Also: logtype, _zlf__zl_logtype. | undocumented |
| **Poll** (`poll`) | One check of a monitor from one location at one time, with its result (up or down), response time, reason and per-type measurements. GET /reports/log_reports/{id} returns polls; only the last 30 days are kept. Also: poll log, check result, log report, collection. |  |
| **Poll availability** (`poll_availability`) | The result of one poll as a string, "1" up and "0" down. Also: availability, up, down. |  |
| **Poll group (s247cli)** (`poll_group`) | s247cli's default view of poll logs: one row per poll time across every location that polled then. status is up, down (every location down) or partial; down_at names the failing locations when partial; response_ms is the mean over locations that reported one. --by-location gives the raw per-location rows. Also: partial, down_at, grouped polls. |  |
| **Poll response time** (`poll_response_time`) | The response time of one poll in milliseconds, as a string. Other timing fields (dns_time, ssl_time, fb_time, con_time) break it down by phase. Also: response_time, response_ms, latency. |  |

### Scheduled maintenance

Scheduled maintenance windows and the commands that change them.

| Term | Definition | Flags |
|---|---|---|
| **Scheduled maintenance** (`scheduled_maintenance`) | A window, once or recurring, in which Site24x7 treats the selected monitors, monitor groups or tags as under maintenance: alerts are suppressed and the time counts as maintenance, not downtime. With perform_monitoring false no data is collected during the window. Also: maintenance, maintenance window, schedule maintenance, maintenance_id. |  |
| **Time zone** (`timezone`) | The time zone a maintenance window's start and end times are read in (the timezone key). Without --tz the account's time zone applies. Also: time zone, tz, timezone. |  |

Code tables: `maintenance_status_code` (3 values), `maintenance_type_code` (7 values). Run `s247cli explain <table> <code>` for one value.

### Monitors

Monitors, their types and configuration, and monitoring locations.

| Term | Definition | Flags |
|---|---|---|
| **Muted alerts** (`alert_mute`) | Alerts silenced for the whole account, or for chosen monitors and monitor groups, for a while. Monitoring goes on; only notifications stop. Mute Monitor Alerts reads, sets and clears it. Also: mute alerts, unmute, muted monitors. |  |
| **AWS external ID** (`aws_external_id`) | The external ID Site24x7 asks for when an AWS account is connected with a cross-account role. The GET that returns it generates a new one, so s247cli api refuses it. Also: external id, aws external id. |  |
| **AWS management action** (`aws_management_action`) | A start, stop, reboot or similar action that Site24x7 sends to an AWS resource (EC2, RDS, Lightsail and others) through its monitor. Also: aws actions, ec2 start stop. |  |
| **Check frequency** (`check_frequency`) | How often the monitor polls, in minutes, as a string ("5"). s247cli prints it as check_frequency_min. Also: polling interval, poll frequency, interval. | inferred |
| **Monitoring location** (`location`) | A Site24x7 probe location (city/country) that polls monitors. Identified by location_id; names come from GET /location_template. In performance reports, location "0" is the aggregate over all locations (s247cli prints it as "all"). Also: probe location, poll location, vantage point, location_id. |  |
| **Location profile** (`location_profile`) | A named set of locations assigned to a monitor (location_profile_id). Reports list the profile with its locations under location_profiles. Also: location_profile_id. |  |
| **Monitor** (`monitor`) | One configured check that Site24x7 runs on a schedule against a target (a website, DNS server, host, certificate, BGP prefix, ...) from one or more locations. Status, reports, outages and poll logs are all per monitor. Also: check, probe, resource, monitored resource. |  |
| **Monitor ID** (`monitor_id`) | Numeric ID of a monitor, sent and returned as a string of digits. Same value as resource_id in reports and monitor_id in status, outage and log data. s247cli accepts only digits. Also: resource_id, monitor id. |  |
| **Monitor display name** (`monitor_name`) | The monitor's display name. It is "display_name" in configuration and outage data, "name" in current status, and "resource_name" in reports. Names are not unique; use the ID to identify a monitor. Also: display_name, name, resource_name. | inferred |
| **Monitor note** (`monitor_note`) | A free-text note kept on a monitor, read, set and cleared with the Note endpoints. Also: note, notes. |  |
| **Monitor parameters** (`monitor_parameters`) | The request-body fields for creating or updating a monitor, one table per monitor type (website, REST API, DNS, server and so on). Retrieve Monitor reads the same fields back. Also: monitor parameters, monitor form fields. |  |
| **Monitor state** (`monitor_state`) | Whether a monitor is switched on. 0 active, 5 suspended. Suspended monitors are not polled; their time counts as unmanaged in reports. Also: state, active, suspended, enabled. |  |
| **Monitor target** (`monitor_target`) | What the monitor checks. Each type stores it in its own field: website, url, host_name, hostname, domain_name, dns_host, ip_address, endpoint, server or prefix. s247cli prints the first of these that is set as "target". Also: target, url, host, domain. | inferred |
| **Monitor type** (`monitor_type`) | The kind of check a monitor performs, as an upper-case code such as URL (website), DNS, SSL_CERT or BGP. It is "type" in configuration and "monitor_type" in status and reports. The type decides which fields a monitor has and which performance metrics it reports. Also: type, monitor kind, check type. |  |
| **Notification profile** (`notification_profile`) | Settings that decide how and when alerts are sent for a monitor (notification_profile_id). Also: notification_profile_id, alert settings. | inferred |
| **Poll now** (`poll_now`) | An on-demand check of a monitor outside its check frequency, and the status of that check. Starting one is a side effect, so s247cli api refuses GET /monitor/poll_now; GET /monitor/status_poll_now only reads its result. Also: poll monitor, polling status, check now. |  |
| **Threshold profile** (`threshold_profile`) | Rules that decide when a poll result counts as trouble or down, assigned to a monitor (threshold_profile_id). Reports show its down_condition. Also: threshold_profile_id, thresholds. |  |
| **Transaction step** (`transaction_step`) | One step of a REST API transaction or web transaction (browser) monitor: a request or a page in the sequence the monitor replays. The steps of a monitor are read with GET /monitors/steps/{monitor_id}. Also: steps, monitor steps, transaction steps. |  |
| **User group** (`user_group`) | A group of users who receive a monitor's alerts (user_group_ids). Also: user_group_ids, alert contacts. | inferred |

Code tables: `monitor_state_code` (2 values), `monitor_type_code` (27 values). Run `s247cli explain <table> <code>` for one value.

### MSP and business units

Managed service provider (MSP) accounts, their customer accounts and the status of their monitors.

| Term | Definition | Flags |
|---|---|---|
| **Business unit** (`business_unit`) | A sub-account of a Business Units (BU) account, with its own monitors and license share. The BU endpoints need the Site24x7.Bu scopes. Also: business units, bu. |  |
| **MSP customer account** (`msp_customer`) | A customer account managed by an MSP account, identified by its user_id and its zaaid (account ID), with a name. The zaaid is what the customerZaaid request header takes to act on that account. Also: msp customer, customer account, zaaid, customer_name, managed customer. | inferred |
| **MSP third-party integration** (`msp_integration`) | A third-party integration (webhook, PagerDuty, Slack, ServiceNow and others) defined at MSP level. Its settings hold service keys and tokens, so s247cli api refuses msp/integration. Also: msp integrations. |  |
| **MSP monitor status** (`msp_monitor_status`) | The status of one monitor in a customer account, with the time it was last polled and the reason it is down or in trouble, as seen from the MSP account. Also: global monitor status, customer wise monitor status. |  |
| **MSP profile** (`msp_profile`) | A location, threshold or notification profile, or an email template, that an MSP defines once at MSP level for its customer accounts. Also: msp location profile, msp threshold profile, msp notification profile, msp email template. |  |
| **MSP monitor counts** (`msp_status_count`) | The number of monitors in each status (up, down, trouble, critical, maintenance, suspended, discovery, configuration error) and in total for one customer account. The report is paged with from and limit and uses API version 2.1. Also: customer wise monitor count, monitor count based on status. |  |
| **MSP customer subscription** (`msp_subscription`) | The plan, monitor and add-on limits and usage of each customer account of an MSP. Also: customer subscriptions. |  |

### On-call schedules

On-call schedules and their shifts.

| Term | Definition | Flags |
|---|---|---|
| **On-call schedule** (`on_call_schedule`) | A named schedule that says which user groups are alerted in which shift, with a timezone, an optional rotation and days excluded from it. Also: on call, on-call, on_call_schedule_id, rota. |  |
| **On-call shift** (`on_call_shift`) | One shift of an on-call schedule: a name, a start time of day, a duration in hours and the user groups alerted during it. Also: shift, shifts. | inferred |

### Outages and alarms

Outages and alarms of monitors.

| Term | Definition | Flags |
|---|---|---|
| **Alarm** (`alarm`) | A down, trouble or critical event raised for a monitor in the window. GET /reports/alarm lists alarms of every monitor; GET /reports/alarm/{id} lists one monitor's and adds its availability summary. Also: alert, alarms. |  |
| **Alarm technician** (`alarm_technician`) | The user an alarm is assigned to, set with Assign Technician (also at MSP level). The assignment is a write; the read APIs do not return it. Also: assign technician, technician. |  |
| **Open outage** (`open_outage`) | An outage still in progress. The outage report has no field for it; s247cli investigate treats an outage as open when the monitor is not up now and the outage has no end or ends within 15 minutes of now. Also: ongoing outage, current outage, outage in progress. | inferred |
| **Outage** (`outage`) | A period in which one monitor was down, in trouble, critical or in maintenance, with start, end, duration and reason. Returned per monitor by GET /reports/outage/{id}. Also: incident, downtime event, outage_id, event. |  |
| **Outage comment** (`outage_comment`) | The latest comment a user added to the outage (latest_comment). "-" means none; s247cli prints nothing then. Also: latest_comment, comment, note. |  |
| **Outage reason** (`outage_reason`) | Site24x7's text for why the event happened, e.g. a BGP route error. Also: reason, cause. |  |
| **Outage type** (`outage_type`) | What kind of event an outage or alarm is: 0 down, 2 trouble, 3 critical, 7 maintenance (same numbers as the monitor status constants). Also: type, event type. |  |
| **Root cause analysis** (`rca`) | An RCA report Site24x7 can attach to an outage (rca, image_file). The compact output drops RCA file paths and screenshot URLs. Also: RCA, root cause, image_file. | not_recorded |

Code tables: `outage_type_code` (4 values). Run `s247cli explain <table> <code>` for one value.

### Profiles

Threshold, notification and location profiles that monitors point to (monitor-profiles commands).

| Term | Definition | Flags |
|---|---|---|
| **Attribute alert group** (`attribute_alert_group`) | A set of monitor attributes whose threshold breaches alert a chosen user group, with the list of attributes that can be used (Attribute Details). Also: attribute groups, attribute alert groups, attribute details. |  |
| **Resource check parameters** (`resource_check_parameters`) | The request-body reference of the checks a resource check profile can hold. It has no endpoints of its own. Also: resource check parameters. |  |
| **Resource check profile** (`resource_check_profile`) | A profile of resource checks (files, directories, processes, services and so on) applied to server monitors. The API reads one by ID; it has no list. Also: resource profile, resource checks. |  |
| **Threshold parameters** (`threshold_parameters`) | The request-body reference of threshold attributes per monitor type, used when creating or updating threshold profiles. It has no endpoints of its own. Also: threshold attributes. |  |
| **Threshold rule** (`threshold_rule`) | One limit inside a threshold profile: when an attribute's polled value is above, below or equal to a value for a number of polls (strategy), the monitor goes trouble, critical or down. Response time limits come as primary and secondary lists (for the primary and secondary location checks). Also: threshold, limit, comparison_operator, polls_check. |  |
| **Threshold severity** (`threshold_severity`) | The status a monitor takes when a threshold rule is met: down (0), trouble (2) or critical (3). Also: severity. |  |
| **Time-based threshold profile** (`time_based_threshold`) | A threshold profile (profile_type 3) whose thresholds change with the time of day or week. It is read and written through the same /threshold_profiles endpoints as other threshold profiles. Also: time based threshold, time-based threshold profile. |  |

Code tables: `alert_medium_code` (5 values), `threshold_profile_type_code` (3 values), `threshold_severity_code` (3 values). Run `s247cli explain <table> <code>` for one value.

### Other report types

The report types of the API reference that s247cli has no command for: basic availability, summary, step, busy hours, trend, forecast, top and bottom N, custom, FQDN, security and scheduled reports.

| Term | Definition | Flags |
|---|---|---|
| **Basic availability** (`basic_availability`) | Availability and downtime percentages and durations by monitor, group, type, tag or for all monitors, from /availability. s247cli reads the availability summary report instead, because this endpoint was seen to report an open outage as up time when the window ends before now. Also: basic availability report. |  |
| **Bottom N report** (`bottom_n_report`) | The N monitors of a type with the lowest value of an attribute for a period, optionally within a group. Also: bottom n. |  |
| **Busy hours report** (`busy_hours_report`) | Response time or other attributes of a monitor grouped by hour of day or day of week (segment_type), to show when it is busiest. Also: busy hours. |  |
| **Custom report** (`custom_report`) | A report defined by the user (monitors, attributes, period), including the global benchmark report. The API only creates, changes and deletes them; it has no documented read. Also: custom reports, global benchmark report. |  |
| **Forecast report** (`forecast_report`) | A projection of a resource attribute (such as disk or memory use) of a monitor or monitor type, by day or by percentage. Also: forecast. |  |
| **SSL and domain expiry report** (`fqdn_report`) | The FQDN report: SSL certificate and domain expiry dates of the monitored domains. Also: fqdn report, ssl and domain expiry, domain expiry. |  |
| **Health trend report** (`health_trend_report`) | Counts of downs, alarms and similar events per monitor, group, type or for all monitors, to show how health changes over time. Also: trend report, health trend. |  |
| **Scheduled report** (`scheduled_report`) | A report Site24x7 generates and emails on a schedule (daily, weekly, monthly) to chosen users. Also: scheduled reports, report schedule. |  |
| **Security report** (`security_report`) | Brand reputation, SSL/TLS grade, RBL (blocklist) and website defacement reports of website monitors. Also: brand reputation, rbl report, defacement report, ssl grade. |  |
| **Step summary report** (`step_summary_report`) | Availability or response time of each step of a transaction monitor, by monitor (and location) or by group, for a report period. Also: step summary. |  |
| **Summary report** (`summary_report`) | A per-monitor (or group, type or all monitors) summary of availability and performance attributes for a report period. Also: summary reports. |  |
| **Top N availability report** (`top_n_availability_report`) | The N monitors with the best availability for a period, for all monitors, a type or a group. Also: top n availability. |  |
| **Top N report** (`top_n_report`) | The N monitors of a type with the highest value of an attribute (response time by default) for a period, optionally within a group. Also: top n. |  |

### Availability and performance reports

Availability and performance reports, and the metrics they carry.

| Term | Definition | Flags |
|---|---|---|
| **All-locations aggregate** (`aggregate_location`) | In performance table_data, the key "0" holds the aggregate over all locations. Other keys are location IDs. s247cli prints "0" as "all". Also: location 0, all locations, overall. | docs_vs_live |
| **Alarm count** (`alarm_count`) | Number of alarms in the window (alarm_count). It can be much larger than down_count (docs sample: 229 alarms, 19 downs), so it likely also counts trouble and critical alarms. Not present in every response. Also: alarms, alert count. | inferred |
| **Availability report** (`availability_report`) | Up, down, maintenance and unmanaged time of one monitor over a report window, with counts, MTTR and MTBF; optionally broken down per location. Also: uptime, uptime report, SLA report, availability summary. |  |
| **Down count** (`down_count`) | Number of times the monitor went down in the window (down_count). MTTR and MTBF divide by it. Also: outage count, number of outages, downs. |  |
| **Downtime** (`downtime`) | Time in the window during which the monitor was down (downtime_duration). Trouble and critical time are not downtime. Also: down time, outage time, downtime_duration. | inferred |
| **Granularity** (`granularity`) | The aggregation step of a performance report (unit_of_time): raw, hourly, daily, weekly or monthly. Site24x7 allows only some granularities per period and rejects the rest. The response names it in info.metric_aggregation_name. Also: unit_of_time, aggregation, resolution. |  |
| **Group uptime** (`group_uptime`) | The availability of a monitor group in the web UI's group reports: the plain average of its monitors' availability percentages (sum divided by the number of monitors), not weighted by monitored time. | not_recorded |
| **Maintenance mode** (`maintenance_mode`) | Whether an availability report counts scheduled maintenance as its own share ("separate", the default) or as up time ("up"). s247cli reports availability works out "up" from the durations with --maintenance-as-up (no API option is sent) and shows the mode in summary.maintenance_mode. Also: maintenance_required, maintenance-as-up, maintenance as up, maintenance time for uptime calculation. | not_recorded |
| **Maintenance time** (`maintenance_time`) | Time the monitor spent in a scheduled maintenance window (maintenance_duration). It is part of monitored time. Also: maintenance, maintenance_duration, scheduled maintenance. |  |
| **Monitored time** (`monitored_time`) | The time in the window that Site24x7 counted for a monitor: up + down + maintenance. It leaves out unmanaged (suspended) time and time the monitor did not exist or was not polled. All availability percentages are shares of monitored time, not of the window. Also: monitored, counted time, measured time. |  |
| **Performance metric** (`performance_metric`) | One measured quantity in a performance report, keyed by an upper-case key (RESPONSETIME, ...), with a title and unit. Which keys exist depends on the monitor type. Also: metric, RESPONSETIME, response time, table_data. |  |
| **Performance report** (`performance_report`) | Per-metric aggregates (average, min, max, 95th percentile) and optional time series for one monitor over a window, per location and for all locations together (location "0"). Also: response time report, performance. |  |
| **Report window** (`report_window`) | The start and end time Site24x7 actually used for a report (info.start_time, info.end_time), with the period's name (info.period_name). It can differ from what the period name suggests. Also: window, report period, from, to, start_time, end_time. |  |
| **Unmanaged time** (`unmanaged_time`) | Time the monitor was suspended (unmanaged_duration). It is not part of monitored time and does not lower availability. Also: unmanaged, suspended time, unmanaged_duration. |  |

Code tables: `unit_of_time_code` (5 values). Run `s247cli explain <table> <code>` for one value.

### Real User Monitoring

Real User Monitoring applications.

| Term | Definition | Flags |
|---|---|---|
| **RUM application** (`rum_application`) | A web or mobile application (type web, android, ios...) monitored by Real User Monitoring through a script or SDK. It reports unique users, sessions, errors, load time parts and how many users were satisfied, tolerating or frustrated against its Apdex threshold. Also: rum, real user monitoring, rum app, real user monitor. | inferred |
| **RUM filterable performance** (`rum_filterable_performance`) | Performance of a RUM application for one metric type, optionally filtered by one or two dimensions (browser, device, country, connection). Also: rum performance list. |  |
| **RUM graph data** (`rum_graph`) | Time series of a RUM application: response time split-up, throughput and the development summary. Also: rum graph. |  |
| **RUM JavaScript error** (`rum_js_error`) | JavaScript errors seen by RUM in real browsers, as a summary and a list. Also: js errors, javascript errors. |  |
| **RUM application metrics** (`rum_metrics`) | Geography, transaction, browser and device break-ups of a RUM application for a time window. Also: rum geographic, rum browser, rum device. |  |
| **RUM resource** (`rum_resource`) | Performance of the resources (scripts, images, styles) a RUM application loads, overall and per domain. Also: rum resources. |  |
| **RUM top report** (`rum_top_report`) | The top 10 or top N countries, regions or internet service providers of a RUM application by an attribute. Also: rum top 10, rum top n, isp report. |  |
| **RUM transaction** (`rum_transaction`) | One page or transaction of a RUM application as measured in real browsers, read by its name. Also: rum transaction details, individual transaction. |  |
| **RUM transaction graph** (`rum_transaction_graph`) | Time series of one RUM transaction: response time split-up, throughput and response time. Also: rum transaction graphs. |  |

### SLA reports

SLA reports, which compare a monitor's results with the SLA targets set in Site24x7.

| Term | Definition | Flags |
|---|---|---|
| **SLA report** (`sla_report`) | The result of one SLA for one monitor over a report window: the target (expected), what was achieved, and whether the target was met. There are availability, response time and composite SLAs. The SLA definitions (sla_id, targets, business hours) are set in Site24x7; the API reference has report endpoints only. Also: sla, sla reports, sla_reports, service level agreement report. |  |
| **SLA executive summary** (`sla_summary`) | The SLA results of one monitor group in one report: the report window, overall availability and response time SLA percentages, the best response time and, per monitor, its availability and response time SLA outcomes. Also: executive summary, executive_summary, sla summary. | inferred |

### Current status

Current status of monitors, status counts and per-location poll results.

| Term | Definition | Flags |
|---|---|---|
| **Current status** (`current_status`) | A snapshot of every monitor's latest status, grouped by monitor group, with the primary attribute value, down reason, how long the status has lasted, and per-location results. Also: live status, dashboard status, status now. |  |
| **Down reason** (`down_reason`) | Site24x7's text explaining the current non-up status, e.g. a DNS or BGP error. s247cli prints it as "reason". Also: reason, error message, failure reason. |  |
| **Last polled time** (`last_polled`) | When the monitor (or one location) last ran its check, in the Site24x7 date format. Also: last_polled_time, last check, last poll. |  |
| **Monitor status** (`monitor_status`) | The result of a monitor's latest poll, as a number: 0 down, 1 up, 2 trouble, 3 critical, 5 suspended, 7 maintenance, 9 discovery, 10 configuration error. Location results are combined into one monitor status. Also: status, health, state of monitor, up, down, trouble, critical. |  |
| **Primary attribute** (`primary_attribute`) | The main measurement a monitor type reports in current status (for a website, response time): attribute_key, attribute_label, attribute_value and unit. s247cli prints value with its unit. Also: attribute, attribute_value, value, metric value. | inferred |
| **Status count** (`status_count`) | Number of monitors in each status (up, down, trouble, critical, maintenance, suspended, discovery, configuration_error) plus total. Also: counts, monitor counts, summary counts. |  |
| **Status duration** (`status_duration`) | How long the monitor has been in its current status, as duration text. downtime_millis gives the same span in milliseconds for monitors that are down. Also: duration, since, downtime_millis. | inferred |

Code tables: `monitor_status_code` (8 values). Run `s247cli explain <table> <code>` for one value.

### Status pages

Public status pages and their announcements.

| Term | Definition | Flags |
|---|---|---|
| **Status page announcement** (`status_announcement`) | A message shown on a status page: a heading, a description, a start time, an expiry and whether it is pinned on top. Also: announcement, announcements, status announcement. | inferred |
| **Status page** (`status_page`) | A public page that shows the status of selected monitors or monitor groups to customers (status_viewid), with an optional custom domain and announcements. It is a different object from an Operations dashboard. Also: status pages, status dashboard, status_viewid, status_dashboards, public status page. |  |

### Tags

Tags that label monitors.

| Term | Definition | Flags |
|---|---|---|
| **Tag** (`tag`) | A label attached to monitors, with a name, an optional value and a type (user defined or system generated for AWS). Tags group monitors across monitor groups and can scope maintenance windows and reports. Also: tags, tag_id, tag_name, tag_value, label. |  |

Code tables: `tag_type_code` (2 values). Run `s247cli explain <table> <code>` for one value.

### Console-only features (no API)

Console features that have no API. They are listed so that explain can say so, not because s247cli can read them.

| Term | Definition | Flags |
|---|---|---|
| **Account settings** (`account_settings`) | The My Account page (profile, time zone, preferences). No read API in /help/api. Also: my account. | ui_only |
| **ADDM flow map** (`addm_flow_map`) | The application discovery and dependency map. No API. Also: addm, flow map. | ui_only |
| **Advanced analytics** (`advanced_analytics`) | Zoho Analytics reports on Site24x7 data. No API. Also: zoho analytics. | ui_only |
| **AI integrations** (`ai_integration`) | AI integrations and log forwarding settings. No API section. Also: ai integrations, log forwarding. | ui_only |
| **Alarm acknowledge and assign** (`alarm_acknowledge`) | Acknowledging an alarm or assigning it to a user in the console. The state is not in the alarm APIs. Also: acknowledge, assign alarm, alarm owner. | ui_only |
| **Alarm category** (`alarm_category`) | A user-defined label to group alarms in the console. No API section. Also: alarm categories. | ui_only |
| **Alert log** (`alert_log`) | The console list of notifications Site24x7 sent and whether they were delivered. No API section; s247cli investigate can only infer possible missed alerts. Also: alert logs, notification log. | ui_only |
| **Confirmed anomaly toggle** (`anomaly_confirmation`) | The console switch between detected and confirmed anomalies. Not documented in the anomaly API. Also: confirmed anomalies, detected anomalies. | ui_only |
| **APM business transaction rule** (`apm_business_transaction_rule`) | Rules that name and group APM business transactions, and request attributes. No API section. Also: business transaction rules, request attributes. | ui_only |
| **APM custom attributes and flow map** (`apm_custom_attribute`) | APM flow map, custom attributes and host license views. No API. Also: custom attributes, apm flow map. | ui_only |
| **APM process monitoring rule** (`apm_process_rule`) | Auto-profiler rules that decide which processes APM Insight instruments. No API section. Also: auto profiler, process monitoring rules. | ui_only |
| **AppLogs saved search and alert** (`applog_saved_search`) | Saved searches, log tags and log alerts. Not in /help/api; only in the console and the knowledge base. Also: saved search, log alert, log tags. | ui_only |
| **Capacity planning** (`capacity_planning`) | Forecast views of resource use in the console. No API section. Also: capacity, capacity planning. | ui_only |
| **CDN report** (`cdn_report`) | CDN performance reports. No API section. Also: cdn reports. | ui_only |
| **Custom dashboard** (`custom_dashboard`) | Custom dashboards and their widgets. No documented read API; s247cli dashboards reads operations dashboards only. Also: custom dashboards, widgets. | ui_only |
| **Custom role** (`custom_role`) | A user role with chosen permissions. No API section. Also: user roles, custom roles. | ui_only |
| **Discovered resources** (`discovered_resources`) | Resources found by discovery but not yet monitored. No API. Also: discovery. | ui_only |
| **Downloads** (`downloads_page`) | The console page to download agents and pollers. No API. Also: agent download, poller download. | ui_only |
| **Help assistant** (`help_assistant`) | The in-app help assistant and onboarding checklist. No API. Also: onboarding, quick links. | ui_only |
| **Kubernetes dashboards** (`kubernetes_dashboard`) | Kubernetes infrastructure dashboards. No API section. Also: kubernetes. | ui_only |
| **License usage tiles** (`license_usage`) | Basic, host and advanced license usage tiles and the confirmed anomalies counter of the monitor status page. Not in current_status. Also: license tiles. | ui_only |
| **LLM observability** (`llm_observability`) | LLM observability (beta) dashboards. No API section. Also: llm, opentelemetry llm. | ui_only |
| **Meraki discovery** (`meraki_discovery`) | The Meraki organisation discovery wizard. Console only; discovered devices read back as monitors. Also: meraki. | ui_only |
| **Mobile APM** (`mobile_apm`) | Mobile application performance monitoring. No API section. Also: mobileapm, mobile apm. | ui_only |
| **Monitor import and export** (`monitor_export`) | Exporting monitors to CSV and importing them. Console only. Also: export monitors, import monitors, csv export. | ui_only |
| **NetFlow** (`netflow`) | Flow export configuration and NetFlow traffic views. No API section. Also: flow export, netflow traffic. | ui_only |
| **Network discovery** (`network_discovery`) | Network device discovery and inventory. No API section. Also: agentless discovery, device discovery. | ui_only |
| **NOC view** (`noc_view`) | The full-screen network operations center layout of monitor status. The layout is console only; the data is current status. Also: noc. | ui_only |
| **Notification template** (`notification_template`) | The message layout used for alerts. No API section. Also: notification templates. | ui_only |
| **Plugin catalogue** (`plugin_catalogue`) | The catalogue of plugin integrations. No API. Also: plugins. | ui_only |
| **On-premise poller dashboards** (`poller_health_dashboard`) | Latency, high availability, health and inventory dashboards of on-premise pollers. No API. Also: poller health dashboard. | ui_only |
| **Public report** (`public_report`) | A report shared by a public link. No API section; s247cli never prints share links. Also: public reports, shared report. | ui_only |
| **Reanalyze RCA** (`rca_reanalyze`) | Re-running the root cause analysis of an outage. UI only; the API only reads the report. Also: reanalyze, rerun rca. | ui_only |
| **Scheduled IT automation** (`scheduled_it_automation`) | IT automations run on a schedule. The list and form have no API section of their own. Also: schedule it automation. | ui_only |
| **SDN integrations** (`sdn_integration`) | Software-defined network integrations such as Arista CloudVision. No API section. Also: sdn, cloudvision. | ui_only |
| **Service level objective** (`slo`) | An SLO tracked in the console. Not the same as the SLA settings API. Also: SLOs, service level objectives. | ui_only |
| **Smart group** (`smart_group`) | A monitor group filled by rules instead of by hand. No API section. Also: smart groups. | ui_only |
| **VMware health dashboard** (`vmware_health_dashboard`) | The VMware health dashboard and child-type lists (datastores, resource pools and so on). Not documented as APIs. Also: vmware dashboard, datastore list. | ui_only |
| **Web performance tiles** (`web_performance_tile`) | Lighthouse, CDN report, Web Vitals, Apdex and industry rank tiles of a monitor summary. No documented API. Also: lighthouse, web vitals, apdex tile, industry rank. | ui_only |
| **IT automation workflow** (`workflow`) | A chain of IT automation steps (a circuit) in the console. No API section; single IT automations do have one. Also: workflows, circuits, circuit executions. | ui_only |
| **Zia agent** (`zia_agent`) | Zia agents, tasks and guardrail profiles in the console. No API section. Also: zia, guardrail profiles, zia tasks. | ui_only |

### Users and user groups

Users of the account, their roles, and the user groups that receive alerts.

| Term | Definition | Flags |
|---|---|---|
| **User** (`user`) | A person with a login to the Site24x7 account, with a role, user group memberships and the alert mediums they are notified by. Also: users, user_id, account user, contact. |  |
| **User role** (`user_role`) | The access level of a user (user_role): no access, super administrator, administrator, operator, billing contact, spokesperson, hosting provider or read only. StatusIQ and CloudSpend roles are separate fields. Also: user_role, role, access level. |  |

Code tables: `product_code` (3 values), `user_role_code` (8 values). Run `s247cli explain <table> <code>` for one value.

## Metrics

### Alarm count (`alarm_count_metric`)

Number of alarms in the window, as given by the API.

- Formula: `alarm_count (as given by the API)`
- Unit: alarms. Grain: monitor x report window.
- In s247cli: `reports availability` `summary.alarm_count`
- Concept: Alarm count. Lineage: fx.rec.report_availability, fx.docs.report_availability_summary. Certification: draft. Flags: inferred.

Pitfalls:

- Not the same as down_count; which statuses it counts is not documented here.
- Absent from some responses; s247cli then leaves the field out.

### Availability % (`availability_pct`)

Share of monitored time in which the monitor was up.

- Formula: `100 * availability_duration / (availability_duration + downtime_duration + maintenance_duration)`
- Unit: percent. Grain: monitor x report window (x location with --locations).
- Excludes: Unmanaged (suspended) time and time the monitor did not exist or was not polled. The denominator is monitored time, not the report window.
- Rounding: The API gives 2 decimals; the web UI shows 3. s247cli recomputes 3 decimals from the durations, which are themselves given to the minute.
- No data: When nothing was monitored (all durations 0), the API still says 100 for the summary and "-" per location (recorded).
- In s247cli: `reports availability` `summary.availability_pct`; `reports availability` `locations.availability_pct`
- Concept: Availability report. Lineage: code.reports, doc.status, live.availability_monitored, fx.rec.report_availability, fx.rec.report_availability_summary, fx.docs.report_availability_summary, api.reports.availability.params, help.monitor_summary_report. Certification: draft.

Pitfalls:

- Reported case: a monitor created 1h32m into a 24h window and down since showed 0.03% available with 22h28m down (UI: 0.029%). That is correct: the 1h32m before it existed is not monitored time. Compare summary.monitored with the window before reading the percentage.
- GET /availability/monitor/{id} (basic availability) is wrong for windows that end before now when an outage is still open. Recorded, one monitor that went down at 16:19 on day D and stayed down, asked on day D+1 for period 2 ("Last 7 days (till yesterday)"): basic says 100% available, 0 down events, 7h41m up; /reports/availability_summary/{id} says 0.086%, 1 down event, 7h41m down (the outage start matches the web UI). A custom 7d window ending now gave 28.8% / 18h40m down (basic) against 0.025% / 26h13m down (summary). Windows that end now and lie inside the outage (24h, Today) agree. s247cli therefore only calls the summary endpoint. Fixtures: report_availability_basic_7d.json against report_availability_7d.json.
- For reports alarms without a monitor ID, durations and counts are summed over all monitors (recorded: 11 days of up time in a 24h window).
- Maintenance is its own share by default (summary.maintenance_mode "separate"). With --maintenance-as-up it counts as up time and maintenance_mode is "up". The web UI has the same choice ("Maintenance time for uptime calculation"): before comparing with a UI report, check which mode both used.

### Down count (`down_count_metric`)

Number of down events in the window.

- Formula: `down_count (as given by the API)`
- Unit: events. Grain: monitor x report window (x location).
- In s247cli: `reports availability` `summary.down_count`
- Concept: Down count. Lineage: fx.rec.report_availability. Certification: draft.

### Downtime duration (`downtime_duration`)

Total time down in the window, as duration text.

- Formula: `downtime_duration (as given by the API)`
- Unit: duration. Grain: monitor x report window (x location).
- In s247cli: `reports availability` `summary.downtime`
- Concept: Downtime. Lineage: fx.rec.report_availability. Certification: draft.

### Downtime % (`downtime_pct`)

Share of monitored time in which the monitor was down.

- Formula: `100 * downtime_duration / (availability_duration + downtime_duration + maintenance_duration)`
- Unit: percent. Grain: monitor x report window.
- Rounding: same as availability_pct
- In s247cli: `reports availability` `summary.downtime_pct`
- Concept: Availability report. Lineage: code.reports, fx.rec.report_alarms. Certification: draft.

Pitfalls:

- availability_pct + downtime_pct + maintenance_pct = 100 (up to rounding); unmanaged_pct is not part of that sum.

### Maintenance % (`maintenance_pct`)

Share of monitored time spent in scheduled maintenance.

- Formula: `100 * maintenance_duration / (availability_duration + downtime_duration + maintenance_duration)`
- Unit: percent. Grain: monitor x report window.
- Rounding: same as availability_pct
- In s247cli: `reports availability` `summary.maintenance_pct`
- Concept: Availability report. Lineage: code.reports. Certification: draft.

Pitfalls:

- 0 with --maintenance-as-up (summary.maintenance_mode "up"): the maintenance time is then inside availability_pct.

### Monitored time (duration) (`monitored_duration`)

Up + down + maintenance time, the denominator of the availability percentages.

- Formula: `availability_duration + downtime_duration + maintenance_duration`
- Unit: duration. Grain: monitor x report window.
- In s247cli: `reports availability` `summary.monitored`; `reports availability` `summary.note`
- Concept: Monitored time. Lineage: code.reports, live.availability_monitored. Certification: draft.

Pitfalls:

- Shorter than the window when the monitor was created, suspended or not polled during part of it.

### Monitors by status (`monitors_by_status`)

Number of monitors whose current status is a given value.

- Formula: `COUNT(monitor) GROUP BY monitor_status`
- Unit: monitors. Grain: account (or group / type with status --group / --type).
- In s247cli: `status` `counts.up`
- Concept: Status count. Lineage: api.status_count, fx.rec.status_count. Certification: draft.

Pitfalls:

- total is the sum of every bucket, suspended included (recorded: 94 = 66 up + 1 down + 3 configuration_error + 24 suspended). Do not read total as "monitors being checked".

### MTBF (mean time between failures) (`mtbf`)

Average up time per down event in the window; needs at least 2 down events.

- Formula: `availability_duration / down_count`
- Unit: duration. Grain: monitor x report window (x location).
- No data: Undefined when down_count is under 2; the CLI gives null with mtbf_note. Not consistent when down_count is 0: for the same monitor and window, /availability/monitor returned the up time (3h8m) while /reports/alarm/{id} returned "0 Mins 0 Secs" (recorded).
- In s247cli: `reports availability` `summary.mtbf`
- Concept: Availability report. Lineage: fx.rec.report_alarms, fx.rec.report_availability, fx.docs.report_availability_summary. Certification: draft.

Pitfalls:

- With no failures MTBF is undefined; treat 0 or the full up time as "no failures", not as a measurement.
- MTBF is undefined below 2 outages (needs 2+): the API still returns a value for 1 (for example 23 Secs), which is not a mean. The CLI reports mtbf as null.

### MTTR (mean time to repair) (`mttr`)

Average length of a down event in the window.

- Formula: `downtime_duration / down_count`
- Unit: duration. Grain: monitor x report window (x location).
- No data: Undefined when down_count is 0. The API returns "0 Mins 0 Secs"; the CLI gives null with mttr_note.
- In s247cli: `reports availability` `summary.mttr`
- Concept: Availability report. Lineage: fx.rec.report_alarms, fx.docs.report_availability_summary. Certification: draft.

Pitfalls:

- Only down time counts; trouble and critical periods are not repairs here.
- Undefined with no outage: the CLI reports mttr as null (needs 1+ outage).

### Performance average (`perf_average`)

Mean of a performance metric over the window at the chosen granularity.

- Formula: `table_data.<location>.<METRIC>.average`
- Unit: the metric's unit (base_unit, e.g. ms). Grain: monitor x metric x location x report window.
- In s247cli: `reports performance` `metrics.avg`
- Concept: Performance metric. Lineage: fx.rec.report_performance, code.reports. Certification: draft.

Pitfalls:

- Location "0" ("all") aggregates every location; per-location values can differ widely.

### Performance maximum (`perf_max`)

Largest value of a performance metric in the window.

- Formula: `table_data.<location>.<METRIC>.max`
- Unit: the metric's unit. Grain: monitor x metric x location x report window.
- In s247cli: `reports performance` `metrics.max`
- Concept: Performance metric. Lineage: fx.rec.report_performance. Certification: draft.

### Performance minimum (`perf_min`)

Smallest value of a performance metric in the window.

- Formula: `table_data.<location>.<METRIC>.min`
- Unit: the metric's unit. Grain: monitor x metric x location x report window.
- In s247cli: `reports performance` `metrics.min`
- Concept: Performance metric. Lineage: fx.rec.report_performance. Certification: draft.

### Performance 95th percentile (`perf_p95`)

95th percentile of a performance metric in the window.

- Formula: `table_data.<location>.<METRIC>.95_percentile`
- Unit: the metric's unit. Grain: monitor x metric x location x report window.
- In s247cli: `reports performance` `metrics.p95`
- Concept: Performance metric. Lineage: fx.rec.report_performance. Certification: draft.

Pitfalls:

- Not always present; s247cli leaves p95 out when the API has none.

### Unmanaged % (`unmanaged_pct`)

Site24x7's unmanaged_percentage, passed through (rounded to 3 decimals). Its denominator is not documented: it is not a share of monitored time (docs sample: 66.73% unmanaged next to 93.36% available).

- Formula: `unmanaged_percentage (as given by the API)`
- Unit: percent. Grain: monitor x report window.
- In s247cli: `reports availability` `summary.unmanaged_pct`
- Concept: Availability report. Lineage: fx.docs.report_availability_summary, code.reports. Certification: draft. Flags: inferred.

## Mappings by area

Kind read is a GET; write changes Site24x7. The s247cli column names the command, the `s247cli api` path, refused, or not implemented. Group is the API reference group.

### Account configuration

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /email_templates` | Site24x7.Admin.Read | 2.0 | `s247cli api email_templates` | `email_template` | 43 | not_recorded |
| read | `GET /email_templates/{template_id}` | Site24x7.Admin.Read | 2.0 | `s247cli api email_templates/{template_id}` | `email_template` | 43 | not_recorded |
| write | `POST /email_templates` | Site24x7.Admin.Create | 2.0 | not implemented | `email_template` | 43 | not_recorded |
| write | `DELETE /email_templates/{template_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `email_template` | 43 | not_recorded |
| write | `PUT /email_templates/{template_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `email_template` | 43 | not_recorded |
| read | `GET /global_parameters` | Site24x7.Admin.Read | 2.0 | `s247cli api global_parameters` | `global_parameter` | 44 | not_recorded |
| write | `POST /global_parameters` | Site24x7.Admin.Create | 2.0 | not implemented | `global_parameter` | 44 | not_recorded |
| write | `DELETE /global_parameters/{parameter_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `global_parameter` | 44 | not_recorded |
| write | `PUT /global_parameters/{parameter_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `global_parameter` | 44 | not_recorded |
| read | `GET /rules` | Site24x7.Admin.Read | 2.0 | `s247cli api rules` | `configuration_rule` | 51 | not_recorded |
| read | `GET /rules/{rule_id}` | Site24x7.Admin.Read | 2.0 | `s247cli api rules/{rule_id}` | `configuration_rule` | 51 | not_recorded |
| write | `DELETE /rules/{rule_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `configuration_rule` | 51 | not_recorded |
| write | `PUT /rules/run_rule/{rule_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `configuration_rule` | 51 | inferred, not_recorded |
| read | `GET /monitors/bulk_action/status` | Site24x7.Admin.Read | 2.0 | `s247cli api monitors/bulk_action/status` | `bulk_action` | 52 | not_recorded |
| write | `PUT /monitors/bulk_action` | Site24x7.Admin.Update | 2.0 | not implemented | `bulk_action` | 52 | not_recorded |
| read | `GET /business_hours` | Site24x7.Admin.Read | 2.0 | `s247cli api business_hours` | `business_hours` | 54 | not_recorded |
| read | `GET /business_hours/{business_hours_id}` | Site24x7.Admin.Read | 2.0 | `s247cli api business_hours/{business_hours_id}` | `business_hours` | 54 | not_recorded |
| write | `POST /business_hours` | Site24x7.Admin.Create | 2.0 | not implemented | `business_hours` | 54 | not_recorded |
| write | `DELETE /business_hours/{business_hours_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `business_hours` | 54 | not_recorded |
| write | `PUT /business_hours/{business_hours_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `business_hours` | 54 | not_recorded |
| read | `GET /milestone` | Site24x7.Admin.Read | 2.0 | `s247cli api milestone` | `milestone_marker` | 56 | not_recorded |
| write | `POST /milestone` | Site24x7.Admin.Create | 2.0 | not implemented | `milestone_marker` | 56 | not_recorded |
| write | `DELETE /milestone` | Site24x7.Admin.Delete | 2.0 | not implemented | `milestone_marker` | 56 | not_recorded |
| write | `PUT /milestone` | Site24x7.Admin.Update | 2.0 | not implemented | `milestone_marker` | 56 | not_recorded |
| read | `GET /sla_settings/{sla_id}` | Site24x7.Admin.Read | 2.0 | `s247cli api sla_settings/{sla_id}` | `sla_setting` | 57 | not_recorded |
| read | `GET /sla_settings` | Site24x7.Admin.Read | 2.0 | `s247cli api sla_settings` | `sla_setting` | 57 | not_recorded |
| write | `POST /sla_settings` | Site24x7.Admin.Create | 2.0 | not implemented | `sla_setting` | 57 | not_recorded |
| write | `DELETE /sla_settings/{sla_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `sla_setting` | 57 | not_recorded |
| write | `PUT /sla_settings/{sla_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `sla_setting` | 57 | not_recorded |
| read | `GET /uptime_buttons` | Site24x7.Reports.Read | 2.0 | `s247cli api uptime_buttons` | `uptime_button` | 60 | not_recorded |
| read | `GET /uptime_buttons/{monitor_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api uptime_buttons/{monitor_id}` | `uptime_button` | 60 | not_recorded |
| write | `POST /uptime_buttons` | Site24x7.Reports.Create | 2.0 | not implemented | `uptime_button` | 60 | not_recorded |
| write | `DELETE /uptime_buttons/{monitor_id}` | Site24x7.Reports.Delete | 2.0 | not implemented | `uptime_button` | 60 | not_recorded |
| write | `PUT /uptime_buttons/{monitor_id}` | Site24x7.Reports.Update | 2.0 | not implemented | `uptime_button` | 60 | not_recorded |
| read | `GET /subscriptions` | Site24x7.Account.Read | 2.0 | `s247cli api subscriptions` | `subscription` | 61 | not_recorded |
| read | `GET /credential_profiles` | Site24x7.Admin.Read | 2.0 | `s247cli api credential_profiles` | `credential_profile` | 84 | not_recorded |
| write | `POST /credential_profile` | Site24x7.Admin.Create | 2.0 | not implemented | `credential_profile` | 84 | not_recorded |
| write | `DELETE /credential_profile/{profile_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `credential_profile` | 84 | not_recorded |
| write | `PUT /credential_profile/{profile_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `credential_profile` | 84 | not_recorded |
| write | `PUT /poller/{primary_poller_id}/configure_ha_poller/{failover_poller_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `on_premise_poller` | 85 | not_recorded |
| write | `PUT /pollergroup/updatesettings` | Site24x7.Admin.Update | 2.0 | not implemented | `on_premise_poller_group` | 86 | inferred, not_recorded |
| write | `POST /monitors` | Site24x7.Admin.Create | 2.0 | not implemented | `on_premise_poller_group` | 86 | inferred, not_recorded |
| write | `PUT /monitors/pollergroup/redistribute/{poller_group_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `on_premise_poller_group` | 86 | inferred, not_recorded |

### Anomalies

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /reports/anomaly/monitor_groups` | Site24x7.Reports.Read | 2.0 | `anomalies group` | `anomaly` | 62 | not_recorded |
| read | `GET /reports/anomaly` | Site24x7.Reports.Read | 2.0 | `anomalies list` | `anomaly` | 62 | not_recorded |
| read | `GET /reports/anomaly/monitors/type` | Site24x7.Reports.Read | 2.0 | `anomalies monitor` | `anomaly` | 62 | not_recorded |
| read | `GET /anomaly_settings` | Site24x7.Admin.Read | 2.0 | `s247cli api anomaly_settings` | `anomaly_setting` | 62 | inferred, not_recorded |
| read | `GET /reports/anomaly/cloud/{parent_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/anomaly/cloud/{parent_id}` | `anomaly` | 62 | not_recorded |
| write | `PUT /anomaly_settings/{attribute_group_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `anomaly_setting` | 62 | inferred, not_recorded |

### APM Insight

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /apminsight/app/{id}/{time_window}` | Site24x7.Reports.Read | 2.0 | `apm app` | `apm_application` | 63 | not_recorded |
| read | `GET /apminsight/app/{time_window}` | Site24x7.Reports.Read | 2.0 | `apm apps` | `apm_application` | 63 | not_recorded |
| write | `DELETE /apminsight/app/{application_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `apm_application` | 63 | not_recorded |
| write | `POST /apminsight/app/{application_id}/manage` | Site24x7.Admin.Create | 2.0 | not implemented | `apm_application` | 63 | not_recorded |
| write | `POST /apminsight/app/{application_id}/unmanage` | Site24x7.Admin.Create | 2.0 | not implemented | `apm_application` | 63 | not_recorded |
| read | `GET /apminsight/ins/agent_info` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/ins/agent_info` | `apm_instance` | 64 | not_recorded |
| read | `GET /apminsight/ins/{time_window}` | Site24x7.Reports.Read | 2.0 | `apm instances` | `apm_instance` | 64 | not_recorded |
| read | `GET /apminsight/ins/{instance_id}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/ins/{instance_id}/{time_window}` | `apm_instance` | 64 | not_recorded |
| write | `DELETE /apminsight/ins/{instance_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `apm_instance` | 64 | not_recorded |
| write | `POST /apminsight/ins/{instance_id}/manage` | Site24x7.Admin.Create | 2.0 | not implemented | `apm_instance` | 64 | not_recorded |
| write | `POST /apminsight/ins/{instance_id}/unmanage` | Site24x7.Admin.Create | 2.0 | not implemented | `apm_instance` | 64 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/bgtxn/list/{limit}/{attribute_type}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/bgtxn/list/{limit}/{attribute_type}/{time_window}` | `apm_transaction` | 65 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/db/list/{limit}/{attribute_type}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/db/list/{limit}/{attribute_type}/{time_window}` | `apm_database_operation` | 65 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/error/list/{limit}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/error/list/{limit}/{time_window}` | `apm_error` | 65 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/txn/list/{limit}/{attribute_type}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/txn/list/{limit}/{attribute_type}/{time_window}` | `apm_transaction` | 65 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/bgtxn/{txn_id}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/bgtxn/{txn_id}/{time_window}` | `apm_transaction` | 65 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/db/{operation_id}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/db/{operation_id}/{time_window}` | `apm_database_operation` | 65 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/{txn_type}/{txn_id}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/{txn_type}/{txn_id}/{time_window}` | `apm_transaction` | 65 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/tr/list/{limit}/{attr_trc_constant}/{threshold_level}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/tr/list/{limit}/{attr_trc_constant}/{threshold_level}/{time_window}` | `apm_trace` | 66 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/tr/{trace_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/tr/{trace_id}` | `apm_trace` | 66 | not_recorded |
| write | `DELETE /apminsight/app/{application_id}/tr` | Site24x7.Admin.Delete | 2.0 | not implemented | `apm_trace` | 66 | not_recorded |
| write | `DELETE /apminsight/{resource_type}/{resource_id}/tr/{instance_id}_{txn_id}_{collection_time}` | Site24x7.Admin.Delete | 2.0 | not implemented | `apm_trace` | 66 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/graph/{attribute_type}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/graph/{attribute_type}/{time_window}` | `apm_graph` | 67 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/db/graph/{graph_constant}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/db/graph/{graph_constant}/{time_window}` | `apm_graph` | 67 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/{txn_type}/{txn_id}/graph/{graph_constant}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/{txn_type}/{txn_id}/graph/{graph_constant}/{time_window}` | `apm_graph` | 67 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/iis/details/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/iis/details/{time_window}` | `apm_runtime_metrics` | 68 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/jvm/config` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/jvm/config` | `apm_runtime_metrics` | 68 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/jvm/gc/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/jvm/gc/{time_window}` | `apm_runtime_metrics` | 68 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/jvm/summary/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/jvm/summary/{time_window}` | `apm_runtime_metrics` | 68 | not_recorded |
| read | `GET /apminsight/{resource_type}/{resource_id}/jvm/threads/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api apminsight/{resource_type}/{resource_id}/jvm/threads/{time_window}` | `apm_runtime_metrics` | 68 | not_recorded |
| read | `GET /apminsight/agent_config_profiles` | Site24x7.Admin.Read | 2.0 | `s247cli api apminsight/agent_config_profiles` | `apm_agent_config_profile` | 69 | not_recorded |
| read | `GET /apminsight/agent_config_profiles/{agent_type}` | Site24x7.Admin.Read | 2.0 | `s247cli api apminsight/agent_config_profiles/{agent_type}` | `apm_agent_config_profile` | 69 | not_recorded |
| read | `GET /apminsight/default_agent_config_profile/{agent_type}` | Site24x7.Admin.Read | 2.0 | `s247cli api apminsight/default_agent_config_profile/{agent_type}` | `apm_agent_config_profile` | 69 | not_recorded |
| write | `POST /apminsight/agent_config_profile` | Site24x7.Admin.Create | 2.0 | not implemented | `apm_agent_config_profile` | 69 | not_recorded |
| write | `DELETE /apminsight/agent_config_profile/{profile_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `apm_agent_config_profile` | 69 | not_recorded |
| write | `PUT /apminsight/agent_config_profile/{profile_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `apm_agent_config_profile` | 69 | not_recorded |

### Audit log

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /audit_logs` | Site24x7.Operations.Read | 2.0 | `audit list` | `audit_log` | 45 | not_recorded |

### IT automation

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| write | `PUT /monitors/{monitor_id}` | Site24x7.Admin.Update | 2.1 | `automations map` | `it_automation` | 4 | not_recorded |
| read | `GET /it_automation/{id}` | Site24x7.Operations.Read | 2.0 | `automations get` | `it_automation` | 47 | not_recorded |
| read | `GET /it_automation` | Site24x7.Operations.Read | 2.0 | `automations list` | `it_automation` | 47 | not_recorded |
| write | `POST /it_automation` | Site24x7.Operations.Create | 2.0 | `automations create` | `it_automation` | 47 | not_recorded |
| write | `PUT /it_automation/{action_id}` | Site24x7.Operations.Update | 2.0 | `automations update` | `it_automation` | 47 | not_recorded |
| write | `DELETE /it_automation/{action_id}` | Site24x7.Operations.Delete | 2.0 | not implemented | `it_automation` | 47 | not_recorded |
| write | `PUT /it_automation/execute` | Site24x7.Operations.Update | 2.0 | not implemented | `it_automation` | 47 | inferred, not_recorded |
| read | `GET /it_automation/log_report` | Site24x7.Operations.Read | 2.0 | `automations logs` | `automation_log` | 48 | not_recorded |

### Cloud and virtualisation

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /esx_server_details/{esx_server_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api esx_server_details/{esx_server_id}` | `esx_server_metrics` | 5 | inferred, not_recorded |
| read | `GET /reports/inventory/{monitor_type}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/inventory/{monitor_type}` | `azure_inventory` | 80 | not_recorded |

### Core: data centers, auth and output

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /monitor_type_constants` | Site24x7.Admin.Read | 2.0 | `s247cli api monitor_type_constants` | `monitor_type` | 2 | not_recorded |
| read | `GET /device_key` | Site24x7.Admin.Read | 2.0 | refused by `api` | `device_key` | 2 | not_recorded |

### Operations dashboards

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /dashboard_views` | Site24x7.Reports.Read | 2.0 | `dashboards list` | `operations_dashboard` | 59 |  |
| read | `GET /dashboard_views/{id}` | Site24x7.Reports.Read | 2.0 | `dashboards get` | `operations_dashboard` | 59 | not_recorded |
| write | `POST /dashboard_views` | Site24x7.Reports.Create | 2.0 | not implemented | `operations_dashboard` | 59 | not_recorded |
| write | `DELETE /dashboard_views/{dashboard_viewid}` | Site24x7.Reports.Delete | 2.0 | not implemented | `operations_dashboard` | 59 | not_recorded |
| write | `PUT /dashboard_views/{dashboard_viewid}` | Site24x7.Reports.Update | 2.0 | not implemented | `operations_dashboard` | 59 | not_recorded |

### Monitor groups

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /monitor_groups/{id}` | Site24x7.Admin.Read | 2.1 | `monitors groups get` | `monitor_group` | 27 | not_recorded |
| read | `GET /monitor_groups` | Site24x7.Admin.Read | 2.1 | `monitors groups list` | `monitor_group` | 27 |  |
| write | `POST /monitor_groups` | Site24x7.Admin.Create | 2.1 | not implemented | `monitor_group` | 27 | not_recorded |
| write | `DELETE /monitor_groups/{group_id}` | Site24x7.Admin.Delete | 2.1 | not implemented | `monitor_group` | 27 | not_recorded |
| write | `PUT /monitor_groups/{group_id}` | Site24x7.Admin.Update | 2.1 | not implemented | `monitor_group` | 27 | not_recorded |
| write | `PUT /monitor_groups/add_monitors` | Site24x7.Admin.Update | 2.0 | not implemented | `monitor_group` | 27 | not_recorded |
| write | `PUT /monitor_groups/add_monitors/name` | Site24x7.Admin.Update | 2.0 | not implemented | `monitor_group` | 27 | not_recorded |
| read | `GET /subgroups/{group_id}` | Site24x7.Admin.Read | 2.0 | `s247cli api subgroups/{group_id}` | `subgroup` | 28 | not_recorded |
| write | `POST /subgroups` | Site24x7.Admin.Create | 2.0 | not implemented | `subgroup` | 28 | not_recorded |
| write | `DELETE /subgroups/{group_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `subgroup` | 28 | not_recorded |
| write | `PUT /subgroups/{group_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `subgroup` | 28 | not_recorded |
| read | `GET /monitor_group_view/{id}` | Site24x7.Admin.Read | 2.0 | `monitors groups view` | `monitor_group` | 29 | not_recorded |

### Integrations and secrets

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /oauth2_providers` | Site24x7.Admin.Read | 2.0 | refused by `api` | `oauth_provider` | 41 | not_recorded |
| read | `GET /oauth2_providers/{provider_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `oauth_provider` | 41 | not_recorded |
| write | `POST /oauth2_providers` | Site24x7.Admin.Create | 2.0 | not implemented | `oauth_provider` | 41 | not_recorded |
| write | `DELETE /oauth2_providers/{provider_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `oauth_provider` | 41 | not_recorded |
| write | `PUT /oauth2_providers/{provider_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `oauth_provider` | 41 | not_recorded |
| read | `GET /jwt` | Site24x7.Admin.Read | 2.0 | refused by `api` | `web_token` | 42 | not_recorded |
| write | `POST /jwt` | Site24x7.Admin.Create | 2.0 | not implemented | `web_token` | 42 | not_recorded |
| write | `DELETE /jwt/{token_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `web_token` | 42 | not_recorded |
| write | `PUT /jwt/{token_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `web_token` | 42 | not_recorded |
| read | `GET /third_party_services` | Site24x7.Admin.Read | 2.0 | `s247cli api third_party_services` | `third_party_integration` | 49 | not_recorded |
| read | `GET /integration/bigpanda/{service_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `third_party_integration` | 49 | not_recorded |
| read | `GET /integration/connectwise/{service_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `third_party_integration` | 49 | not_recorded |
| read | `GET /integration/event_bridge/{service_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `third_party_integration` | 49 | not_recorded |
| read | `GET /integration/fresh_desk/{service_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `third_party_integration` | 49 | not_recorded |
| read | `GET /integration/fresh_service/{service_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `third_party_integration` | 49 | not_recorded |
| read | `GET /integration/hipchat/{service_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `third_party_integration` | 49 | not_recorded |
| read | `GET /integration/opsgenie/{service_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `third_party_integration` | 49 | not_recorded |
| read | `GET /integration/pager_duty/{service_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `third_party_integration` | 49 | not_recorded |
| read | `GET /integration/service_now/{service_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `third_party_integration` | 49 | not_recorded |
| read | `GET /integration/slack/{service_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `third_party_integration` | 49 | not_recorded |
| read | `GET /integration/stride/{service_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `third_party_integration` | 49 | not_recorded |
| read | `GET /integration/telegram/{service_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `third_party_integration` | 49 | not_recorded |
| read | `GET /integration/webhooks/{service_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `third_party_integration` | 49 | not_recorded |
| read | `GET /integration/zen_desk/{service_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/thirdparty_service/activate/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `POST /integration/bigpanda` | Site24x7.Admin.Create | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `POST /integration/connectwise` | Site24x7.Admin.Create | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `POST /integration/event_bridge` | Site24x7.Admin.Create | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `POST /integration/fresh_desk` | Site24x7.Admin.Create | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `POST /integration/fresh_service` | Site24x7.Admin.Create | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `POST /integration/hipchat` | Site24x7.Admin.Create | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `POST /integration/opsgenie` | Site24x7.Admin.Create | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `POST /integration/pager_duty` | Site24x7.Admin.Create | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `POST /integration/service_now` | Site24x7.Admin.Create | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `POST /integration/slack` | Site24x7.Admin.Create | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `POST /integration/stride` | Site24x7.Admin.Create | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `POST /integration/telegram` | Site24x7.Admin.Create | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `POST /integration/webhooks` | Site24x7.Admin.Create | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `POST /integration/zen_desk` | Site24x7.Admin.Create | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `DELETE /integration/thirdparty_service/{service_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/thirdparty_service/suspend/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/bigpanda/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/connectwise/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/event_bridge/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/fresh_desk/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/fresh_service/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/hipchat/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/opsgenie/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/pager_duty/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/service_now/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/slack/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/telegram/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/webhooks/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/stride/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |
| write | `PUT /integration/zen_desk/{service_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `third_party_integration` | 49 | not_recorded |

### Poll logs and AppLogs

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /applog/search/{start}/{end}/1-{limit}/{desc\|asc}?query=` | Site24x7.Reports.Read | 2.0 | `logs search` | `applog` | none | not_recorded, undocumented |
| read | `GET /reports/log_reports/{id}` | Site24x7.Reports.Read | 2.0 | `logs monitor` | `poll` | 25 |  |
| read | `GET /applog/logtype/{logtype_id}` | Site24x7.Operations.Read | 2.0 | `s247cli api applog/logtype/{logtype_id}` | `log_type` | 82 | not_recorded |
| read | `GET /applog/logtypes` | Site24x7.Operations.Read | 2.0 | `s247cli api applog/logtypes` | `log_type` | 82 | not_recorded |
| write | `POST /applog/logtype` | Site24x7.Operations.Create | 2.0 | not implemented | `log_type` | 82 | not_recorded |
| write | `DELETE /applog/logtype/{logtype_id}` | Site24x7.Operations.Delete | 2.0 | not implemented | `log_type` | 82 | not_recorded |
| write | `PUT /applog/logtype/{logtype_id}` | Site24x7.Operations.Update | 2.0 | not implemented | `log_type` | 82 | not_recorded |
| read | `GET /applog/log_profiles/{profile_id}` | Site24x7.Operations.Read | 2.0 | `s247cli api applog/log_profiles/{profile_id}` | `log_profile` | 83 | not_recorded |
| read | `GET /applog/log_profiles` | Site24x7.Operations.Read | 2.0 | `s247cli api applog/log_profiles` | `log_profile` | 83 | not_recorded |
| write | `POST /applog/log_profiles` | Site24x7.Operations.Create | 2.0 | not implemented | `log_profile` | 83 | not_recorded |
| write | `DELETE /applog/log_profiles/{profile_id}` | Site24x7.Operations.Delete | 2.0 | not implemented | `log_profile` | 83 | not_recorded |
| write | `PUT /applog/log_profiles/{profile_id}` | Site24x7.Operations.Update | 2.0 | not implemented | `log_profile` | 83 | not_recorded |

### Scheduled maintenance

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /maintenance/{id}` | Site24x7.Operations.Read | 2.0 | `maintenance get` | `scheduled_maintenance` | 53 | not_recorded |
| read | `GET /maintenance` | Site24x7.Operations.Read | 2.0 | `maintenance list` | `scheduled_maintenance` | 53 | not_recorded |
| write | `PUT /end_maintenance` | Site24x7.Operations.Update | 2.0 | not implemented | `scheduled_maintenance` | 53 | not_recorded |
| write | `PUT /end_maintenance/name` | Site24x7.Operations.Update | 2.0 | not implemented | `scheduled_maintenance` | 53 | not_recorded |
| write | `POST /maintenance` | Site24x7.Operations.Create | 2.0 | `maintenance create` | `scheduled_maintenance` | 53 | not_recorded |
| write | `DELETE /maintenance/{maintenance_id}` | Site24x7.Operations.Delete | 2.0 | `maintenance delete` | `scheduled_maintenance` | 53 | not_recorded |
| write | `PUT /maintenance/{maintenance_id}` | Site24x7.Operations.Update | 2.0 | `maintenance update` | `scheduled_maintenance` | 53 | not_recorded |
| write | `POST /start_maintenance` | Site24x7.Operations.Create | 2.0 | not implemented | `scheduled_maintenance` | 53 | not_recorded |
| write | `POST /start_maintenance/name` | Site24x7.Operations.Create | 2.0 | not implemented | `scheduled_maintenance` | 53 | not_recorded |

### Monitors

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /monitors/steps/{monitor_id}` | Site24x7.Admin.Read | 2.0 | `s247cli api monitors/steps/{monitor_id}` | `transaction_step` | 3 | not_recorded |
| read | `GET /aws/external_id` | Site24x7.Admin.Read | 2.0 | refused by `api` | `aws_external_id` | 4 | not_recorded |
| read | `GET /monitors/{id}` | Site24x7.Admin.Read | 2.1 | `monitors get` | `monitor` | 4 |  |
| read | `GET /monitors` | Site24x7.Admin.Read | 2.0 | `monitors list` | `monitor` | 4 |  |
| read | `GET /mute_alerts` | Site24x7.Operations.Read | 2.0 | `s247cli api mute_alerts` | `alert_mute` | 4 | not_recorded |
| read | `GET /monitor/poll_now/{monitor_id}` | Site24x7.Admin.Read | 2.0 | refused by `api` | `poll_now` | 4 | not_recorded |
| read | `GET /monitor/status_poll_now/{monitor_id}` | Site24x7.Admin.Read | 2.0 | `s247cli api monitor/status_poll_now/{monitor_id}` | `poll_now` | 4 | not_recorded |
| read | `GET /monitors/name/{name}` | Site24x7.Admin.Read | 2.1 | `monitors get` | `monitor` | 4 | not_recorded |
| read | `GET /monitors/{monitor_id}/monitor_groups` | Site24x7.Admin.Read | 2.0 | `s247cli api monitors/{monitor_id}/monitor_groups` | `monitor_group` | 4 | not_recorded |
| write | `PUT /monitors/activate/{monitor_id}` | Site24x7.Operations.Update | 2.0 | not implemented | `monitor` | 4 | not_recorded |
| write | `PUT /aws/management_actions/analytics/{monitor_id}` | Site24x7.Operations.Update | 2.0 | not implemented | `aws_management_action` | 4 | inferred, not_recorded |
| write | `PUT /aws/management_actions/ec2/{monitor_id}` | Site24x7.Operations.Update | 2.0 | not implemented | `aws_management_action` | 4 | inferred, not_recorded |
| write | `PUT /aws/management_actions/lightsail_database/{monitor_id}` | Site24x7.Operations.Update | 2.0 | not implemented | `aws_management_action` | 4 | inferred, not_recorded |
| write | `PUT /aws/management_actions/lightsail_instance/{monitor_id}` | Site24x7.Operations.Update | 2.0 | not implemented | `aws_management_action` | 4 | inferred, not_recorded |
| write | `PUT /aws/management_actions/ec2/name/{instance_id}` | Site24x7.Operations.Update | 2.0 | not implemented | `aws_management_action` | 4 | inferred, not_recorded |
| write | `PUT /aws/management_actions/rds/name/{instance_id}` | Site24x7.Operations.Update | 2.0 | not implemented | `aws_management_action` | 4 | inferred, not_recorded |
| write | `PUT /aws/management_actions/rds/{monitor_id}` | Site24x7.Operations.Update | 2.0 | not implemented | `aws_management_action` | 4 | inferred, not_recorded |
| write | `POST /monitors` | Site24x7.Admin.Create | 2.1 | not implemented | `monitor` | 4 | not_recorded |
| write | `DELETE /monitors/{monitor_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `monitor` | 4 | not_recorded |
| write | `DELETE /monitors/name/{display_name}` | Site24x7.Admin.Delete | 2.0 | not implemented | `monitor` | 4 | not_recorded |
| write | `DELETE /monitors` | Site24x7.Admin.Delete | 2.0 | not implemented | `monitor` | 4 | not_recorded |
| write | `DELETE /monitors/client_certificate/{monitor_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `monitor` | 4 | not_recorded |
| write | `PUT /monitors/uptime_check/disable/{monitor_id}` | Site24x7.Operations.Update | 2.0 | not implemented | `monitor` | 4 | not_recorded |
| write | `PUT /monitors/client_certificate/{monitor_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `monitor` | 4 | not_recorded |
| write | `PUT /monitors/uptime_check/enable/{monitor_id}` | Site24x7.Operations.Update | 2.0 | not implemented | `monitor` | 4 | not_recorded |
| write | `PUT /mute_alerts` | Site24x7.Operations.Update | 2.0 | not implemented | `alert_mute` | 4 | not_recorded |
| write | `DELETE /unmute_alerts` | Site24x7.Operations.Delete | 2.0 | not implemented | `alert_mute` | 4 | not_recorded |
| write | `PUT /monitors/suspend/{monitor_id}` | Site24x7.Operations.Update | 2.0 | not implemented | `monitor` | 4 | not_recorded |
| write | `PUT /unmute_specific_alerts` | Site24x7.Operations.Update | 2.0 | not implemented | `alert_mute` | 4 | inferred, not_recorded |
| write | `PUT /monitors/{monitor_id}/monitor_groups` | Site24x7.Admin.Update | 2.0 | not implemented | `monitor_group` | 4 | not_recorded |
| read | `GET /location_template` | Site24x7.Reports.Read | 2.0 | `logs monitor` | `location` | 34 |  |
| read | `GET /monitors/notes/{monitor_id}` | Site24x7.Admin.Read | 2.0 | `s247cli api monitors/notes/{monitor_id}` | `monitor_note` | 81 | not_recorded |
| write | `PUT /monitors/notes/{monitor_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `monitor_note` | 81 | inferred, not_recorded |
| write | `DELETE /monitors/notes/{monitor_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `monitor_note` | 81 | not_recorded |

### MSP and business units

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /short/msp/customers` | Site24x7.Msp.Read | 2.0 | `msp customers` | `msp_customer` | 2 | not_recorded |
| read | `GET /msp/audit_logs` | Site24x7.Operations.Read | 2.0 | `s247cli api msp/audit_logs` | `audit_log` | 8 | inferred, not_recorded |
| read | `GET /msp/customers/monitors/status/count` | Site24x7.Msp.Read | 2.1 | `msp counts` | `msp_status_count` | 8 | not_recorded |
| read | `GET /msp/email_templates/{template_id}` | Site24x7.Msp.Read | 2.0 | `s247cli api msp/email_templates/{template_id}` | `msp_profile` | 8 | inferred, not_recorded |
| read | `GET /msp/email_templates` | Site24x7.Msp.Read | 2.0 | `s247cli api msp/email_templates` | `msp_profile` | 8 | inferred, not_recorded |
| read | `GET /msp/location_profiles/{profile_id}` | Site24x7.Msp.Read | 2.0 | `s247cli api msp/location_profiles/{profile_id}` | `msp_profile` | 8 | inferred, not_recorded |
| read | `GET /msp/location_profiles` | Site24x7.Msp.Read | 2.0 | `s247cli api msp/location_profiles` | `msp_profile` | 8 | inferred, not_recorded |
| read | `GET /msp/monitors/status` | Site24x7.Msp.Read | 2.0 | `msp monitors` | `msp_monitor_status` | 8 | not_recorded |
| read | `GET /msp/notification_profiles/{profile_id}` | Site24x7.Msp.Read | 2.0 | `s247cli api msp/notification_profiles/{profile_id}` | `msp_profile` | 8 | inferred, not_recorded |
| read | `GET /msp/notification_profiles` | Site24x7.Msp.Read | 2.0 | `s247cli api msp/notification_profiles` | `msp_profile` | 8 | inferred, not_recorded |
| read | `GET /msp/customers/monitors/status` | Site24x7.Msp.Read | 2.0 | `msp status` | `msp_monitor_status` | 8 | not_recorded |
| read | `GET /msp/integration/connectwise/{service_id}` | Site24x7.Msp.Read | 2.0 | refused by `api` | `msp_integration` | 8 | inferred, not_recorded |
| read | `GET /msp/integration/fresh_service/{service_id}` | Site24x7.Msp.Read | 2.0 | refused by `api` | `msp_integration` | 8 | inferred, not_recorded |
| read | `GET /msp/integration/opsgenie/{service_id}` | Site24x7.Msp.Read | 2.0 | refused by `api` | `msp_integration` | 8 | inferred, not_recorded |
| read | `GET /msp/integration/pager_duty/{service_id}` | Site24x7.Msp.Read | 2.0 | refused by `api` | `msp_integration` | 8 | inferred, not_recorded |
| read | `GET /msp/integration/service_now/{service_id}` | Site24x7.Msp.Read | 2.0 | refused by `api` | `msp_integration` | 8 | inferred, not_recorded |
| read | `GET /msp/integration/slack/{service_id}` | Site24x7.Msp.Read | 2.0 | refused by `api` | `msp_integration` | 8 | inferred, not_recorded |
| read | `GET /msp/integration/telegram/{service_id}` | Site24x7.Msp.Read | 2.0 | refused by `api` | `msp_integration` | 8 | inferred, not_recorded |
| read | `GET /msp/third_party_services` | Site24x7.Msp.Read | 2.0 | `s247cli api msp/third_party_services` | `msp_integration` | 8 | inferred, not_recorded |
| read | `GET /msp/integration/webhooks/{service_id}` | Site24x7.Msp.Read | 2.0 | refused by `api` | `msp_integration` | 8 | inferred, not_recorded |
| read | `GET /msp/integration/zen_desk/{service_id}` | Site24x7.Msp.Read | 2.0 | refused by `api` | `msp_integration` | 8 | inferred, not_recorded |
| read | `GET /msp/threshold_profiles/{profile_id}` | Site24x7.Msp.Read | 2.1 | `s247cli api msp/threshold_profiles/{profile_id}` | `msp_profile` | 8 | not_recorded |
| read | `GET /msp/threshold_profiles` | Site24x7.Msp.Read | 2.1 | `s247cli api msp/threshold_profiles` | `msp_profile` | 8 | not_recorded |
| read | `GET /msp/customers/subscriptions` | Site24x7.Msp.Read | 2.0 | `s247cli api msp/customers/subscriptions` | `msp_subscription` | 8 | not_recorded |
| write | `PUT /msp/alarms/technician` | Site24x7.Msp.Update | 2.0 | not implemented | `alarm_technician` | 8 | inferred, not_recorded |
| write | `POST /msp/email_templates` | Site24x7.Msp.Create | 2.0 | not implemented | `msp_profile` | 8 | inferred, not_recorded |
| write | `DELETE /msp/email_templates/{template_id}` | Site24x7.Msp.Delete | 2.0 | not implemented | `msp_profile` | 8 | inferred, not_recorded |
| write | `PUT /msp/email_templates/{template_id}` | Site24x7.Msp.Update | 2.0 | not implemented | `msp_profile` | 8 | inferred, not_recorded |
| write | `POST /msp/location_profiles` | Site24x7.Msp.Create | 2.0 | not implemented | `msp_profile` | 8 | inferred, not_recorded |
| write | `DELETE /msp/location_profiles/{profile_id}` | Site24x7.Msp.Delete | 2.0 | not implemented | `msp_profile` | 8 | inferred, not_recorded |
| write | `PUT /msp/location_profiles/{profile_id}` | Site24x7.Msp.Update | 2.0 | not implemented | `msp_profile` | 8 | inferred, not_recorded |
| write | `POST /msp/notification_profiles` | Site24x7.Msp.Create | 2.0 | not implemented | `msp_profile` | 8 | inferred, not_recorded |
| write | `DELETE /msp/notification_profiles/{profile_id}` | Site24x7.Msp.Delete | 2.0 | not implemented | `msp_profile` | 8 | inferred, not_recorded |
| write | `PUT /msp/notification_profiles/{profile_id}` | Site24x7.Msp.Update | 2.0 | not implemented | `msp_profile` | 8 | inferred, not_recorded |
| write | `POST /msp/integration/connectwise` | Site24x7.Msp.Create | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `PUT /msp/integration/connectwise/{service_id}` | Site24x7.Msp.Update | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `POST /msp/integration/fresh_service` | Site24x7.Msp.Create | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `PUT /msp/integration/fresh_service/{service_id}` | Site24x7.Msp.Update | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `POST /msp/integration/opsgenie` | Site24x7.Msp.Create | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `PUT /msp/integration/opsgenie/{service_id}` | Site24x7.Msp.Update | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `POST /msp/integration/pager_duty` | Site24x7.Msp.Create | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `PUT /msp/integration/pager_duty/{service_id}` | Site24x7.Msp.Update | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `POST /msp/integration/service_now` | Site24x7.Msp.Create | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `PUT /msp/integration/service_now/{service_id}` | Site24x7.Msp.Update | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `POST /msp/integration/slack` | Site24x7.Msp.Create | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `PUT /msp/integration/slack/{service_id}` | Site24x7.Msp.Update | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `POST /msp/integration/telegram` | Site24x7.Msp.Create | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `PUT /msp/integration/telegram/{service_id}` | Site24x7.Msp.Update | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `DELETE /msp/integration/thirdparty_service/{service_id}` | Site24x7.Msp.Delete | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `POST /msp/integration/webhooks` | Site24x7.Msp.Create | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `PUT /msp/integration/webhooks/{service_id}` | Site24x7.Msp.Update | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `POST /msp/integration/zen_desk` | Site24x7.Msp.Create | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `PUT /msp/integration/zen_desk/{service_id}` | Site24x7.Msp.Update | 2.0 | not implemented | `msp_integration` | 8 | inferred, not_recorded |
| write | `POST /msp/threshold_profiles` | Site24x7.Msp.Create | 2.1 | not implemented | `msp_profile` | 8 | inferred, not_recorded |
| write | `DELETE /msp/threshold_profiles/{profile_id}` | Site24x7.Msp.Delete | 2.1 | not implemented | `msp_profile` | 8 | not_recorded |
| write | `PUT /msp/threshold_profiles/{profile_id}` | Site24x7.Msp.Update | 2.1 | not implemented | `msp_profile` | 8 | inferred, not_recorded |
| read | `GET /bu/business_units/subscriptions` | Site24x7.Bu.Read | 2.0 | `s247cli api bu/business_units/subscriptions` | `business_unit` | 9 | not_recorded |
| write | `PUT /bu/business_units/license/{user_id}` | Site24x7.Bu.Update | 2.0 | not implemented | `business_unit` | 9 | not_recorded |

### On-call schedules

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /on_call_schedules/{id}` | Site24x7.Admin.Read | 2.0 | `oncall get` | `on_call_schedule` | 33 | not_recorded |
| read | `GET /on_call_schedules` | Site24x7.Admin.Read | 2.0 | `oncall list` | `on_call_schedule` | 33 | not_recorded |
| write | `POST /on_call_schedules` | Site24x7.Admin.Create | 2.0 | not implemented | `on_call_schedule` | 33 | not_recorded |
| write | `DELETE /on_call_schedules/{on_call_schedule_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `on_call_schedule` | 33 | not_recorded |
| write | `PUT /on_call_schedules/{on_call_schedule_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `on_call_schedule` | 33 | not_recorded |

### Outages and alarms

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /reports/alarm` | Site24x7.Reports.Read | 2.0 | `reports alarms` | `alarm` | 22 | docs_vs_live |
| read | `GET /reports/alarm/{id}` | Site24x7.Reports.Read | 2.0 | `reports alarms` | `alarm` | 22 |  |
| read | `GET /reports/alarms` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/alarms` | `alarm` | 22 | not_recorded |
| read | `GET /reports/alarm/group/{group_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/alarm/group/{group_id}` | `alarm` | 22 | not_recorded |
| read | `GET /reports/comments/{monitor_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/comments/{monitor_id}` | `outage_comment` | 22 | not_recorded |
| read | `GET /reports/comments/{monitor_id}/{outage_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/comments/{monitor_id}/{outage_id}` | `outage_comment` | 22 | not_recorded |
| read | `GET /reports/outage` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/outage` | `outage` | 22 | not_recorded |
| read | `GET /reports/outage/cloud/{parent_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/outage/cloud/{parent_id}` | `outage` | 22 | not_recorded |
| read | `GET /reports/outage/group/{group_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/outage/group/{group_id}` | `outage` | 22 | not_recorded |
| read | `GET /reports/outage/tag/{tag_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/outage/tag/{tag_id}` | `outage` | 22 | not_recorded |
| read | `GET /reports/outage/{id}` | Site24x7.Reports.Read | 2.0 | `reports outages` | `outage` | 22 |  |
| write | `POST /reports/comments/{monitor_id}/{outage_id}` | Site24x7.Reports.Create | 2.0 | not implemented | `outage_comment` | 22 | not_recorded |
| write | `PUT /alarms/technician` | Site24x7.Operations.Update | 2.0 | not implemented | `alarm_technician` | 22 | inferred, not_recorded |
| write | `PUT /reports/outage/name/{display_name}` | Site24x7.Reports.Update | 2.0 | not implemented | `outage` | 22 | inferred, not_recorded |
| write | `PUT /reports/outage/{monitor_id}` | Site24x7.Reports.Update | 2.0 | not implemented | `outage` | 22 | inferred, not_recorded |
| write | `DELETE /reports/comments/{monitor_id}/{outage_id}` | Site24x7.Reports.Delete | 2.0 | not implemented | `outage_comment` | 22 | not_recorded |
| write | `DELETE /reports/outage/{monitor_id}/{outage_id}` | Site24x7.Reports.Delete | 2.0 | not implemented | `outage` | 22 | not_recorded |
| write | `PUT /reports/mark_downtime/{monitor_id}/{outage_id}` | Site24x7.Reports.Update | 2.0 | not implemented | `outage` | 22 | not_recorded |
| write | `PUT /reports/mark_maintenance/{monitor_id}/{outage_id}` | Site24x7.Reports.Update | 2.0 | not implemented | `outage` | 22 | not_recorded |
| write | `PUT /reports/comments/{monitor_id}/{outage_id}` | Site24x7.Reports.Update | 2.0 | not implemented | `outage_comment` | 22 | not_recorded |
| write | `PUT /reports/comments/{monitor_id}/{outage_id}/{comment_id}` | Site24x7.Reports.Update | 2.0 | not implemented | `outage_comment` | 22 | not_recorded |
| read | `GET /monitors/rca/{monitor_id}` | Site24x7.Admin.Read | 2.0 | `s247cli api monitors/rca/{monitor_id}` | `rca` | 26 | not_recorded |

### Profiles

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /attribute_details` | Site24x7.Admin.Read | 2.0 | `s247cli api attribute_details` | `attribute_alert_group` | 32 | not_recorded |
| read | `GET /attribute_groups` | Site24x7.Admin.Read | 2.0 | `s247cli api attribute_groups` | `attribute_alert_group` | 32 | not_recorded |
| write | `POST /attribute_groups` | Site24x7.Admin.Create | 2.0 | not implemented | `attribute_alert_group` | 32 | not_recorded |
| write | `DELETE /attribute_groups/{group_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `attribute_alert_group` | 32 | not_recorded |
| write | `PUT /attribute_groups/{group_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `attribute_alert_group` | 32 | not_recorded |
| read | `GET /location_profiles/{id}` | Site24x7.Admin.Read | 2.0 | `monitor-profiles location get` | `location_profile` | 34 | not_recorded |
| read | `GET /location_profiles` | Site24x7.Admin.Read | 2.0 | `monitor-profiles location list` | `location_profile` | 34 | not_recorded |
| write | `POST /location_profiles` | Site24x7.Admin.Create | 2.0 | not implemented | `location_profile` | 34 | not_recorded |
| write | `DELETE /location_profiles/{profile_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `location_profile` | 34 | not_recorded |
| write | `PUT /location_profiles/{profile_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `location_profile` | 34 | not_recorded |
| read | `GET /threshold_profiles/{id}` | Site24x7.Admin.Read | 2.1 | `monitor-profiles threshold get` | `threshold_profile` | 36 | not_recorded |
| read | `GET /threshold_profiles` | Site24x7.Admin.Read | 2.1 | `monitor-profiles threshold list` | `threshold_profile` | 36 | not_recorded |
| write | `POST /threshold_profiles` | Site24x7.Admin.Create | 2.1 | not implemented | `threshold_profile` | 36 | not_recorded |
| write | `DELETE /threshold_profiles/{profile_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `threshold_profile` | 36 | not_recorded |
| write | `PUT /threshold_profiles/{profile_id}` | Site24x7.Admin.Update | 2.1 | not implemented | `threshold_profile` | 36 | not_recorded |
| read | `GET /threshold_profiles/{id}` | Site24x7.Admin.Read | 2.1 | `monitor-profiles threshold get` | `time_based_threshold` | 37 | not_recorded |
| write | `POST /threshold_profiles` | Site24x7.Admin.Create | 2.0 | not implemented | `time_based_threshold` | 37 | not_recorded |
| write | `DELETE /threshold_profiles/{profile_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `time_based_threshold` | 37 | not_recorded |
| write | `PUT /threshold_profiles/{profile_id}` | Site24x7.Admin.Update | 2.1 | not implemented | `time_based_threshold` | 37 | not_recorded |
| read | `GET /notification_profiles/{id}` | Site24x7.Admin.Read | 2.0 | `monitor-profiles notification get` | `notification_profile` | 38 | not_recorded |
| read | `GET /notification_profiles` | Site24x7.Admin.Read | 2.0 | `monitor-profiles notification list` | `notification_profile` | 38 | not_recorded |
| write | `POST /notification_profiles` | Site24x7.Admin.Create | 2.0 | not implemented | `notification_profile` | 38 | not_recorded |
| write | `DELETE /notification_profiles/{profile_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `notification_profile` | 38 | not_recorded |
| write | `PUT /notification_profiles/{profile_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `notification_profile` | 38 | not_recorded |
| read | `GET /resource_profile/{profile_id}` | Site24x7.Admin.Read | 2.1 | `s247cli api resource_profile/{profile_id}` | `resource_check_profile` | 39 | not_recorded |
| write | `POST /resource_profile` | Site24x7.Admin.Create | 2.1 | not implemented | `resource_check_profile` | 39 | not_recorded |
| write | `PUT /resource_profile/{profile_id}` | Site24x7.Admin.Update | 2.1 | not implemented | `resource_check_profile` | 39 | not_recorded |

### Other report types

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /availability/monitor/{monitor_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api availability/monitor/{monitor_id}` | `basic_availability` | 7 | not_recorded |
| read | `GET /availability/group/{group_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api availability/group/{group_id}` | `basic_availability` | 7 | not_recorded |
| read | `GET /availability/monitor_type/{monitor_type}` | Site24x7.Reports.Read | 2.0 | `s247cli api availability/monitor_type/{monitor_type}` | `basic_availability` | 7 | not_recorded |
| read | `GET /availability/tag/{tag_id}/monitor_type/{monitor_type}` | Site24x7.Reports.Read | 2.0 | `s247cli api availability/tag/{tag_id}/monitor_type/{monitor_type}` | `basic_availability` | 7 | not_recorded |
| read | `GET /availability` | Site24x7.Reports.Read | 2.0 | `s247cli api availability` | `basic_availability` | 7 | not_recorded |
| read | `GET /reports/summary/{monitor_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/summary/{monitor_id}` | `summary_report` | 10 | not_recorded |
| read | `GET /reports/summary/group/{group_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/summary/group/{group_id}` | `summary_report` | 10 | not_recorded |
| read | `GET /reports/summary/type/{monitor_type}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/summary/type/{monitor_type}` | `summary_report` | 10 | not_recorded |
| read | `GET /reports/summary` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/summary` | `summary_report` | 10 | not_recorded |
| read | `GET /reports/step_summary/group/{group_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/step_summary/group/{group_id}` | `step_summary_report` | 12 | not_recorded |
| read | `GET /reports/step_summary/{monitor_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/step_summary/{monitor_id}` | `step_summary_report` | 12 | not_recorded |
| read | `GET /reports/busy_hours/{monitor_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/busy_hours/{monitor_id}` | `busy_hours_report` | 13 | not_recorded |
| read | `GET /reports/trend/{monitor_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/trend/{monitor_id}` | `health_trend_report` | 14 | not_recorded |
| read | `GET /reports/trend/group/{group_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/trend/group/{group_id}` | `health_trend_report` | 14 | not_recorded |
| read | `GET /reports/trend/type/{monitor_type}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/trend/type/{monitor_type}` | `health_trend_report` | 14 | not_recorded |
| read | `GET /reports/trend` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/trend` | `health_trend_report` | 14 | not_recorded |
| read | `GET /reports/forecast/{monitor_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/forecast/{monitor_id}` | `forecast_report` | 15 | not_recorded |
| read | `GET /reports/forecast/type/{monitor_type}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/forecast/type/{monitor_type}` | `forecast_report` | 15 | not_recorded |
| read | `GET /reports/top_n/{monitor_type}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/top_n/{monitor_type}` | `top_n_report` | 16 | not_recorded |
| read | `GET /reports/top_n/{monitor_type}/{attribute_name}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/top_n/{monitor_type}/{attribute_name}` | `top_n_report` | 16 | not_recorded |
| read | `GET /reports/availability/top_n/group/{group_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/availability/top_n/group/{group_id}` | `top_n_availability_report` | 17 | not_recorded |
| read | `GET /reports/availability/top_n/type/{monitor_type}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/availability/top_n/type/{monitor_type}` | `top_n_availability_report` | 17 | not_recorded |
| read | `GET /reports/availability/top_n` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/availability/top_n` | `top_n_availability_report` | 17 | not_recorded |
| read | `GET /reports/bottom_n/{monitor_type}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/bottom_n/{monitor_type}` | `bottom_n_report` | 18 | not_recorded |
| read | `GET /reports/bottom_n/{monitor_type}/{attribute_name}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/bottom_n/{monitor_type}/{attribute_name}` | `bottom_n_report` | 18 | not_recorded |
| write | `POST /reports/custom` | Site24x7.Reports.Create | 2.0 | not implemented | `custom_report` | 20 | not_recorded |
| write | `POST /reports/custom/global_benchmark_report` | Site24x7.Reports.Create | 2.0 | not implemented | `custom_report` | 20 | not_recorded |
| write | `DELETE /reports/custom/{report_id}` | Site24x7.Reports.Delete | 2.0 | not implemented | `custom_report` | 20 | not_recorded |
| write | `PUT /reports/custom/{report_id}` | Site24x7.Reports.Update | 2.0 | not implemented | `custom_report` | 20 | not_recorded |
| write | `PUT /reports/custom/global_benchmark_report/{report_id}` | Site24x7.Reports.Update | 2.0 | not implemented | `custom_report` | 20 | not_recorded |
| read | `GET /reports/fqdn/ssl_domain_reports` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/fqdn/ssl_domain_reports` | `fqdn_report` | 21 | not_recorded |
| read | `GET /reports/brand_reputation/all` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/brand_reputation/all` | `security_report` | 24 | not_recorded |
| read | `GET /reports/rbl/all` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/rbl/all` | `security_report` | 24 | not_recorded |
| read | `GET /reports/ssl_cert/all` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/ssl_cert/all` | `security_report` | 24 | not_recorded |
| read | `GET /reports/website_defacement/{monitor_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/website_defacement/{monitor_id}` | `security_report` | 24 | not_recorded |
| read | `GET /reports/website_defacement/all` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/website_defacement/all` | `security_report` | 24 | not_recorded |
| read | `GET /scheduled_reports/{report_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api scheduled_reports/{report_id}` | `scheduled_report` | 55 | not_recorded |
| read | `GET /scheduled_reports` | Site24x7.Reports.Read | 2.0 | `s247cli api scheduled_reports` | `scheduled_report` | 55 | not_recorded |
| write | `DELETE /scheduled_reports/{report_id}` | Site24x7.Reports.Delete | 2.0 | not implemented | `scheduled_report` | 55 | not_recorded |
| write | `POST /scheduled_reports` | Site24x7.Reports.Create | 2.0 | not implemented | `scheduled_report` | 55 | not_recorded |
| write | `PUT /scheduled_reports/{report_id}` | Site24x7.Reports.Update | 2.0 | not implemented | `scheduled_report` | 55 | not_recorded |

### Availability and performance reports

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /reports/availability_summary/{id}` | Site24x7.Reports.Read | 2.0 | `reports availability` | `availability_report` | 11 |  |
| read | `GET /reports/availability_summary/group/{group_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/availability_summary/group/{group_id}` | `availability_report` | 11 | not_recorded |
| read | `GET /reports/availability_summary/type/{monitor_type}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/availability_summary/type/{monitor_type}` | `availability_report` | 11 | not_recorded |
| read | `GET /reports/availability_summary/tag/{monitor_type}/{tag_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/availability_summary/tag/{monitor_type}/{tag_id}` | `availability_report` | 11 | not_recorded |
| read | `GET /reports/availability_summary` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/availability_summary` | `availability_report` | 11 | not_recorded |
| read | `GET /reports/performance/{id}` | Site24x7.Reports.Read | 2.0 | `reports performance` | `performance_report` | 19 |  |
| read | `GET /reports/performance/group/{group_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/performance/group/{group_id}` | `performance_report` | 19 | not_recorded |
| read | `GET /reports/performance/type/{monitor_type}` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/performance/type/{monitor_type}` | `performance_report` | 19 | not_recorded |
| read | `GET /reports/performance` | Site24x7.Reports.Read | 2.0 | `s247cli api reports/performance` | `performance_report` | 19 | not_recorded |

### Real User Monitoring

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /rum/web/view/{id}/{time_window}` | Site24x7.Reports.Read | 2.0 | `rum app` | `rum_application` | 70 | not_recorded |
| read | `GET /rum/web/view/userapps/{time_window}` | Site24x7.Reports.Read | 2.0 | `rum apps` | `rum_application` | 70 | not_recorded |
| read | `GET /rum/web/view/{application_id}/browser/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/browser/{time_window}` | `rum_metrics` | 71 | not_recorded |
| read | `GET /rum/web/view/{application_id}/device/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/device/{time_window}` | `rum_metrics` | 71 | not_recorded |
| read | `GET /rum/web/view/{application_id}/geographic/{attribute}/{limit}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/geographic/{attribute}/{limit}/{time_window}` | `rum_metrics` | 71 | not_recorded |
| read | `GET /rum/web/view/{application_id}/wt/list/avgRT/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/wt/list/avgRT/{time_window}` | `rum_metrics` | 71 | not_recorded |
| read | `GET /rum/web/view/{application_id}/performance/list/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/performance/list/{time_window}` | `rum_filterable_performance` | 72 | not_recorded |
| read | `GET /rum/web/view/{application_id}/geographic/{attribute}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/geographic/{attribute}/{time_window}` | `rum_top_report` | 73 | not_recorded |
| read | `GET /rum/web/view/{application_id}/geographic/{attribute}/{country}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/geographic/{attribute}/{country}/{time_window}` | `rum_top_report` | 73 | not_recorded |
| read | `GET /rum/web/view/{application_id}/isp/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/isp/{time_window}` | `rum_top_report` | 73 | not_recorded |
| read | `GET /rum/web/view/{application_id}/geographic/{attribute}/{limit}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/geographic/{attribute}/{limit}/{time_window}` | `rum_top_report` | 74 | not_recorded |
| read | `GET /rum/web/view/{application_id}/geographic/{country}/{attribute}/{limit}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/geographic/{country}/{attribute}/{limit}/{time_window}` | `rum_top_report` | 74 | not_recorded |
| read | `GET /rum/web/view/{application_id}/isp/{limit}/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/isp/{limit}/{time_window}` | `rum_top_report` | 74 | not_recorded |
| read | `GET /rum/web/view/{application_id}/developer/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/developer/{time_window}` | `rum_graph` | 75 | not_recorded |
| read | `GET /rum/web/view/{application_id}/graph/responsetime/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/graph/responsetime/{time_window}` | `rum_graph` | 75 | not_recorded |
| read | `GET /rum/web/view/{application_id}/graph/throughput/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/graph/throughput/{time_window}` | `rum_graph` | 75 | not_recorded |
| read | `GET /rum/web/view/{id}/{time_window}` | Site24x7.Reports.Read | 2.0 | `rum app` | `rum_transaction` | 76 | not_recorded |
| read | `GET /rum/web/view/{application_id}/wt/graph/rtandthroughput/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/wt/graph/rtandthroughput/{time_window}` | `rum_transaction_graph` | 77 | not_recorded |
| read | `GET /rum/web/view/{application_id}/wt/graph/responsetime/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/wt/graph/responsetime/{time_window}` | `rum_transaction_graph` | 77 | not_recorded |
| read | `GET /rum/web/view/{application_id}/wt/graph/rtStacked/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/wt/graph/rtStacked/{time_window}` | `rum_transaction_graph` | 77 | not_recorded |
| read | `GET /rum/web/view/{application_id}/wt/graph/throughput/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/wt/graph/throughput/{time_window}` | `rum_transaction_graph` | 77 | not_recorded |
| read | `GET /rum/web/view/{application_id}/error/filter/list/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/error/filter/list/{time_window}` | `rum_js_error` | 78 | not_recorded |
| read | `GET /rum/web/view/{application_id}/error/filter/info/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/error/filter/info/{time_window}` | `rum_js_error` | 78 | not_recorded |
| read | `GET /rum/web/view/{application_id}/domain/info/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/domain/info/{time_window}` | `rum_resource` | 79 | not_recorded |
| read | `GET /rum/web/view/{application_id}/resources/overview/{time_window}` | Site24x7.Reports.Read | 2.0 | `s247cli api rum/web/view/{application_id}/resources/overview/{time_window}` | `rum_resource` | 79 | not_recorded |

### SLA reports

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /reports/sla_reports/availability` | Site24x7.Reports.Read | 2.0 | `reports sla availability` | `sla_report` | 23 | not_recorded |
| read | `GET /reports/sla_reports/composite` | Site24x7.Reports.Read | 2.0 | `reports sla composite` | `sla_report` | 23 | not_recorded |
| read | `GET /reports/sla_reports/response` | Site24x7.Reports.Read | 2.0 | `reports sla response` | `sla_report` | 23 | not_recorded |
| read | `GET /reports/sla_reports/executive_summary/{group_id}` | Site24x7.Reports.Read | 2.0 | `reports sla summary` | `sla_summary` | 23 | not_recorded |

### Current status

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /current_status` | Site24x7.Reports.Read | 2.0 | `status` | `current_status` | 6 |  |
| read | `GET /current_status/type/{type}` | Site24x7.Reports.Read | 2.0 | `status` | `current_status` | 6 | not_recorded |
| read | `GET /current_status/{id}` | Site24x7.Reports.Read | 2.0 | `status` | `current_status` | 6 |  |
| read | `GET /current_status/group/{id}` | Site24x7.Reports.Read | 2.0 | `status` | `current_status` | 6 | not_recorded |
| read | `GET /monitor_groups/status/count/{group_id}` | Site24x7.Reports.Read | 2.0 | `s247cli api monitor_groups/status/count/{group_id}` | `status_count` | 6 | not_recorded |
| read | `GET /monitor_types/status/count` | Site24x7.Reports.Read | 2.0 | `s247cli api monitor_types/status/count` | `status_count` | 6 | not_recorded |
| read | `GET /monitors/status/count` | Site24x7.Reports.Read | 2.0 | `status` | `status_count` | 6 |  |

### Status pages

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /announcement` | Site24x7.Reports.Read | 2.0 | `s247cli api announcement` | `status_announcement` | 58 | inferred, not_recorded |
| read | `GET /announcement/{status_viewid}` | Site24x7.Operations.Read | 2.0 | `status-pages announcements` | `status_announcement` | 58 | not_recorded |
| read | `GET /status_dashboards/{id}` | Site24x7.Reports.Read | 2.0 | `status-pages get` | `status_page` | 58 | not_recorded |
| read | `GET /status_dashboards` | Site24x7.Reports.Read | 2.0 | `status-pages list` | `status_page` | 58 | not_recorded |
| write | `POST /status_dashboards` | Site24x7.Reports.Create | 2.0 | not implemented | `status_page` | 58 | not_recorded |
| write | `POST /announcement/{status_viewid}` | Site24x7.Operations.Create | 2.0 | not implemented | `status_announcement` | 58 | not_recorded |
| write | `DELETE /status_dashboards/{status_viewid}` | Site24x7.Reports.Delete | 2.0 | not implemented | `status_page` | 58 | not_recorded |
| write | `DELETE /announcement/{status_viewid}/{announcement_id}` | Site24x7.Operations.Delete | 2.0 | not implemented | `status_announcement` | 58 | not_recorded |
| write | `PUT /status_dashboards/{status_viewid}` | Site24x7.Reports.Update | 2.0 | not implemented | `status_page` | 58 | not_recorded |
| write | `PUT /announcement/{status_viewid}/{announcement_id}` | Site24x7.Operations.Update | 2.0 | not implemented | `status_announcement` | 58 | not_recorded |

### Tags

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /tags/{id}` | Site24x7.Admin.Read | 2.0 | `tags get` | `tag` | 50 | not_recorded |
| read | `GET /tags/{id}/monitors` | Site24x7.Admin.Read | 2.0 | `tags monitors` | `tag` | 50 | not_recorded |
| read | `GET /tags` | Site24x7.Admin.Read | 2.0 | `tags list` | `tag` | 50 | not_recorded |
| write | `POST /tags` | Site24x7.Admin.Create | 2.0 | not implemented | `tag` | 50 | not_recorded |
| write | `DELETE /tags/{tag_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `tag` | 50 | not_recorded |
| write | `PUT /tags/{tag_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `tag` | 50 | not_recorded |

### Users and user groups

| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |
|---|---|---|---|---|---|---|---|
| read | `GET /users/{id}` | Site24x7.Account.Read | 2.0 | `users get` | `user` | 30 | not_recorded |
| read | `GET /users` | Site24x7.Account.Read | 2.0 | `users list` | `user` | 30 | not_recorded |
| write | `POST /users` | Site24x7.Account.Create | 2.0 | not implemented | `user` | 30 | not_recorded |
| write | `DELETE /users/{user_id}` | Site24x7.Account.Delete | 2.0 | not implemented | `user` | 30 | not_recorded |
| write | `PUT /users/{user_id}` | Site24x7.Account.Update | 2.0 | not implemented | `user` | 30 | not_recorded |
| read | `GET /user_groups/{id}` | Site24x7.Admin.Read | 2.0 | `users groups get` | `user_group` | 31 | not_recorded |
| read | `GET /user_groups` | Site24x7.Admin.Read | 2.0 | `users groups list` | `user_group` | 31 | not_recorded |
| write | `POST /user_groups` | Site24x7.Admin.Create | 2.0 | not implemented | `user_group` | 31 | not_recorded |
| write | `DELETE /user_groups/{user_group_id}` | Site24x7.Admin.Delete | 2.0 | not implemented | `user_group` | 31 | not_recorded |
| write | `PUT /user_groups/{user_group_id}` | Site24x7.Admin.Update | 2.0 | not implemented | `user_group` | 31 | not_recorded |

## Relationships

- `alarm_of_monitor`: Alarm to Monitor, many to one. s247cli reports alarms [monitor_id]
- `anomaly_of_monitor`: Anomaly to Monitor, many to one. s247cli anomalies monitor <monitor_id>; s247cli anomalies list names the monitors that have any.
- `apm_application_has_instances`: APM Insight application to APM Insight instance, one to many. s247cli apm app <id> gives instance_ids; s247cli apm instances --app <id> lists them.
- `applog_of_monitor`: AppLogs entry to Monitor, many to one.
- `automation_log_of_automation`: Automation log to IT automation, many to one. s247cli automations logs --action <action_id> lists one automation's runs for a day
- `availability_per_location`: Availability report to Monitoring location, one to many. s247cli reports availability <id> --locations
- `current_outage`: Current status to Outage, many to one.
- `dashboard_shows_groups`: Operations dashboard to Monitor group, many to many. s247cli dashboards get <id> (selection_type 1)
- `dashboard_shows_monitors`: Operations dashboard to Monitor, many to many. s247cli dashboards get <id> (selection_type 2)
- `group_has_subgroups`: Monitor group to Subgroup, one to many. s247cli monitors groups list --subgroups
- `location_profile_has_locations`: Location profile to Monitoring location, many to many. reports availability <id> --locations lists the locations that reported.
- `maintenance_covers_group`: Scheduled maintenance to Monitor group, many to many. s247cli maintenance get <id> (group_ids, when selection is monitor groups)
- `maintenance_covers_monitor`: Scheduled maintenance to Monitor, many to many. s247cli maintenance list --monitor <id> (windows that list the monitor directly; group and tag coverage is not matched)
- `maintenance_covers_tag`: Scheduled maintenance to Tag, many to many. s247cli maintenance get <id> (tag_ids, when selection is tags)
- `monitor_alerts_user_group`: Monitor to User group, many to many.
- `monitor_in_group`: Monitor to Monitor group, many to many. s247cli monitors groups get <group_id> gives monitor_ids; s247cli status --group <group_id> gives their status.
- `monitor_uses_location_profile`: Monitor to Location profile, many to one.
- `monitor_uses_notification_profile`: Monitor to Notification profile, many to one.
- `monitor_uses_threshold_profile`: Monitor to Threshold profile, many to one.
- `msp_customer_has_monitors`: MSP customer account to MSP monitor status, one to many. s247cli msp status --customer <zaaid or name> lists the customer's monitors; s247cli msp counts gives totals.
- `on_call_shift_alerts_user_group`: On-call shift to User group, many to many. s247cli oncall get <id> gives each shift's user_group_ids; s247cli users groups get <id> gives the members.
- `outage_of_monitor`: Outage to Monitor, many to one. s247cli reports outages <monitor_id>
- `performance_per_location`: Performance report to Monitoring location, one to many. s247cli reports performance <id> [--location <location_id>]
- `poll_at_location`: Poll to Monitoring location, many to one. s247cli logs monitor <id> --by-location names each location.
- `poll_of_monitor`: Poll to Monitor, many to one. s247cli logs monitor <monitor_id>
- `report_of_monitor`: Availability report to Monitor, many to one.
- `sla_report_of_monitor`: SLA report to Monitor, many to one. s247cli reports sla availability --monitor <id>
- `sla_summary_of_group`: SLA executive summary to Monitor group, many to one. s247cli reports sla summary <group_id>
- `status_of_monitor`: Current status to Monitor, one to one. s247cli status <monitor_id> gives one monitor with its locations.
- `status_page_has_announcement`: Status page to Status page announcement, one to many. s247cli status-pages announcements <id>
- `status_page_shows_groups`: Status page to Monitor group, many to many. s247cli status-pages get <id> (monitor_group_ids, when selection is monitor_groups)
- `status_per_location`: Current status to Monitoring location, one to many.
- `tag_has_monitors`: Tag to Monitor, many to many. s247cli tags monitors <tag_id> gives monitor_ids; s247cli monitors get <id> shows each.
- `user_in_group`: User to User group, many to many. s247cli users list --group <group_id> lists the members; s247cli users groups get <id> gives user_ids.

## Lineage

Every element cites these sources. The crawl files live outside the repository.

| Id | Kind | Reference | Section or note | Crawl file |
|---|---|---|---|---|
| `api.maintenance.write` | api_doc | https://www.site24x7.com/help/api/#schedule-maintenances | Schedule Maintenances: Create, Retrieve, Update, Delete Maintenance | api/53-schedule-maintenances/001-create-maintenance.md |
| `api.it_automation.write` | api_doc | https://www.site24x7.com/help/api/#it-automation | IT Automation: Create, Retrieve, Update Automation; IT Automation Parameters: Invoke URL | api/47-it-automation/001-create-automation.md |
| `api.monitors.update` | api_doc | https://www.site24x7.com/help/api/#update-monitor | Update Monitor (version 2.1, action_ids) | api/04-monitors/004-update-monitor.md |
| `api.root` | api_doc | https://www.site24x7.com/help/api/ | API Root Endpoint; Zoho Accounts Root Endpoint |  |
| `api.headers` | api_doc | https://www.site24x7.com/help/api/ | Request headers (Authorization, Accept version) |  |
| `api.constants.status` | api_doc | https://www.site24x7.com/help/api/#constants | Status constants |  |
| `api.constants.state` | api_doc | https://www.site24x7.com/help/api/#constants | State constants |  |
| `api.constants.monitor_type` | api_doc | https://www.site24x7.com/help/api/#constants | Monitor Type constants |  |
| `api.constants.period` | api_doc | https://www.site24x7.com/help/api/#constants | Period and supported granularities |  |
| `api.constants.outage_type` | api_doc | https://www.site24x7.com/help/api/#constants | Outage and Alarms Type constants |  |
| `api.constants.unit_of_time` | api_doc | https://www.site24x7.com/help/api/#constants | Unit of time (performance report granularity) |  |
| `api.date_format` | api_doc | https://www.site24x7.com/help/api/ | Date format |  |
| `api.monitors.list` | api_doc | https://www.site24x7.com/help/api/ | List of Monitors |  |
| `api.monitors.get` | api_doc | https://www.site24x7.com/help/api/ | Retrieve Monitor |  |
| `api.monitor_groups` | api_doc | https://www.site24x7.com/help/api/ | Monitor Groups |  |
| `api.current_status` | api_doc | https://www.site24x7.com/help/api/ | Current Status |  |
| `api.status_count` | api_doc | https://www.site24x7.com/help/api/ | Current Status: monitor status count |  |
| `api.location_template` | api_doc | https://www.site24x7.com/help/api/ | Location Template |  |
| `api.reports.availability` | api_doc | https://www.site24x7.com/help/api/ | Basic Availability by monitor |  |
| `api.reports.availability_summary` | api_doc | https://www.site24x7.com/help/api/ | Availability Summary by monitor |  |
| `api.reports.performance` | api_doc | https://www.site24x7.com/help/api/ | Performance Report by Monitor |  |
| `api.reports.outage` | api_doc | https://www.site24x7.com/help/api/ | Get Outage Details of Monitor |  |
| `api.reports.alarms` | api_doc | https://www.site24x7.com/help/api/ | Get Alarms; Get Alarms of Monitor |  |
| `api.reports.log_reports` | api_doc | https://www.site24x7.com/help/api/ | Log Report By Date; Log Report By Period |  |
| `api.dashboards` | api_doc | https://www.site24x7.com/help/api/ | Operations Dashboard |  |
| `api.oauth` | api_doc | https://www.site24x7.com/help/api/ | Authentication (Zoho OAuth) |  |
| `help.applog.export` | help_doc | https://www.site24x7.com/help/log-management/export-logs.html | bulk export script |  |
| `help.applog.query_language` | help_doc | https://www.site24x7.com/help/log-management/query-language.html |  |  |
| `help.monitor_summary_report` | help_doc | https://www.site24x7.com/help/reports/monitor-reports/monitor-summary-report.html | Availability Summary; Monitor Suspended Summary | docs/help__reports__monitor-reports__monitor-summary-report.md |
| `help.group_availability_summary` | help_doc | https://www.site24x7.com/help/reports/monitor-groups-report/availability-summary-report.html | Availability Summary (Total Uptime) | docs/help__reports__monitor-groups-report__availability-summary-report.md |
| `api.reports.availability.params` | api_doc | https://www.site24x7.com/help/api/#basic-availability-by-monitor | Basic Availability by monitor: query parameters | api/07-basic-availability/001-basic-availability-by-monitor.md |
| `zoho.oauth` | help_doc | https://www.zoho.com/accounts/protocol/oauth.html | Zoho OAuth protocol docs (API console hosts, revoke) |  |
| `fx.rec.monitors` | recorded_fixture | testdata/fixtures/recorded/monitors.json |  |  |
| `fx.rec.monitor` | recorded_fixture | testdata/fixtures/recorded/monitor.json |  |  |
| `fx.rec.monitor_groups` | recorded_fixture | testdata/fixtures/recorded/monitor_groups.json |  |  |
| `fx.rec.current_status` | recorded_fixture | testdata/fixtures/recorded/current_status.json |  |  |
| `fx.rec.current_status_monitor` | recorded_fixture | testdata/fixtures/recorded/current_status_monitor.json |  |  |
| `fx.rec.status_count` | recorded_fixture | testdata/fixtures/recorded/status_count.json |  |  |
| `fx.rec.location_template` | recorded_fixture | testdata/fixtures/recorded/location_template.json |  |  |
| `fx.rec.report_availability` | recorded_fixture | testdata/fixtures/recorded/report_availability.json |  |  |
| `fx.rec.report_availability_summary` | recorded_fixture | testdata/fixtures/recorded/report_availability_summary.json |  |  |
| `fx.rec.report_availability_7d` | recorded_fixture | testdata/fixtures/recorded/report_availability_7d.json | availability_summary, period 2, monitor down since the day before |  |
| `fx.rec.report_availability_basic_7d` | recorded_fixture | testdata/fixtures/recorded/report_availability_basic_7d.json | availability/monitor, same monitor and window: reports the outage as up time |  |
| `fx.rec.report_performance` | recorded_fixture | testdata/fixtures/recorded/report_performance.json |  |  |
| `fx.rec.report_outage` | recorded_fixture | testdata/fixtures/recorded/report_outage.json | no outages in the window: outage_details is absent |  |
| `fx.rec.report_alarms` | recorded_fixture | testdata/fixtures/recorded/report_alarms.json |  |  |
| `fx.rec.report_alarm_monitor` | recorded_fixture | testdata/fixtures/recorded/report_alarm_monitor.json |  |  |
| `fx.rec.log_report` | recorded_fixture | testdata/fixtures/recorded/log_report.json |  |  |
| `fx.rec.dashboard_views` | recorded_fixture | testdata/fixtures/recorded/dashboard_views.json |  |  |
| `fx.docs.report_outage` | docs_fixture | testdata/fixtures/docs/report_outage.json |  |  |
| `fx.docs.log_report_date` | docs_fixture | testdata/fixtures/docs/log_report_date.json |  |  |
| `fx.docs.monitor_groups` | docs_fixture | testdata/fixtures/docs/monitor_groups.json |  |  |
| `fx.docs.report_availability_summary` | docs_fixture | testdata/fixtures/docs/report_availability_summary.json |  |  |
| `fx.docs.dashboard_views` | docs_fixture | testdata/fixtures/docs/dashboard_views.json |  |  |
| `doc.constants` | repo_doc | testdata/docs/site24x7_constants.txt |  |  |
| `doc.m3` | repo_doc | testdata/docs/m3_endpoints.md |  |  |
| `doc.m4` | repo_doc | testdata/docs/m4_endpoints.md |  |  |
| `doc.status` | repo_doc | docs/STATUS.md |  |  |
| `doc.investigate_plan` | repo_doc | docs/investigate-plan.md |  |  |
| `doc.investigate_endpoints` | repo_doc | testdata/docs/investigate_endpoints.md |  |  |
| `doc.writes` | repo_doc | testdata/docs/write_endpoints.md |  |  |
| `doc.crawl_gaps` | repo_doc | docs/ontology/CRAWL-GAPS.md |  |  |
| `code.constants` | code | internal/site24x7/constants.go |  |  |
| `code.models` | code | internal/site24x7/models.go |  |  |
| `code.reports` | code | internal/site24x7/reports.go |  |  |
| `code.dc` | code | internal/dc/dc.go |  |  |
| `code.period` | code | internal/timeutil/period.go |  |  |
| `code.errors` | code | internal/output/errors.go |  |  |
| `code.auth` | code | internal/auth |  |  |
| `code.logs` | code | internal/cli/logs.go |  |  |
| `code.investigate` | code | internal/investigate/conclude.go |  |  |
| `live.oauth_spike` | live | testdata/docs/site24x7_constants.txt | OAuth spike results |  |
| `live.m3` | live | testdata/docs/m3_endpoints.md | Response shapes (live); Docs vs live differences |  |
| `live.m4` | live | testdata/docs/m4_endpoints.md |  |  |
| `live.sla_summary` | live | testdata/docs/t8_endpoints.md | Executive summary SLA (reports sla summary): documented vs live |  |
| `live.investigate` | live | testdata/docs/investigate_endpoints.md | Notes and differences |  |
| `live.availability_monitored` | live | testdata/fixtures/recorded/report_availability.json | monitor created inside the 24h window: availability_duration 3h8m, unmanaged 0, 100% available |  |
| `live.network_timeouts` | live | docs/STATUS.md | about 1 in 4 calls to site24x7.in timed out after ~21s |  |
| `ui.alarms` | ui | Alarms | acknowledge, assign and alarm category state | ui/alarms-main.md |
| `ui.alarm_categories` | ui | Admin > User Management > Alarm Categories |  | ui/admin-user-management-alarms-category.md |
| `ui.alert_logs` | ui | Admin > Operations > Alert Logs |  | ui/admin-operations-alert-logs.md |
| `ui.slos` | ui | Home > SLOs |  | ui/home-slos-list.md |
| `ui.smart_groups` | ui | Admin > Inventory > Smart Groups |  | ui/admin-inventory-smart-groups-list.md |
| `ui.workflows` | ui | Admin > IT Automation > Workflows |  | ui/admin-it-automation-circuit-executions.md |
| `ui.notification_templates` | ui | Admin > Configuration Profiles > Notification Template |  | ui/admin-configuration-profiles-notification-template.md |
| `ui.custom_roles` | ui | Admin > User Management > User Roles |  | ui/admin-user-management-user-roles.md |
| `ui.public_reports` | ui | Admin > Share > Public Reports |  | ui/admin-share-public-reports.md |
| `ui.capacity_planning` | ui | Home > Capacity |  | ui/home-capacity.md |
| `ui.rca_reanalyze` | ui | Home > Monitors > monitor > RCA |  | ui/home-monitors-id-rca.md |
| `ui.applog_alerts` | ui | Admin > AppLogs > Alerts and saved searches |  | ui/admin-applog-alerts.md |
| `ui.zia` | ui | Admin > Zia > agents, tasks and guardrails |  | ui/admin-zia-guardrail-profiles.md |
| `api.tags_list` | api_doc | https://www.site24x7.com/help/api/#list-of-all-tags | List of all Tags | api/50-tags/005-list-of-all-tags.md |
| `api.tags_get` | api_doc | https://www.site24x7.com/help/api/#retrieve-tag | Retrieve Tag | api/50-tags/002-retrieve-tag.md |
| `api.tags_monitors` | api_doc | https://www.site24x7.com/help/api/#retrieve-monitor-ids-associated-with-the-tag | Retrieve Monitor IDs Associated with the Tag | api/50-tags/006-retrieve-monitor-ids-associated-with-the-tag.md |
| `api.threshold_profiles` | api_doc | https://www.site24x7.com/help/api/#list-threshold-profiles | List Threshold Profiles | api/36-threshold-profiles/006-list-threshold-profiles.md |
| `api.threshold_profile_get` | api_doc | https://www.site24x7.com/help/api/#retrieve-threshold-profile | Retrieve Threshold Profile | api/36-threshold-profiles/003-retrieve-threshold-profile.md |
| `api.notification_profiles` | api_doc | https://www.site24x7.com/help/api/#list-notification-profiles | List Notification Profiles | api/38-enhanced-notification-profiles/005-list-notification-profiles.md |
| `api.notification_profile_get` | api_doc | https://www.site24x7.com/help/api/#retrieve-notification-profile | Retrieve Notification Profile | api/38-enhanced-notification-profiles/002-retrieve-notification-profile.md |
| `api.location_profiles` | api_doc | https://www.site24x7.com/help/api/#list-of-all-location-profiles | List of all Location Profiles | api/34-location-profiles/005-list-of-all-location-profiles.md |
| `api.location_profile_get` | api_doc | https://www.site24x7.com/help/api/#retrieve-location-profile | Retrieve Location Profile | api/34-location-profiles/002-retrieve-location-profile.md |
| `api.users_list` | api_doc | https://www.site24x7.com/help/api/#list-of-all-users | List of all Users | api/30-users/005-list-of-all-users.md |
| `api.users_get` | api_doc | https://www.site24x7.com/help/api/#retrieve-user | Retrieve User | api/30-users/002-retrieve-user.md |
| `api.user_groups_list` | api_doc | https://www.site24x7.com/help/api/#list-of-all-user-groups | List of all User Groups | api/31-user-groups/005-list-of-all-user-groups.md |
| `api.user_groups_get` | api_doc | https://www.site24x7.com/help/api/#retrieve-user-group | Retrieve User Group | api/31-user-groups/002-retrieve-user-group.md |
| `api.maintenance_list` | api_doc | https://www.site24x7.com/help/api/#list-maintenance | List Maintenance | api/53-schedule-maintenances/005-list-maintenance.md |
| `api.maintenance_get` | api_doc | https://www.site24x7.com/help/api/#retrieve-maintenance | Retrieve Maintenance | api/53-schedule-maintenances/002-retrieve-maintenance.md |
| `api.it_automation_list` | api_doc | https://www.site24x7.com/help/api/#list-automations | List Automations | api/47-it-automation/005-list-automations.md |
| `api.it_automation_get` | api_doc | https://www.site24x7.com/help/api/#retrive-automation | Retrive Automation | api/47-it-automation/002-retrive-automation.md |
| `api.it_automation_logs` | api_doc | https://www.site24x7.com/help/api/#retrieve-action | Retrieve Action | api/48-it-automation-logs/001-retrieve-action.md |
| `api.audit_logs` | api_doc | https://www.site24x7.com/help/api/#retrieve-action | Retrieve Action | api/45-audit-logs/001-retrieve-action.md |
| `api.on_call_list` | api_doc | https://www.site24x7.com/help/api/#list-of-all-on-call-schedules | List of all On-Call Schedules | api/33-on-call-schedules/005-list-of-all-on-call-schedules.md |
| `api.on_call_get` | api_doc | https://www.site24x7.com/help/api/#retrieve-on-call-schedule | Retrieve On-Call Schedule | api/33-on-call-schedules/002-retrieve-on-call-schedule.md |
| `api.status_pages_list` | api_doc | https://www.site24x7.com/help/api/#list-of-status-pages | List of Status Pages | api/58-status-pages/005-list-of-status-pages.md |
| `api.status_pages_get` | api_doc | https://www.site24x7.com/help/api/#retrieve-a-status-page | Retrieve a Status Page | api/58-status-pages/002-retrieve-a-status-page.md |
| `api.status_pages_announcements` | api_doc | https://www.site24x7.com/help/api/#retrieve-announcements-using-auth-token | Retrieve Announcements Using Auth-token | api/58-status-pages/007-retrieve-announcements-using-auth-token.md |
| `api.business_view` | api_doc | https://www.site24x7.com/help/api/#retrieve-business-view | Retrieve Business View | api/29-business-view/001-retrieve-business-view.md |
| `api.sla_availability` | api_doc | https://www.site24x7.com/help/api/#availability-sla | Availability SLA | api/23-sla-reports/001-availability-sla.md |
| `api.sla_response` | api_doc | https://www.site24x7.com/help/api/#response-sla | Response SLA | api/23-sla-reports/002-response-sla.md |
| `api.sla_composite` | api_doc | https://www.site24x7.com/help/api/#composite-sla | Composite SLA | api/23-sla-reports/003-composite-sla.md |
| `api.sla_executive_summary` | api_doc | https://www.site24x7.com/help/api/#executive-summary-sla | Executive Summary SLA | api/23-sla-reports/004-executive-summary-sla.md |
| `api.anomaly_dashboard` | api_doc | https://www.site24x7.com/help/api/#anomaly-dashboard | Anomaly Dashboard | api/62-anomaly/001-anomaly-dashboard.md |
| `api.anomaly_monitor` | api_doc | https://www.site24x7.com/help/api/#anomaly-report-by-monitor | Anomaly Report by Monitor | api/62-anomaly/003-anomaly-report-by-monitor.md |
| `api.anomaly_group` | api_doc | https://www.site24x7.com/help/api/#anomaly-report-by-monitor-group | Anomaly Report by Monitor Group | api/62-anomaly/004-anomaly-report-by-monitor-group.md |
| `api.apm_apps` | api_doc | https://www.site24x7.com/help/api/#list-all-apm-applications | List all APM Applications | api/63-apm-insight-applications/001-list-all-apm-applications.md |
| `api.apm_app` | api_doc | https://www.site24x7.com/help/api/#single-application-details | Single Application details | api/63-apm-insight-applications/002-single-application-details.md |
| `api.apm_instances` | api_doc | https://www.site24x7.com/help/api/#list-all-apm-instances | List all APM instances | api/64-apm-insight-instances/001-list-all-apm-instances.md |
| `api.rum_apps` | api_doc | https://www.site24x7.com/help/api/#list-all-rum-applications | List all RUM applications | api/70-rum-applications/001-list-all-rum-applications.md |
| `api.rum_app` | api_doc | https://www.site24x7.com/help/api/#single-rum-application-details | Single RUM application details | api/70-rum-applications/002-single-rum-application-details.md |
| `api.msp_customers` | api_doc | https://www.site24x7.com/help/api/#msp-api | MSP API | api/02-getting-started/006-msp-api.md |
| `api.msp_monitors` | api_doc | https://www.site24x7.com/help/api/#global-monitor-status | Global Monitor Status | api/08-msp/001-global-monitor-status.md |
| `api.msp_status` | api_doc | https://www.site24x7.com/help/api/#customer-wise-monitor-status | Customer Wise Monitor Status | api/08-msp/002-customer-wise-monitor-status.md |
| `api.msp_counts` | api_doc | https://www.site24x7.com/help/api/#customer-wise-monitor-count-based-on-status | Customer Wise Monitor Count Based on Status | api/08-msp/003-customer-wise-monitor-count-based-on-status.md |
| `api.constants.threshold_condition` | api_doc | https://www.site24x7.com/help/api/#constants | Threshold Condition Constants | api/02-getting-started/013-constants.md |
| `api.constants.threshold_severity` | api_doc | https://www.site24x7.com/help/api/#constants | Threshold Severity Constants | api/02-getting-started/013-constants.md |
| `api.constants.user_access` | api_doc | https://www.site24x7.com/help/api/#constants | Site24x7 User Access Constants; Product Constants | api/02-getting-started/013-constants.md |
| `api.constants.alerting` | api_doc | https://www.site24x7.com/help/api/#constants | Alerting Constants | api/02-getting-started/013-constants.md |
| `api.constants.maintenance` | api_doc | https://www.site24x7.com/help/api/#constants | Schedule Maintenance Constants; Schedule Maintenance Status Constants | api/02-getting-started/013-constants.md |
| `api.constants.sla` | api_doc | https://www.site24x7.com/help/api/#constants | SLA Constants | api/02-getting-started/013-constants.md |
| `api.constants.anomaly` | api_doc | https://www.site24x7.com/help/api/#constants | Anomaly Threshold Constants | api/02-getting-started/013-constants.md |
| `api.constants.time_window` | api_doc | https://www.site24x7.com/help/api/#constants | Time Window Constants | api/02-getting-started/013-constants.md |
| `api.constants.action_type` | api_doc | https://www.site24x7.com/help/api/#it-automation-parameters | IT Automation Parameters: action_type per action | api/46-it-automation-parameters |
| `fx.docs.tags` | docs_fixture | testdata/fixtures/docs/tags.json |  |  |
| `fx.docs.tag` | docs_fixture | testdata/fixtures/docs/tag.json |  |  |
| `fx.docs.tag_monitors` | docs_fixture | testdata/fixtures/docs/tag_monitors.json |  |  |
| `fx.docs.threshold_profiles` | docs_fixture | testdata/fixtures/docs/threshold_profiles.json |  |  |
| `fx.docs.threshold_profile` | docs_fixture | testdata/fixtures/docs/threshold_profile.json |  |  |
| `fx.docs.threshold_profile_shapes` | docs_fixture | testdata/fixtures/docs/threshold_profile_shapes.json | synthetic, hand-written: one attribute per rule shape |  |
| `fx.docs.notification_profiles` | docs_fixture | testdata/fixtures/docs/notification_profiles.json |  |  |
| `fx.docs.notification_profile` | docs_fixture | testdata/fixtures/docs/notification_profile.json |  |  |
| `fx.docs.location_profiles` | docs_fixture | testdata/fixtures/docs/location_profiles.json |  |  |
| `fx.docs.location_profile` | docs_fixture | testdata/fixtures/docs/location_profile.json |  |  |
| `fx.docs.location_template` | docs_fixture | testdata/fixtures/docs/location_template.json |  |  |
| `fx.docs.users` | docs_fixture | testdata/fixtures/docs/users.json |  |  |
| `fx.docs.user` | docs_fixture | testdata/fixtures/docs/user.json |  |  |
| `fx.docs.user_groups` | docs_fixture | testdata/fixtures/docs/user_groups.json |  |  |
| `fx.docs.user_group` | docs_fixture | testdata/fixtures/docs/user_group.json |  |  |
| `fx.docs.maintenance` | docs_fixture | testdata/fixtures/docs/maintenance.json |  |  |
| `fx.docs.maintenance_one` | docs_fixture | testdata/fixtures/docs/maintenance_one.json |  |  |
| `fx.docs.it_automation` | docs_fixture | testdata/fixtures/docs/it_automation.json |  |  |
| `fx.docs.it_automation_one` | docs_fixture | testdata/fixtures/docs/it_automation_one.json |  |  |
| `fx.docs.it_automation_log_report` | docs_fixture | testdata/fixtures/docs/it_automation_log_report.json |  |  |
| `fx.docs.audit_logs` | docs_fixture | testdata/fixtures/docs/audit_logs.json |  |  |
| `fx.docs.on_call_schedules` | docs_fixture | testdata/fixtures/docs/on_call_schedules.json |  |  |
| `fx.docs.on_call_schedule` | docs_fixture | testdata/fixtures/docs/on_call_schedule.json |  |  |
| `fx.docs.status_dashboards` | docs_fixture | testdata/fixtures/docs/status_dashboards.json |  |  |
| `fx.docs.status_dashboard` | docs_fixture | testdata/fixtures/docs/status_dashboard.json |  |  |
| `fx.docs.announcements` | docs_fixture | testdata/fixtures/docs/announcements.json |  |  |
| `fx.docs.monitor_group_view` | docs_fixture | testdata/fixtures/docs/monitor_group_view.json |  |  |
| `fx.docs.sla_availability` | docs_fixture | testdata/fixtures/docs/sla_availability.json |  |  |
| `fx.docs.sla_response` | docs_fixture | testdata/fixtures/docs/sla_response.json |  |  |
| `fx.docs.sla_composite` | docs_fixture | testdata/fixtures/docs/sla_composite.json |  |  |
| `fx.docs.sla_executive_summary` | docs_fixture | testdata/fixtures/docs/sla_executive_summary.json |  |  |
| `fx.docs.sla_executive_summary_live` | docs_fixture | testdata/fixtures/docs/sla_executive_summary_live.json | made-up values in the shape the live API returns |  |
| `fx.docs.anomaly_dashboard` | docs_fixture | testdata/fixtures/docs/anomaly_dashboard.json |  |  |
| `fx.docs.anomaly_monitor` | docs_fixture | testdata/fixtures/docs/anomaly_monitor.json |  |  |
| `fx.docs.anomaly_group` | docs_fixture | testdata/fixtures/docs/anomaly_group.json |  |  |
| `fx.docs.apm_apps` | docs_fixture | testdata/fixtures/docs/apm_apps.json |  |  |
| `fx.docs.apm_app` | docs_fixture | testdata/fixtures/docs/apm_app.json |  |  |
| `fx.docs.apm_instances` | docs_fixture | testdata/fixtures/docs/apm_instances.json |  |  |
| `fx.docs.rum_apps` | docs_fixture | testdata/fixtures/docs/rum_apps.json |  |  |
| `fx.docs.rum_app` | docs_fixture | testdata/fixtures/docs/rum_app.json |  |  |
| `fx.docs.msp_customers` | docs_fixture | testdata/fixtures/docs/msp_customers.json |  |  |
| `fx.docs.msp_monitors_status` | docs_fixture | testdata/fixtures/docs/msp_monitors_status.json |  |  |
| `fx.docs.msp_customers_status` | docs_fixture | testdata/fixtures/docs/msp_customers_status.json |  |  |
| `fx.docs.msp_customers_count` | docs_fixture | testdata/fixtures/docs/msp_customers_count.json |  |  |
| `doc.t8` | repo_doc | testdata/docs/t8_endpoints.md |  |  |
| `doc.coverage` | repo_doc | docs/coverage.md |  |  |
| `code.t8` | code | internal/site24x7/t8_enums.go |  |  |
| `api.group.01` | api_doc | https://www.site24x7.com/help/api/#introduction | Introduction | api/01-introduction |
| `api.group.02` | api_doc | https://www.site24x7.com/help/api/#getting-started | Getting Started | api/02-getting-started |
| `api.group.03` | api_doc | https://www.site24x7.com/help/api/#monitor-parameters | Monitor Parameters | api/03-monitor-parameters |
| `api.group.04` | api_doc | https://www.site24x7.com/help/api/#monitors | Monitors | api/04-monitors |
| `api.group.05` | api_doc | https://www.site24x7.com/help/api/#vmware-esx/esxi-server-metric-details | VMware ESX/ESXi Server Metric Details | api/05-vmware-esx-esxi-server-metric-details |
| `api.group.06` | api_doc | https://www.site24x7.com/help/api/#current-status | Current Status | api/06-current-status |
| `api.group.07` | api_doc | https://www.site24x7.com/help/api/#basic-availability | Basic Availability | api/07-basic-availability |
| `api.group.08` | api_doc | https://www.site24x7.com/help/api/#msp | MSP | api/08-msp |
| `api.group.09` | api_doc | https://www.site24x7.com/help/api/#business-units | Business Units | api/09-business-units |
| `api.group.10` | api_doc | https://www.site24x7.com/help/api/#summary-reports | Summary Reports | api/10-summary-reports |
| `api.group.11` | api_doc | https://www.site24x7.com/help/api/#availability-summary-reports | Availability Summary Reports | api/11-availability-summary-reports |
| `api.group.12` | api_doc | https://www.site24x7.com/help/api/#step-summary-reports | Step Summary Reports | api/12-step-summary-reports |
| `api.group.13` | api_doc | https://www.site24x7.com/help/api/#busy-hours-report | Busy Hours Report | api/13-busy-hours-report |
| `api.group.14` | api_doc | https://www.site24x7.com/help/api/#health-trend-report | Health Trend Report | api/14-health-trend-report |
| `api.group.15` | api_doc | https://www.site24x7.com/help/api/#forecast-reports | Forecast Reports | api/15-forecast-reports |
| `api.group.16` | api_doc | https://www.site24x7.com/help/api/#top-n-reports | Top N Reports | api/16-top-n-reports |
| `api.group.17` | api_doc | https://www.site24x7.com/help/api/#top-n-availability-reports | Top N Availability Reports | api/17-top-n-availability-reports |
| `api.group.18` | api_doc | https://www.site24x7.com/help/api/#bottom-n-reports | Bottom N Reports | api/18-bottom-n-reports |
| `api.group.19` | api_doc | https://www.site24x7.com/help/api/#performance-reports | Performance Reports | api/19-performance-reports |
| `api.group.20` | api_doc | https://www.site24x7.com/help/api/#custom-reports | Custom Reports | api/20-custom-reports |
| `api.group.21` | api_doc | https://www.site24x7.com/help/api/#fqdn-report | FQDN Report | api/21-fqdn-report |
| `api.group.22` | api_doc | https://www.site24x7.com/help/api/#outage-and-alarms | Outage and Alarms | api/22-outage-and-alarms |
| `api.group.23` | api_doc | https://www.site24x7.com/help/api/#sla-reports | SLA Reports | api/23-sla-reports |
| `api.group.24` | api_doc | https://www.site24x7.com/help/api/#security-reports | Security Reports | api/24-security-reports |
| `api.group.25` | api_doc | https://www.site24x7.com/help/api/#log-report | Log Report | api/25-log-report |
| `api.group.26` | api_doc | https://www.site24x7.com/help/api/#rca-report | RCA Report | api/26-rca-report |
| `api.group.27` | api_doc | https://www.site24x7.com/help/api/#monitor-groups | Monitor Groups | api/27-monitor-groups |
| `api.group.28` | api_doc | https://www.site24x7.com/help/api/#subgroups | Subgroups | api/28-subgroups |
| `api.group.29` | api_doc | https://www.site24x7.com/help/api/#business-view | Business View | api/29-business-view |
| `api.group.30` | api_doc | https://www.site24x7.com/help/api/#users | Users | api/30-users |
| `api.group.31` | api_doc | https://www.site24x7.com/help/api/#user-groups | User Groups | api/31-user-groups |
| `api.group.32` | api_doc | https://www.site24x7.com/help/api/#attribute-alert-groups | Attribute Alert Groups | api/32-attribute-alert-groups |
| `api.group.33` | api_doc | https://www.site24x7.com/help/api/#on-call-schedules | On-Call Schedules | api/33-on-call-schedules |
| `api.group.34` | api_doc | https://www.site24x7.com/help/api/#location-profiles | Location Profiles | api/34-location-profiles |
| `api.group.35` | api_doc | https://www.site24x7.com/help/api/#threshold-parameters | Threshold Parameters | api/35-threshold-parameters |
| `api.group.36` | api_doc | https://www.site24x7.com/help/api/#threshold-profiles | Threshold Profiles | api/36-threshold-profiles |
| `api.group.37` | api_doc | https://www.site24x7.com/help/api/#time-based-threshold-profiles | Time-based Threshold Profiles | api/37-time-based-threshold-profiles |
| `api.group.38` | api_doc | https://www.site24x7.com/help/api/#enhanced-notification-profiles | Enhanced Notification Profiles | api/38-enhanced-notification-profiles |
| `api.group.39` | api_doc | https://www.site24x7.com/help/api/#resource-checks-profiles | Resource Checks Profiles | api/39-resource-checks-profiles |
| `api.group.40` | api_doc | https://www.site24x7.com/help/api/#resource-checks-parameters | Resource Checks Parameters | api/40-resource-checks-parameters |
| `api.group.41` | api_doc | https://www.site24x7.com/help/api/#oauth-providers | OAuth Providers | api/41-oauth-providers |
| `api.group.42` | api_doc | https://www.site24x7.com/help/api/#web-tokens | Web Tokens | api/42-web-tokens |
| `api.group.43` | api_doc | https://www.site24x7.com/help/api/#email-templates | Email Templates | api/43-email-templates |
| `api.group.44` | api_doc | https://www.site24x7.com/help/api/#global-parameters | Global Parameters | api/44-global-parameters |
| `api.group.45` | api_doc | https://www.site24x7.com/help/api/#audit-logs | Audit Logs | api/45-audit-logs |
| `api.group.46` | api_doc | https://www.site24x7.com/help/api/#it-automation-parameters | IT Automation Parameters | api/46-it-automation-parameters |
| `api.group.47` | api_doc | https://www.site24x7.com/help/api/#it-automation | IT Automation | api/47-it-automation |
| `api.group.48` | api_doc | https://www.site24x7.com/help/api/#it-automation-logs | IT Automation Logs | api/48-it-automation-logs |
| `api.group.49` | api_doc | https://www.site24x7.com/help/api/#third-party-integrations | Third-Party Integrations | api/49-third-party-integrations |
| `api.group.50` | api_doc | https://www.site24x7.com/help/api/#tags | Tags | api/50-tags |
| `api.group.51` | api_doc | https://www.site24x7.com/help/api/#configuration-rules | Configuration Rules | api/51-configuration-rules |
| `api.group.52` | api_doc | https://www.site24x7.com/help/api/#bulk-action | Bulk Action | api/52-bulk-action |
| `api.group.53` | api_doc | https://www.site24x7.com/help/api/#schedule-maintenances | Schedule Maintenances | api/53-schedule-maintenances |
| `api.group.54` | api_doc | https://www.site24x7.com/help/api/#business-hours | Business Hours | api/54-business-hours |
| `api.group.55` | api_doc | https://www.site24x7.com/help/api/#schedule-reports | Scheduled Reports | api/55-schedule-reports |
| `api.group.56` | api_doc | https://www.site24x7.com/help/api/#milestone-markers | Milestone Markers | api/56-milestone-markers |
| `api.group.57` | api_doc | https://www.site24x7.com/help/api/#sla-settings | SLA Settings | api/57-sla-settings |
| `api.group.58` | api_doc | https://www.site24x7.com/help/api/#status-pages | Status Pages | api/58-status-pages |
| `api.group.59` | api_doc | https://www.site24x7.com/help/api/#operations-dashboards | Operations Dashboards | api/59-operations-dashboards |
| `api.group.60` | api_doc | https://www.site24x7.com/help/api/#uptime-buttons | Uptime Buttons | api/60-uptime-buttons |
| `api.group.61` | api_doc | https://www.site24x7.com/help/api/#subscriptions | Subscriptions | api/61-subscriptions |
| `api.group.62` | api_doc | https://www.site24x7.com/help/api/#anomaly | Anomaly | api/62-anomaly |
| `api.group.63` | api_doc | https://www.site24x7.com/help/api/#apm-insight-applications | APM Insight Applications | api/63-apm-insight-applications |
| `api.group.64` | api_doc | https://www.site24x7.com/help/api/#apm-insight-instances | APM Insight Instances | api/64-apm-insight-instances |
| `api.group.65` | api_doc | https://www.site24x7.com/help/api/#apm-insight-metrics | APM Insight Metrics | api/65-apm-insight-metrics |
| `api.group.66` | api_doc | https://www.site24x7.com/help/api/#apm-insight-traces | APM Insight Traces | api/66-apm-insight-traces |
| `api.group.67` | api_doc | https://www.site24x7.com/help/api/#apm-insight-reports | APM Insight Reports | api/67-apm-insight-reports |
| `api.group.68` | api_doc | https://www.site24x7.com/help/api/#apm-insight-jvm-/-iis-metrics | APM Insight JVM and IIS Metrics | api/68-apm-insight-jvm-iis-metrics |
| `api.group.69` | api_doc | https://www.site24x7.com/help/api/#apm-insight-agent-configurations | APM Insight Agent Configurations | api/69-apm-insight-agent-configurations |
| `api.group.70` | api_doc | https://www.site24x7.com/help/api/#rum-applications | RUM Applications | api/70-rum-applications |
| `api.group.71` | api_doc | https://www.site24x7.com/help/api/#rum-application-metrics | RUM Application Metrics | api/71-rum-application-metrics |
| `api.group.72` | api_doc | https://www.site24x7.com/help/api/#rum-application---filterable-performance | RUM Application Filterable Performance | api/72-rum-application-filterable-performance |
| `api.group.73` | api_doc | https://www.site24x7.com/help/api/#rum-application---top-10-report | RUM Application Top 10 Report | api/73-rum-application-top-10-report |
| `api.group.74` | api_doc | https://www.site24x7.com/help/api/#rum-application---top-n-report | RUM Application Top N Report | api/74-rum-application-top-n-report |
| `api.group.75` | api_doc | https://www.site24x7.com/help/api/#rum-application-graph-data | RUM Application Graph Data | api/75-rum-application-graph-data |
| `api.group.76` | api_doc | https://www.site24x7.com/help/api/#rum-application---individual-transaction-details | RUM Individual Transaction Details | api/76-rum-application-individual-transaction-d |
| `api.group.77` | api_doc | https://www.site24x7.com/help/api/#rum-application---individual-transaction-graph-data | RUM Individual Transaction Graphs | api/77-rum-application-individual-transaction-g |
| `api.group.78` | api_doc | https://www.site24x7.com/help/api/#rum-js-errors | RUM JS Errors | api/78-rum-js-errors |
| `api.group.79` | api_doc | https://www.site24x7.com/help/api/#rum-resources | RUM Resources | api/79-rum-resources |
| `api.group.80` | api_doc | https://www.site24x7.com/help/api/#azure | Azure | api/80-azure |
| `api.group.81` | api_doc | https://www.site24x7.com/help/api/#note | Note | api/81-note |
| `api.group.82` | api_doc | https://www.site24x7.com/help/api/#applog-log-types | AppLog Log Types | api/82-applog-log-types |
| `api.group.83` | api_doc | https://www.site24x7.com/help/api/#applog-log-profiles | AppLog Log Profiles | api/83-applog-log-profiles |
| `api.group.84` | api_doc | https://www.site24x7.com/help/api/#credential-profiles | Credential Profiles | api/84-credential-profiles |
| `api.group.85` | api_doc | https://www.site24x7.com/help/api/#on-premise-poller | On-Premise Poller | api/85-on-premise-poller |
| `api.group.86` | api_doc | https://www.site24x7.com/help/api/#on-premise-poller-group | On-Premise Poller Group | api/86-on-premise-poller-group |
| `ui.apm_business_transaction_rule` | ui | #/admin/apm-insight/apm-business-txn-rules-configuration |  | ui/admin-apm-insight-apm-business-txn-rules-configuration.md |
| `ui.apm_process_rule` | ui | #/admin/apm-insight/auto-profiler-rule |  | ui/admin-apm-insight-auto-profiler-rule.md |
| `ui.downloads_page` | ui | #/admin/downloads/downloads |  | ui/admin-downloads-downloads.md |
| `ui.addm_flow_map` | ui | #/admin/inventory/addm-flow-map |  | ui/admin-inventory-addm-flow-map.md |
| `ui.monitor_export` | ui | #/admin/inventory/export-monitors |  | ui/admin-inventory-export-monitors.md |
| `ui.scheduled_it_automation` | ui | #/admin/it-automation/schedule-it-automations |  | ui/admin-it-automation-schedule-it-automations.md |
| `ui.account_settings` | ui | #/admin/my-account/my-account |  | ui/admin-my-account-my-account.md |
| `ui.poller_health_dashboard` | ui | #/admin/onpremise-poller/healthdashboard |  | ui/admin-onpremise-poller-healthdashboard.md |
| `ui.ai_integration` | ui | #/admin/third-party-integration/ai-integration |  | ui/admin-third-party-integration-ai-integration.md |
| `ui.apm_custom_attribute` | ui | #/apm/apm-custom-attributes |  | ui/apm-apm-custom-attributes.md |
| `ui.llm_observability` | ui | #/apm/llm/details/dashboard/D |  | ui/apm-llm-details-dashboard-d.md |
| `ui.mobile_apm` | ui | #/apm/mobile/list |  | ui/apm-mobile-list.md |
| `ui.anomaly_confirmation` | ui | #/home/anomaly-summary |  | ui/home-anomaly-summary.md |
| `ui.custom_dashboard` | ui | #/home/dashboards |  | ui/home-dashboards.md |
| `ui.noc_view` | ui | #/home/noc-view |  | ui/home-noc-view.md |
| `ui.web_performance_tile` | ui | #/home/monitors/<id>/Summary |  | ui/home-monitors-id-summary.md |
| `ui.license_usage` | ui | #/home/monitors |  | ui/home-monitors.md |
| `ui.kubernetes_dashboard` | ui | #/kubernetes/kubernetes-infrastructure-dashboard |  | ui/kubernetes-kubernetes-infrastructure-dashboard.md |
| `ui.meraki_discovery` | ui | #/meraki/meraki-discovery/MERAKIORG |  | ui/meraki-meraki-discovery-merakiorg.md |
| `ui.netflow` | ui | #/netflow/flow-export-form |  | ui/netflow-flow-export-form.md |
| `ui.network_discovery` | ui | #/network/agentless-discovery/HP |  | ui/network-agentless-discovery-hp.md |
| `ui.plugin_catalogue` | ui | #/plugins/PLUGIN/-/- |  | ui/plugins-plugin.md |
| `ui.cdn_report` | ui | #/reports/cdn/reports-list |  | ui/reports-cdn-reports-list.md |
| `ui.advanced_analytics` | ui | #/reports/zanalytics/reports-list |  | ui/reports-zanalytics-reports-list.md |
| `ui.sdn_integration` | ui | #/sdn/arista-cloudvision/cloudvision |  | ui/sdn-arista-cloudvision-cloudvision.md |
| `ui.vmware_health_dashboard` | ui | #/vmware/bulk-update |  | ui/vmware-bulk-update.md |
| `ui.discovered_resources` | ui | #/web/discovered-resources |  | ui/web-discovered-resources.md |
| `ui.help_assistant` | ui | #/home/help-assistant |  | ui/home-help-assistant.md |

## Flags and certification

- `docs_vs_live`: the docs and the live API disagree.
- `inferred`: derived from data or code, not stated by Site24x7.
- `not_recorded`: no recorded real response shows it.
- `ui_only`: only seen in the web console, no API.
- `undocumented`: not in the official Site24x7 docs.

Certification: `draft` until a person checks an element against its sources; then `reviewed`, and `certified` once it is relied on. 733 of 733 elements are draft.
