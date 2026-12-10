---
name: s247cli
description: Read Site24x7 monitoring data with the s247cli command line - what is down now, monitor and group configuration, Operations Dashboards, availability, performance, outage and alarm reports, and per-poll logs. Use when the user asks about Site24x7 monitors, uptime, outages, alarms, response times or dashboards, or wants a maintenance window or IT automation changed. Reads by default; writes dry-run first and need --yes.
---

# Using s247cli

s247cli reads by default; writes dry-run first and need `--yes`. It can change only
maintenance windows and IT automations (see "Changing Site24x7"). For any other change,
tell the user to make it in the Site24x7 web console.

## First steps

0. If `s247cli` is not on PATH, install it with
   `go install github.com/JoanathanPS/s247cli/cmd/s247cli@latest` (Go 1.27.4 or later).
1. Run `s247cli schema --compact` once (about 8 KB): every command with a one-line
   summary and its OAuth scope. Then run `s247cli schema <command>` for the one you need:
   arguments, flags, endpoint, a JSON Schema of its output (`response`), whether the
   endpoint is in the API reference (`documented`) and a worked `example`.
   `s247cli schema --search availability` finds commands by name, summary or concept.
   The full `s247cli schema` (about 190 KB) also has `workflows`, `best_practices` and
   `anti_patterns`; read those once.
2. Check the login with `s247cli auth status`. Exit code 3 means you are not logged in.
   - Ask the user to run `s247cli auth login` (it opens a browser), or to set
     `S247_ACCESS_TOKEN` and `S247_DC`.
   - If login prints a `{"event":"device_code","url":...,"user_code":...}` line on stderr,
     give the URL to the user and wait. When `code_in_url` is true the page
     fills in the code itself; the user only checks it matches `user_code` and approves.
   - Never ask for, print or store tokens.

## Output

- You get compact JSON automatically, because the CLI detects agents.
- On success, stdout gets `{"data":...,"meta":{"count":N,"truncated":bool}}`. `meta` appears when the result holds a list.
- On error, stderr gets `{"error":{"code","message","hint"}}`. Follow the `hint`.
- Lists return at most 100 items. If `meta.truncated` is true, filter or pass `--limit N`
  (`0` means no limit; `logs search` takes 1 to 1000). Prefer filtering to raising the limit.
- `--full`, on `monitors`, `dashboards` and `logs search`, returns the API's raw records. Use it only when the compact fields are not enough,
  because it is much larger.
- `--jq EXPR` filters the whole `{"data":...,"meta":...}` document and prints each result on its own line, compact
  (`jq -c` style). Use it to keep output small instead of piping to `jq`. Strings stay JSON-quoted unless you add `--jq-raw`.
  It needs JSON output (`-o yaml` or `-o table` with it is a usage error) and does not apply to `mcp`, `watch` or `completion`.
  A bad expression exits 2 with `bad_jq` before any request is made; a runtime error exits 2 with `jq_error`.
  Errors on stderr are never filtered.
  `s247cli status --jq '.data[] | select(.status=="down") | .name'` lists the names of down monitors;
  `s247cli monitors list --jq '.data | length'` counts the first page.

| Exit code | Meaning | What to do |
|---|---|---|
| 0 | OK | |
| 1 | API error | Report the message |
| 2 | Bad command, flag or argument | Fix it; check `s247cli schema` |
| 3 | Auth problem, or the plan has no API access | `auth_rejected`: ask the user to log in. `access_denied`: logging in again will not help; check the ID, account, data center or scope |
| 4 | Not found | Check the ID with a `list` command |
| 5 | Rate limited (`rate_limited`), temporary failure or network timeout (`network_timeout`) | Wait (use the retry-after time if given), then retry once |

## Answering common questions

| Question | Command |
|---|---|
| What is down right now? | `s247cli status` (counts plus problem monitors, worst first) |
| Only down or critical monitors | `s247cli status --status down,critical` |
| Status of one monitor, per location | `s247cli status <monitor_id>` |
| Find a monitor's ID | `s247cli monitors list --name <part of name>` |
| All URL monitors | `s247cli monitors list --type URL` |
| A monitor's settings | `s247cli monitors get <id or exact name>` |
| A group's monitors and status | `s247cli monitors groups list`, then `s247cli status --group <group_id>` |
| Uptime of X over the last 7 days | `s247cli reports availability <id> --from 7d` (up to now) |
| Which locations fail most | `s247cli reports availability <id> --from 7d --locations` |
| Response time trend | `s247cli reports performance <id> --period 24h --granularity hourly` |
| Outages last month | `s247cli reports outages <id> --period last-month` |
| Alarms today, all monitors | `s247cli reports alarms --period today` |
| Failed polls of a monitor today | `s247cli logs monitor <id> --down` |
| Which dashboards exist and what they cover | `s247cli dashboards list` |
| Why did X go down? What else is affected? | `s247cli investigate <id or name>` (see below) |
| Which monitors does a tag or group hold | `s247cli tags monitors <tag_id>`, `s247cli monitors groups view <group_id>` (tree with status) |
| Who gets alerted, and who is on call | `s247cli users list --group <id>`, `s247cli oncall list`, `s247cli monitor-profiles notification list` |
| Is a monitor in maintenance, or about to be | `s247cli maintenance list --status in_progress`, `--monitor <id>` |
| What changed in the account lately | `s247cli audit list --from 7d` |
| Did automations run, and did they fail | `s247cli automations logs --failed` (one day, `--date`) |
| Did we meet the SLA | `s247cli reports sla availability --failed`, `s247cli reports sla summary <group_id>` |
| Unusual response times | `s247cli anomalies list`, then `anomalies monitor <id>` |
| Status page or its announcements | `s247cli status-pages list`, `status-pages announcements <id>` |
| APM or real user monitoring | `s247cli apm apps`, `s247cli rum apps` (`--window` H, H3, H6, hD or D; or `--date`) |
| MSP customers and their monitors | `s247cli msp counts`, `s247cli msp monitors --status down` (needs `Site24x7.Msp.Read`) |
| An endpoint with no command | `s247cli api <path> -q key=value` (GET only) |

## Investigating an incident

`s247cli investigate <id or name>` returns one report with six sections: `dependencies`,
`history`, `alerting`, `activity`, `maintenance`, `automation`. Defaults: 30 days
(`--days` up to 90), incident time = start of the latest outage (`--at` to set it).

1. Lead with `data.summary`; its first line is `data.conclusion`, the top probable cause with its
   evidence. Causes are inferred by rules, `likely` or `possible`, never certain: say
   "probably". Then other `history.probable_causes`.
2. Name `dependencies.affected` (related monitors not up now), `dependencies.relevant`
   (dependencies and same-host DNS/SSL/domain checks, with `why`) and high-severity
   `alerting.gaps`. `dependencies.peers_by_type` counts the group members by type; don't list them all. The member
   list (`dependencies.peers`) is only in the JSON with `--full`. A monitor in `relevant` shows
   up in `affected` and `history.related` by ID only: look its name up in `relevant`.
3. `activity.verdict` says whether a Site24x7 change came before the incident. Events with
   `relevant: false` happened after it and cannot be the cause. External events
   (cloud provider, infrastructure events) are not in the API.
4. List `recommendations` as suggestions with their `how`. `investigate` never applies
   them. For maintenance and automation changes, offer the matching write command
   (dry run first, see "Changing Site24x7"); anything else is done in the web console.
5. Mention `gaps` that matter for the question (dependency tree, service map, alert logs,
   ...) with their `console_path`.
6. A section with status `partial` or `failed` has `errors`: say that part is incomplete.

For a person, `-o markdown` gives the same report as Markdown, ready to share.

## Changing Site24x7

Write commands: `maintenance create|update|delete`, `automations create|update`,
`apply <plan.json>`. `s247cli schema` marks them with `write`.
Mapping an automation to a monitor is not enabled (exit 2, `not_enabled`): tell the user to do it
in the Site24x7 console.

1. Run the command without `--yes`. It sends nothing, prints the plan and exits 6
   (`needs_confirmation`). Show the user the `after` (create) or `diff` (update, delete: `before`) and any `notes`; the raw payload is not printed.
2. Never pass `--yes` without the user's explicit approval of that plan in this
   conversation. Then re-run with `--yes --expect <plan_hash>`.
   `--tz` takes an IANA name or an abbreviation (IST maps to Asia/Kolkata, but IST is ambiguous: say which one you used). Exit 2 `bad_timezone` lists close names.
3. Exit 6 with `plan_changed`: live state changed since the plan. Show the new plan and ask again.
4. Exit 3 with `write_login_required` or `missing_write_scope`: ask the user to run
   `s247cli auth login --write`. Do not use the read login for writes.
5. Delete needs `--confirm-name` with the exact name; ask the user to confirm the name.
6. Exit 1 with `verify_failed`: the write was sent but did not read back as planned. Tell
   the user and point them at the console.
7. `investigate` recommendations are suggestions; turn one into a write command only when
   the user asks, and still dry-run first.

## Meaning of numbers

Run `s247cli explain <term>` before you interpret a number, field or code. It works
offline and needs no login. It returns the definition, formula, what is excluded,
rounding, pitfalls and sources. `s247cli schema <command>` lists the terms that
command returns in `terms`. Elements marked `draft` have not been checked by a person;
facts with the flag `inferred` or `undocumented` are not stated by Site24x7, so say so.

| Example | What it explains |
|---|---|
| `s247cli explain availability_pct` | How availability is computed |
| `s247cli explain status 2` | One code of a code table |
| `s247cli explain summary.mttr` | A CLI output field |
| `s247cli explain --search outage` | Every term that matches |

Common mistakes:

- Availability is a share of monitored time, not of the window. Unmanaged time and
  time before the monitor existed are left out.
- Status (up, down, trouble, critical, ...) is the last poll's result. State (active,
  suspended) is whether the monitor is polled at all.
- Outages (`reports outages`) are one monitor's events and include maintenance. Alarms
  (`reports alarms`) are down, trouble and critical events only. Not every outage is
  downtime.
- Location `"0"` in per-location data means all locations combined.
- The API gives durations to the minute, so percentages are only as exact as that.
- AppLogs (`logs search`) is experimental and undocumented.

## More guides

- [skills/](skills/README.md): task playbooks (investigate, alert audit, maintenance, availability report,
  outage triage, automation).
- [agents/](agents/README.md): one guide per API area, with pitfalls and which parts are api only.

## Notes

- The groups of the API reference with no command are listed in `docs/coverage.md`; use
  `s247cli api <path>` for those.
- IDs are long numeric strings. Pass them exactly as the `list` commands return them.
- Time windows: `--period` takes `1h 6h 12h 24h 7d 30d 3mo today yesterday this-week last-week
  this-month last-month this-quarter last-quarter this-year last-poll`. `--from`/`--to` take
  RFC3339, `YYYY-MM-DD`, or a relative time such as `2h` or `3d`.
- For "the last N days/hours up to now" use `--from 7d`, not `--period 7d`: period windows end at
  midnight, so today is missing.
- `logs monitor` only covers the last 30 days. It returns one row per poll time; add
  `--by-location` only when you need each location's result.
- If stderr has a `window_ends_before_now` warning, the report window stopped before now
  (e.g. `--period 7d` ends at midnight). Re-run with `--from 7d` before saying nothing happened.
- `logs search` (AppLogs) is EXPERIMENTAL: its endpoint is not in the Site24x7 API reference.
  Say so when you use its results.
- `users` leaves out email addresses unless you pass `--email`, and never prints phone numbers.
  `automations`, `status-pages`, `apm` and `rum` never print passwords, URLs with tokens, share links or
  keys; `--full` redacts the secrets. Do not ask for them or paste them anywhere.
- The `msp` commands need the scope `Site24x7.Msp.Read`, which the default login lacks. If one fails
  with exit 3, ask the user to log in again with `s247cli auth login --scopes ...` including it.
- `dashboards` leaves out share links on purpose. `--full` includes them. Do not paste them
  anywhere public, because anyone with the link can view the dashboard.
- Availability percentages (3 decimals) are shares of `summary.monitored` (up + down +
  maintenance time), not of the whole window. When `summary.note` is present, the monitor was
  not monitored for part of the window (created or suspended inside it): say so, and quote
  `monitored` next to the percentage.
- Keep answers short. Quote the numbers, such as availability percentage, down count and
  duration, rather than dumping the JSON.
