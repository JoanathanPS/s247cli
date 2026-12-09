# Plan: `s247cli investigate` and incident remediation

Status, 2026-12-09:
- Approved: phase 1 (read-only `investigate` with six sections and the gaps) is built,
  in `internal/investigate` and `internal/cli/investigate.go`, verified live (IN, 0 errors).
- Decided: "reuse automation" stays a recommendation in `investigate` output.
- Built (2026-12-10, approved by the task owner): phase 4 writes, following section 3:
  `auth login --write`, `internal/apiwrite`, exit 6, `maintenance create|update|delete`,
  `automations create|update|map`, `apply`. Differences: no interactive TTY prompt (a dry
  run always exits 6); `--on` has no `critical` (no such action rule); `investigate
  --plan-out` is not built yet, write commands take `--plan-out` instead; write commands
  read with the read login and write with the write login. Details in
  `testdata/docs/write_endpoints.md`.
- Built differently from this plan, or not yet:
  - Output is `-o json|yaml|table`. No `-o markdown` yet.
  - No standalone read subcommands (`profiles`, `maintenance list`, `automations`, `audit logs`);
    `investigate` reads those endpoints itself. `s247cli api` covers them for now.
  - Recurring maintenance windows are not expanded into dates (`schedule_expanded: false`).
    Maintenance-suppressed alerts come from outages of type maintenance.
  - Infrastructure events, Azure activity logs and APM service matching are listed as gaps.
    They are not queried.
  - Milestones, anomalies, monitor notes and outage comments are not read yet.
  - The recommended-automation table is a starting table in code, marked in each
    recommendation as needing review. It is not in the ontology yet; the ontology
    session owns `ontology/`.

Original plan below.

Request: an incident investigation workflow, `s247cli investigate <monitor>` plus a skill.
It produces one report with six sections. Sections 1 to 4 read only. Sections 5 and 6
recommend changes **and offer to apply them** (TL decision): dry-run by default, apply
only with `--yes`, a distinct exit code for "needs confirmation", write scopes only via a
separate login.

Sources: `ontology-workspace/crawl/INDEX.md`, `crawl/api/*` (API reference, split by
section), `crawl/docs/*` (help pages), `crawl/ui/*` (console walkthrough). File names
below are relative to `crawl/`. Every endpoint must still be checked against
https://www.site24x7.com/help/api/ and live before it is coded (AGENTS.md rule 4), with
results in `testdata/docs/investigate_endpoints.md`.

---

## 1. Endpoint map per subtask

Columns: method and path, version header, OAuth scope, crawl file. All read endpoints use
scopes the CLI already requests (`Account.Read`, `Admin.Read`, `Reports.Read`,
`Operations.Read`), so the read side needs no login change.

### 0. Shared: resolve the target (runs first, once)

| Endpoint | Ver | Scope | Crawl file |
|---|---|---|---|
| `GET /monitors/{id}` / `GET /monitors/name/{name}` | 2.1 | Admin.Read | `api/04-monitors/002`, `003` |
| `GET /monitors` | 2.0 | Admin.Read | `api/04-monitors/008` |
| `GET /monitors/{id}/monitor_groups` | 2.0 | Admin.Read | `api/04-monitors/020` |
| `GET /current_status/{id}` | 2.0 | Reports.Read | already used by `status` |

The raw Retrieve Monitor record holds every link the sections need:
`dependency_resource_ids`, `threshold_profile_id`, `notification_profile_id`,
`user_group_ids`, `action_ids`, `third_party_services`, `monitor_groups`,
`location_profile_id`, `tag_ids`. The compact `monitors get` output drops these today, so
`investigate` reads the raw record.

### 1. Dependencies

| Need | Endpoint | Ver | Scope | Crawl file |
|---|---|---|---|---|
| Monitors this one depends on (alert suppression parents) | `dependency_resource_ids` in `GET /monitors/{id}` | 2.1 | Admin.Read | `api/03-monitor-parameters/*` ("Suppress alert when dependent monitor is down") |
| Monitors that depend on this one (dependents) | `GET /monitors` (full), invert `dependency_resource_ids` | 2.0 | Admin.Read | `api/04-monitors/008` |
| Group-level dependency | `GET /monitor_groups/{id}`: `dependency_resource_ids`, `suppress_alert`, `health_threshold_count` | 2.1 | Admin.Read | `api/27-monitor-groups/001`, `002` |
| Group siblings | `GET /monitor_groups/{id}` `monitors[]`, `GET /subgroups/{id}` | 2.1 / 2.0 | Admin.Read | `api/27-*`, `api/28-subgroups/002` |
| Business view (group topology) | `GET /monitor_group_view/{group_id}` | 2.0 | Admin.Read | `api/29-business-view/001` |
| Cloud parent/children (AWS/Azure/K8s child resources) | `GET /reports/outage/cloud/{parent_id}`, `GET /reports/inventory/{monitor_type}` (Azure) | 2.0 | Reports.Read | `api/22-outage-and-alarms/005`, `api/80-azure/001` |
| Tag peers | `GET /tags/{tag_id}/monitors` | 2.0 | Admin.Read | `api/50-tags/006` |
| APM app behind a URL monitor | `GET /apminsight/app/{time_window}`, `GET /apminsight/app/{id}/{time_window}` | 2.0 | Reports.Read | `api/63-apm-insight-applications/001`, `002` |

**Gaps** (no public API: dependency tree view, service maps, Layer 2 map, ADDM):

| Gap | Instead |
|---|---|
| Dependency tree (cloud, K8s, server) | Build our own graph from `dependency_resource_ids` (both directions), group membership and business view, cloud parent IDs, and tags. Label each edge with its source (`configured_dependency`, `group`, `cloud_parent`, `tag`). Report "UI dependency tree not available via API" in `gaps[]`. |
| Service maps (APM flow map) | List APM applications and their instances for the time window; match to the monitor by host/URL (heuristic, flagged `inferred`). |
| Layer 2 map (network) | None by API. Fall back to group and tag peers of network devices. Tell the user to check *Network > Layer 2 Maps* in the console (link text only, no share links). |
| ADDM | Out of scope (as requested). Record in `gaps[]` with the console path. |
| Any of the above via undocumented console XHR | Not proposed. Same policy as AppLogs: only after TL approval, marked EXPERIMENTAL. |

Output: `upstream[]` (what this monitor depends on), `downstream[]` (what depends on it),
`peers[]` (same group/tag/parent), each with `id`, `name`, `type`, `status`, `edge`,
`source`; plus `affected[]` = downstream and peers that are currently down/critical/trouble.

### 2. Outage history (monitor plus parents and dependents, 30 to 90 days)

| Need | Endpoint | Ver | Scope | Crawl file |
|---|---|---|---|---|
| Outages of one monitor | `GET /reports/outage/{id}?period=` (custom `period=50` + `start_date`/`end_date`) | 2.0 | Reports.Read | `api/22-outage-and-alarms/002` |
| Outages of a group | `GET /reports/outage/group/{group_id}` | 2.0 | Reports.Read | `api/22-.../003` |
| Outages by tag / cloud parent | `GET /reports/outage/tag/{tag_id}`, `/reports/outage/cloud/{parent_id}` | 2.0 | Reports.Read | `api/22-.../004`, `005` |
| Alarms (down/trouble/critical) | `GET /reports/alarm/{id}`, `/reports/alarm/group/{id}` | 2.0 | Reports.Read | `api/22-.../012`, `013` (live path is `/reports/alarm`, see STATUS.md) |
| Outage comments (RCA notes) | `GET /reports/comments/{id}?period=`, `/reports/comments/{id}/{outage_id}` | 2.0 | Reports.Read | `api/22-.../014`, `015` |
| Availability, MTTR | `GET /reports/availability_summary/{id}` | 2.0 | Reports.Read | already in `reports availability` |
| Anomalies | `GET /reports/anomaly/monitors/type?monitor_id=`, `/reports/anomaly/monitor_groups?group_id=` | 2.0 | Reports.Read | `api/62-anomaly/003`, `004` |
| Milestone markers (deploys) | `GET /milestone` | 2.0 | Admin.Read | `api/56-milestone-markers/001` (docs path reads `/api/milestone`; check live) |

Default window 30 days, `--days` up to 90. One call per monitor for self, upstream and
downstream (cap at `--max-related 20`, ordered by edge strength), not one per day.

Analysis (pure Go, no API):
- Patterns: count, total and median duration, MTTR, time-of-day and weekday histogram,
  recurrence (same hour or weekday), flapping (outages < 5 min apart), location skew
  (only one location failing points to network/region, not the target).
- Probable root cause, ranked, each with evidence and a confidence word
  (`likely`/`possible`): upstream outage overlapping this one (starts first, ends after),
  many peers down in the same minute (shared cause), outage reason strings (DNS, SSL,
  connection timeout, HTTP 5xx), a milestone or audit-log change shortly before (from
  section 4), anomaly at the start. Never stated as fact; the skill must say "probable".
- Outages inside maintenance are counted apart (they are not downtime; see ontology
  `outage` vs `alarm`).

### 3. Threshold and notification profiles

| Need | Endpoint | Ver | Scope | Crawl file |
|---|---|---|---|---|
| Threshold profile | `GET /threshold_profiles/{profile_id}` | 2.1 | Admin.Read | `api/36-threshold-profiles/003` |
| Time-based thresholds | same path, `time_based_threshold` | 2.1 | Admin.Read | `api/37-time-based-threshold-profiles/002` |
| Threshold attribute meanings | (static) | | | `api/35-threshold-parameters/*` (2356 keys) |
| Notification profile | `GET /notification_profiles/{profile_id}` | 2.0 | Admin.Read | `api/38-enhanced-notification-profiles/002` |
| Alert contacts | `GET /user_groups/{id}`, `GET /users`, `GET /users/{id}` | 2.0 | Admin.Read / Account.Read | `api/31-user-groups/002`, `api/30-users/005`, `002` |
| On-call | `GET /on_call_schedules`, `/on_call_schedules/{id}` | 2.0 | Admin.Read | `api/33-on-call-schedules/*` |
| Business hours | `GET /business_hours/{id}` | 2.0 | Admin.Read | `api/54-business-hours/002` |
| Attribute alert groups | `GET /attribute_groups`, `GET /attribute_details` | 2.0 | Admin.Read | `api/32-attribute-alert-groups/004`, `005` |
| Third-party integrations | `GET /third_party_services`, `GET /integration/{kind}/{service_id}` | 2.0 | Admin.Read | `api/49-third-party-integrations/046`, `002`..`041` |
| Muted alerts | `GET /mute_alerts` | 2.0 | Operations.Read | `api/04-monitors/018` |
| Configuration rules (auto-applied profiles) | `GET /rules`, `/rules/{id}` | 2.0 | Admin.Read | `api/51-configuration-rules/*` |
| Alarms vs notifications | `GET /reports/alarm/{id}` | 2.0 | Reports.Read | `api/22-.../012` |

Checks (rule table, each rule has an id, severity, evidence, lineage):
- Missing links: no notification profile, no user group, user group with no members,
  members with no verified email/SMS (only if the user record exposes it; check live),
  no on-call schedule when the profile is outside business hours.
- Notification profile: `notification_delay` long compared to check frequency,
  `notify_every` off for long outages, `suppress_automation`, `outside_business_hours`
  silencing, `escalation_wait_time` with no escalation group.
- Thresholds: likely inverted or unit errors (`cpu > 5` instead of `95`, response time
  threshold below the observed median so it always fires, or far above the p99 so it
  never fires), using the last 30 days of `reports performance` as the baseline;
  thresholds only on some locations; `poll_count`/strategy that delays alerts by more
  than N polls.
- Integrations: mapped `third_party_services` that are missing or point at disabled
  services; integrations that exist but are not mapped to the monitor.
- Mutes: the monitor or its group muted during the outage window.
- Dependency suppression: `dependency_resource_ids` set and the parent was down, so the
  alert was suppressed by design (link to section 1).

**Gap: alert logs** (sent notifications, delivery status) have no API (`ui/admin-operations-alert-logs.md`).
Instead: infer "missed alert" when an alarm exists in `/reports/alarm/{id}` but the
profile chain above would not have delivered it (no contacts, muted, maintenance,
suppressed by dependency, delay longer than the outage). Report as `possible_missed_alert`
with the reason; tell the user to confirm in *Admin > Operations > Alert Logs*.

Output: `gaps[]` with `rule`, `severity` (`high`/`medium`/`low`), `finding`, `evidence`,
`fix_hint` (text only; this section never writes).

### 4. Activity logs (our change or outside?)

| Need | Endpoint | Ver | Scope | Crawl file |
|---|---|---|---|---|
| Site24x7 audit log (config changes, who, before/after) | `GET /audit_logs?time_greater_than=&time_less_than=` | 2.0 | Operations.Read | `api/45-audit-logs/001` |
| IT automation runs | `GET /it_automation/log_report` | 2.0 | Operations.Read | `api/48-it-automation-logs/001` |
| Monitor notes | `GET /monitors/notes/{id}` | 2.0 | Admin.Read | `api/81-note/001` |
| Milestones | `GET /milestone` | 2.0 | Admin.Read | `api/56-milestone-markers/001` |
| Azure activity logs (Azure monitors only) | AppLogs search (`logs search`, EXPERIMENTAL) | n/a | Operations.Read? | `docs/help__azure.md` ("Activity Logs" tab needs AppLogs) |
| Infrastructure events | AppLogs search (`logs search`, EXPERIMENTAL) | n/a | Operations.Read? | `docs/help__admin__operations__infrastructure-events.md` ("stored in AppLogs and can be retrieved using queries") |

Gaps and what to do:
- **Infrastructure events**: no documented endpoint, but the help page says they are
  stored in AppLogs. Plan: find the log type name live (UI query bar) and query it with
  the existing experimental AppLogs endpoint. Until verified, the section says
  "not checked" and gives the console path. Flag `undocumented`.
- **Azure activity logs**: same; only when the monitor or its parent is an Azure type and
  AppLogs collection is enabled. Otherwise `skipped` with reason.
- AWS CloudTrail / GCP audit logs: no Site24x7 API; out of scope, say so.

Classification: each event within `[outage_start - lookback, outage_end]`
(default lookback 24 h) becomes `internal` (audit log entry by an account member,
automation run, milestone), `external` (Azure activity log or infrastructure event not
matched to an audit entry), or `unknown`. Summary line: "N internal changes, M external
events before the outage; closest: <event> <minutes> before".

Note: audit log `params` and `previous_params` can contain names and emails. Compact
output keeps `resource_type`, `remarks`, `time`, `resource_id`, a diff of changed keys,
and `modified_by` only as "account member" unless `--show-users`.

### 5. Maintenance

| Need | Endpoint | Ver | Scope | Crawl file |
|---|---|---|---|---|
| List maintenances | `GET /maintenance` | 2.0 | Operations.Read | `api/53-schedule-maintenances/005` |
| One maintenance | `GET /maintenance/{maintenance_id}` | 2.0 | Operations.Read | `api/53-.../002` |
| Outages marked as maintenance | outage report entries with maintenance type | 2.0 | Reports.Read | `api/22-.../002` |
| **Write**: create | `POST /maintenance` | 2.0 | **Operations.Create** | `api/53-.../001` |
| **Write**: update | `PUT /maintenance/{maintenance_id}` | 2.0 | **Operations.Update** | `api/53-.../003` |
| **Write**: delete | `DELETE /maintenance/{maintenance_id}` | 2.0 | **Operations.Delete** | `api/53-.../004` |

Not proposed (too broad for a remediation flow): ad hoc start/end (`api/53-.../006`..`009`),
mark outage as maintenance / maintenance as outage (`api/22-.../006`, `007`,
`Reports.Update`, rewrites history and availability).

Analysis:
- Which maintenances cover the monitor (directly, via group with `subgroup_monitors`, or
  via tag), expanded into concrete windows for the report period using
  `maintenance_type`, `week_days`, `start_week`, `timezone`.
- Missed alerts due to maintenance: alarms or outages inside a window, especially with
  `perform_monitoring=false` (no data at all) or windows longer than the change they
  were made for.
- Recommendations: `create` (repeated outages at the same weekday/hour with an audit or
  milestone change, no maintenance), `modify` (window too wide, wrong timezone, missing
  the dependent monitors, `perform_monitoring` off), `delete` (expired, never matched an
  outage, `maintenance_end_on` in the past but still listed, or covers a monitor that no
  longer exists). Each recommendation carries a full write payload (see 3).

### 6. IT Automation

| Need | Endpoint | Ver | Scope | Crawl file |
|---|---|---|---|---|
| List automations | `GET /it_automation` | 2.0 | Operations.Read | `api/47-it-automation/005` |
| One automation | `GET /it_automation/{action_id}` | 2.0 | Operations.Read | `api/47-.../002` |
| Runs and results | `GET /it_automation/log_report` | 2.0 | Operations.Read | `api/48-it-automation-logs/001` |
| Action types and params | (static) | | | `api/46-it-automation-parameters/*` |
| Mapped to the monitor | `action_ids` in `GET /monitors/{id}` | 2.1 | Admin.Read | `api/03-monitor-parameters/*` |
| **Write**: create automation | `POST /it_automation` | 2.0 | **Operations.Create** | `api/47-.../001` |
| **Write**: update automation | `PUT /it_automation/{action_id}` | 2.0 | **Operations.Update** | `api/47-.../003` |
| **Write**: map (reuse) to monitor | `PUT /monitors/{id}` with `action_ids` | 2.1 | **Admin.Update** | `api/04-monitors/004` |

Not proposed: `DELETE /it_automation/{id}`, `PUT /it_automation/execute` (runs scripts,
reboots servers: a real-world side effect, not a config change).

Analysis:
- Available: every automation, with type and last run status.
- Unmapped: automations mapped to no monitor (invert `action_ids` across `GET /monitors`).
- Failing: mapped automations whose recent runs have `action_status` 0.
- Recommended but missing: a static rule table, built from help/KB pages and kept in the
  ontology with lineage (e.g. Windows service down -> `Windows service` restart action;
  server high CPU -> `server script`; EC2 unreachable -> EC2 reboot action;
  URL down -> `invoke URL` webhook to the on-call tool). Match by monitor type and the
  outage reasons from section 2. Prefer **reuse** (an existing automation of the right
  type, mapped elsewhere) over **create**.
- Updating a monitor (`PUT /monitors/{id}`) needs the full monitor body: the payload is
  built from the raw GET record plus the changed `action_ids`, and the diff shows only
  that key. Check live whether a partial body is accepted before coding.

---

## 2. CLI commands

### Read (no login change)

| Command | Purpose |
|---|---|
| `investigate <id or exact name>` | Runs all six sections, prints the report. Flags: `--days 30` (max 90), `--sections deps,history,alerting,activity,maintenance,automation`, `--at <time>` (the incident time, default the latest outage), `--max-related 20`, `--lookback 24h`, `--full`, `-o json|yaml|table|markdown`. Never writes. |
| `monitors deps <id>` | Section 1 alone: upstream, downstream, peers. |
| `profiles threshold list\|get`, `profiles notification list\|get` | Threshold and notification profiles. |
| `usergroups list\|get`, `users list\|get` (compact: no emails or phone numbers unless `--full`) | Alert contacts. |
| `integrations list\|get` | Third-party services. |
| `maintenance list\|get` | Maintenances, with `--monitor <id>` to filter. |
| `automations list\|get`, `automations logs` | IT automation and run log. |
| `audit logs --from --to` | Audit log. |
| `alerts muted` | `GET /mute_alerts`. |

Small sub-commands keep each endpoint testable on its own, give agents something to call
when they need one piece, and let `investigate` reuse the same fetch code.

### Write (new, separate login, dry-run by default)

| Command | API | Scope |
|---|---|---|
| `maintenance create --monitor <id>... --type once\|daily\|weekly\|monthly --start --end --tz [--perform-monitoring]` | `POST /maintenance` | Operations.Create |
| `maintenance update <maintenance_id> [same flags]` | `PUT /maintenance/{id}` | Operations.Update |
| `maintenance delete <maintenance_id>` | `DELETE /maintenance/{id}` | Operations.Delete |
| `automations create --type <action_type> --name ... [type flags]` | `POST /it_automation` | Operations.Create |
| `automations update <action_id> [flags]` | `PUT /it_automation/{id}` | Operations.Update |
| `automations map <action_id> --monitor <id> --on down,trouble,critical,up` | `PUT /monitors/{id}` | Admin.Update |
| `apply <plan.json> [--only rec-1,rec-3] [--yes]` | any of the above | as above |

`investigate --plan-out plan.json` writes the section 5 and 6 recommendations as a plan.
`apply` executes it. The skill uses `apply`; humans can use either.

---

## 3. Write safety design

1. **Two clients, two packages.** `internal/api.Client` stays GET-only;
   `TestClientIsGETOnly` and `TestEveryCommandIsGETOnly` stay as they are (the run list
   covers every read command). A new `internal/apiwrite.Client` has exactly
   `CreateMaintenance`, `UpdateMaintenance`, `DeleteMaintenance`, `CreateAutomation`,
   `UpdateAutomation`, `UpdateMonitorActions`. No generic `Post(path, body)`.
   Paths are constants; IDs still go through `checkID`. A test lists its methods (like
   `TestClientIsGETOnly`) and fails on any addition, so each new write is a reviewed change.
2. **Only write commands import it.** A test parses imports and fails if anything other
   than `internal/cli/write_*.go` imports `internal/apiwrite`. `api <path>` stays GET-only.
3. **Separate login.** `s247cli auth login --write` requests only
   `Site24x7.Operations.Create`, `Site24x7.Operations.Update`, `Site24x7.Operations.Delete`,
   `Site24x7.Admin.Update` (each command checks only the one it needs). The token is stored
   under a separate key (`write`) in the same token store. Read commands never load it;
   write commands never fall back to the read token. `auth status` shows both, `auth logout
   --write` revokes only the write token. `S247_ACCESS_TOKEN` never authorizes writes;
   `S247_WRITE_ACCESS_TOKEN` is a separate variable for CI, off by default.
   Open question: should the write token skip the refresh token (log in again each time)?
4. **Dry-run by default.** Without `--yes`, a write command sends nothing. It fetches the
   current state with GETs, prints the plan (`action`, `endpoint`, `before`, `after`,
   `diff`, `payload`), and exits **6 (`needs_confirmation`)**. Exit 6 is new and added to
   `internal/output/errors.go`; codes 0 to 5 keep their meaning. stderr gets
   `{"error":{"code":"needs_confirmation","message":"dry run, nothing changed","hint":"re-run with --yes to apply"}}`.
5. **`--yes` applies,** and only that exact plan: the dry run prints a `plan_hash`
   (hash of endpoint + payload + before-state). `apply --yes --expect <hash>` refuses
   (exit 6 again) if the live state changed since the dry run. Agents must pass `--expect`.
6. **No prompts in agent mode.** A TTY human gets an interactive "Apply? [y/N]" on a dry
   run; agents and pipes never get a prompt, only exit 6.
7. **Blast radius limits.** One `apply` changes at most `--max-changes 5` (default)
   objects. Delete requires `--yes` and the object's exact display name via
   `--confirm-name`. No bulk deletes, no "all monitors" maintenance
   (`selection_type` "all" is rejected locally).
8. **Audit trail.** Every applied change appends a JSON line to
   `<config dir>/s247cli/writes.log` (time, command, endpoint, IDs, plan hash, result;
   no tokens). Created objects get `description: "created by s247cli investigate <ts>"`,
   so they show in the Site24x7 audit log as ours.
9. **Verify after write.** After a write the command GETs the object again and prints the
   new state; a mismatch exits 1 with `verify_failed`.
10. **Docs and skill.** SKILL.md gets a "Changing Site24x7" section: never pass `--yes`
    without the user's explicit approval of the shown plan in this conversation; show the
    diff, not the JSON payload. Writes stay out of `scripts/agent-test.sh` default runs.

The top of SKILL.md ("s247cli is read-only") and AGENTS.md rule 1 must be rewritten to
"read-only by default; writes are limited to the commands in section 3". That is a
contract change and needs the TL's sign-off in writing first.

---

## 4. Report format

One document, both forms built from the same Go struct.

JSON (stdout, existing contract):

```json
{
  "data": {
    "target": {"id": "...", "name": "...", "type": "URL", "status": "down"},
    "window": {"from": "...", "to": "...", "incident_at": "..."},
    "summary": ["Down 3 times in 30 days, MTTR 14m", "Probable cause: upstream DNS monitor down first"],
    "sections": {
      "dependencies": {"status": "ok", "upstream": [], "downstream": [], "peers": [], "affected": []},
      "history":      {"status": "ok", "outages": [], "patterns": {}, "probable_causes": []},
      "alerting":     {"status": "ok", "gaps": [], "possible_missed_alerts": []},
      "activity":     {"status": "partial", "internal": [], "external": [], "closest": {}},
      "maintenance":  {"status": "ok", "windows": [], "missed_alerts": [], "recommendations": []},
      "automation":   {"status": "ok", "mapped": [], "unmapped": [], "failing": [], "recommendations": []}
    },
    "recommendations": [{"id": "rec-1", "section": "maintenance", "action": "create", "why": "...", "command": "s247cli maintenance create ...", "plan_hash": "..."}],
    "gaps": [{"what": "alert logs", "reason": "no public API", "instead": "...", "console_path": "Admin > Operations > Alert Logs"}],
    "terms": ["outage", "alarm", "availability_pct", "maintenance_window"]
  },
  "meta": {"calls": 37, "duration_ms": 8120, "errors": 1}
}
```

- Each section has `status`: `ok`, `partial` (some calls failed; `errors[]` says which),
  `skipped` (not applicable, e.g. Azure logs for a URL monitor), `failed`.
  One failed section never fails the whole run; exit 0 if the target resolved.
- Exit codes: 0 report produced, 3 no read login, 4 monitor not found, 5 all calls
  timed out. `investigate` never returns 6, because it never writes.
- Lists inside sections obey `--limit` (default 20 per list here) with `truncated`.

Human (`-o table` on a TTY, `-o markdown` for tickets): a title line, a 3 to 6 line
summary, then one heading per section with a short table, then "Recommendations" with
the exact commands, then "Not covered by the API" listing gaps and console paths.

---

## 5. How the subtasks run

**Inside the CLI, not as parallel subagents.**
- Step 0 resolves the target and loads shared data once (raw monitor, full monitor list,
  groups) into a per-run cache.
- Sections 1 to 6 then run concurrently in Go (`errgroup`, at most 3 calls in flight).
  The cap matters: the IN DC times out about 1 call in 4 from this network, and
  rate limits apply. Each call gets the existing retry on exit-5 errors.
- Section 2's root-cause step needs section 1's graph, and section 5 needs section 2's
  outages: those read from the cache after their inputs finish (a small DAG, not
  strict phases).

Why not one subagent per section: data collection is deterministic and the same for
every run, so it belongs in tested Go code. Six agents would each pay startup cost,
repeat the same monitor lookups, and could get different numbers. The skill uses one
agent: run `investigate`, read the JSON, explain it, use `explain <term>` for meanings,
then offer the recommendations. A subagent is worth it only for optional deep dives
(e.g. reading 90 days of `logs monitor` for one location), started by the skill when a
section's `status` asks for it.

**Skill** (`skills/investigate/SKILL.md` or a section in SKILL.md, TL to choose):
1. `s247cli investigate <monitor> -o json --plan-out plan.json`.
2. Lead with `summary`, then probable cause with its evidence, always "probable".
3. List `gaps` honestly with console paths.
4. For recommendations: show each diff, ask the user, then
   `s247cli apply plan.json --only rec-N --yes --expect <hash>`. On exit 3 with
   `write_login_required`, ask the user to run `s247cli auth login --write`.

---

## 6. Ontology terms to add

Coordinate with the ontology session; it owns `s247cli/ontology/`. Proposed new file
`ontology/incident.yaml` (and additions to `monitors.yaml`, `outages.yaml`), all `draft`:

- Concepts: `dependency` (configured alert suppression, `dependency_resource_ids`),
  `upstream`, `downstream`, `affected_monitor`, `suppressed_alert`, `threshold_profile`,
  `time_based_threshold`, `notification_profile`, `user_group`, `alert_contact`,
  `on_call_schedule`, `business_hours`, `third_party_integration`, `muted_alert`,
  `configuration_rule`, `maintenance_window`, `maintenance_type`, `perform_monitoring`,
  `it_automation`, `automation_mapping`, `automation_run`, `audit_log_entry`,
  `milestone_marker`, `infrastructure_event`, `azure_activity_log`, `alert_log`
  (`ui_only`), `dependency_tree` / `service_map` / `layer2_map` / `addm` (`ui_only`, with
  the "instead" text), `probable_root_cause`, `missed_alert`.
- Enums: maintenance type, maintenance status, maintenance end type, week/day constants,
  resource selection type, action type, action rule (`alert_type` on `action_ids`),
  `action_status` (1 success, 0 failed), notification medium, anomaly severity.
- Metrics: `outage_recurrence`, `flap_count`, `mttr` (reuse), `maintenance_coverage`
  (share of outage time inside maintenance).
- Relationships: monitor -> threshold_profile, monitor -> notification_profile ->
  user_group -> user, monitor -> it_automation (`action_ids`), monitor -> monitor
  (`dependency_resource_ids`), maintenance -> monitor/group/tag, audit_log_entry -> resource.
- Rules: the alerting-gap rules and the recommended-automation table live in the
  ontology too (`rules:` key, new element kind; needs the ontology session's agreement),
  so `explain` can say why a gap was flagged.

---

## 7. Tests

Following AGENTS.md rule 3 for every new command:
- `--help` examples, `apiDoc(...)` with scope, version, endpoints and output shape
  (`TestSchemaCoversEveryCommand`).
- Read commands in the `TestEveryCommandIsGETOnly` run list; `investigate` with all
  sections included.
- Docs fixtures under `testdata/fixtures/docs/` for every new endpoint; recorded,
  scrubbed fixtures once a live call works (users, audit logs and integrations need new
  scrub rules for emails, phones, webhook URLs and tokens; `scrub.Leaks` must catch them).

New tests:
- Section units on fixtures: dependency graph inversion (cycles, self-reference,
  missing IDs), outage overlap and pattern maths, threshold rules (`cpu > 5` flagged,
  `cpu > 95` not), maintenance window expansion across timezones and DST, unmapped
  automation detection, audit log classification.
- `investigate` end to end against the fake server: one section's endpoint returns 500,
  report still exits 0 with that section `partial`.
- Concurrency: fake server counts in-flight requests; never more than 3. `-race`.
- Golden JSON and markdown report for one fixture monitor.
- Writes:
  - `TestWriteClientMethods`: exact method list of `apiwrite.Client`.
  - `TestOnlyWriteCommandsImportApiwrite` (import scan).
  - Every write command without `--yes` sends zero non-GET requests and exits 6.
  - With `--yes` but a changed before-state, `--expect` mismatch exits 6, sends nothing.
  - Read token only -> exit 3 `write_login_required`; write token never used by reads.
  - `--max-changes`, `--confirm-name`, `selection_type` "all" rejection.
  - Payloads match docs request examples (golden), and the post-write verify.
  - `TestSchemaExitCodesMatchConstants` updated for exit 6.
- Live tests (`S247_LIVE_TEST=1`) for reads only. Write live tests need a separate opt-in
  (`S247_LIVE_WRITE_TEST=1`) and a throwaway test account; they create, update and delete
  one maintenance and one invoke-URL automation named `s247cli-test-*`.

---

## 8. Phases

1. Read commands for sections 3 to 6 data (profiles, users, integrations, maintenance,
   automations, audit), each verified live and recorded.
2. `monitors deps` and `investigate` with sections 1 to 4, report formats, skill (read part).
3. Sections 5 and 6 analysis and recommendations (still read-only output).
4. Write: `auth login --write`, `apiwrite`, exit 6, maintenance writes, then automation
   writes, then `automations map`, `apply`. Only after TL sign-off on section 3.
5. Experimental: infrastructure events and Azure activity logs through AppLogs, once the
   log types are known.

## 9. Open questions for the TL

1. Sign-off on changing the "read-only" contract (SKILL.md, AGENTS.md rule 1, README).
2. Write scopes: is `Site24x7.Admin.Update` (needed to map an automation to a monitor)
   acceptable, or should "reuse" stay a recommendation only?
3. Exit code 6 for `needs_confirmation`: OK as the new stable code?
4. Write token: keep a refresh token, or require a fresh `auth login --write` each session?
5. Use AppLogs (undocumented) for infrastructure events and Azure activity logs?
6. Who owns the recommended-automation rule table, and which KB pages are authoritative?
7. Skill as a section of SKILL.md or a separate `skills/investigate/` skill?

## Notes found while planning

- `GET /monitor/poll_now/{id}` (`api/04-monitors/013`) is a GET that triggers a poll.
  The GET-only guard does not stop it, and `s247cli api monitor/poll_now/<id>` would run
  it today. Suggest a denylist in `api` for side-effect GETs (`poll_now`, and any others
  found in the crawl). Separate small fix.
- The compact `monitors get` output omits profile, dependency and automation links;
  `investigate` uses the raw record. Adding them to compact output is optional.
