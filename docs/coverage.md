# API coverage

Every one of the 86 groups of the Site24x7 API reference (https://www.site24x7.com/help/api/) and how s247cli covers it.

| Status | Meaning |
|---|---|
| command | s247cli has a command for it |
| api only | no command; read it with `s247cli api <path>` |
| refused | `s247cli api` refuses the GET: it returns a secret or has a side effect |
| skipped | no GET endpoint, or only a request-body reference |

29 commands, 48 api only, 2 refused, 7 skipped.

| # | Group | Status | Command(s) or reason |
|---|---|---|---|
| 1 | Introduction | skipped | No endpoints. |
| 2 | Getting Started | command | `auth login`, `auth status`, `auth refresh` and `auth logout`. `device_key` is refused (secret). `monitor_type_constants` via `api`. |
| 3 | Monitor Parameters | skipped | Request-body reference only, no endpoints. |
| 4 | Monitors | command | `monitors list`, `monitors get`. `mute_alerts`, `monitors/{id}/monitor_groups` and `status_poll_now` via `api`. `monitor/poll_now` and `aws/external_id` are refused (side effects). |
| 5 | VMware ESX/ESXi Server Metric Details | api only | Per-server metric details. |
| 6 | Current Status | command | `status`. Group and type counts via `api`. |
| 7 | Basic Availability | api only | Wrong while an outage is open and the window ends before now, so `reports availability` uses the summary endpoint instead. |
| 8 | MSP | command | `msp customers`, `msp monitors`, `msp status` and `msp counts` (scope `Site24x7.Msp.Read`). Per-MSP profiles, templates and audit via `api`. `msp/integration` is refused (secrets). Assign technician is a write. |
| 9 | Business Units | api only | `Bu.Read`, niche. |
| 10 | Summary Reports | api only | Summary reports. |
| 11 | Availability Summary Reports | command | `reports availability <monitor_id>`. Group, type and tag forms via `api`. |
| 12 | Step Summary Reports | api only | Step summary reports. |
| 13 | Busy Hours Report | api only | Busy hours report. |
| 14 | Health Trend Report | api only | Health trend report. |
| 15 | Forecast Reports | api only | Forecast reports. |
| 16 | Top N Reports | api only | Top N reports. |
| 17 | Top N Availability Reports | api only | Top N availability reports. |
| 18 | Bottom N Reports | api only | Bottom N reports. |
| 19 | Performance Reports | command | `reports performance <monitor_id>`. |
| 20 | Custom Reports | api only | Custom reports. |
| 21 | FQDN Report | api only | FQDN report. |
| 22 | Outage and Alarms | command | `reports outages`, `reports alarms`. |
| 23 | SLA Reports | command | `reports sla availability`, `reports sla response`, `reports sla composite` and `reports sla summary`. |
| 24 | Security Reports | api only | Security reports. |
| 25 | Log Report | command | `logs monitor`. |
| 26 | RCA Report | api only | RCA report. |
| 27 | Monitor Groups | command | `monitors groups list` and `monitors groups get`. |
| 28 | Subgroups | api only | Subgroups. `monitors groups list --subgroups` lists them. |
| 29 | Business View | command | `monitors groups view <group_id>`. |
| 30 | Users | command | `users list` and `users get`. Scope `Site24x7.Account.Read`. Email only with `--email`. |
| 31 | User Groups | command | `users groups list` and `users groups get`. |
| 32 | Attribute Alert Groups | api only | Attribute alert groups. |
| 33 | On-Call Schedules | command | `oncall list` and `oncall get`. |
| 34 | Location Profiles | command | `monitor-profiles location list` and `monitor-profiles location get`. |
| 35 | Threshold Parameters | skipped | Request-body reference only, no endpoints. |
| 36 | Threshold Profiles | command | `monitor-profiles threshold list` and `monitor-profiles threshold get`. |
| 37 | Time-based Threshold Profiles | command | `monitor-profiles threshold list` and `monitor-profiles threshold get`. Same endpoint as 36; `profile_type` 3 is time based. |
| 38 | Enhanced Notification Profiles | command | `monitor-profiles notification list` and `monitor-profiles notification get`. |
| 39 | Resource Checks Profiles | api only | Get by ID only. |
| 40 | Resource Checks Parameters | skipped | Request-body reference only, no endpoints. |
| 41 | OAuth Providers | refused | `oauth2_providers` returns client secrets. |
| 42 | Web Tokens | refused | `jwt` returns web tokens and credentials. |
| 43 | Email Templates | api only | Email templates. |
| 44 | Global Parameters | api only | Global parameters. |
| 45 | Audit Logs | command | `audit list`. |
| 46 | IT Automation Parameters | skipped | Request-body reference only, no endpoints. |
| 47 | IT Automation | command | `automations list` and `automations get`. Writes: `automations create`, `automations update` and `automations map`. |
| 48 | IT Automation Logs | command | `automations logs`. |
| 49 | Third-Party Integrations | api only | Third-party integrations. `integration/*` is refused (service keys and tokens). |
| 50 | Tags | command | `tags list`, `tags get` and `tags monitors`. |
| 51 | Configuration Rules | api only | Configuration rules. |
| 52 | Bulk Action | api only | Bulk action. |
| 53 | Schedule Maintenances | command | `maintenance list` and `maintenance get`. Writes: `maintenance create`, `maintenance update` and `maintenance delete`. |
| 54 | Business Hours | api only | Business hours. |
| 55 | Scheduled Reports | api only | Scheduled reports. |
| 56 | Milestone Markers | api only | Milestone markers. |
| 57 | SLA Settings | api only | SLA settings. |
| 58 | Status Pages | command | `status-pages list`, `status-pages get` and `status-pages announcements`. |
| 59 | Operations Dashboards | command | `dashboards list` and `dashboards get`. |
| 60 | Uptime Buttons | api only | Uptime buttons. |
| 61 | Subscriptions | api only | Subscriptions. |
| 62 | Anomaly | command | `anomalies list`, `anomalies monitor` and `anomalies group`. |
| 63 | APM Insight Applications | command | `apm apps` and `apm app`. |
| 64 | APM Insight Instances | command | `apm instances`. |
| 65 | APM Insight Metrics | api only | APM Insight metrics. |
| 66 | APM Insight Traces | api only | APM Insight traces. |
| 67 | APM Insight Reports | api only | APM Insight reports. |
| 68 | APM Insight JVM and IIS Metrics | api only | APM Insight JVM and IIS metrics. |
| 69 | APM Insight Agent Configurations | api only | APM Insight agent configurations. |
| 70 | RUM Applications | command | `rum apps` and `rum app`. |
| 71 | RUM Application Metrics | api only | RUM application metrics. |
| 72 | RUM Application Filterable Performance | api only | RUM filterable performance. |
| 73 | RUM Application Top 10 Report | api only | RUM top 10 report. |
| 74 | RUM Application Top N Report | api only | RUM top N report. |
| 75 | RUM Application Graph Data | api only | RUM graph data. |
| 76 | RUM Individual Transaction Details | api only | RUM individual transaction details. |
| 77 | RUM Individual Transaction Graphs | api only | RUM individual transaction graphs. |
| 78 | RUM JS Errors | api only | RUM JS errors. |
| 79 | RUM Resources | api only | RUM resources. |
| 80 | Azure | api only | Azure inventory. |
| 81 | Note | api only | Note. |
| 82 | AppLog Log Types | api only | AppLog log types. |
| 83 | AppLog Log Profiles | api only | AppLog log profiles. |
| 84 | Credential Profiles | api only | Credential profiles. |
| 85 | On-Premise Poller | skipped | Write only, no GET. |
| 86 | On-Premise Poller Group | skipped | Write only, no GET. |

## Using api only groups

```sh
s247cli api <path> -q key=value
s247cli api /monitors/status/count
```

`api` takes any documented GET path, relative to the API base, and the same `-q key=value` pairs the reference lists. It sends GET only, always with the same login, and refuses the paths marked refused above with exit 2 and the code `side_effect_get` or `secret_get`. Check `s247cli schema api` for the details.

Writes are not in this table. They are the `maintenance`, `automations` and `apply` write commands, which are dry runs unless `--yes` is given. See `docs/STATUS.md`.

The commands of groups 8, 23, 29 to 31, 33, 34, 36 to 38, 45, 47, 48, 50, 53, 58, 62 to 64 and 70 were built from the docs samples in `testdata/fixtures/docs` and were not called against a live account. `testdata/docs/t8_endpoints.md` lists them.
