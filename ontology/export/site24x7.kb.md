# Site24x7 knowledge base

Generated from the s247cli ontology v0.1.0 with `s247cli explain --export kb`. It explains what Site24x7 terms, metrics and codes mean and where the traps are. Do not edit it by hand: change the ontology and generate it again.

Every entry shows a certification status. `draft` means no person has checked it yet. Flags mark weaker facts:

- `docs_vs_live`: the docs and the live API disagree.
- `inferred`: derived from data or code, not stated by Site24x7.
- `not_recorded`: no recorded real response shows it.
- `ui_only`: only seen in the web console, no API.
- `undocumented`: not in the official Site24x7 docs.

## Concepts

### Access token (`access_token`)

Short-lived Zoho OAuth token sent as "Authorization: Zoho-oauthtoken <token>". s247cli refreshes it with the refresh token when it expires.

Also called: token, oauthtoken, bearer token.

Not the same as refresh_token: The refresh token is long-lived and only used to get new access tokens; revoking it ends the login.

Certification: draft.

### All-locations aggregate (`aggregate_location`)

In performance table_data, the key "0" holds the aggregate over all locations. Other keys are location IDs. s247cli prints "0" as "all".

Also called: location 0, all locations, overall.

Flags: docs_vs_live (the docs and the live API disagree).

Certification: draft.

### Alarm (`alarm`)

A down, trouble or critical event raised for a monitor in the window. GET /reports/alarm lists alarms of every monitor; GET /reports/alarm/{id} lists one monitor's and adds its availability summary.

Also called: alert, alarms.

Certification: draft.

### Alarm count (`alarm_count`)

Number of alarms in the window (alarm_count). It can be much larger than down_count (docs sample: 229 alarms, 19 downs), so it likely also counts trouble and critical alarms. Not present in every response.

Also called: alarms, alert count.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Alarm technician (`alarm_technician`)

The user an alarm is assigned to, set with Assign Technician (also at MSP level). The assignment is a write; the read APIs do not return it.

Also called: assign technician, technician.

Not the same as alarm_acknowledge: alarm_acknowledge is the console state; this is the write that assigns a user.

Certification: draft.

### Muted alerts (`alert_mute`)

Alerts silenced for the whole account, or for chosen monitors and monitor groups, for a while. Monitoring goes on; only notifications stop. Mute Monitor Alerts reads, sets and clears it.

Also called: mute alerts, unmute, muted monitors.

Not the same as scheduled_maintenance: Maintenance pauses monitoring and keeps the time out of availability; muting only stops alerts.

Certification: draft.

### Anomaly (`anomaly`)

An unusual reading Site24x7's baseline model detected for a monitor at a location: the attribute (such as Response Time), the value, the baseline it was compared with and a severity. The baseline is the 95th percentile of the same hour over the past four weeks.

Also called: anomalies, anomaly detection, anomaly report, AI anomaly, Zia anomaly.

Not the same as alarm: An alarm is a threshold or status change; an anomaly is a deviation from the learned baseline and may raise no alert.

Note: occurred_time is epoch milliseconds in a string; s247cli returns it as UTC RFC 3339.

Note: anomaly_comment is HTML; s247cli returns it as plain text.

Note: The documented example requests severity=CONFIRMED,LIKELY but returns an Info row too.

Note: The anomaly dashboard is not a flat list: it holds an array of monitors and an array of monitor groups, so s247cli omits meta.count there.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Anomaly setting (`anomaly_setting`)

Whether anomaly detection is on, and its scoring, per attribute group. Read with GET /anomaly_settings and changed with a PUT.

Also called: anomaly settings.

Certification: draft.

### Anomaly severity (`anomaly_severity`)

How sure Site24x7 is that a reading is anomalous: confirmed, likely or info. The dashboard shows the highest severity of a monitor or group.

Also called: anomaly severity, anomaly_severity_types.

Certification: draft.

### Plan without API access (`api_plan_access`)

Site24x7 answers "API is not supported for this pack..." when the account's plan has no API access. s247cli maps it to error code plan_no_api and exit 3.

Also called: plan_no_api, pack not supported.

Certification: draft.

### API version header (`api_version`)

The version requested in "Accept: application/json; version=2.0". Some endpoints need 2.1: Retrieve Monitor and the monitor groups endpoints. The response shape can differ by version.

Also called: version header, Accept header.

Certification: draft.

### APM agent configuration profile (`apm_agent_config_profile`)

Settings pushed to APM Insight agents of one agent type, with one default profile per type.

Also called: agent configuration, agent config profile.

Certification: draft.

### APM Insight application (`apm_application`)

An application (for example a Java or .NET service) monitored by Site24x7 APM Insight through an agent, with its response time, throughput, errors and Apdex over a time window. It groups instances.

Also called: apm, apm insight, apm application, apminsight.

Not the same as monitor: A monitor is a configured check (monitor_id); an APM application is reported by an agent and has its own application_id.

Note: The record has rum_info with a rumAppKey (a key of the linked RUM application) and report URLs; s247cli leaves them out and redacts the key in --full.

Note: response_time is milliseconds in the example values; throughput is per minute as the API reports it (not documented).

Certification: draft.

### APM database operation (`apm_database_operation`)

A database call made by an APM Insight application, with its count and response time.

Also called: db operation, database operations.

Certification: draft.

### APM error (`apm_error`)

An error or exception recorded by an APM Insight agent.

Also called: apm errors, exceptions.

Certification: draft.

### APM graph data (`apm_graph`)

Time series behind the APM Insight graphs: response time, throughput and Apdex of an application, instance, transaction or database operation.

Also called: apm reports, apm graph.

Certification: draft.

### APM Insight instance (`apm_instance`)

One agent (host and port) of an APM Insight application, with its type (java, dotnet, ...), agent version and performance.

Also called: instance, apm instance, ins, instance_id.

Certification: draft.

### JVM and IIS metrics (`apm_runtime_metrics`)

Runtime metrics of an APM Insight Java instance (JVM summary, garbage collection, threads, configuration) or an IIS application.

Also called: jvm metrics, iis metrics, garbage collector.

Certification: draft.

### APM and RUM time window (`apm_time_window`)

The time_window path segment of APM Insight and RUM requests: H (last hour), H3, H6, hD (12 hours) or D (1 day), or SD/dd.mm.yyyy for one day.

Also called: time_window, time window.

Note: Not the report period constants of other reports (period=...). s247cli sends --window as given and --date as SD/dd.mm.yyyy; any other value is refused before a request.

Certification: draft.

### APM trace (`apm_trace`)

A recorded slow or failed transaction with its component break-up, kept by APM Insight.

Also called: traces, transaction trace.

Certification: draft.

### APM transaction (`apm_transaction`)

A web or background transaction of an APM Insight application or instance, with its response time, throughput, Apdex and errors.

Also called: web transaction, background transaction, txn.

Not the same as rum_transaction: A RUM transaction is measured in the browser; an APM transaction on the server.

Certification: draft.

### AppLogs entry (`applog`)

One log line stored in Site24x7 AppLogs (log management), with a log type, severity, timestamp, message and type-specific fields. Searched with GET /applog/search/... and the AppLogs query language.

Also called: log, log entry, AppLogs, log management.

Note: The search endpoint is not in the API reference; it is only shown in the bulk-export help page. s247cli marks logs search as experimental.

Note: Infrastructure Events entries carry sourcename (monitor name), monitorid, eventtype and severity (e.g. Down, Location.Up).

Flags: undocumented (not in the official Site24x7 docs).

Certification: draft.

### AppLogs ErrorCode (`applog_error_code`)

Status code inside an AppLogs search response: "0" ok. "1701" was seen for windows with no matching logs, and s247cli treats it as zero results. That meaning is inferred, not documented.

Also called: ErrorCode, 1701.

Flags: inferred (derived from data or code, not stated by Site24x7); undocumented (not in the official Site24x7 docs).

Certification: draft.

### AppLogs query (`applog_query`)

A query in the AppLogs query language, e.g. logtype="Infrastructure Events" and severity="Critical". Path times are read in the account's time zone; results are fetched 1-based, at most 1000 per call.

Also called: query, query language, log search.

Flags: undocumented (not in the official Site24x7 docs).

Certification: draft.

### Attribute alert group (`attribute_alert_group`)

A set of monitor attributes whose threshold breaches alert a chosen user group, with the list of attributes that can be used (Attribute Details).

Also called: attribute groups, attribute alert groups, attribute details.

Certification: draft.

### Audit log entry (`audit_log`)

A record of a change or login in the Site24x7 account: when it happened, what kind of resource it touched, its ID and name, the action (remarks) and the parameters before and after.

Also called: audit logs, audit trail, change log, audit_logs.

Note: s247cli keeps only the names of the settings that changed (changed_keys), not their values or the user who made the change. --full has both.

Note: The time window is sent as time_greater_than and time_less_than in Site24x7's date format.

Certification: draft.

### Automation log (`automation_log`)

One run of an IT automation: when it ran, which automation and monitor, why it ran (incident_reason, such as "Execute on Down"), whether it succeeded (action_status 1) or failed (0), and what it returned (action_reason).

Also called: automation run, action log, log_report, it_automation log.

Note: The API reference lists the date query parameter (yyyy-mm-dd) as mandatory; s247cli always sends it (default today). The investigate report calls the endpoint without it.

Certification: draft.

### Availability report (`availability_report`)

Up, down, maintenance and unmanaged time of one monitor over a report window, with counts, MTTR and MTBF; optionally broken down per location.

Also called: uptime, uptime report, SLA report, availability summary.

Certification: draft.

### AWS external ID (`aws_external_id`)

The external ID Site24x7 asks for when an AWS account is connected with a cross-account role. The GET that returns it generates a new one, so s247cli api refuses it.

Also called: external id, aws external id.

Certification: draft.

### AWS management action (`aws_management_action`)

A start, stop, reboot or similar action that Site24x7 sends to an AWS resource (EC2, RDS, Lightsail and others) through its monitor.

Also called: aws actions, ec2 start stop.

Certification: draft.

### Azure inventory (`azure_inventory`)

Inventory details of Azure resources discovered by an Azure monitor, by monitor type and optionally by monitor ID.

Also called: azure, inventory details.

Certification: draft.

### Basic availability (`basic_availability`)

Availability and downtime percentages and durations by monitor, group, type, tag or for all monitors, from /availability. s247cli reads the availability summary report instead, because this endpoint was seen to report an open outage as up time when the window ends before now.

Also called: basic availability report.

Not the same as availability_report: The availability summary report is what reports availability reads; it counts an open outage correctly.

Certification: draft.

### Bottom N report (`bottom_n_report`)

The N monitors of a type with the lowest value of an attribute for a period, optionally within a group.

Also called: bottom n.

Certification: draft.

### Bulk action (`bulk_action`)

One change applied to many monitors at once (profiles, poll interval, alerting and so on), with a status of how many succeeded or failed.

Also called: bulk actions, bulk update.

Certification: draft.

### Business hours (`business_hours`)

Days and times that count as business hours. Reports, SLAs and notification profiles can be limited to them through business_hours_id.

Also called: business hour, business_hours_id.

Certification: draft.

### Business unit (`business_unit`)

A sub-account of a Business Units (BU) account, with its own monitors and license share. The BU endpoints need the Site24x7.Bu scopes.

Also called: business units, bu.

Not the same as msp_customer: An MSP customer is a separate customer account; a business unit is part of one organisation.

Certification: draft.

### Busy hours report (`busy_hours_report`)

Response time or other attributes of a monitor grouped by hour of day or day of week (segment_type), to show when it is busiest.

Also called: busy hours.

Certification: draft.

### Check frequency (`check_frequency`)

How often the monitor polls, in minutes, as a string ("5"). s247cli prints it as check_frequency_min.

Also called: polling interval, poll frequency, interval.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### s247cli output envelope (`cli_envelope`)

s247cli prints {"data":...,"meta":{"count","truncated"}} on stdout (meta only for lists) and {"error":{"code","message","hint"}} on stderr. Lists default to --limit 100; --full returns the raw API records.

Also called: output contract, json output, meta, truncated.

Certification: draft.

### Collection time (`collection_time`)

When a poll ran (collection_time; the docs spell it collectiontime).

Also called: collectiontime, poll time, time.

Flags: docs_vs_live (the docs and the live API disagree).

Certification: draft.

### Threshold comparison operator (`comparison_operator`)

How a threshold profile compares a polled value with its limit (comparison_operator). The codes are listed in the API reference under Threshold Condition Constants.

Also called: comparison_operator, operator.

Note: Documented codes: 1 >, 2 <, 3 >=, 4 <=, 5 =, 6 not equal. An earlier version of this entry inferred 1 to 3 from 72 live profiles; the documented table agrees and adds 4 to 6.

Note: Text attributes use a different table (Text Threshold Condition Constants: equals, contains, ...) that s247cli does not decode.

Certification: draft.

### Configuration rule (`configuration_rule`)

A rule that applies settings (profiles, groups, tags) to monitors that match its criteria, when they are added or when the rule is run.

Also called: configuration rules, rules.

Certification: draft.

### Credential profile (`credential_profile`)

Stored credentials that monitors use to log in to a target. The list endpoint returns names and types, not passwords.

Also called: credential profiles, credentials.

Certification: draft.

### Current status (`current_status`)

A snapshot of every monitor's latest status, grouped by monitor group, with the primary attribute value, down reason, how long the status has lasted, and per-location results.

Also called: live status, dashboard status, status now.

Certification: draft.

### Custom report (`custom_report`)

A report defined by the user (monitors, attributes, period), including the global benchmark report. The API only creates, changes and deletes them; it has no documented read.

Also called: custom reports, global benchmark report.

Certification: draft.

### Dashboard selection type (`dashboard_selection`)

Which monitors a dashboard shows: 0 all monitors, 1 monitor groups, 2 chosen monitors. With 0, the live response had no monitors, monitor_groups or subgroup_monitors keys.

Also called: selection_type.

Note: The values come from the docs' Update section; the Create section omits them.

Certification: draft.

### Data center (`data_center`)

The Site24x7/Zoho region that holds an account. It fixes both the Zoho Accounts (OAuth) host and the Site24x7 API host. A token from one data center does not work against another.

Also called: DC, region, dc code.

Note: s247cli accepts "com" as an alias for "us".

Note: The Site24x7 page lists the AE/SA API console hosts without the zoho. part; s247cli assumes a typo and uses api-console.zoho.ae and .sa.

Certification: draft.

### Site24x7 date format (`date_format`)

Timestamps in requests and responses use yyyy-MM-dd'T'HH:mm:ssZ, for example 2026-12-08T19:27:50+0530, in the account's time zone offset. Responses also carry formatted_* variants meant for display.

Also called: timestamp format, date time format.

Certification: draft.

### Dependency (`dependency`)

A monitor this one depends on (dependency_resource_ids). While it is down, alerts of this monitor are suppressed. A group can have its own dependency, which covers every monitor in the group.

Also called: dependency_resource_ids, upstream, parent monitor, dependent monitor, downstream.

Not the same as peer: A dependency is configured in Site24x7; a peer only shares a group with the target.

Note: Upstream is what the monitor depends on; downstream is the monitors that depend on it, found by inverting dependency_resource_ids over the monitor list.

Note: Site24x7 has a dependency tree view in the console, but no API for it. The report builds its own from configured dependencies and group membership.

Certification: draft.

### Device key (`device_key`)

A secret key of the account that agents (server, APM, poller) use to register with Site24x7. The API reference documents a GET that returns it; s247cli api refuses that path and never prints it.

Also called: device_key.

Certification: draft.

### Down count (`down_count`)

Number of times the monitor went down in the window (down_count). MTTR and MTBF divide by it.

Also called: outage count, number of outages, downs.

Certification: draft.

### Down reason (`down_reason`)

Site24x7's text explaining the current non-up status, e.g. a DNS or BGP error. s247cli prints it as "reason".

Also called: reason, error message, failure reason.

Certification: draft.

### Downtime (`downtime`)

Time in the window during which the monitor was down (downtime_duration). Trouble and critical time are not downtime.

Also called: down time, outage time, downtime_duration.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Duration text (`duration_text`)

Site24x7 reports durations as text such as "3 days 0 Hrs 0 Mins", "21 Hrs 53 Mins" or "0 Mins 23 Secs". Values over a minute are given to the minute (seconds dropped), so sums of durations can be a few minutes short of the window.

Also called: duration, Hrs Mins.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Email template (`email_template`)

A custom email layout for alert emails, created and read through the Email Templates endpoints.

Also called: email templates.

Not the same as notification_template: Notification templates are a console feature with no API; email templates have one.

Certification: draft.

### VMware ESX/ESXi server metrics (`esx_server_metrics`)

Metric details of one VMware ESX or ESXi server monitor, read by its server ID.

Also called: esx server details, esxi metrics, vmware host metrics.

Certification: draft.

### Forecast report (`forecast_report`)

A projection of a resource attribute (such as disk or memory use) of a monitor or monitor type, by day or by percentage.

Also called: forecast.

Not the same as capacity_planning: Capacity planning is a console view; the forecast report projects single attributes through the API.

Certification: draft.

### SSL and domain expiry report (`fqdn_report`)

The FQDN report: SSL certificate and domain expiry dates of the monitored domains.

Also called: fqdn report, ssl and domain expiry, domain expiry.

Certification: draft.

### Global parameter (`global_parameter`)

A named value (static or computed by a function) that monitors can reference, for example in REST API requests.

Also called: global parameters.

Certification: draft.

### Granularity (`granularity`)

The aggregation step of a performance report (unit_of_time): raw, hourly, daily, weekly or monthly. Site24x7 allows only some granularities per period and rejects the rest. The response names it in info.metric_aggregation_name.

Also called: unit_of_time, aggregation, resolution.

Certification: draft.

### Group status (`group_status`)

A status value for a whole monitor group, using the monitor status constants. How Site24x7 derives it from member statuses (see health_threshold_count) is not documented here.

Also called: group health.

Note: GET /monitor_group_view/{id} returns the whole tree with each group's and monitor's status in one call (s247cli monitors groups view).

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Group uptime (`group_uptime`)

The availability of a monitor group in the web UI's group reports: the plain average of its monitors' availability percentages (sum divided by the number of monitors), not weighted by monitored time.

Not the same as availability_report: A monitor's availability is up time over its monitored time; a group's is the average of those percentages, so a monitor monitored for 1 hour counts as much as one monitored all window.

Note: s247cli has no group availability command; this is for reading UI reports.

Flags: not_recorded (no recorded real response shows it).

Certification: draft.

### Group health threshold (`health_threshold_count`)

A per-group number that appears to set how many member monitors must fail before the group's status changes. Meaning not yet sourced from the docs.

Also called: health_threshold_count.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Health trend report (`health_trend_report`)

Counts of downs, alarms and similar events per monitor, group, type or for all monitors, to show how health changes over time.

Also called: trend report, health trend.

Certification: draft.

### Gap (`investigate_gap`)

Two different things the report calls gaps. An API gap (the "gaps" list) is a question the public API cannot answer, with what the report does instead and the console path to check by hand. An alerting gap (section alerting, "gaps") is a rule hit: a setting that could stop alerts from reaching anyone, with a severity of high, medium, low or info.

Also called: gaps, api gap, alerting gap, finding.

Not the same as possible_missed_alert: A missed alert is about one outage; an alerting gap is about the setup.

Note: Alerting gap rules include no_threshold_profile, no_notification_profile, notification_delay, no_escalation, missing_integration, empty_user_group, no_recipients, muted and dependency_suppression.

Certification: draft.

### Investigate report (`investigate_report`)

The output of "s247cli investigate <monitor>": six sections about one monitor, a conclusion, recommendations and the gaps the public API cannot answer. Read-only; it never changes Site24x7.

Also called: incident report, investigation.

Note: Sections, in order: dependencies, history, alerting, activity, maintenance, automation.

Certification: draft.

### Report section (`investigate_section`)

One of the six parts of the report, picked with --sections: deps (what this monitor depends on and what depends on it), history (outages and patterns), alerting (who is told and why alerts may not have come), activity (recent changes), maintenance (windows that hide or stop alerts) and automation (IT automations that could react).

Also called: section, sections, --sections.

Certification: draft.

### IT automation (`it_automation`)

An action Site24x7 runs when a mapped monitor changes state, such as calling a URL (Invoke URL, action_type 1), running a server script or restarting a service. A monitor lists its automations in action_ids, each with an alert_type (0 down, 1 up, 2 trouble, -1 any status change, 20 attribute change).

Also called: automation, action, action_id, action_ids.

Note: s247cli creates and updates only Invoke URL automations, without URL credentials.

Note: Mapping an automation uses Update Monitor (version 2.1, Site24x7.Admin.Update), which takes the monitor's full body. Disabled: not enabled until live-tested on a test monitor; map it in the Site24x7 console.

Certification: draft.

### IT automation parameters (`it_automation_parameters`)

The request-body reference of an IT automation, one table per action type (URL, email, script, AWS, server commands and so on). It has no endpoints of its own.

Also called: automation parameters.

Certification: draft.

### Last polled time (`last_polled`)

When the monitor (or one location) last ran its check, in the Site24x7 date format.

Also called: last_polled_time, last check, last poll.

Certification: draft.

### Monitoring location (`location`)

A Site24x7 probe location (city/country) that polls monitors. Identified by location_id; names come from GET /location_template. In performance reports, location "0" is the aggregate over all locations (s247cli prints it as "all").

Also called: probe location, poll location, vantage point, location_id.

Certification: draft.

### Location profile (`location_profile`)

A named set of locations assigned to a monitor (location_profile_id). Reports list the profile with its locations under location_profiles.

Also called: location_profile_id.

Certification: draft.

### Log profile (`log_profile`)

An AppLogs profile: which files of which log type the agents collect, and from which monitors.

Also called: log profiles, applog profile.

Certification: draft.

### Log type (`log_type`)

The kind of AppLogs data, e.g. "Infrastructure Events", used in queries as logtype="...". An unknown log type returns an API error.

Also called: logtype, _zlf__zl_logtype.

Note: _zlf__zl_logtype came back as s247oneindex live, not the query's log type name.

Flags: undocumented (not in the official Site24x7 docs).

Certification: draft.

### Maintenance mode (`maintenance_mode`)

Whether an availability report counts scheduled maintenance as its own share ("separate", the default) or as up time ("up"). s247cli reports availability works out "up" from the durations with --maintenance-as-up (no API option is sent) and shows the mode in summary.maintenance_mode.

Also called: maintenance_required, maintenance-as-up, maintenance as up, maintenance time for uptime calculation.

Not the same as unmanaged_pct: Maintenance is planned downtime and is part of monitored time in both modes; unmanaged (suspended) time is never part of it.

Note: The API has maintenance_required only on the basic availability endpoints, which s247cli does not use; with the summary endpoint s247cli adds maintenance_duration to up time itself.

Note: In "up" mode s247cli computes availability as (up + maintenance) / monitored time from the durations, so the result is the same whether or not the API already moved maintenance into up time. How the API changes its own fields is not recorded.

Flags: not_recorded (no recorded real response shows it).

Certification: draft.

### Maintenance time (`maintenance_time`)

Time the monitor spent in a scheduled maintenance window (maintenance_duration). It is part of monitored time.

Also called: maintenance, maintenance_duration, scheduled maintenance.

Certification: draft.

### Milestone marker (`milestone_marker`)

A marker at a point in time on a monitor (a release, a change) shown on its graphs.

Also called: milestone, markers.

Certification: draft.

### Monitor (`monitor`)

One configured check that Site24x7 runs on a schedule against a target (a website, DNS server, host, certificate, BGP prefix, ...) from one or more locations. Status, reports, outages and poll logs are all per monitor.

Also called: check, probe, resource, monitored resource.

Not the same as monitor_group: A group is a named set of monitors; it has its own status but is not polled.

Not the same as monitor_state: State is the configuration switch (active/suspended); status is the last poll's result.

Note: Reports call the monitor a resource: info.resource_id / resource_name, resource_type_name "Monitor".

Certification: draft.

### Monitor group (`monitor_group`)

A named set of monitors, used to organise them, to scope dashboards and status views, and to compute a group status. A monitor can be in several groups.

Also called: group, monitor groups, group_id.

Not the same as monitor: Groups are not polled and have no reports of their own in s247cli.

Not the same as user_group: User groups are people who get alerts, not monitors.

Note: Pitfall: a monitor can belong to several groups, so summing monitor_count over groups double-counts it. Recorded: three groups with counts 23, 64 and 3 add up to 90, but they hold 88 distinct monitors. Count distinct monitor IDs (monitors groups get, or monitors list) for a total.

Certification: draft.

### Monitor ID (`monitor_id`)

Numeric ID of a monitor, sent and returned as a string of digits. Same value as resource_id in reports and monitor_id in status, outage and log data. s247cli accepts only digits.

Also called: resource_id, monitor id.

Certification: draft.

### Monitor display name (`monitor_name`)

The monitor's display name. It is "display_name" in configuration and outage data, "name" in current status, and "resource_name" in reports. Names are not unique; use the ID to identify a monitor.

Also called: display_name, name, resource_name.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Monitor note (`monitor_note`)

A free-text note kept on a monitor, read, set and cleared with the Note endpoints.

Also called: note, notes.

Certification: draft.

### Monitor parameters (`monitor_parameters`)

The request-body fields for creating or updating a monitor, one table per monitor type (website, REST API, DNS, server and so on). Retrieve Monitor reads the same fields back.

Also called: monitor parameters, monitor form fields.

Certification: draft.

### Monitor state (`monitor_state`)

Whether a monitor is switched on. 0 active, 5 suspended. Suspended monitors are not polled; their time counts as unmanaged in reports.

Also called: state, active, suspended, enabled.

Not the same as monitor_status: Status 5 also means suspended, but status is the current-status value, and it has more values (up, down, ...).

Certification: draft.

### Monitor status (`monitor_status`)

The result of a monitor's latest poll, as a number: 0 down, 1 up, 2 trouble, 3 critical, 5 suspended, 7 maintenance, 9 discovery, 10 configuration error. Location results are combined into one monitor status.

Also called: status, health, state of monitor, up, down, trouble, critical.

Not the same as monitor_state: State is configuration (0 active / 5 suspended); status is the live result.

Not the same as outage_type: Outage types reuse 0/2/3/7 for down/trouble/critical/maintenance, but describe a past event, not the current status.

Note: s247cli status shows down, trouble, critical and configuration_error by default ("problem statuses"); --all shows every monitor.

Note: How location results are combined into the monitor status is not documented here.

Note: Codes 4, 6 and 8 are not defined in the API reference (Getting Started, Status Constants, and the GET /monitors/status/count response). Suspended is 5 and maintenance is 7, as in the status constants table; 4 is not suspended.

Certification: draft.

### Monitor target (`monitor_target`)

What the monitor checks. Each type stores it in its own field: website, url, host_name, hostname, domain_name, dns_host, ip_address, endpoint, server or prefix. s247cli prints the first of these that is set as "target".

Also called: target, url, host, domain.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Monitor type (`monitor_type`)

The kind of check a monitor performs, as an upper-case code such as URL (website), DNS, SSL_CERT or BGP. It is "type" in configuration and "monitor_type" in status and reports. The type decides which fields a monitor has and which performance metrics it reports.

Also called: type, monitor kind, check type.

Certification: draft.

### Monitored time (`monitored_time`)

The time in the window that Site24x7 counted for a monitor: up + down + maintenance. It leaves out unmanaged (suspended) time and time the monitor did not exist or was not polled. All availability percentages are shares of monitored time, not of the window.

Also called: monitored, counted time, measured time.

Not the same as report_window: A 24h window can have 3h of monitored time; 100% then means 3h up.

Not the same as unmanaged_time: Unmanaged time is outside monitored time.

Note: Recorded: a monitor created inside a 24h window had availability_duration 3h8m, unmanaged 0 and 100%: time before creation is neither monitored nor unmanaged.

Note: s247cli prints it as summary.monitored and adds summary.note when it is more than 5 minutes shorter than the window.

Certification: draft.

### MSP customer account (`msp_customer`)

A customer account managed by an MSP account, identified by its user_id and its zaaid (account ID), with a name. The zaaid is what the customerZaaid request header takes to act on that account.

Also called: msp customer, customer account, zaaid, customer_name, managed customer.

Note: The msp commands need the scope Site24x7.Msp.Read, which is not in the default login: add it with auth login --scopes. Accounts that are not MSP accounts get an authorization error.

Note: GET /short/msp/customers lists no scope in the API reference; Site24x7.Msp.Read is assumed and unverified.

Note: Calls on behalf of one customer (the customerZaaid header) are not supported: the API client sends no custom headers.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### MSP third-party integration (`msp_integration`)

A third-party integration (webhook, PagerDuty, Slack, ServiceNow and others) defined at MSP level. Its settings hold service keys and tokens, so s247cli api refuses msp/integration.

Also called: msp integrations.

Certification: draft.

### MSP monitor status (`msp_monitor_status`)

The status of one monitor in a customer account, with the time it was last polled and the reason it is down or in trouble, as seen from the MSP account.

Also called: global monitor status, customer wise monitor status.

Certification: draft.

### MSP profile (`msp_profile`)

A location, threshold or notification profile, or an email template, that an MSP defines once at MSP level for its customer accounts.

Also called: msp location profile, msp threshold profile, msp notification profile, msp email template.

Certification: draft.

### MSP monitor counts (`msp_status_count`)

The number of monitors in each status (up, down, trouble, critical, maintenance, suspended, discovery, configuration error) and in total for one customer account. The report is paged with from and limit and uses API version 2.1.

Also called: customer wise monitor count, monitor count based on status.

Certification: draft.

### MSP customer subscription (`msp_subscription`)

The plan, monitor and add-on limits and usage of each customer account of an MSP.

Also called: customer subscriptions.

Not the same as subscription: subscription is the account the token belongs to; this lists every customer account of an MSP.

Certification: draft.

### Network timeout (`network_timeout`)

A connection to the Site24x7 API that times out. s247cli reports error code network_timeout with exit 5 (retry later).

Also called: timeout, WSAETIMEDOUT.

Certification: draft.

### Notification profile (`notification_profile`)

Settings that decide how and when alerts are sent for a monitor (notification_profile_id).

Also called: notification_profile_id, alert settings.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### OAuth client (`oauth_client`)

A client registered in the Zoho API Console. s247cli uses a Mobile-based client with PKCE and no secret for browser login. A Non-browser client (with a secret) is needed for the device flow.

Also called: client id, Zoho API console client, self client.

Not the same as access_token: The client identifies the app; the token is a user's grant to it.

Note: A Non-browser client used in the browser flow fails with "Invalid Redirect Uri".

Note: The client ID comes from S247_CLIENT_ID, --client-id or config.toml. It is never committed.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Login flow (`oauth_flow`)

How s247cli gets a token. "browser": authorization code with PKCE (S256) and a loopback redirect to http://127.0.0.1:8765/callback. "device": the OAuth device flow for machines without a browser. "env": an access token given in S247_ACCESS_TOKEN, used as-is with no refresh.

Also called: auth flow, login, PKCE, device flow, loopback.

Note: The device flow is implemented but not verified live (needs a Non-browser client).

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### OAuth provider (`oauth_provider`)

An OAuth 2.0 provider configured so that REST API monitors can fetch tokens (client credentials or password grant). Its settings include client secrets, so s247cli api refuses oauth2_providers.

Also called: oauth providers, oauth2 provider.

Not the same as oauth_client: oauth_client is the Zoho client s247cli logs in with; an OAuth provider is used by monitors.

Certification: draft.

### OAuth scope (`oauth_scope`)

A permission requested at login. s247cli asks for four read scopes only. Each command's scope is listed by "s247cli schema".

Also called: scope, permission.

Certification: draft.

### On-call schedule (`on_call_schedule`)

A named schedule that says which user groups are alerted in which shift, with a timezone, an optional rotation and days excluded from it.

Also called: on call, on-call, on_call_schedule_id, rota.

Certification: draft.

### On-call shift (`on_call_shift`)

One shift of an on-call schedule: a name, a start time of day, a duration in hours and the user groups alerted during it.

Also called: shift, shifts.

Note: The API reference does not state the unit of duration; the examples read as hours.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### On-premise poller (`on_premise_poller`)

A Site24x7 poller installed in a private network to monitor resources the cloud locations cannot reach. The API only configures a standby (failover) poller.

Also called: poller, on-prem poller, standby poller.

Certification: draft.

### On-premise poller group (`on_premise_poller_group`)

A set of on-premise pollers that share monitors, with primary and standby pollers. The API creates groups, changes members and redistributes monitors; it has no read.

Also called: poller group.

Certification: draft.

### Open outage (`open_outage`)

An outage still in progress. The outage report has no field for it; s247cli investigate treats an outage as open when the monitor is not up now and the outage has no end or ends within 15 minutes of now.

Also called: ongoing outage, current outage, outage in progress.

Not the same as outage: Any outage in the window; an open one has not ended yet.

Note: Live, an outage in progress came back with end_time equal to the request's end_date, not empty.

Note: Only while an outage is open does investigate count the locations that report the monitor down.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Operations dashboard (`operations_dashboard`)

A saved dashboard view of monitor status, scoped to all monitors, some monitor groups, or some monitors (selection_type). There is no endpoint for its widgets.

Also called: dashboard, dashboard view, dashboard_viewid, NOC view.

Note: permalink and embed_code are public share links: anyone with them can view the dashboard. s247cli's compact output drops them; --full keeps them.

Note: A missing ID returns HTTP 404 "Resource not found." (exit 4).

Certification: draft.

### Outage (`outage`)

A period in which one monitor was down, in trouble, critical or in maintenance, with start, end, duration and reason. Returned per monitor by GET /reports/outage/{id}.

Also called: incident, downtime event, outage_id, event.

Not the same as alarm: Alarms (GET /reports/alarm) are down, trouble and critical events across all monitors or one; outages are one monitor's events and include maintenance.

Not the same as downtime: Downtime is the total down time in a window; an outage is one event, and not every outage is a down event.

Note: For an outage still in progress, end is the end of the window (s247cli).

Note: Without a window flag, s247cli reports outages uses the last 7 days up to now, so an outage in progress today is included; --period 7d would leave today out.

Certification: draft.

### Outage comment (`outage_comment`)

The latest comment a user added to the outage (latest_comment). "-" means none; s247cli prints nothing then.

Also called: latest_comment, comment, note.

Certification: draft.

### Outage reason (`outage_reason`)

Site24x7's text for why the event happened, e.g. a BGP route error.

Also called: reason, cause.

Certification: draft.

### Outage type (`outage_type`)

What kind of event an outage or alarm is: 0 down, 2 trouble, 3 critical, 7 maintenance (same numbers as the monitor status constants).

Also called: type, event type.

Certification: draft.

### Peer (`peer`)

Another monitor in a group that the target belongs to. Peers are given as counts by monitor type; the list of peers is only in JSON with --full.

Also called: peers, group peer, same group.

Not the same as relevant_peer: A relevant peer is a related monitor that explains something about the incident; a peer only shares a group.

Not the same as dependency: A dependency is configured; a peer is only the same group.

Certification: draft.

### Performance metric (`performance_metric`)

One measured quantity in a performance report, keyed by an upper-case key (RESPONSETIME, ...), with a title and unit. Which keys exist depends on the monitor type.

Also called: metric, RESPONSETIME, response time, table_data.

Certification: draft.

### Performance report (`performance_report`)

Per-metric aggregates (average, min, max, 95th percentile) and optional time series for one monitor over a window, per location and for all locations together (location "0").

Also called: response time report, performance.

Certification: draft.

### Poll (`poll`)

One check of a monitor from one location at one time, with its result (up or down), response time, reason and per-type measurements. GET /reports/log_reports/{id} returns polls; only the last 30 days are kept.

Also called: poll log, check result, log report, collection.

Not the same as applog: AppLogs are ingested log lines (events, application logs), not monitor polls.

Not the same as outage: An outage spans many polls; one failed poll is not necessarily an outage.

Note: A date before the monitor existed gives "Invalid data."

Note: The response's "report" is an object for a single poll and an array otherwise.

Certification: draft.

### Poll availability (`poll_availability`)

The result of one poll as a string, "1" up and "0" down.

Also called: availability, up, down.

Not the same as availability_pct: The report metric is a percentage over monitored time; this is one poll's 0/1 result.

Certification: draft.

### Poll group (s247cli) (`poll_group`)

s247cli's default view of poll logs: one row per poll time across every location that polled then. status is up, down (every location down) or partial; down_at names the failing locations when partial; response_ms is the mean over locations that reported one. --by-location gives the raw per-location rows.

Also called: partial, down_at, grouped polls.

Certification: draft.

### Poll now (`poll_now`)

An on-demand check of a monitor outside its check frequency, and the status of that check. Starting one is a side effect, so s247cli api refuses GET /monitor/poll_now; GET /monitor/status_poll_now only reads its result.

Also called: poll monitor, polling status, check now.

Not the same as poll: A poll is any check; poll now is one started by hand.

Certification: draft.

### Poll response time (`poll_response_time`)

The response time of one poll in milliseconds, as a string. Other timing fields (dns_time, ssl_time, fb_time, con_time) break it down by phase.

Also called: response_time, response_ms, latency.

Certification: draft.

### Possible missed alert (`possible_missed_alert`)

An outage for which no notification may have been sent, inferred from the alarms and the notification setup (mute, maintenance, dependency suppression, notification delay). Alert logs would show it, but they have no API.

Also called: missed alert, possible_missed_alerts.

Note: Check Admin > Operations > Alert Logs to confirm.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Primary attribute (`primary_attribute`)

The main measurement a monitor type reports in current status (for a website, response time): attribute_key, attribute_label, attribute_value and unit. s247cli prints value with its unit.

Also called: attribute, attribute_value, value, metric value.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Probable cause (`probable_cause`)

A cause the report proposes for an incident, with a confidence of likely or possible and the evidence for it. Always inferred: s247cli applies rules to outage reasons, related outages and locations. It is not a Site24x7 root cause analysis.

Also called: probable causes, conclusion, root cause guess.

Not the same as rca: An RCA is a report Site24x7 attaches to an outage; a probable cause is s247cli's own guess from the data.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Root cause analysis (`rca`)

An RCA report Site24x7 can attach to an outage (rca, image_file). The compact output drops RCA file paths and screenshot URLs.

Also called: RCA, root cause, image_file.

Flags: not_recorded (no recorded real response shows it).

Certification: draft.

### Recommendation (`recommendation`)

A suggested change from the report (action, object, why, how). Text only in v1: s247cli investigate does not change Site24x7. Actions are create, modify, delete or reuse, on an object such as a maintenance window or an IT automation.

Also called: recommendations, suggested fix.

Note: The table of recommended automations is a starting table in code and is marked in each recommendation as needing review.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Refresh token (`refresh_token`)

Long-lived token used to get new access tokens. "auth logout" revokes it with POST /oauth/v2/revoke/token on the Accounts host, using a Basic header of base64("<client_id>:").

Also called: offline token.

Note: /oauth/v2/token/revoke, as written in the Site24x7 docs, is not a real endpoint (returns an HTML error page).

Flags: docs_vs_live (the docs and the live API disagree).

Certification: draft.

### Relevant peer (`relevant_peer`)

A related monitor worth looking at first: an upstream or downstream dependency, or a monitor of the same host or domain (DNS, SSL certificate, domain expiry). Each has a one-line reason why it matters.

Also called: relevant, relevant monitors, same_host.

Note: Whether a same-host monitor matters is a rule in s247cli (by monitor type), not something Site24x7 states.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Report period (`report_period`)

The time window a report covers, sent as period=<constant>. Period 50 is a custom window that needs start_date and end_date.

Also called: period, window, time range, timeframe.

Not the same as monitored_time: The period is the requested window; monitored time is the part of it Site24x7 counted. Percentages use monitored time.

Note: An invalid period gives "Invalid value passed for period".

Note: The report's info.start_time/end_time give the window Site24x7 actually used.

Certification: draft.

### Report window (`report_window`)

The start and end time Site24x7 actually used for a report (info.start_time, info.end_time), with the period's name (info.period_name). It can differ from what the period name suggests.

Also called: window, report period, from, to, start_time, end_time.

Not the same as monitored_time: The window is the requested span; monitored time is the part Site24x7 counted.

Note: Period 2 (7d) is named "Last 7 days (till yesterday)": it runs from midnight 7 days ago to today's midnight, so today is left out (recorded).

Note: Report data may stop at info.generated_time if that is before end_time.

Certification: draft.

### Resource check parameters (`resource_check_parameters`)

The request-body reference of the checks a resource check profile can hold. It has no endpoints of its own.

Also called: resource check parameters.

Certification: draft.

### Resource check profile (`resource_check_profile`)

A profile of resource checks (files, directories, processes, services and so on) applied to server monitors. The API reads one by ID; it has no list.

Also called: resource profile, resource checks.

Certification: draft.

### RUM application (`rum_application`)

A web or mobile application (type web, android, ios...) monitored by Real User Monitoring through a script or SDK. It reports unique users, sessions, errors, load time parts and how many users were satisfied, tolerating or frustrated against its Apdex threshold.

Also called: rum, real user monitoring, rum app, real user monitor.

Not the same as apm_application: An APM application is measured on the server by an agent; a RUM application is measured in the user's browser or device.

Note: The API sends counts and times as strings, and the application key, license key and rum_config are secrets: s247cli converts the numbers, never prints the keys and redacts them in --full.

Note: total_response_time has no documented unit; in the examples it equals frontend, backend and network time added up, so it reads as an average in milliseconds.

Note: In the apps list, page_views and the limits belong to the account, not to each application.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### RUM filterable performance (`rum_filterable_performance`)

Performance of a RUM application for one metric type, optionally filtered by one or two dimensions (browser, device, country, connection).

Also called: rum performance list.

Certification: draft.

### RUM graph data (`rum_graph`)

Time series of a RUM application: response time split-up, throughput and the development summary.

Also called: rum graph.

Certification: draft.

### RUM JavaScript error (`rum_js_error`)

JavaScript errors seen by RUM in real browsers, as a summary and a list.

Also called: js errors, javascript errors.

Certification: draft.

### RUM application metrics (`rum_metrics`)

Geography, transaction, browser and device break-ups of a RUM application for a time window.

Also called: rum geographic, rum browser, rum device.

Certification: draft.

### RUM resource (`rum_resource`)

Performance of the resources (scripts, images, styles) a RUM application loads, overall and per domain.

Also called: rum resources.

Certification: draft.

### RUM top report (`rum_top_report`)

The top 10 or top N countries, regions or internet service providers of a RUM application by an attribute.

Also called: rum top 10, rum top n, isp report.

Certification: draft.

### RUM transaction (`rum_transaction`)

One page or transaction of a RUM application as measured in real browsers, read by its name.

Also called: rum transaction details, individual transaction.

Certification: draft.

### RUM transaction graph (`rum_transaction_graph`)

Time series of one RUM transaction: response time split-up, throughput and response time.

Also called: rum transaction graphs.

Certification: draft.

### Scheduled maintenance (`scheduled_maintenance`)

A window, once or recurring, in which Site24x7 treats the selected monitors, monitor groups or tags as under maintenance: alerts are suppressed and the time counts as maintenance, not downtime. With perform_monitoring false no data is collected during the window.

Also called: maintenance, maintenance window, schedule maintenance, maintenance_id.

Not the same as maintenance_mode: maintenance_mode is a report duration (time a monitor spent in maintenance); a scheduled maintenance is the window that causes it.

Not the same as maintenance_time: maintenance_time is the measured time in maintenance inside a report window.

Note: maintenance_type: 1 daily, 2 weekly by time, 8 weekly by day, 3 once, 5 monthly by date, 6 monthly by day, 9 yearly. s247cli creates once, daily and weekly (8).

Note: selection_type: 1 monitor groups, 2 monitors, 3 tags. 0 (all monitors) is not supported by the API for maintenance and s247cli refuses it.

Note: Update Maintenance takes the full body: s247cli reads the window first and changes only the given fields.

Certification: draft.

### Scheduled report (`scheduled_report`)

A report Site24x7 generates and emails on a schedule (daily, weekly, monthly) to chosen users.

Also called: scheduled reports, report schedule.

Not the same as public_report: A public report is shared by link; a scheduled report is emailed.

Certification: draft.

### Security report (`security_report`)

Brand reputation, SSL/TLS grade, RBL (blocklist) and website defacement reports of website monitors.

Also called: brand reputation, rbl report, defacement report, ssl grade.

Certification: draft.

### SLA report (`sla_report`)

The result of one SLA for one monitor over a report window: the target (expected), what was achieved, and whether the target was met. There are availability, response time and composite SLAs. The SLA definitions (sla_id, targets, business hours) are set in Site24x7; the API reference has report endpoints only.

Also called: sla, sla reports, sla_reports, service level agreement report.

Not the same as availability_report: An availability report is a monitor's measured up and down time; an SLA report compares it with a target.

Not the same as slo: SLOs are a console feature with no API; SLA reports are read through /reports/sla_reports.

Note: The report period is mandatory; s247cli defaults it to 30d.

Note: Availability and composite rows have a result (targetname: Success, Poor...) and expected and achieved percentages; response time rows have overalltargets instead, with the share of time in each outcome.

Note: totaltime and totalmaintenancetime have no documented unit and are not returned in compact output.

Certification: draft.

### SLA setting (`sla_setting`)

An SLA definition: the availability and response time objectives for a set of monitors, which the SLA reports measure.

Also called: sla settings, sla definition.

Not the same as slo: An SLO is a console feature with no API; SLA settings have one.

Not the same as sla_report: The SLA report measures against an SLA setting.

Certification: draft.

### SLA executive summary (`sla_summary`)

The SLA results of one monitor group in one report: the report window, overall availability and response time SLA percentages, the best response time and, per monitor, its availability and response time SLA outcomes.

Also called: executive summary, executive_summary, sla summary.

Note: best_response_time is {time, colour}. s247cli returns the time as best_response_time_ms (read as milliseconds) and drops the four display colours.

Note: Without a configured SLA the live API sends only availability and response_time per monitor, and no summary percentages.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Status page announcement (`status_announcement`)

A message shown on a status page: a heading, a description, a start time, an expiry and whether it is pinned on top.

Also called: announcement, announcements, status announcement.

Note: expiry_time is a string in the docs example ("5") and its unit is not documented; s247cli passes it through.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Status count (`status_count`)

Number of monitors in each status (up, down, trouble, critical, maintenance, suspended, discovery, configuration_error) plus total.

Also called: counts, monitor counts, summary counts.

Certification: draft.

### Status duration (`status_duration`)

How long the monitor has been in its current status, as duration text. downtime_millis gives the same span in milliseconds for monitors that are down.

Also called: duration, since, downtime_millis.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Status page (`status_page`)

A public page that shows the status of selected monitors or monitor groups to customers (status_viewid), with an optional custom domain and announcements. It is a different object from an Operations dashboard.

Also called: status pages, status dashboard, status_viewid, status_dashboards, public status page.

Not the same as operations_dashboard: An Operations dashboard (dashboard_views) is an internal view; a status page (status_dashboards) is public and has announcements.

Note: permalink and embed_code are public share links and domain_verification.key proves domain ownership. s247cli's compact output drops them; --full keeps the links and redacts the key.

Note: monitor_groups is the string 0 when none, or a list of group IDs, depending on the record.

Note: Only GET /announcement/{status_viewid} (auth token) is supported; the public form GET /announcement?id= needs no login and is not used.

Certification: draft.

### Step summary report (`step_summary_report`)

Availability or response time of each step of a transaction monitor, by monitor (and location) or by group, for a report period.

Also called: step summary.

Certification: draft.

### Subgroup (`subgroup`)

A monitor group nested inside another. GET /monitor_groups returns subgroups only with subgroup_required=true (s247cli --subgroups).

Also called: nested group, child group, subgroup_required.

Flags: not_recorded (no recorded real response shows it).

Certification: draft.

### Subscription (`subscription`)

The plan of the account: monitor, add-on and alert credit limits and how much of each is used.

Also called: subscriptions, license, plan usage.

Certification: draft.

### Summary report (`summary_report`)

A per-monitor (or group, type or all monitors) summary of availability and performance attributes for a report period.

Also called: summary reports.

Certification: draft.

### Tag (`tag`)

A label attached to monitors, with a name, an optional value and a type (user defined or system generated for AWS). Tags group monitors across monitor groups and can scope maintenance windows and reports.

Also called: tags, tag_id, tag_name, tag_value, label.

Not the same as monitor_group: A group is a container with its own status; a tag is a label with no status of its own.

Note: The colour (tag_color) is not in compact output.

Certification: draft.

### Third-party integration (`third_party_integration`)

An alert integration with another service (webhook, PagerDuty, Slack, OpsGenie, ServiceNow, ConnectWise, EventBridge, Zendesk and others). GET /third_party_services lists them; the per-service GETs return keys and tokens and are refused by s247cli api.

Also called: integrations, third party services, webhook, pagerduty, slack.

Certification: draft.

### Threshold parameters (`threshold_parameters`)

The request-body reference of threshold attributes per monitor type, used when creating or updating threshold profiles. It has no endpoints of its own.

Also called: threshold attributes.

Certification: draft.

### Threshold profile (`threshold_profile`)

Rules that decide when a poll result counts as trouble or down, assigned to a monitor (threshold_profile_id). Reports show its down_condition.

Also called: threshold_profile_id, thresholds.

Certification: draft.

### Threshold rule (`threshold_rule`)

One limit inside a threshold profile: when an attribute's polled value is above, below or equal to a value for a number of polls (strategy), the monitor goes trouble, critical or down. Response time limits come as primary and secondary lists (for the primary and secondary location checks).

Also called: threshold, limit, comparison_operator, polls_check.

Not the same as threshold_profile: A profile is the named set of rules a monitor uses; a rule is one limit in it.

Note: s247cli flattens a profile by walking its top-level keys. Each attribute value is one of: a rule object with comparison_operator; a state limit without an operator ({severity, value}, or with strategy and polls_check; the value is a bool or number, for example notify when the site is down); a plain list of rule objects; an object with primary/secondary lists (response time style limits); or the older form with the limit under a trouble, critical or down key (the reference: trouble is supported until version 2.0), which becomes a rule of that severity.

Note: A rule without comparison_operator has an empty operator. The reference does not give state limits an operator, so none is invented. A rule with text_attribute true compares text, so its operator is read from the Text Threshold Condition Constants (1 equals, 3 contains...).

Note: An object like {notify: true} (HEALTHCHECK) is a setting, not a rule, and is skipped. Plain keys such as down_location_threshold are not rules. attribute_count is the number of attributes that have at least one rule.

Note: Checked 2026-12-10 against 72 live profiles (read-only): 35 profiles have rules, 118 rules in all (80 state limits, 33 list rules, 2 text rules, 3 older inline trouble rules). The other 37 profiles hold no limit attributes.

Certification: draft.

### Threshold severity (`threshold_severity`)

The status a monitor takes when a threshold rule is met: down (0), trouble (2) or critical (3).

Also called: severity.

Not the same as monitor_status: Severity is part of a rule; status is the monitor's current state.

Certification: draft.

### Time-based threshold profile (`time_based_threshold`)

A threshold profile (profile_type 3) whose thresholds change with the time of day or week. It is read and written through the same /threshold_profiles endpoints as other threshold profiles.

Also called: time based threshold, time-based threshold profile.

Certification: draft.

### Time zone (`timezone`)

The time zone a maintenance window's start and end times are read in (the timezone key). Without --tz the account's time zone applies.

Also called: time zone, tz, timezone.

Note: s247cli checks --tz before any request: an abbreviation (IST, UTC, GMT, PST, PDT, EST, EDT, CST, CDT, MST, MDT, CET, CEST, EET, BST, JST, KST, SGT, HKT, AEST, AEDT and a few more) is mapped to one IANA name (IST to Asia/Kolkata, PST and PDT to America/Los_Angeles, EST and EDT to America/New_York); anything else must be an IANA name, matched ignoring case.

Note: Abbreviations are ambiguous: IST is also Irish and Israel time, CST also China and Cuba time, BST also Bangladesh time. s247cli picks the most common reading; pass an IANA name to be exact.

Note: The API reference gives no list of accepted time zones. The list s247cli checks against is the IANA database, which is not verified against the API. Examples in the reference use Asia/Calcutta, Asia/Kolkata, Etc/GMT+12, US/Samoa and Pacific/Tahiti.

Note: An unknown value exits 2 with code bad_timezone and a hint listing close names.

Certification: draft.

### Top N availability report (`top_n_availability_report`)

The N monitors with the best availability for a period, for all monitors, a type or a group.

Also called: top n availability.

Certification: draft.

### Top N report (`top_n_report`)

The N monitors of a type with the highest value of an attribute (response time by default) for a period, optionally within a group.

Also called: top n.

Certification: draft.

### Transaction step (`transaction_step`)

One step of a REST API transaction or web transaction (browser) monitor: a request or a page in the sequence the monitor replays. The steps of a monitor are read with GET /monitors/steps/{monitor_id}.

Also called: steps, monitor steps, transaction steps.

Certification: draft.

### Unmanaged time (`unmanaged_time`)

Time the monitor was suspended (unmanaged_duration). It is not part of monitored time and does not lower availability.

Also called: unmanaged, suspended time, unmanaged_duration.

Note: The API docs sample has a location with 91 days unmanaged and still 93.36% available.

Certification: draft.

### Uptime button (`uptime_button`)

An embeddable badge that shows the uptime of a monitor on a website. Its embed code is a share link; s247cli does not print share links.

Also called: uptime buttons, uptime badge.

Certification: draft.

### User (`user`)

A person with a login to the Site24x7 account, with a role, user group memberships and the alert mediums they are notified by.

Also called: users, user_id, account user, contact.

Not the same as user_group: A user group is a set of users that alerts and on-call shifts address; a user is one person.

Note: Email addresses and phone numbers are personal data. s247cli users prints neither by default; --email adds the address and the mobile number is never printed. --full redacts mobile numbers.

Note: GET /users needs Site24x7.Account.Read, not Admin.Read.

Certification: draft.

### User group (`user_group`)

A group of users who receive a monitor's alerts (user_group_ids).

Also called: user_group_ids, alert contacts.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### User role (`user_role`)

The access level of a user (user_role): no access, super administrator, administrator, operator, billing contact, spokesperson, hosting provider or read only. StatusIQ and CloudSpend roles are separate fields.

Also called: user_role, role, access level.

Certification: draft.

### Web token (`web_token`)

A token definition (JWT or similar) that REST API monitors fetch and send. It holds credentials, so s247cli api refuses jwt.

Also called: jwt, web tokens.

Certification: draft.

## Console-only features (no API)

These exist in the Site24x7 web console but the API has no section for them, so s247cli cannot read them.

### Account settings (`account_settings`)

The My Account page (profile, time zone, preferences). No read API in /help/api.

Also called: my account.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### ADDM flow map (`addm_flow_map`)

The application discovery and dependency map. No API.

Also called: addm, flow map.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Advanced analytics (`advanced_analytics`)

Zoho Analytics reports on Site24x7 data. No API.

Also called: zoho analytics.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### AI integrations (`ai_integration`)

AI integrations and log forwarding settings. No API section.

Also called: ai integrations, log forwarding.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Alarm acknowledge and assign (`alarm_acknowledge`)

Acknowledging an alarm or assigning it to a user in the console. The state is not in the alarm APIs.

Also called: acknowledge, assign alarm, alarm owner.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Alarm category (`alarm_category`)

A user-defined label to group alarms in the console. No API section.

Also called: alarm categories.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Alert log (`alert_log`)

The console list of notifications Site24x7 sent and whether they were delivered. No API section; s247cli investigate can only infer possible missed alerts.

Also called: alert logs, notification log.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Confirmed anomaly toggle (`anomaly_confirmation`)

The console switch between detected and confirmed anomalies. Not documented in the anomaly API.

Also called: confirmed anomalies, detected anomalies.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### APM business transaction rule (`apm_business_transaction_rule`)

Rules that name and group APM business transactions, and request attributes. No API section.

Also called: business transaction rules, request attributes.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### APM custom attributes and flow map (`apm_custom_attribute`)

APM flow map, custom attributes and host license views. No API.

Also called: custom attributes, apm flow map.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### APM process monitoring rule (`apm_process_rule`)

Auto-profiler rules that decide which processes APM Insight instruments. No API section.

Also called: auto profiler, process monitoring rules.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### AppLogs saved search and alert (`applog_saved_search`)

Saved searches, log tags and log alerts. Not in /help/api; only in the console and the knowledge base.

Also called: saved search, log alert, log tags.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Capacity planning (`capacity_planning`)

Forecast views of resource use in the console. No API section.

Also called: capacity, capacity planning.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### CDN report (`cdn_report`)

CDN performance reports. No API section.

Also called: cdn reports.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Custom dashboard (`custom_dashboard`)

Custom dashboards and their widgets. No documented read API; s247cli dashboards reads operations dashboards only.

Also called: custom dashboards, widgets.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Custom role (`custom_role`)

A user role with chosen permissions. No API section.

Also called: user roles, custom roles.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Discovered resources (`discovered_resources`)

Resources found by discovery but not yet monitored. No API.

Also called: discovery.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Downloads (`downloads_page`)

The console page to download agents and pollers. No API.

Also called: agent download, poller download.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Help assistant (`help_assistant`)

The in-app help assistant and onboarding checklist. No API.

Also called: onboarding, quick links.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Kubernetes dashboards (`kubernetes_dashboard`)

Kubernetes infrastructure dashboards. No API section.

Also called: kubernetes.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### License usage tiles (`license_usage`)

Basic, host and advanced license usage tiles and the confirmed anomalies counter of the monitor status page. Not in current_status.

Also called: license tiles.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### LLM observability (`llm_observability`)

LLM observability (beta) dashboards. No API section.

Also called: llm, opentelemetry llm.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Meraki discovery (`meraki_discovery`)

The Meraki organisation discovery wizard. Console only; discovered devices read back as monitors.

Also called: meraki.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Mobile APM (`mobile_apm`)

Mobile application performance monitoring. No API section.

Also called: mobileapm, mobile apm.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Monitor import and export (`monitor_export`)

Exporting monitors to CSV and importing them. Console only.

Also called: export monitors, import monitors, csv export.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### NetFlow (`netflow`)

Flow export configuration and NetFlow traffic views. No API section.

Also called: flow export, netflow traffic.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Network discovery (`network_discovery`)

Network device discovery and inventory. No API section.

Also called: agentless discovery, device discovery.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### NOC view (`noc_view`)

The full-screen network operations center layout of monitor status. The layout is console only; the data is current status.

Also called: noc.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Notification template (`notification_template`)

The message layout used for alerts. No API section.

Also called: notification templates.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Plugin catalogue (`plugin_catalogue`)

The catalogue of plugin integrations. No API.

Also called: plugins.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### On-premise poller dashboards (`poller_health_dashboard`)

Latency, high availability, health and inventory dashboards of on-premise pollers. No API.

Also called: poller health dashboard.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Public report (`public_report`)

A report shared by a public link. No API section; s247cli never prints share links.

Also called: public reports, shared report.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Reanalyze RCA (`rca_reanalyze`)

Re-running the root cause analysis of an outage. UI only; the API only reads the report.

Also called: reanalyze, rerun rca.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Scheduled IT automation (`scheduled_it_automation`)

IT automations run on a schedule. The list and form have no API section of their own.

Also called: schedule it automation.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### SDN integrations (`sdn_integration`)

Software-defined network integrations such as Arista CloudVision. No API section.

Also called: sdn, cloudvision.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Service level objective (`slo`)

An SLO tracked in the console. Not the same as the SLA settings API.

Also called: SLOs, service level objectives.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Smart group (`smart_group`)

A monitor group filled by rules instead of by hand. No API section.

Also called: smart groups.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### VMware health dashboard (`vmware_health_dashboard`)

The VMware health dashboard and child-type lists (datastores, resource pools and so on). Not documented as APIs.

Also called: vmware dashboard, datastore list.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Web performance tiles (`web_performance_tile`)

Lighthouse, CDN report, Web Vitals, Apdex and industry rank tiles of a monitor summary. No documented API.

Also called: lighthouse, web vitals, apdex tile, industry rank.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### IT automation workflow (`workflow`)

A chain of IT automation steps (a circuit) in the console. No API section; single IT automations do have one.

Also called: workflows, circuits, circuit executions.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

### Zia agent (`zia_agent`)

Zia agents, tasks and guardrail profiles in the console. No API section.

Also called: zia, guardrail profiles, zia tasks.

Flags: ui_only (only seen in the web console, no API).

Certification: draft.

## Code tables

### Alerting mode constants (`alert_medium_code`)

Codes for the concept Notification profile. JSON keys: notification_medium, notify_medium.

| Code | Name | Meaning |
|---|---|---|
| 1 | email |  |
| 2 | sms |  |
| 3 | voice_call |  |
| 4 | im |  |
| 5 | twitter |  |

Certification: draft.

### Anomaly severity constants (`anomaly_severity_code`)

Codes for the concept Anomaly severity. JSON keys: severity.

| Code | Name | Meaning |
|---|---|---|
| 1 | confirmed | CONFIRMED |
| 2 | likely | LIKELY |
| 3 | info | INFO |

Certification: draft.

### API gap names (`api_gap_code`)

Codes for the concept Gap. JSON keys: what.

| Code | Name | Meaning |
|---|---|---|
| dependency_tree | Dependency tree view (no API) |  |
| service_map | APM service map (no API) |  |
| layer2_map | Layer 2 map (no API) |  |
| addm | ADDM (no API) |  |
| alert_logs | Alert logs (no API) |  |
| infrastructure_events | Infrastructure events (AppLogs only) |  |
| azure_activity_logs | Azure activity logs (AppLogs only) |  |

Certification: draft.

### APM and RUM time windows (`apm_time_window_code`)

Codes for the concept APM and RUM time window. JSON keys: time_window.

| Code | Name | Meaning |
|---|---|---|
| H | last_hour |  |
| H3 | last_3_hours |  |
| H6 | last_6_hours |  |
| hD | last_12_hours |  |
| D | last_day |  |

Certification: draft.

### IT automation action types (`automation_action_type_code`)

Codes for the concept IT automation. JSON keys: action_type.

| Code | Name | Meaning |
|---|---|---|
| 1 | invoke_url |  |
| 2 | server_script |  |
| 3 | server_command |  |
| 4 | windows_service |  |
| 5 | server_reboot |  |
| 6 | hyper_v |  |
| 7 | iis |  |
| 8 | mark_as_maintenance |  |
| 9 | ec2_action |  |
| 10 | rds_action |  |
| 11 | lambda |  |
| 12 | sns_publish |  |
| 13 | elasticache_memcached_node_reboot |  |
| 14 | elasticache_memcached_cluster_reboot |  |
| 15 | elasticache_redis_node_reboot |  |
| 16 | sqs_send_message |  |
| 17 | kinesis_analytics |  |
| 19 | elastic_beanstalk |  |
| 20 | api_gateway_url |  |
| 21 | redshift_reboot |  |
| 22 | ses_send_email |  |
| 23 | kinesis_put_record |  |
| 24 | step_function |  |
| 25 | emr_add_step |  |
| 26 | workspace_action |  |
| 27 | neptune_reboot |  |
| 28 | lightsail_instance |  |
| 29 | amazon_mq_reboot |  |
| 30 | lightsail_database |  |
| 32 | dms_task |  |
| 33 | fsx_action |  |
| 34 | lambda_edge |  |
| 35 | sftp_server |  |
| 39 | ddb_cluster |  |
| 40 | ddb_instance_reboot |  |
| 41 | appstream |  |
| 42 | invoke_api_url |  |
| 46 | batch_job |  |
| 48 | rotate_secret |  |

Certification: draft.

### Automation log status (`automation_log_status_code`)

Codes for the concept Automation log. JSON keys: action_status.

| Code | Name | Meaning |
|---|---|---|
| 1 | success |  |
| 0 | failed |  |

Certification: draft.

### Threshold comparison operator codes (`comparison_operator_code`)

Codes for the concept Threshold comparison operator. JSON keys: comparison_operator.

| Code | Name | Meaning |
|---|---|---|
| 1 | greater_than / > |  |
| 2 | less_than / < |  |
| 3 | greater_or_equal / >= |  |
| 4 | less_or_equal / <= |  |
| 5 | equal / = |  |
| 6 | not_equal / != |  |

Certification: draft.

### Dashboard selection type constants (`dashboard_selection_code`)

Codes for the concept Dashboard selection type. JSON keys: selection_type.

| Code | Name | Meaning |
|---|---|---|
| 0 | all | all monitors |
| 1 | groups | monitor groups |
| 2 | monitors | chosen monitors |

Certification: draft.

### Data center codes (`data_center_code`)

Codes for the concept Data center. CLI flag: `--dc`.

| Code | Name | Meaning |
|---|---|---|
| us | United States | accounts.zoho.com, www.site24x7.com/api |
| eu | Europe | accounts.zoho.eu, www.site24x7.eu/api |
| cn | China | accounts.zoho.com.cn, www.site24x7.cn/api |
| in | India | accounts.zoho.in, www.site24x7.in/api |
| au | Australia | accounts.zoho.com.au, www.site24x7.net.au/api |
| jp | Japan | accounts.zoho.jp, app.site24x7.jp/api |
| ca | Canada | accounts.zohocloud.ca, www.site24x7.ca/api |
| uk | United Kingdom | accounts.zoho.uk, app.site24x7.uk/api |
| ae | United Arab Emirates | accounts.zoho.ae, app.site24x7.ae/api |
| sa | Saudi Arabia | accounts.zoho.sa, www.site24x7.sa/api |

Certification: draft.

### s247cli exit codes (`exit_code`)

Codes for the concept s247cli output envelope.

| Code | Name | Meaning |
|---|---|---|
| 0 | ok | success |
| 1 | api | API error or unexpected failure |
| 2 | usage | bad command, flag or argument |
| 3 | auth | not logged in, token expired or rejected, missing scope, or the plan has no API access |
| 4 | not_found | the resource or command does not exist |
| 5 | retry | rate limited, network timeout or temporary Site24x7 failure; retry later |

Certification: draft.

### Report section names (`investigate_section_code`)

Codes for the concept Report section. CLI flag: `--sections`.

| Code | Name | Meaning |
|---|---|---|
| deps | Dependencies |  |
| history | Outage history and patterns |  |
| alerting | Alerting setup and gaps |  |
| activity | Recent changes |  |
| maintenance | Maintenance windows |  |
| automation | IT automation |  |

Certification: draft.

### Schedule maintenance status constants (`maintenance_status_code`)

Codes for the concept Scheduled maintenance. JSON keys: maintenance_status.

| Code | Name | Meaning |
|---|---|---|
| I | in_progress | maintenance in progress |
| C | completed | maintenance completed |
| V | scheduled | recurring maintenance that will run on its next cycle |

Certification: draft.

### Schedule maintenance constants (`maintenance_type_code`)

Codes for the concept Scheduled maintenance. JSON keys: maintenance_type.

| Code | Name | Meaning |
|---|---|---|
| 1 | daily |  |
| 2 | weekly_by_time |  |
| 3 | once |  |
| 5 | monthly_by_date |  |
| 6 | monthly_by_day |  |
| 8 | weekly_by_day |  |
| 9 | yearly |  |

Certification: draft.

### Monitor state constants (`monitor_state_code`)

Codes for the concept Monitor state. JSON keys: state.

| Code | Name | Meaning |
|---|---|---|
| 0 | active / Active |  |
| 5 | suspended / Suspended |  |

Certification: draft.

### Monitor status constants (`monitor_status_code`)

Codes for the concept Monitor status. JSON keys: status. CLI flag: `--status`.

| Code | Name | Meaning |
|---|---|---|
| 0 | down / Down |  |
| 1 | up / Up |  |
| 2 | trouble / Trouble |  |
| 3 | critical / Critical |  |
| 5 | suspended / Suspended |  |
| 7 | maintenance / Maintenance |  |
| 9 | discovery / Discovery |  |
| 10 | configuration_error / Configuration Error |  |

Certification: draft.

### Monitor type codes (`monitor_type_code`)

Codes for the concept Monitor type. JSON keys: monitor_type, type. CLI flag: `--type`.

| Code | Name | Meaning |
|---|---|---|
| URL | Website |  |
| HOMEPAGE | Web Page Speed (Browser) |  |
| URL-SEQ | Web Transaction |  |
| REALBROWSER | Web Transaction (Browser) |  |
| RESTAPI | REST API |  |
| FILEUPLOAD | File Upload |  |
| GRPC | gRPC |  |
| SSL_CERT | SSL/TLS Certificate |  |
| PING | Ping |  |
| PORT | Port (Custom Protocol) |  |
| UDP | UDP |  |
| DNS | DNS Server |  |
| PORT-POP | POP Server |  |
| PORT-SMTP | SMTP Server |  |
| PORT_FTP | FTP Server |  |
| SMTP | Mail Delivery |  |
| FTP | FTP Transfer |  |
| SERVER | Server Monitor |  |
| MSEXCHANGE | MS Exchange Monitor |  |
| AMAZON | Amazon Cloud Services Monitor |  |
| EC2INSTANCE | EC2 Server Instance Monitor |  |
| RDSINSTANCE | RDS Instance Monitor |  |
| BGP |  | seen in recorded monitors; label not yet sourced [inferred] |
| BRANDREPUTATION |  | seen in recorded monitors; label not yet sourced [inferred] |
| DOMAINEXPIRY |  | seen in recorded monitors; label not yet sourced [inferred] |
| ISP |  | seen in recorded monitors; label not yet sourced [inferred] |
| WEBSITEDEFACEMENT |  | seen in recorded monitors; label not yet sourced [inferred] |

Certification: draft.

### OAuth scopes used by s247cli (`oauth_scope_value`)

Codes for the concept OAuth scope.

| Code | Name | Meaning |
|---|---|---|
| Site24x7.Account.Read |  | account details |
| Site24x7.Admin.Read |  | monitor and monitor group configuration |
| Site24x7.Reports.Read |  | current status, reports, log reports, dashboards |
| Site24x7.Operations.Read |  | operations data |
| Site24x7.Msp.Read |  | MSP data (msp commands); not in the default login, add it with auth login --scopes |

Certification: draft.

### Outage and alarm type constants (`outage_type_code`)

Codes for the concept Outage type. JSON keys: type.

| Code | Name | Meaning |
|---|---|---|
| 0 | down / Down |  |
| 2 | trouble / Trouble |  |
| 3 | critical / Critical |  |
| 7 | maintenance / Maintenance |  |

Certification: draft.

### Product constants (`product_code`)

Codes for the concept User group. JSON keys: product_id.

| Code | Name | Meaning |
|---|---|---|
| 0 | site24x7 |  |
| 1 | statusiq |  |
| 2 | cloudspend |  |

Certification: draft.

### Report period constants (`report_period_id`)

Codes for the concept Report period. JSON keys: period. CLI flag: `--period`.

| Code | Name | Meaning |
|---|---|---|
| 0 | 1h / Last 1 hour |  |
| 1 | 24h / Last 24 hours |  |
| 2 | 7d / Last 7 Days |  |
| 3 | today / Today |  |
| 4 | yesterday / Yesterday |  |
| 5 | 30d / Last 30 Days |  |
| 7 | last-month / Last Month |  |
| 8 | this-year / This Year |  |
| 9 | this-quarter / This Quarter |  |
| 11 | this-week / This Week |  |
| 12 | last-week / Last Week |  |
| 13 | this-month / This Month |  |
| 17 | 6h / Last 6 hours |  |
| 18 | 12h / Last 12 hours |  |
| 22 | last-quarter / Last Quarter |  |
| 25 | 3mo / Last 3 Months |  |
| 50 | custom / Custom Period | needs start_date and end_date (s247cli --from/--to) |
| 51 | last-poll / Last Poll |  |

Certification: draft.

### Tag type constants (`tag_type_code`)

Codes for the concept Tag. JSON keys: tag_type.

| Code | Name | Meaning |
|---|---|---|
| 1 | user | user defined tag |
| 2 | aws | AWS system generated tag |

Certification: draft.

### Threshold profile type constants (`threshold_profile_type_code`)

Codes for the concept Threshold profile. JSON keys: profile_type.

| Code | Name | Meaning |
|---|---|---|
| 1 | static | static threshold |
| 2 | zia_based | Zia based threshold |
| 3 | time_based | time-based threshold profile |

Certification: draft.

### Threshold severity constants (`threshold_severity_code`)

Codes for the concept Threshold severity. JSON keys: severity.

| Code | Name | Meaning |
|---|---|---|
| 0 | down |  |
| 2 | trouble |  |
| 3 | critical |  |

Certification: draft.

### Performance granularity constants (`unit_of_time_code`)

Codes for the concept Granularity. JSON keys: unit_of_time. CLI flag: `--granularity`.

| Code | Name | Meaning |
|---|---|---|
| 1 | raw |  |
| 2 | hourly |  |
| 3 | daily |  |
| 4 | weekly |  |
| 5 | monthly |  |

Certification: draft.

### Site24x7 user access constants (`user_role_code`)

Codes for the concept User role. JSON keys: user_role.

| Code | Name | Meaning |
|---|---|---|
| 0 | no_access |  |
| 1 | super_admin | Super Administrator |
| 2 | admin | Administrator |
| 3 | operator |  |
| 4 | billing_contact |  |
| 5 | spokesperson |  |
| 6 | hosting_provider |  |
| 10 | read_only |  |

Certification: draft.

## Metrics

### Alarm count (`alarm_count_metric`)

Number of alarms in the window, as given by the API.

Formula: `alarm_count (as given by the API)`. Unit: alarms. Grain: monitor x report window.

Concept: Alarm count.

In s247cli: `reports availability` field `summary.alarm_count`.

It has 2 pitfall(s); see the Pitfalls section, entry `alarm_count_metric`.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

### Availability % (`availability_pct`)

Share of monitored time in which the monitor was up.

Formula: `100 * availability_duration / (availability_duration + downtime_duration + maintenance_duration)`. Unit: percent. Grain: monitor x report window (x location with --locations).

Excludes: Unmanaged (suspended) time and time the monitor did not exist or was not polled. The denominator is monitored time, not the report window.

Rounding: The API gives 2 decimals; the web UI shows 3. s247cli recomputes 3 decimals from the durations, which are themselves given to the minute.

When there is no data: When nothing was monitored (all durations 0), the API still says 100 for the summary and "-" per location (recorded).

Concept: Availability report.

In s247cli: `reports availability` field `locations.availability_pct`; `reports availability` field `summary.availability_pct`.

It has 4 pitfall(s); see the Pitfalls section, entry `availability_pct`.

Certification: draft.

### Down count (`down_count_metric`)

Number of down events in the window.

Formula: `down_count (as given by the API)`. Unit: events. Grain: monitor x report window (x location).

Concept: Down count.

In s247cli: `reports availability` field `summary.down_count`.

Certification: draft.

### Downtime duration (`downtime_duration`)

Total time down in the window, as duration text.

Formula: `downtime_duration (as given by the API)`. Unit: duration. Grain: monitor x report window (x location).

Concept: Downtime.

In s247cli: `reports availability` field `summary.downtime`.

Certification: draft.

### Downtime % (`downtime_pct`)

Share of monitored time in which the monitor was down.

Formula: `100 * downtime_duration / (availability_duration + downtime_duration + maintenance_duration)`. Unit: percent. Grain: monitor x report window.

Rounding: same as availability_pct

Concept: Availability report.

In s247cli: `reports availability` field `summary.downtime_pct`.

It has 1 pitfall(s); see the Pitfalls section, entry `downtime_pct`.

Certification: draft.

### Maintenance % (`maintenance_pct`)

Share of monitored time spent in scheduled maintenance.

Formula: `100 * maintenance_duration / (availability_duration + downtime_duration + maintenance_duration)`. Unit: percent. Grain: monitor x report window.

Rounding: same as availability_pct

Concept: Availability report.

In s247cli: `reports availability` field `summary.maintenance_pct`.

It has 1 pitfall(s); see the Pitfalls section, entry `maintenance_pct`.

Certification: draft.

### Monitored time (duration) (`monitored_duration`)

Up + down + maintenance time, the denominator of the availability percentages.

Formula: `availability_duration + downtime_duration + maintenance_duration`. Unit: duration. Grain: monitor x report window.

Concept: Monitored time.

In s247cli: `reports availability` field `summary.monitored`; `reports availability` field `summary.note`.

It has 1 pitfall(s); see the Pitfalls section, entry `monitored_duration`.

Certification: draft.

### Monitors by status (`monitors_by_status`)

Number of monitors whose current status is a given value.

Formula: `COUNT(monitor) GROUP BY monitor_status`. Unit: monitors. Grain: account (or group / type with status --group / --type).

Concept: Status count.

In s247cli: `status` field `counts.up`.

It has 1 pitfall(s); see the Pitfalls section, entry `monitors_by_status`.

Certification: draft.

### MTBF (mean time between failures) (`mtbf`)

Average up time per down event in the window; needs at least 2 down events.

Formula: `availability_duration / down_count`. Unit: duration. Grain: monitor x report window (x location).

When there is no data: Undefined when down_count is under 2; the CLI gives null with mtbf_note. Not consistent when down_count is 0: for the same monitor and window, /availability/monitor returned the up time (3h8m) while /reports/alarm/{id} returned "0 Mins 0 Secs" (recorded).

Concept: Availability report.

In s247cli: `reports availability` field `summary.mtbf`.

It has 2 pitfall(s); see the Pitfalls section, entry `mtbf`.

Note: Checked on fixtures: 11d3h51m / 5 = 2d5h34m (recorded alarms); 128d7h57m / 19 = 6d18h6m (docs sample).

Certification: draft.

### MTTR (mean time to repair) (`mttr`)

Average length of a down event in the window.

Formula: `downtime_duration / down_count`. Unit: duration. Grain: monitor x report window (x location).

When there is no data: Undefined when down_count is 0. The API returns "0 Mins 0 Secs"; the CLI gives null with mttr_note.

Concept: Availability report.

In s247cli: `reports availability` field `summary.mttr`.

It has 2 pitfall(s); see the Pitfalls section, entry `mttr`.

Note: Checked on fixtures: 9h8m / 5 = 1h50m (recorded alarms); 7d15h36m / 19 = 9h40m (docs sample).

Certification: draft.

### Performance average (`perf_average`)

Mean of a performance metric over the window at the chosen granularity.

Formula: `table_data.<location>.<METRIC>.average`. Unit: the metric's unit (base_unit, e.g. ms). Grain: monitor x metric x location x report window.

Concept: Performance metric.

In s247cli: `reports performance` field `metrics.avg`.

It has 1 pitfall(s); see the Pitfalls section, entry `perf_average`.

Certification: draft.

### Performance maximum (`perf_max`)

Largest value of a performance metric in the window.

Formula: `table_data.<location>.<METRIC>.max`. Unit: the metric's unit. Grain: monitor x metric x location x report window.

Concept: Performance metric.

In s247cli: `reports performance` field `metrics.max`.

Certification: draft.

### Performance minimum (`perf_min`)

Smallest value of a performance metric in the window.

Formula: `table_data.<location>.<METRIC>.min`. Unit: the metric's unit. Grain: monitor x metric x location x report window.

Concept: Performance metric.

In s247cli: `reports performance` field `metrics.min`.

Certification: draft.

### Performance 95th percentile (`perf_p95`)

95th percentile of a performance metric in the window.

Formula: `table_data.<location>.<METRIC>.95_percentile`. Unit: the metric's unit. Grain: monitor x metric x location x report window.

Concept: Performance metric.

In s247cli: `reports performance` field `metrics.p95`.

It has 1 pitfall(s); see the Pitfalls section, entry `perf_p95`.

Certification: draft.

### Unmanaged % (`unmanaged_pct`)

Site24x7's unmanaged_percentage, passed through (rounded to 3 decimals). Its denominator is not documented: it is not a share of monitored time (docs sample: 66.73% unmanaged next to 93.36% available).

Formula: `unmanaged_percentage (as given by the API)`. Unit: percent. Grain: monitor x report window.

Concept: Availability report.

In s247cli: `reports availability` field `summary.unmanaged_pct`.

Flags: inferred (derived from data or code, not stated by Site24x7).

Certification: draft.

## Pitfalls

Mistakes that give a wrong reading of a number. Each entry names the metric it belongs to.

### Alarm count (`alarm_count_metric`)

- Not the same as down_count; which statuses it counts is not documented here.
- Absent from some responses; s247cli then leaves the field out.

### Availability % (`availability_pct`)

- Reported case: a monitor created 1h32m into a 24h window and down since showed 0.03% available with 22h28m down (UI: 0.029%). That is correct: the 1h32m before it existed is not monitored time. Compare summary.monitored with the window before reading the percentage.
- GET /availability/monitor/{id} (basic availability) is wrong for windows that end before now when an outage is still open. Recorded, one monitor that went down at 16:19 on day D and stayed down, asked on day D+1 for period 2 ("Last 7 days (till yesterday)"): basic says 100% available, 0 down events, 7h41m up; /reports/availability_summary/{id} says 0.086%, 1 down event, 7h41m down (the outage start matches the web UI). A custom 7d window ending now gave 28.8% / 18h40m down (basic) against 0.025% / 26h13m down (summary). Windows that end now and lie inside the outage (24h, Today) agree. s247cli therefore only calls the summary endpoint. Fixtures: report_availability_basic_7d.json against report_availability_7d.json.
- For reports alarms without a monitor ID, durations and counts are summed over all monitors (recorded: 11 days of up time in a 24h window).
- Maintenance is its own share by default (summary.maintenance_mode "separate"). With --maintenance-as-up it counts as up time and maintenance_mode is "up". The web UI has the same choice ("Maintenance time for uptime calculation"): before comparing with a UI report, check which mode both used.

### Downtime % (`downtime_pct`)

- availability_pct + downtime_pct + maintenance_pct = 100 (up to rounding); unmanaged_pct is not part of that sum.

### Maintenance % (`maintenance_pct`)

- 0 with --maintenance-as-up (summary.maintenance_mode "up"): the maintenance time is then inside availability_pct.

### Monitored time (duration) (`monitored_duration`)

- Shorter than the window when the monitor was created, suspended or not polled during part of it.

### Monitors by status (`monitors_by_status`)

- total is the sum of every bucket, suspended included (recorded: 94 = 66 up + 1 down + 3 configuration_error + 24 suspended). Do not read total as "monitors being checked".

### MTBF (mean time between failures) (`mtbf`)

- With no failures MTBF is undefined; treat 0 or the full up time as "no failures", not as a measurement.
- MTBF is undefined below 2 outages (needs 2+): the API still returns a value for 1 (for example 23 Secs), which is not a mean. The CLI reports mtbf as null.

### MTTR (mean time to repair) (`mttr`)

- Only down time counts; trouble and critical periods are not repairs here.
- Undefined with no outage: the CLI reports mttr as null (needs 1+ outage).

### Performance average (`perf_average`)

- Location "0" ("all") aggregates every location; per-location values can differ widely.

### Performance 95th percentile (`perf_p95`)

- Not always present; s247cli leaves p95 out when the API has none.

## Relationships

- `alarm_of_monitor`: Alarm to Monitor, many to one. s247cli reports alarms [monitor_id]
- `anomaly_of_monitor`: Anomaly to Monitor, many to one. s247cli anomalies monitor <monitor_id>; s247cli anomalies list names the monitors that have any.
- `apm_application_has_instances`: APM Insight application to APM Insight instance, one to many. s247cli apm app <id> gives instance_ids; s247cli apm instances --app <id> lists them.
- `applog_of_monitor`: AppLogs entry to Monitor, many to one.
- `automation_log_of_automation`: Automation log to IT automation, many to one. s247cli automations logs --action <action_id> lists one automation's runs for a day
- `availability_per_location`: Availability report to Monitoring location, one to many. s247cli reports availability <id> --locations
- `current_outage`: Current status to Outage, many to one.
- `dashboard_shows_groups`: Operations dashboard to Monitor group, many to many. s247cli dashboards get <id> (selection_type 1) The docs describe monitor_groups as a string; s247cli accepts a comma-separated string or an array.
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

## Endpoints

| Kind | Endpoint | API version | Scope | s247cli | Concept |
|---|---|---|---|---|---|
| read | `GET /apminsight/ins/agent_info` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/ins/agent_info` | APM Insight instance |
| read | `GET /reports/alarm` | 2.0 | Site24x7.Reports.Read | `reports alarms` | Alarm |
| read | `GET /reports/alarm/{id}` | 2.0 | Site24x7.Reports.Read | `reports alarms` | Alarm |
| read | `GET /reports/anomaly/monitor_groups` | 2.0 | Site24x7.Reports.Read | `anomalies group` | Anomaly |
| read | `GET /reports/anomaly` | 2.0 | Site24x7.Reports.Read | `anomalies list` | Anomaly |
| read | `GET /reports/anomaly/monitors/type` | 2.0 | Site24x7.Reports.Read | `anomalies monitor` | Anomaly |
| read | `GET /anomaly_settings` | 2.0 | Site24x7.Admin.Read | `s247cli api anomaly_settings` | Anomaly setting |
| read | `GET /apminsight/app/{id}/{time_window}` | 2.0 | Site24x7.Reports.Read | `apm app` | APM Insight application |
| read | `GET /apminsight/app/{time_window}` | 2.0 | Site24x7.Reports.Read | `apm apps` | APM Insight application |
| read | `GET /apminsight/ins/{time_window}` | 2.0 | Site24x7.Reports.Read | `apm instances` | APM Insight instance |
| read | `GET /apminsight/{resource_type}/{resource_id}/graph/{attribute_type}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/graph/{attribute_type}/{time_window}` | APM graph data |
| read | `GET /applog/search/{start}/{end}/1-{limit}/{desc\|asc}?query=` | 2.0 | Site24x7.Reports.Read | `logs search` | AppLogs entry |
| read | `GET /attribute_details` | 2.0 | Site24x7.Admin.Read | `s247cli api attribute_details` | Attribute alert group |
| read | `GET /audit_logs` | 2.0 | Site24x7.Operations.Read | `audit list` | Audit log entry |
| read | `GET /it_automation/{id}` | 2.0 | Site24x7.Operations.Read | `automations get` | IT automation |
| read | `GET /it_automation` | 2.0 | Site24x7.Operations.Read | `automations list` | IT automation |
| read | `GET /it_automation/log_report` | 2.0 | Site24x7.Operations.Read | `automations logs` | Automation log |
| read | `GET /reports/availability_summary/{id}` | 2.0 | Site24x7.Reports.Read | `reports availability` | Availability report |
| read | `GET /reports/availability_summary/group/{group_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/availability_summary/group/{group_id}` | Availability report |
| read | `GET /reports/availability_summary/type/{monitor_type}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/availability_summary/type/{monitor_type}` | Availability report |
| read | `GET /reports/availability_summary/tag/{monitor_type}/{tag_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/availability_summary/tag/{monitor_type}/{tag_id}` | Availability report |
| read | `GET /reports/availability_summary` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/availability_summary` | Availability report |
| read | `GET /availability/monitor/{monitor_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api availability/monitor/{monitor_id}` | Basic availability |
| read | `GET /availability/group/{group_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api availability/group/{group_id}` | Basic availability |
| read | `GET /availability/monitor_type/{monitor_type}` | 2.0 | Site24x7.Reports.Read | `s247cli api availability/monitor_type/{monitor_type}` | Basic availability |
| read | `GET /availability/tag/{tag_id}/monitor_type/{monitor_type}` | 2.0 | Site24x7.Reports.Read | `s247cli api availability/tag/{tag_id}/monitor_type/{monitor_type}` | Basic availability |
| read | `GET /availability` | 2.0 | Site24x7.Reports.Read | `s247cli api availability` | Basic availability |
| read | `GET /reports/bottom_n/{monitor_type}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/bottom_n/{monitor_type}` | Bottom N report |
| read | `GET /reports/bottom_n/{monitor_type}/{attribute_name}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/bottom_n/{monitor_type}/{attribute_name}` | Bottom N report |
| read | `GET /reports/brand_reputation/all` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/brand_reputation/all` | Security report |
| read | `GET /rum/web/view/{application_id}/browser/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/browser/{time_window}` | RUM application metrics |
| read | `GET /monitors/bulk_action/status` | 2.0 | Site24x7.Admin.Read | `s247cli api monitors/bulk_action/status` | Bulk action |
| read | `GET /reports/busy_hours/{monitor_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/busy_hours/{monitor_id}` | Busy hours report |
| read | `GET /reports/anomaly/cloud/{parent_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/anomaly/cloud/{parent_id}` | Anomaly |
| read | `GET /monitor_type_constants` | 2.0 | Site24x7.Admin.Read | `s247cli api monitor_type_constants` | Monitor type |
| read | `GET /current_status` | 2.0 | Site24x7.Reports.Read | `status` | Current status |
| read | `GET /current_status/type/{type}` | 2.0 | Site24x7.Reports.Read | `status` | Current status |
| read | `GET /current_status/{id}` | 2.0 | Site24x7.Reports.Read | `status` | Current status |
| read | `GET /current_status/group/{id}` | 2.0 | Site24x7.Reports.Read | `status` | Current status |
| read | `GET /dashboard_views` | 2.0 | Site24x7.Reports.Read | `dashboards list` | Operations dashboard |
| read | `GET /apminsight/{resource_type}/{resource_id}/db/graph/{graph_constant}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/db/graph/{graph_constant}/{time_window}` | APM graph data |
| read | `GET /rum/web/view/{application_id}/developer/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/developer/{time_window}` | RUM graph data |
| read | `GET /rum/web/view/{application_id}/device/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/device/{time_window}` | RUM application metrics |
| read | `GET /device_key` | 2.0 | Site24x7.Admin.Read | refused by `api` | Device key |
| read | `GET /rum/web/view/{application_id}/domain/info/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/domain/info/{time_window}` | RUM resource |
| read | `GET /reports/forecast/{monitor_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/forecast/{monitor_id}` | Forecast report |
| read | `GET /reports/forecast/type/{monitor_type}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/forecast/type/{monitor_type}` | Forecast report |
| read | `GET /aws/external_id` | 2.0 | Site24x7.Admin.Read | refused by `api` | AWS external ID |
| read | `GET /rum/web/view/{application_id}/geographic/{attribute}/{limit}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/geographic/{attribute}/{limit}/{time_window}` | RUM application metrics |
| read | `GET /reports/alarms` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/alarms` | Alarm |
| read | `GET /reports/alarm/group/{group_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/alarm/group/{group_id}` | Alarm |
| read | `GET /apminsight/agent_config_profiles` | 2.0 | Site24x7.Admin.Read | `s247cli api apminsight/agent_config_profiles` | APM agent configuration profile |
| read | `GET /apminsight/agent_config_profiles/{agent_type}` | 2.0 | Site24x7.Admin.Read | `s247cli api apminsight/agent_config_profiles/{agent_type}` | APM agent configuration profile |
| read | `GET /reports/comments/{monitor_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/comments/{monitor_id}` | Outage comment |
| read | `GET /applog/logtype/{logtype_id}` | 2.0 | Site24x7.Operations.Read | `s247cli api applog/logtype/{logtype_id}` | Log type |
| read | `GET /apminsight/default_agent_config_profile/{agent_type}` | 2.0 | Site24x7.Admin.Read | `s247cli api apminsight/default_agent_config_profile/{agent_type}` | APM agent configuration profile |
| read | `GET /applog/log_profiles/{profile_id}` | 2.0 | Site24x7.Operations.Read | `s247cli api applog/log_profiles/{profile_id}` | Log profile |
| read | `GET /reports/comments/{monitor_id}/{outage_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/comments/{monitor_id}/{outage_id}` | Outage comment |
| read | `GET /reports/outage` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/outage` | Outage |
| read | `GET /reports/outage/cloud/{parent_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/outage/cloud/{parent_id}` | Outage |
| read | `GET /reports/outage/group/{group_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/outage/group/{group_id}` | Outage |
| read | `GET /reports/outage/tag/{tag_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/outage/tag/{tag_id}` | Outage |
| read | `GET /scheduled_reports/{report_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api scheduled_reports/{report_id}` | Scheduled report |
| read | `GET /sla_settings/{sla_id}` | 2.0 | Site24x7.Admin.Read | `s247cli api sla_settings/{sla_id}` | SLA setting |
| read | `GET /monitor_groups/{id}` | 2.1 | Site24x7.Admin.Read | `monitors groups get` | Monitor group |
| read | `GET /monitor_group_view/{id}` | 2.0 | Site24x7.Admin.Read | `monitors groups view` | Monitor group |
| read | `GET /monitor_groups` | 2.1 | Site24x7.Admin.Read | `monitors groups list` | Monitor group |
| read | `GET /reports/trend/{monitor_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/trend/{monitor_id}` | Health trend report |
| read | `GET /reports/trend/group/{group_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/trend/group/{group_id}` | Health trend report |
| read | `GET /reports/trend/type/{monitor_type}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/trend/type/{monitor_type}` | Health trend report |
| read | `GET /reports/trend` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/trend` | Health trend report |
| read | `GET /apminsight/{resource_type}/{resource_id}/iis/details/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/iis/details/{time_window}` | JVM and IIS metrics |
| read | `GET /reports/inventory/{monitor_type}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/inventory/{monitor_type}` | Azure inventory |
| read | `GET /rum/web/view/{application_id}/error/filter/list/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/error/filter/list/{time_window}` | RUM JavaScript error |
| read | `GET /rum/web/view/{application_id}/error/filter/info/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/error/filter/info/{time_window}` | RUM JavaScript error |
| read | `GET /apminsight/{resource_type}/{resource_id}/jvm/config` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/jvm/config` | JVM and IIS metrics |
| read | `GET /apminsight/{resource_type}/{resource_id}/jvm/gc/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/jvm/gc/{time_window}` | JVM and IIS metrics |
| read | `GET /apminsight/{resource_type}/{resource_id}/jvm/summary/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/jvm/summary/{time_window}` | JVM and IIS metrics |
| read | `GET /apminsight/{resource_type}/{resource_id}/jvm/threads/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/jvm/threads/{time_window}` | JVM and IIS metrics |
| read | `GET /apminsight/{resource_type}/{resource_id}/bgtxn/list/{limit}/{attribute_type}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/bgtxn/list/{limit}/{attribute_type}/{time_window}` | APM transaction |
| read | `GET /apminsight/{resource_type}/{resource_id}/db/list/{limit}/{attribute_type}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/db/list/{limit}/{attribute_type}/{time_window}` | APM database operation |
| read | `GET /apminsight/{resource_type}/{resource_id}/error/list/{limit}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/error/list/{limit}/{time_window}` | APM error |
| read | `GET /milestone` | 2.0 | Site24x7.Admin.Read | `s247cli api milestone` | Milestone marker |
| read | `GET /apminsight/{resource_type}/{resource_id}/tr/list/{limit}/{attr_trc_constant}/{threshold_level}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/tr/list/{limit}/{attr_trc_constant}/{threshold_level}/{time_window}` | APM trace |
| read | `GET /apminsight/{resource_type}/{resource_id}/txn/list/{limit}/{attribute_type}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/txn/list/{limit}/{attribute_type}/{time_window}` | APM transaction |
| read | `GET /attribute_groups` | 2.0 | Site24x7.Admin.Read | `s247cli api attribute_groups` | Attribute alert group |
| read | `GET /business_hours` | 2.0 | Site24x7.Admin.Read | `s247cli api business_hours` | Business hours |
| read | `GET /rules` | 2.0 | Site24x7.Admin.Read | `s247cli api rules` | Configuration rule |
| read | `GET /email_templates` | 2.0 | Site24x7.Admin.Read | `s247cli api email_templates` | Email template |
| read | `GET /global_parameters` | 2.0 | Site24x7.Admin.Read | `s247cli api global_parameters` | Global parameter |
| read | `GET /third_party_services` | 2.0 | Site24x7.Admin.Read | `s247cli api third_party_services` | Third-party integration |
| read | `GET /applog/log_profiles` | 2.0 | Site24x7.Operations.Read | `s247cli api applog/log_profiles` | Log profile |
| read | `GET /applog/logtypes` | 2.0 | Site24x7.Operations.Read | `s247cli api applog/logtypes` | Log type |
| read | `GET /oauth2_providers` | 2.0 | Site24x7.Admin.Read | refused by `api` | OAuth provider |
| read | `GET /credential_profiles` | 2.0 | Site24x7.Admin.Read | `s247cli api credential_profiles` | Credential profile |
| read | `GET /scheduled_reports` | 2.0 | Site24x7.Reports.Read | `s247cli api scheduled_reports` | Scheduled report |
| read | `GET /sla_settings` | 2.0 | Site24x7.Admin.Read | `s247cli api sla_settings` | SLA setting |
| read | `GET /uptime_buttons` | 2.0 | Site24x7.Reports.Read | `s247cli api uptime_buttons` | Uptime button |
| read | `GET /jwt` | 2.0 | Site24x7.Admin.Read | refused by `api` | Web token |
| read | `GET /location_profiles/{id}` | 2.0 | Site24x7.Admin.Read | `monitor-profiles location get` | Location profile |
| read | `GET /location_profiles` | 2.0 | Site24x7.Admin.Read | `monitor-profiles location list` | Location profile |
| read | `GET /location_template` | 2.0 | Site24x7.Reports.Read | `logs monitor` | Monitoring location |
| read | `GET /reports/log_reports/{id}` | 2.0 | Site24x7.Reports.Read | `logs monitor` | Poll |
| read | `GET /maintenance/{id}` | 2.0 | Site24x7.Operations.Read | `maintenance get` | Scheduled maintenance |
| read | `GET /maintenance` | 2.0 | Site24x7.Operations.Read | `maintenance list` | Scheduled maintenance |
| read | `GET /monitors/{id}` | 2.1 | Site24x7.Admin.Read | `monitors get` | Monitor |
| read | `GET /monitors` | 2.0 | Site24x7.Admin.Read | `monitors list` | Monitor |
| read | `GET /msp/audit_logs` | 2.0 | Site24x7.Operations.Read | `s247cli api msp/audit_logs` | Audit log entry |
| read | `GET /msp/customers/monitors/status/count` | 2.1 | Site24x7.Msp.Read | `msp counts` | MSP monitor counts |
| read | `GET /short/msp/customers` | 2.0 | Site24x7.Msp.Read | `msp customers` | MSP customer account |
| read | `GET /msp/email_templates/{template_id}` | 2.0 | Site24x7.Msp.Read | `s247cli api msp/email_templates/{template_id}` | MSP profile |
| read | `GET /msp/email_templates` | 2.0 | Site24x7.Msp.Read | `s247cli api msp/email_templates` | MSP profile |
| read | `GET /msp/location_profiles/{profile_id}` | 2.0 | Site24x7.Msp.Read | `s247cli api msp/location_profiles/{profile_id}` | MSP profile |
| read | `GET /msp/location_profiles` | 2.0 | Site24x7.Msp.Read | `s247cli api msp/location_profiles` | MSP profile |
| read | `GET /msp/monitors/status` | 2.0 | Site24x7.Msp.Read | `msp monitors` | MSP monitor status |
| read | `GET /msp/notification_profiles/{profile_id}` | 2.0 | Site24x7.Msp.Read | `s247cli api msp/notification_profiles/{profile_id}` | MSP profile |
| read | `GET /msp/notification_profiles` | 2.0 | Site24x7.Msp.Read | `s247cli api msp/notification_profiles` | MSP profile |
| read | `GET /msp/customers/monitors/status` | 2.0 | Site24x7.Msp.Read | `msp status` | MSP monitor status |
| read | `GET /msp/integration/connectwise/{service_id}` | 2.0 | Site24x7.Msp.Read | refused by `api` | MSP third-party integration |
| read | `GET /msp/integration/fresh_service/{service_id}` | 2.0 | Site24x7.Msp.Read | refused by `api` | MSP third-party integration |
| read | `GET /msp/integration/opsgenie/{service_id}` | 2.0 | Site24x7.Msp.Read | refused by `api` | MSP third-party integration |
| read | `GET /msp/integration/pager_duty/{service_id}` | 2.0 | Site24x7.Msp.Read | refused by `api` | MSP third-party integration |
| read | `GET /msp/integration/service_now/{service_id}` | 2.0 | Site24x7.Msp.Read | refused by `api` | MSP third-party integration |
| read | `GET /msp/integration/slack/{service_id}` | 2.0 | Site24x7.Msp.Read | refused by `api` | MSP third-party integration |
| read | `GET /msp/integration/telegram/{service_id}` | 2.0 | Site24x7.Msp.Read | refused by `api` | MSP third-party integration |
| read | `GET /msp/third_party_services` | 2.0 | Site24x7.Msp.Read | `s247cli api msp/third_party_services` | MSP third-party integration |
| read | `GET /msp/integration/webhooks/{service_id}` | 2.0 | Site24x7.Msp.Read | refused by `api` | MSP third-party integration |
| read | `GET /msp/integration/zen_desk/{service_id}` | 2.0 | Site24x7.Msp.Read | refused by `api` | MSP third-party integration |
| read | `GET /msp/threshold_profiles/{profile_id}` | 2.1 | Site24x7.Msp.Read | `s247cli api msp/threshold_profiles/{profile_id}` | MSP profile |
| read | `GET /msp/threshold_profiles` | 2.1 | Site24x7.Msp.Read | `s247cli api msp/threshold_profiles` | MSP profile |
| read | `GET /mute_alerts` | 2.0 | Site24x7.Operations.Read | `s247cli api mute_alerts` | Muted alerts |
| read | `GET /notification_profiles/{id}` | 2.0 | Site24x7.Admin.Read | `monitor-profiles notification get` | Notification profile |
| read | `GET /notification_profiles` | 2.0 | Site24x7.Admin.Read | `monitor-profiles notification list` | Notification profile |
| read | `GET /on_call_schedules/{id}` | 2.0 | Site24x7.Admin.Read | `oncall get` | On-call schedule |
| read | `GET /on_call_schedules` | 2.0 | Site24x7.Admin.Read | `oncall list` | On-call schedule |
| read | `GET /reports/outage/{id}` | 2.0 | Site24x7.Reports.Read | `reports outages` | Outage |
| read | `GET /rum/web/view/{application_id}/resources/overview/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/resources/overview/{time_window}` | RUM resource |
| read | `GET /reports/performance/{id}` | 2.0 | Site24x7.Reports.Read | `reports performance` | Performance report |
| read | `GET /rum/web/view/{application_id}/performance/list/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/performance/list/{time_window}` | RUM filterable performance |
| read | `GET /reports/performance/group/{group_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/performance/group/{group_id}` | Performance report |
| read | `GET /reports/performance/type/{monitor_type}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/performance/type/{monitor_type}` | Performance report |
| read | `GET /reports/performance` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/performance` | Performance report |
| read | `GET /monitor/poll_now/{monitor_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | Poll now |
| read | `GET /monitor/status_poll_now/{monitor_id}` | 2.0 | Site24x7.Admin.Read | `s247cli api monitor/status_poll_now/{monitor_id}` | Poll now |
| read | `GET /reports/rbl/all` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/rbl/all` | Security report |
| read | `GET /monitors/rca/{monitor_id}` | 2.0 | Site24x7.Admin.Read | `s247cli api monitors/rca/{monitor_id}` | Root cause analysis |
| read | `GET /rum/web/view/{application_id}/wt/graph/rtandthroughput/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/wt/graph/rtandthroughput/{time_window}` | RUM transaction graph |
| read | `GET /rum/web/view/{application_id}/wt/graph/responsetime/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/wt/graph/responsetime/{time_window}` | RUM transaction graph |
| read | `GET /rum/web/view/{application_id}/graph/responsetime/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/graph/responsetime/{time_window}` | RUM graph data |
| read | `GET /rum/web/view/{application_id}/wt/graph/rtStacked/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/wt/graph/rtStacked/{time_window}` | RUM transaction graph |
| read | `GET /monitors/steps/{monitor_id}` | 2.0 | Site24x7.Admin.Read | `s247cli api monitors/steps/{monitor_id}` | Transaction step |
| read | `GET /announcement` | 2.0 | Site24x7.Reports.Read | `s247cli api announcement` | Status page announcement |
| read | `GET /integration/bigpanda/{service_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | Third-party integration |
| read | `GET /business_hours/{business_hours_id}` | 2.0 | Site24x7.Admin.Read | `s247cli api business_hours/{business_hours_id}` | Business hours |
| read | `GET /rules/{rule_id}` | 2.0 | Site24x7.Admin.Read | `s247cli api rules/{rule_id}` | Configuration rule |
| read | `GET /integration/connectwise/{service_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | Third-party integration |
| read | `GET /email_templates/{template_id}` | 2.0 | Site24x7.Admin.Read | `s247cli api email_templates/{template_id}` | Email template |
| read | `GET /integration/event_bridge/{service_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | Third-party integration |
| read | `GET /integration/fresh_desk/{service_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | Third-party integration |
| read | `GET /integration/fresh_service/{service_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | Third-party integration |
| read | `GET /integration/hipchat/{service_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | Third-party integration |
| read | `GET /monitors/name/{name}` | 2.1 | Site24x7.Admin.Read | `monitors get` | Monitor |
| read | `GET /monitor_groups/status/count/{group_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api monitor_groups/status/count/{group_id}` | Status count |
| read | `GET /monitors/{monitor_id}/monitor_groups` | 2.0 | Site24x7.Admin.Read | `s247cli api monitors/{monitor_id}/monitor_groups` | Monitor group |
| read | `GET /monitor_types/status/count` | 2.0 | Site24x7.Reports.Read | `s247cli api monitor_types/status/count` | Status count |
| read | `GET /monitors/notes/{monitor_id}` | 2.0 | Site24x7.Admin.Read | `s247cli api monitors/notes/{monitor_id}` | Monitor note |
| read | `GET /oauth2_providers/{provider_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | OAuth provider |
| read | `GET /dashboard_views/{id}` | 2.0 | Site24x7.Reports.Read | `dashboards get` | Operations dashboard |
| read | `GET /integration/opsgenie/{service_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | Third-party integration |
| read | `GET /integration/pager_duty/{service_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | Third-party integration |
| read | `GET /resource_profile/{profile_id}` | 2.1 | Site24x7.Admin.Read | `s247cli api resource_profile/{profile_id}` | Resource check profile |
| read | `GET /integration/service_now/{service_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | Third-party integration |
| read | `GET /integration/slack/{service_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | Third-party integration |
| read | `GET /integration/stride/{service_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | Third-party integration |
| read | `GET /subgroups/{group_id}` | 2.0 | Site24x7.Admin.Read | `s247cli api subgroups/{group_id}` | Subgroup |
| read | `GET /integration/telegram/{service_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | Third-party integration |
| read | `GET /threshold_profiles/{id}` | 2.1 | Site24x7.Admin.Read | `monitor-profiles threshold get` | Time-based threshold profile |
| read | `GET /uptime_buttons/{monitor_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api uptime_buttons/{monitor_id}` | Uptime button |
| read | `GET /integration/webhooks/{service_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | Third-party integration |
| read | `GET /integration/zen_desk/{service_id}` | 2.0 | Site24x7.Admin.Read | refused by `api` | Third-party integration |
| read | `GET /rum/web/view/{id}/{time_window}` | 2.0 | Site24x7.Reports.Read | `rum app` | RUM application |
| read | `GET /rum/web/view/userapps/{time_window}` | 2.0 | Site24x7.Reports.Read | `rum apps` | RUM application |
| read | `GET /apminsight/{resource_type}/{resource_id}/bgtxn/{txn_id}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/bgtxn/{txn_id}/{time_window}` | APM transaction |
| read | `GET /apminsight/{resource_type}/{resource_id}/db/{operation_id}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/db/{operation_id}/{time_window}` | APM database operation |
| read | `GET /apminsight/ins/{instance_id}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/ins/{instance_id}/{time_window}` | APM Insight instance |
| read | `GET /apminsight/{resource_type}/{resource_id}/tr/{trace_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/tr/{trace_id}` | APM trace |
| read | `GET /apminsight/{resource_type}/{resource_id}/{txn_type}/{txn_id}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/{txn_type}/{txn_id}/{time_window}` | APM transaction |
| read | `GET /reports/sla_reports/availability` | 2.0 | Site24x7.Reports.Read | `reports sla availability` | SLA report |
| read | `GET /reports/sla_reports/composite` | 2.0 | Site24x7.Reports.Read | `reports sla composite` | SLA report |
| read | `GET /reports/sla_reports/response` | 2.0 | Site24x7.Reports.Read | `reports sla response` | SLA report |
| read | `GET /reports/sla_reports/executive_summary/{group_id}` | 2.0 | Site24x7.Reports.Read | `reports sla summary` | SLA executive summary |
| read | `GET /reports/fqdn/ssl_domain_reports` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/fqdn/ssl_domain_reports` | SSL and domain expiry report |
| read | `GET /reports/ssl_cert/all` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/ssl_cert/all` | Security report |
| read | `GET /monitors/status/count` | 2.0 | Site24x7.Reports.Read | `status` | Status count |
| read | `GET /announcement/{status_viewid}` | 2.0 | Site24x7.Operations.Read | `status-pages announcements` | Status page announcement |
| read | `GET /status_dashboards/{id}` | 2.0 | Site24x7.Reports.Read | `status-pages get` | Status page |
| read | `GET /status_dashboards` | 2.0 | Site24x7.Reports.Read | `status-pages list` | Status page |
| read | `GET /reports/step_summary/group/{group_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/step_summary/group/{group_id}` | Step summary report |
| read | `GET /reports/step_summary/{monitor_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/step_summary/{monitor_id}` | Step summary report |
| read | `GET /bu/business_units/subscriptions` | 2.0 | Site24x7.Bu.Read | `s247cli api bu/business_units/subscriptions` | Business unit |
| read | `GET /subscriptions` | 2.0 | Site24x7.Account.Read | `s247cli api subscriptions` | Subscription |
| read | `GET /msp/customers/subscriptions` | 2.0 | Site24x7.Msp.Read | `s247cli api msp/customers/subscriptions` | MSP customer subscription |
| read | `GET /reports/summary/{monitor_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/summary/{monitor_id}` | Summary report |
| read | `GET /reports/summary/group/{group_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/summary/group/{group_id}` | Summary report |
| read | `GET /reports/summary/type/{monitor_type}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/summary/type/{monitor_type}` | Summary report |
| read | `GET /reports/summary` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/summary` | Summary report |
| read | `GET /tags/{id}` | 2.0 | Site24x7.Admin.Read | `tags get` | Tag |
| read | `GET /tags/{id}/monitors` | 2.0 | Site24x7.Admin.Read | `tags monitors` | Tag |
| read | `GET /tags` | 2.0 | Site24x7.Admin.Read | `tags list` | Tag |
| read | `GET /threshold_profiles/{id}` | 2.1 | Site24x7.Admin.Read | `monitor-profiles threshold get` | Threshold profile |
| read | `GET /threshold_profiles` | 2.1 | Site24x7.Admin.Read | `monitor-profiles threshold list` | Threshold profile |
| read | `GET /rum/web/view/{application_id}/graph/throughput/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/graph/throughput/{time_window}` | RUM graph data |
| read | `GET /rum/web/view/{application_id}/wt/graph/throughput/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/wt/graph/throughput/{time_window}` | RUM transaction graph |
| read | `GET /rum/web/view/{application_id}/geographic/{attribute}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/geographic/{attribute}/{time_window}` | RUM top report |
| read | `GET /rum/web/view/{application_id}/geographic/{attribute}/{country}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/geographic/{attribute}/{country}/{time_window}` | RUM top report |
| read | `GET /rum/web/view/{application_id}/isp/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/isp/{time_window}` | RUM top report |
| read | `GET /reports/availability/top_n/group/{group_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/availability/top_n/group/{group_id}` | Top N availability report |
| read | `GET /reports/availability/top_n/type/{monitor_type}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/availability/top_n/type/{monitor_type}` | Top N availability report |
| read | `GET /reports/availability/top_n` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/availability/top_n` | Top N availability report |
| read | `GET /rum/web/view/{application_id}/geographic/{attribute}/{limit}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/geographic/{attribute}/{limit}/{time_window}` | RUM top report |
| read | `GET /rum/web/view/{application_id}/geographic/{country}/{attribute}/{limit}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/geographic/{country}/{attribute}/{limit}/{time_window}` | RUM top report |
| read | `GET /rum/web/view/{application_id}/isp/{limit}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/isp/{limit}/{time_window}` | RUM top report |
| read | `GET /reports/top_n/{monitor_type}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/top_n/{monitor_type}` | Top N report |
| read | `GET /reports/top_n/{monitor_type}/{attribute_name}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/top_n/{monitor_type}/{attribute_name}` | Top N report |
| read | `GET /rum/web/view/{id}/{time_window}` | 2.0 | Site24x7.Reports.Read | `rum app` | RUM transaction |
| read | `GET /rum/web/view/{application_id}/wt/list/avgRT/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api rum/web/view/{application_id}/wt/list/avgRT/{time_window}` | RUM application metrics |
| read | `GET /users/{id}` | 2.0 | Site24x7.Account.Read | `users get` | User |
| read | `GET /user_groups/{id}` | 2.0 | Site24x7.Admin.Read | `users groups get` | User group |
| read | `GET /user_groups` | 2.0 | Site24x7.Admin.Read | `users groups list` | User group |
| read | `GET /users` | 2.0 | Site24x7.Account.Read | `users list` | User |
| read | `GET /esx_server_details/{esx_server_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api esx_server_details/{esx_server_id}` | VMware ESX/ESXi server metrics |
| read | `GET /apminsight/{resource_type}/{resource_id}/{txn_type}/{txn_id}/graph/{graph_constant}/{time_window}` | 2.0 | Site24x7.Reports.Read | `s247cli api apminsight/{resource_type}/{resource_id}/{txn_type}/{txn_id}/graph/{graph_constant}/{time_window}` | APM graph data |
| read | `GET /reports/website_defacement/{monitor_id}` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/website_defacement/{monitor_id}` | Security report |
| read | `GET /reports/website_defacement/all` | 2.0 | Site24x7.Reports.Read | `s247cli api reports/website_defacement/all` | Security report |
| write | `PUT /integration/thirdparty_service/activate/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |
| write | `PUT /monitors/activate/{monitor_id}` | 2.0 | Site24x7.Operations.Update | not implemented | Monitor |
| write | `POST /milestone` | 2.0 | Site24x7.Admin.Create | not implemented | Milestone marker |
| write | `PUT /pollergroup/updatesettings` | 2.0 | Site24x7.Admin.Update | not implemented | On-premise poller group |
| write | `PUT /monitors/notes/{monitor_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Monitor note |
| write | `POST /reports/comments/{monitor_id}/{outage_id}` | 2.0 | Site24x7.Reports.Create | not implemented | Outage comment |
| write | `PUT /anomaly_settings/{attribute_group_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Anomaly setting |
| write | `PUT /msp/alarms/technician` | 2.0 | Site24x7.Msp.Update | not implemented | Alarm technician |
| write | `PUT /alarms/technician` | 2.0 | Site24x7.Operations.Update | not implemented | Alarm technician |
| write | `POST /it_automation` | 2.0 | Site24x7.Operations.Create | `automations create` | IT automation |
| write | `PUT /monitors/{monitor_id}` | 2.1 | Site24x7.Admin.Update | `automations map` | IT automation |
| write | `PUT /it_automation/{action_id}` | 2.0 | Site24x7.Operations.Update | `automations update` | IT automation |
| write | `PUT /aws/management_actions/analytics/{monitor_id}` | 2.0 | Site24x7.Operations.Update | not implemented | AWS management action |
| write | `PUT /aws/management_actions/ec2/{monitor_id}` | 2.0 | Site24x7.Operations.Update | not implemented | AWS management action |
| write | `PUT /aws/management_actions/lightsail_database/{monitor_id}` | 2.0 | Site24x7.Operations.Update | not implemented | AWS management action |
| write | `PUT /aws/management_actions/lightsail_instance/{monitor_id}` | 2.0 | Site24x7.Operations.Update | not implemented | AWS management action |
| write | `PUT /aws/management_actions/ec2/name/{instance_id}` | 2.0 | Site24x7.Operations.Update | not implemented | AWS management action |
| write | `PUT /aws/management_actions/rds/name/{instance_id}` | 2.0 | Site24x7.Operations.Update | not implemented | AWS management action |
| write | `PUT /aws/management_actions/rds/{monitor_id}` | 2.0 | Site24x7.Operations.Update | not implemented | AWS management action |
| write | `PUT /poller/{primary_poller_id}/configure_ha_poller/{failover_poller_id}` | 2.0 | Site24x7.Admin.Update | not implemented | On-premise poller |
| write | `PUT /monitors/bulk_action` | 2.0 | Site24x7.Admin.Update | not implemented | Bulk action |
| write | `POST /applog/logtype` | 2.0 | Site24x7.Operations.Create | not implemented | Log type |
| write | `POST /applog/log_profiles` | 2.0 | Site24x7.Operations.Create | not implemented | Log profile |
| write | `POST /reports/custom` | 2.0 | Site24x7.Reports.Create | not implemented | Custom report |
| write | `POST /reports/custom/global_benchmark_report` | 2.0 | Site24x7.Reports.Create | not implemented | Custom report |
| write | `POST /status_dashboards` | 2.0 | Site24x7.Reports.Create | not implemented | Status page |
| write | `POST /apminsight/agent_config_profile` | 2.0 | Site24x7.Admin.Create | not implemented | APM agent configuration profile |
| write | `POST /announcement/{status_viewid}` | 2.0 | Site24x7.Operations.Create | not implemented | Status page announcement |
| write | `POST /attribute_groups` | 2.0 | Site24x7.Admin.Create | not implemented | Attribute alert group |
| write | `POST /integration/bigpanda` | 2.0 | Site24x7.Admin.Create | not implemented | Third-party integration |
| write | `POST /business_hours` | 2.0 | Site24x7.Admin.Create | not implemented | Business hours |
| write | `POST /integration/connectwise` | 2.0 | Site24x7.Admin.Create | not implemented | Third-party integration |
| write | `POST /credential_profile` | 2.0 | Site24x7.Admin.Create | not implemented | Credential profile |
| write | `POST /email_templates` | 2.0 | Site24x7.Admin.Create | not implemented | Email template |
| write | `POST /integration/event_bridge` | 2.0 | Site24x7.Admin.Create | not implemented | Third-party integration |
| write | `POST /integration/fresh_desk` | 2.0 | Site24x7.Admin.Create | not implemented | Third-party integration |
| write | `POST /integration/fresh_service` | 2.0 | Site24x7.Admin.Create | not implemented | Third-party integration |
| write | `POST /global_parameters` | 2.0 | Site24x7.Admin.Create | not implemented | Global parameter |
| write | `POST /integration/hipchat` | 2.0 | Site24x7.Admin.Create | not implemented | Third-party integration |
| write | `POST /location_profiles` | 2.0 | Site24x7.Admin.Create | not implemented | Location profile |
| write | `POST /monitors` | 2.1 | Site24x7.Admin.Create | not implemented | Monitor |
| write | `POST /monitor_groups` | 2.1 | Site24x7.Admin.Create | not implemented | Monitor group |
| write | `POST /users` | 2.0 | Site24x7.Account.Create | not implemented | User |
| write | `POST /notification_profiles` | 2.0 | Site24x7.Admin.Create | not implemented | Notification profile |
| write | `POST /oauth2_providers` | 2.0 | Site24x7.Admin.Create | not implemented | OAuth provider |
| write | `POST /on_call_schedules` | 2.0 | Site24x7.Admin.Create | not implemented | On-call schedule |
| write | `POST /monitors` | 2.0 | Site24x7.Admin.Create | not implemented | On-premise poller group |
| write | `POST /dashboard_views` | 2.0 | Site24x7.Reports.Create | not implemented | Operations dashboard |
| write | `POST /integration/opsgenie` | 2.0 | Site24x7.Admin.Create | not implemented | Third-party integration |
| write | `PUT /reports/outage/name/{display_name}` | 2.0 | Site24x7.Reports.Update | not implemented | Outage |
| write | `PUT /reports/outage/{monitor_id}` | 2.0 | Site24x7.Reports.Update | not implemented | Outage |
| write | `POST /integration/pager_duty` | 2.0 | Site24x7.Admin.Create | not implemented | Third-party integration |
| write | `POST /resource_profile` | 2.1 | Site24x7.Admin.Create | not implemented | Resource check profile |
| write | `POST /integration/service_now` | 2.0 | Site24x7.Admin.Create | not implemented | Third-party integration |
| write | `POST /sla_settings` | 2.0 | Site24x7.Admin.Create | not implemented | SLA setting |
| write | `POST /integration/slack` | 2.0 | Site24x7.Admin.Create | not implemented | Third-party integration |
| write | `POST /integration/stride` | 2.0 | Site24x7.Admin.Create | not implemented | Third-party integration |
| write | `POST /subgroups` | 2.0 | Site24x7.Admin.Create | not implemented | Subgroup |
| write | `POST /tags` | 2.0 | Site24x7.Admin.Create | not implemented | Tag |
| write | `POST /integration/telegram` | 2.0 | Site24x7.Admin.Create | not implemented | Third-party integration |
| write | `POST /threshold_profiles` | 2.1 | Site24x7.Admin.Create | not implemented | Threshold profile |
| write | `POST /threshold_profiles` | 2.0 | Site24x7.Admin.Create | not implemented | Time-based threshold profile |
| write | `POST /uptime_buttons` | 2.0 | Site24x7.Reports.Create | not implemented | Uptime button |
| write | `POST /user_groups` | 2.0 | Site24x7.Admin.Create | not implemented | User group |
| write | `POST /jwt` | 2.0 | Site24x7.Admin.Create | not implemented | Web token |
| write | `POST /integration/webhooks` | 2.0 | Site24x7.Admin.Create | not implemented | Third-party integration |
| write | `POST /integration/zen_desk` | 2.0 | Site24x7.Admin.Create | not implemented | Third-party integration |
| write | `DELETE /milestone` | 2.0 | Site24x7.Admin.Delete | not implemented | Milestone marker |
| write | `DELETE /status_dashboards/{status_viewid}` | 2.0 | Site24x7.Reports.Delete | not implemented | Status page |
| write | `DELETE /threshold_profiles/{profile_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Threshold profile |
| write | `DELETE /threshold_profiles/{profile_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Time-based threshold profile |
| write | `DELETE /apminsight/app/{application_id}/tr` | 2.0 | Site24x7.Admin.Delete | not implemented | APM trace |
| write | `DELETE /announcement/{status_viewid}/{announcement_id}` | 2.0 | Site24x7.Operations.Delete | not implemented | Status page announcement |
| write | `DELETE /credential_profile/{profile_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Credential profile |
| write | `DELETE /location_profiles/{profile_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Location profile |
| write | `DELETE /apminsight/app/{application_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | APM Insight application |
| write | `DELETE /attribute_groups/{group_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Attribute alert group |
| write | `DELETE /it_automation/{action_id}` | 2.0 | Site24x7.Operations.Delete | not implemented | IT automation |
| write | `DELETE /business_hours/{business_hours_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Business hours |
| write | `DELETE /reports/comments/{monitor_id}/{outage_id}` | 2.0 | Site24x7.Reports.Delete | not implemented | Outage comment |
| write | `DELETE /apminsight/agent_config_profile/{profile_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | APM agent configuration profile |
| write | `DELETE /rules/{rule_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Configuration rule |
| write | `DELETE /reports/custom/{report_id}` | 2.0 | Site24x7.Reports.Delete | not implemented | Custom report |
| write | `DELETE /email_templates/{template_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Email template |
| write | `DELETE /global_parameters/{parameter_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Global parameter |
| write | `DELETE /apminsight/ins/{instance_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | APM Insight instance |
| write | `DELETE /integration/thirdparty_service/{service_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Third-party integration |
| write | `DELETE /applog/log_profiles/{profile_id}` | 2.0 | Site24x7.Operations.Delete | not implemented | Log profile |
| write | `DELETE /applog/logtype/{logtype_id}` | 2.0 | Site24x7.Operations.Delete | not implemented | Log type |
| write | `DELETE /monitors/{monitor_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Monitor |
| write | `DELETE /monitors/name/{display_name}` | 2.0 | Site24x7.Admin.Delete | not implemented | Monitor |
| write | `DELETE /monitor_groups/{group_id}` | 2.1 | Site24x7.Admin.Delete | not implemented | Monitor group |
| write | `DELETE /monitors` | 2.0 | Site24x7.Admin.Delete | not implemented | Monitor |
| write | `DELETE /monitors/notes/{monitor_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Monitor note |
| write | `DELETE /notification_profiles/{profile_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Notification profile |
| write | `DELETE /oauth2_providers/{provider_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | OAuth provider |
| write | `DELETE /on_call_schedules/{on_call_schedule_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | On-call schedule |
| write | `DELETE /dashboard_views/{dashboard_viewid}` | 2.0 | Site24x7.Reports.Delete | not implemented | Operations dashboard |
| write | `DELETE /reports/outage/{monitor_id}/{outage_id}` | 2.0 | Site24x7.Reports.Delete | not implemented | Outage |
| write | `DELETE /scheduled_reports/{report_id}` | 2.0 | Site24x7.Reports.Delete | not implemented | Scheduled report |
| write | `DELETE /apminsight/{resource_type}/{resource_id}/tr/{instance_id}_{txn_id}_{collection_time}` | 2.0 | Site24x7.Admin.Delete | not implemented | APM trace |
| write | `DELETE /sla_settings/{sla_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | SLA setting |
| write | `DELETE /subgroups/{group_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Subgroup |
| write | `DELETE /tags/{tag_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Tag |
| write | `DELETE /uptime_buttons/{monitor_id}` | 2.0 | Site24x7.Reports.Delete | not implemented | Uptime button |
| write | `DELETE /users/{user_id}` | 2.0 | Site24x7.Account.Delete | not implemented | User |
| write | `DELETE /user_groups/{user_group_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | User group |
| write | `DELETE /jwt/{token_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Web token |
| write | `DELETE /monitors/client_certificate/{monitor_id}` | 2.0 | Site24x7.Admin.Delete | not implemented | Monitor |
| write | `PUT /monitors/uptime_check/disable/{monitor_id}` | 2.0 | Site24x7.Operations.Update | not implemented | Monitor |
| write | `PUT /monitors/client_certificate/{monitor_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Monitor |
| write | `PUT /monitors/uptime_check/enable/{monitor_id}` | 2.0 | Site24x7.Operations.Update | not implemented | Monitor |
| write | `PUT /end_maintenance` | 2.0 | Site24x7.Operations.Update | not implemented | Scheduled maintenance |
| write | `PUT /end_maintenance/name` | 2.0 | Site24x7.Operations.Update | not implemented | Scheduled maintenance |
| write | `PUT /it_automation/execute` | 2.0 | Site24x7.Operations.Update | not implemented | IT automation |
| write | `POST /maintenance` | 2.0 | Site24x7.Operations.Create | `maintenance create` | Scheduled maintenance |
| write | `DELETE /maintenance/{maintenance_id}` | 2.0 | Site24x7.Operations.Delete | `maintenance delete` | Scheduled maintenance |
| write | `PUT /maintenance/{maintenance_id}` | 2.0 | Site24x7.Operations.Update | `maintenance update` | Scheduled maintenance |
| write | `POST /apminsight/app/{application_id}/manage` | 2.0 | Site24x7.Admin.Create | not implemented | APM Insight application |
| write | `POST /apminsight/ins/{instance_id}/manage` | 2.0 | Site24x7.Admin.Create | not implemented | APM Insight instance |
| write | `PUT /reports/mark_downtime/{monitor_id}/{outage_id}` | 2.0 | Site24x7.Reports.Update | not implemented | Outage |
| write | `PUT /reports/mark_maintenance/{monitor_id}/{outage_id}` | 2.0 | Site24x7.Reports.Update | not implemented | Outage |
| write | `PUT /reports/custom/{report_id}` | 2.0 | Site24x7.Reports.Update | not implemented | Custom report |
| write | `PUT /reports/custom/global_benchmark_report/{report_id}` | 2.0 | Site24x7.Reports.Update | not implemented | Custom report |
| write | `POST /msp/email_templates` | 2.0 | Site24x7.Msp.Create | not implemented | MSP profile |
| write | `DELETE /msp/email_templates/{template_id}` | 2.0 | Site24x7.Msp.Delete | not implemented | MSP profile |
| write | `PUT /msp/email_templates/{template_id}` | 2.0 | Site24x7.Msp.Update | not implemented | MSP profile |
| write | `POST /msp/location_profiles` | 2.0 | Site24x7.Msp.Create | not implemented | MSP profile |
| write | `DELETE /msp/location_profiles/{profile_id}` | 2.0 | Site24x7.Msp.Delete | not implemented | MSP profile |
| write | `PUT /msp/location_profiles/{profile_id}` | 2.0 | Site24x7.Msp.Update | not implemented | MSP profile |
| write | `POST /msp/notification_profiles` | 2.0 | Site24x7.Msp.Create | not implemented | MSP profile |
| write | `DELETE /msp/notification_profiles/{profile_id}` | 2.0 | Site24x7.Msp.Delete | not implemented | MSP profile |
| write | `PUT /msp/notification_profiles/{profile_id}` | 2.0 | Site24x7.Msp.Update | not implemented | MSP profile |
| write | `POST /msp/integration/connectwise` | 2.0 | Site24x7.Msp.Create | not implemented | MSP third-party integration |
| write | `PUT /msp/integration/connectwise/{service_id}` | 2.0 | Site24x7.Msp.Update | not implemented | MSP third-party integration |
| write | `POST /msp/integration/fresh_service` | 2.0 | Site24x7.Msp.Create | not implemented | MSP third-party integration |
| write | `PUT /msp/integration/fresh_service/{service_id}` | 2.0 | Site24x7.Msp.Update | not implemented | MSP third-party integration |
| write | `POST /msp/integration/opsgenie` | 2.0 | Site24x7.Msp.Create | not implemented | MSP third-party integration |
| write | `PUT /msp/integration/opsgenie/{service_id}` | 2.0 | Site24x7.Msp.Update | not implemented | MSP third-party integration |
| write | `POST /msp/integration/pager_duty` | 2.0 | Site24x7.Msp.Create | not implemented | MSP third-party integration |
| write | `PUT /msp/integration/pager_duty/{service_id}` | 2.0 | Site24x7.Msp.Update | not implemented | MSP third-party integration |
| write | `POST /msp/integration/service_now` | 2.0 | Site24x7.Msp.Create | not implemented | MSP third-party integration |
| write | `PUT /msp/integration/service_now/{service_id}` | 2.0 | Site24x7.Msp.Update | not implemented | MSP third-party integration |
| write | `POST /msp/integration/slack` | 2.0 | Site24x7.Msp.Create | not implemented | MSP third-party integration |
| write | `PUT /msp/integration/slack/{service_id}` | 2.0 | Site24x7.Msp.Update | not implemented | MSP third-party integration |
| write | `POST /msp/integration/telegram` | 2.0 | Site24x7.Msp.Create | not implemented | MSP third-party integration |
| write | `PUT /msp/integration/telegram/{service_id}` | 2.0 | Site24x7.Msp.Update | not implemented | MSP third-party integration |
| write | `DELETE /msp/integration/thirdparty_service/{service_id}` | 2.0 | Site24x7.Msp.Delete | not implemented | MSP third-party integration |
| write | `POST /msp/integration/webhooks` | 2.0 | Site24x7.Msp.Create | not implemented | MSP third-party integration |
| write | `PUT /msp/integration/webhooks/{service_id}` | 2.0 | Site24x7.Msp.Update | not implemented | MSP third-party integration |
| write | `POST /msp/integration/zen_desk` | 2.0 | Site24x7.Msp.Create | not implemented | MSP third-party integration |
| write | `PUT /msp/integration/zen_desk/{service_id}` | 2.0 | Site24x7.Msp.Update | not implemented | MSP third-party integration |
| write | `POST /msp/threshold_profiles` | 2.1 | Site24x7.Msp.Create | not implemented | MSP profile |
| write | `DELETE /msp/threshold_profiles/{profile_id}` | 2.1 | Site24x7.Msp.Delete | not implemented | MSP profile |
| write | `PUT /msp/threshold_profiles/{profile_id}` | 2.1 | Site24x7.Msp.Update | not implemented | MSP profile |
| write | `PUT /mute_alerts` | 2.0 | Site24x7.Operations.Update | not implemented | Muted alerts |
| write | `DELETE /unmute_alerts` | 2.0 | Site24x7.Operations.Delete | not implemented | Muted alerts |
| write | `PUT /monitors/pollergroup/redistribute/{poller_group_id}` | 2.0 | Site24x7.Admin.Update | not implemented | On-premise poller group |
| write | `PUT /rules/run_rule/{rule_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Configuration rule |
| write | `POST /scheduled_reports` | 2.0 | Site24x7.Reports.Create | not implemented | Scheduled report |
| write | `POST /start_maintenance` | 2.0 | Site24x7.Operations.Create | not implemented | Scheduled maintenance |
| write | `POST /start_maintenance/name` | 2.0 | Site24x7.Operations.Create | not implemented | Scheduled maintenance |
| write | `PUT /integration/thirdparty_service/suspend/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |
| write | `PUT /monitors/suspend/{monitor_id}` | 2.0 | Site24x7.Operations.Update | not implemented | Monitor |
| write | `POST /apminsight/app/{application_id}/unmanage` | 2.0 | Site24x7.Admin.Create | not implemented | APM Insight application |
| write | `POST /apminsight/ins/{instance_id}/unmanage` | 2.0 | Site24x7.Admin.Create | not implemented | APM Insight instance |
| write | `PUT /unmute_specific_alerts` | 2.0 | Site24x7.Operations.Update | not implemented | Muted alerts |
| write | `PUT /credential_profile/{profile_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Credential profile |
| write | `PUT /location_profiles/{profile_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Location profile |
| write | `PUT /status_dashboards/{status_viewid}` | 2.0 | Site24x7.Reports.Update | not implemented | Status page |
| write | `PUT /apminsight/agent_config_profile/{profile_id}` | 2.0 | Site24x7.Admin.Update | not implemented | APM agent configuration profile |
| write | `PUT /announcement/{status_viewid}/{announcement_id}` | 2.0 | Site24x7.Operations.Update | not implemented | Status page announcement |
| write | `PUT /attribute_groups/{group_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Attribute alert group |
| write | `PUT /integration/bigpanda/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |
| write | `PUT /business_hours/{business_hours_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Business hours |
| write | `PUT /integration/connectwise/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |
| write | `PUT /applog/logtype/{logtype_id}` | 2.0 | Site24x7.Operations.Update | not implemented | Log type |
| write | `PUT /email_templates/{template_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Email template |
| write | `PUT /integration/event_bridge/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |
| write | `PUT /integration/fresh_desk/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |
| write | `PUT /integration/fresh_service/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |
| write | `PUT /global_parameters/{parameter_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Global parameter |
| write | `PUT /integration/hipchat/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |
| write | `PUT /bu/business_units/license/{user_id}` | 2.0 | Site24x7.Bu.Update | not implemented | Business unit |
| write | `PUT /applog/log_profiles/{profile_id}` | 2.0 | Site24x7.Operations.Update | not implemented | Log profile |
| write | `PUT /milestone` | 2.0 | Site24x7.Admin.Update | not implemented | Milestone marker |
| write | `PUT /monitor_groups/{group_id}` | 2.1 | Site24x7.Admin.Update | not implemented | Monitor group |
| write | `PUT /monitor_groups/add_monitors` | 2.0 | Site24x7.Admin.Update | not implemented | Monitor group |
| write | `PUT /monitor_groups/add_monitors/name` | 2.0 | Site24x7.Admin.Update | not implemented | Monitor group |
| write | `PUT /monitors/{monitor_id}/monitor_groups` | 2.0 | Site24x7.Admin.Update | not implemented | Monitor group |
| write | `PUT /notification_profiles/{profile_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Notification profile |
| write | `PUT /oauth2_providers/{provider_id}` | 2.0 | Site24x7.Admin.Update | not implemented | OAuth provider |
| write | `PUT /on_call_schedules/{on_call_schedule_id}` | 2.0 | Site24x7.Admin.Update | not implemented | On-call schedule |
| write | `PUT /dashboard_views/{dashboard_viewid}` | 2.0 | Site24x7.Reports.Update | not implemented | Operations dashboard |
| write | `PUT /integration/opsgenie/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |
| write | `PUT /reports/comments/{monitor_id}/{outage_id}` | 2.0 | Site24x7.Reports.Update | not implemented | Outage comment |
| write | `PUT /reports/comments/{monitor_id}/{outage_id}/{comment_id}` | 2.0 | Site24x7.Reports.Update | not implemented | Outage comment |
| write | `PUT /integration/pager_duty/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |
| write | `PUT /resource_profile/{profile_id}` | 2.1 | Site24x7.Admin.Update | not implemented | Resource check profile |
| write | `PUT /scheduled_reports/{report_id}` | 2.0 | Site24x7.Reports.Update | not implemented | Scheduled report |
| write | `PUT /integration/service_now/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |
| write | `PUT /sla_settings/{sla_id}` | 2.0 | Site24x7.Admin.Update | not implemented | SLA setting |
| write | `PUT /integration/slack/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |
| write | `PUT /subgroups/{group_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Subgroup |
| write | `PUT /tags/{tag_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Tag |
| write | `PUT /integration/telegram/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |
| write | `PUT /threshold_profiles/{profile_id}` | 2.1 | Site24x7.Admin.Update | not implemented | Threshold profile |
| write | `PUT /threshold_profiles/{profile_id}` | 2.1 | Site24x7.Admin.Update | not implemented | Time-based threshold profile |
| write | `PUT /uptime_buttons/{monitor_id}` | 2.0 | Site24x7.Reports.Update | not implemented | Uptime button |
| write | `PUT /users/{user_id}` | 2.0 | Site24x7.Account.Update | not implemented | User |
| write | `PUT /user_groups/{user_group_id}` | 2.0 | Site24x7.Admin.Update | not implemented | User group |
| write | `PUT /jwt/{token_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Web token |
| write | `PUT /integration/webhooks/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |
| write | `PUT /integration/stride/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |
| write | `PUT /integration/zen_desk/{service_id}` | 2.0 | Site24x7.Admin.Update | not implemented | Third-party integration |

