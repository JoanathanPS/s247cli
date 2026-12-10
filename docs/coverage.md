# API coverage

Every one of the 86 groups of the Site24x7 API reference (https://www.site24x7.com/help/api/) and how s247cli covers it.

Generated from `ontology/coverage.yaml` with `s247cli explain --export coverage`. Do not edit it by hand.
The same data is in the ontology catalog: [CATALOG.md](ontology/CATALOG.md) and [catalog.html](ontology/catalog.html).

| Status | Meaning |
|---|---|
| command | s247cli has a command for it |
| api only | no command; read it with `s247cli api <path>` |
| refused | `s247cli api` refuses the GET: it returns a secret or has a side effect |
| skipped | no GET endpoint, or only a request-body reference |

29 commands, 48 api only, 2 refused, 7 skipped.

| # | Group | Status | Command(s) or reason | Mappings |
|---|---|---|---|---|
| 1 | Introduction | skipped | No endpoints. | 0 read, 0 write |
| 2 | Getting Started | command | `auth login`, `auth status`, `auth refresh` and `auth logout`. `device_key` is refused (secret). `monitor_type_constants` via `api`. | 3 read, 0 write |
| 3 | Monitor Parameters | api only | Request-body reference for creating and updating monitors. One GET, `monitors/steps/{monitor_id}` (transaction monitor steps), via `api`. | 1 read, 0 write |
| 4 | Monitors | command | `monitors list`, `monitors get`. `mute_alerts`, `monitors/{id}/monitor_groups` and `status_poll_now` via `api`. `monitor/poll_now` and `aws/external_id` are refused (side effects). | 8 read, 22 write |
| 5 | VMware ESX/ESXi Server Metric Details | api only | Per-server metric details. | 1 read, 0 write |
| 6 | Current Status | command | `status`. Group and type counts via `api`. | 7 read, 0 write |
| 7 | Basic Availability | api only | Wrong while an outage is open and the window ends before now, so `reports availability` uses the summary endpoint instead. | 5 read, 0 write |
| 8 | MSP | command | `msp customers`, `msp monitors`, `msp status` and `msp counts` (scope `Site24x7.Msp.Read`). Per-MSP profiles, templates and audit via `api`. `msp/integration` is refused (secrets). Assign technician is a write. | 23 read, 32 write |
| 9 | Business Units | api only | `Bu.Read`, niche. | 1 read, 1 write |
| 10 | Summary Reports | api only | Summary reports. | 4 read, 0 write |
| 11 | Availability Summary Reports | command | `reports availability <monitor_id>`. Group, type and tag forms via `api`. | 5 read, 0 write |
| 12 | Step Summary Reports | api only | Step summary reports. | 2 read, 0 write |
| 13 | Busy Hours Report | api only | Busy hours report. | 1 read, 0 write |
| 14 | Health Trend Report | api only | Health trend report. | 4 read, 0 write |
| 15 | Forecast Reports | api only | Forecast reports. | 2 read, 0 write |
| 16 | Top N Reports | api only | Top N reports. | 2 read, 0 write |
| 17 | Top N Availability Reports | api only | Top N availability reports. | 3 read, 0 write |
| 18 | Bottom N Reports | api only | Bottom N reports. | 2 read, 0 write |
| 19 | Performance Reports | command | `reports performance <monitor_id>`. Group, type and all-monitor forms via `api`. | 4 read, 0 write |
| 20 | Custom Reports | skipped | Write only: create, modify and delete custom and global benchmark reports. No GET. | 0 read, 5 write |
| 21 | FQDN Report | api only | FQDN report. | 1 read, 0 write |
| 22 | Outage and Alarms | command | `reports outages`, `reports alarms`. | 11 read, 10 write |
| 23 | SLA Reports | command | `reports sla availability`, `reports sla response`, `reports sla composite` and `reports sla summary`. | 4 read, 0 write |
| 24 | Security Reports | api only | Security reports. | 5 read, 0 write |
| 25 | Log Report | command | `logs monitor`. | 1 read, 0 write |
| 26 | RCA Report | api only | RCA report. | 1 read, 0 write |
| 27 | Monitor Groups | command | `monitors groups list` and `monitors groups get`. | 2 read, 5 write |
| 28 | Subgroups | api only | Subgroups. `monitors groups list --subgroups` lists them. | 1 read, 3 write |
| 29 | Business View | command | `monitors groups view <group_id>`. | 1 read, 0 write |
| 30 | Users | command | `users list` and `users get`. Scope `Site24x7.Account.Read`. Email only with `--email`. | 2 read, 3 write |
| 31 | User Groups | command | `users groups list` and `users groups get`. | 2 read, 3 write |
| 32 | Attribute Alert Groups | api only | Attribute alert groups. | 2 read, 3 write |
| 33 | On-Call Schedules | command | `oncall list` and `oncall get`. | 2 read, 3 write |
| 34 | Location Profiles | command | `monitor-profiles location list` and `monitor-profiles location get`. | 3 read, 3 write |
| 35 | Threshold Parameters | skipped | Request-body reference only, no endpoints. | 0 read, 0 write |
| 36 | Threshold Profiles | command | `monitor-profiles threshold list` and `monitor-profiles threshold get`. | 2 read, 3 write |
| 37 | Time-based Threshold Profiles | command | `monitor-profiles threshold list` and `monitor-profiles threshold get`. Same endpoint as 36; `profile_type` 3 is time based. | 1 read, 3 write |
| 38 | Enhanced Notification Profiles | command | `monitor-profiles notification list` and `monitor-profiles notification get`. | 2 read, 3 write |
| 39 | Resource Checks Profiles | api only | Get by ID only. | 1 read, 2 write |
| 40 | Resource Checks Parameters | skipped | Request-body reference only, no endpoints. | 0 read, 0 write |
| 41 | OAuth Providers | refused | `oauth2_providers` returns client secrets. | 2 read, 3 write |
| 42 | Web Tokens | refused | `jwt` returns web tokens and credentials. | 1 read, 3 write |
| 43 | Email Templates | api only | Email templates. | 2 read, 3 write |
| 44 | Global Parameters | api only | Global parameters. | 1 read, 3 write |
| 45 | Audit Logs | command | `audit list`. | 1 read, 0 write |
| 46 | IT Automation Parameters | skipped | Request-body reference only, no endpoints. | 0 read, 0 write |
| 47 | IT Automation | command | `automations list` and `automations get`. Writes: `automations create` and `automations update`. `automations map` exists but is disabled (hidden, not_enabled) until it is live-tested on a test monitor. | 2 read, 4 write |
| 48 | IT Automation Logs | command | `automations logs`. | 1 read, 0 write |
| 49 | Third-Party Integrations | api only | Third-party integrations. `integration/*` is refused (service keys and tokens). | 15 read, 31 write |
| 50 | Tags | command | `tags list`, `tags get` and `tags monitors`. | 3 read, 3 write |
| 51 | Configuration Rules | api only | Configuration rules. | 2 read, 2 write |
| 52 | Bulk Action | api only | Bulk action. | 1 read, 1 write |
| 53 | Schedule Maintenances | command | `maintenance list` and `maintenance get`. Writes: `maintenance create`, `maintenance update` and `maintenance delete`. | 2 read, 7 write |
| 54 | Business Hours | api only | Business hours. | 2 read, 3 write |
| 55 | Scheduled Reports | api only | Scheduled reports. | 2 read, 3 write |
| 56 | Milestone Markers | api only | Milestone markers. | 1 read, 3 write |
| 57 | SLA Settings | api only | SLA settings. | 2 read, 3 write |
| 58 | Status Pages | command | `status-pages list`, `status-pages get` and `status-pages announcements`. | 4 read, 6 write |
| 59 | Operations Dashboards | command | `dashboards list` and `dashboards get`. | 2 read, 3 write |
| 60 | Uptime Buttons | api only | Uptime buttons. | 2 read, 3 write |
| 61 | Subscriptions | api only | Subscriptions. | 1 read, 0 write |
| 62 | Anomaly | command | `anomalies list`, `anomalies monitor` and `anomalies group`. | 5 read, 1 write |
| 63 | APM Insight Applications | command | `apm apps` and `apm app`. | 2 read, 3 write |
| 64 | APM Insight Instances | command | `apm instances`. | 3 read, 3 write |
| 65 | APM Insight Metrics | api only | APM Insight metrics. | 7 read, 0 write |
| 66 | APM Insight Traces | api only | APM Insight traces. | 2 read, 2 write |
| 67 | APM Insight Reports | api only | APM Insight reports. | 3 read, 0 write |
| 68 | APM Insight JVM and IIS Metrics | api only | APM Insight JVM and IIS metrics. | 5 read, 0 write |
| 69 | APM Insight Agent Configurations | api only | APM Insight agent configurations. | 3 read, 3 write |
| 70 | RUM Applications | command | `rum apps` and `rum app`. | 2 read, 0 write |
| 71 | RUM Application Metrics | api only | RUM application metrics. | 4 read, 0 write |
| 72 | RUM Application Filterable Performance | api only | RUM filterable performance. | 1 read, 0 write |
| 73 | RUM Application Top 10 Report | api only | RUM top 10 report. | 3 read, 0 write |
| 74 | RUM Application Top N Report | api only | RUM top N report. | 3 read, 0 write |
| 75 | RUM Application Graph Data | api only | RUM graph data. | 3 read, 0 write |
| 76 | RUM Individual Transaction Details | api only | RUM individual transaction details. | 1 read, 0 write |
| 77 | RUM Individual Transaction Graphs | api only | RUM individual transaction graphs. | 4 read, 0 write |
| 78 | RUM JS Errors | api only | RUM JS errors. | 2 read, 0 write |
| 79 | RUM Resources | api only | RUM resources. | 2 read, 0 write |
| 80 | Azure | api only | Azure inventory. | 1 read, 0 write |
| 81 | Note | api only | Note. | 1 read, 2 write |
| 82 | AppLog Log Types | api only | AppLog log types. | 2 read, 3 write |
| 83 | AppLog Log Profiles | api only | AppLog log profiles. | 2 read, 3 write |
| 84 | Credential Profiles | api only | Credential profiles. | 1 read, 3 write |
| 85 | On-Premise Poller | skipped | Write only, no GET. | 0 read, 1 write |
| 86 | On-Premise Poller Group | skipped | Write only, no GET. | 0 read, 3 write |

The Mappings column counts the endpoints of the group in the ontology. Run `s247cli explain <concept>` for each one's endpoints, scope and command.

## Using api only groups

```sh
s247cli api <path> -q key=value
s247cli api /monitors/status/count
```

`api` takes any documented GET path, relative to the API base, and the same `-q key=value` pairs the reference lists. It sends GET only, always with the same login, and refuses the paths marked refused above with exit 2 and the code `side_effect_get` or `secret_get`. Check `s247cli schema api` for the details.

Writes are not in this table. They are the `maintenance`, `automations` and `apply` write commands, which are dry runs unless `--yes` is given. See `docs/STATUS.md`.

The commands of groups 8, 23, 29 to 31, 33, 34, 36 to 38, 45, 47, 48, 50, 53, 58, 62 to 64 and 70 were built from the docs samples in `testdata/fixtures/docs` and were not called against a live account. `testdata/docs/t8_endpoints.md` lists them.
