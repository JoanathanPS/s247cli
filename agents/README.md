# Domain guides

One short guide per area of the Site24x7 API, for agents that need background on a part of
s247cli. Task playbooks are in [../skills](../skills/README.md); output format, exit codes and the
write flow are in the root [SKILL.md](../SKILL.md). Which API groups have commands is in
[../docs/coverage.md](../docs/coverage.md).

| Guide | Covers |
|---|---|
| [monitors-status](monitors-status.md) | `monitors`, `status`, `watch`, `tags` |
| [reports-availability-performance](reports-availability-performance.md) | `reports availability`, `reports performance`, `logs monitor` |
| [outages-alarms](outages-alarms.md) | `reports outages`, `reports alarms` |
| [sla](sla.md) | `reports sla ...` |
| [groups-business-view](groups-business-view.md) | `monitors groups ...` |
| [profiles-thresholds](profiles-thresholds.md) | `monitor-profiles ...` |
| [users-oncall](users-oncall.md) | `users ...`, `oncall ...` |
| [maintenance](maintenance.md) | `maintenance ...`, `apply` (writes) |
| [automation](automation.md) | `automations ...` (writes) |
| [audit](audit.md) | `audit list`, `logs search` |
| [status-pages-dashboards](status-pages-dashboards.md) | `status-pages ...`, `dashboards ...` |
| [anomalies](anomalies.md) | `anomalies ...` |
| [apm-rum](apm-rum.md) | `apm ...`, `rum ...` |
| [msp](msp.md) | `msp ...` |
| [auth-config](auth-config.md) | `auth`, `doctor`, `profiles`, `api`, `mcp` |
| [ontology-explain](ontology-explain.md) | `explain`, `schema` |

Each guide has the sections Scope, Commands, Key concepts, Pitfalls, and API-only or blocked.
[_templates](_templates/agent.md) holds the layout for a new guide and the shared write rules.
Every `s247cli ...` command and flag in these files is checked by `TestDocsCommandsExist`.
