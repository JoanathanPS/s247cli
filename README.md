# s247cli

A command line for [Site24x7](https://www.site24x7.com/). It is built for
AI coding agents first and people second: compact JSON when piped or run by an
agent, a table in a terminal, and stable exit codes.

It reads by default; writes dry-run first and need `--yes`. Every read command and
`api` only send GET. The few write commands (maintenance windows and IT automations,
see [Changing Site24x7](#changing-site24x7)) print a plan and change nothing unless
you pass `--yes`, and they use a separate write login.

## Install

Needs Go 1.27.4 or later (see `go.mod`).

```sh
go install github.com/JoanathanPS/s247cli/cmd/s247cli@latest
```

Or build from a checkout: `go build -o s247cli ./cmd/s247cli`.

## Log in

s247cli uses Zoho OAuth with PKCE. You need a Zoho API client
([api-console.zoho.com](https://api-console.zoho.com/)) of type "Mobile-based"
with the redirect URI `http://127.0.0.1:8765/callback`.

```sh
export S247_CLIENT_ID=1000.XXXXXXXX
s247cli auth login --dc in      # opens the browser
s247cli auth status             # data center, scopes, expiry (never the token)
```

- Client file: `s247cli auth login --client-file client.json`, or leave `s247cli-client.json` in the config
  directory. Format and rules: [docs/auth.md](docs/auth.md).
- Data centers: `ae au ca cn eu in jp sa uk us`. Pick yours with `--dc` or `S247_DC`.
- Requested scopes (read): `Site24x7.Account.Read`, `Site24x7.Admin.Read`,
  `Site24x7.Reports.Read`, `Site24x7.Operations.Read`. The write scopes are requested only
  by `s247cli auth login --write`, a separate login (see below).
- Tokens go to the OS keyring. Where there is none, they go to `credentials.json` (mode 0600)
  in the config directory: `<OS config dir>/s247cli`, or `S247_CONFIG_DIR` when that is set. `S247_TOKEN_STORE=file` forces the file.
- Access tokens refresh automatically. `s247cli auth logout` revokes the refresh token at Zoho
  and deletes it locally.
- With no browser (SSH, the callback port busy) login falls back to the device flow.
  The device flow needs a Zoho "Non-browser" client and its secret in `S247_CLIENT_SECRET`.
  It was verified live on the IN data center.

### Headless and CI

Set `S247_ACCESS_TOKEN` to a Zoho access token and `S247_DC` to its data center.
No login or token store is needed. The token is used as-is and never refreshed,
so it works only until Zoho expires it (usually one hour). An expired or rejected token exits with code 3.

```sh
S247_ACCESS_TOKEN=$TOKEN S247_DC=in s247cli status
```

`s247cli auth refresh` refuses to run while `S247_ACCESS_TOKEN` is set.

## Changing Site24x7

| Command | What it changes | Scope |
|---|---|---|
| `maintenance create` | Schedules a once, daily or weekly maintenance window for monitors, groups or tags | `Site24x7.Operations.Create` |
| `maintenance update <id>` | Changes a window (only the flags you pass) | `Site24x7.Operations.Update` |
| `maintenance delete <id> --confirm-name <name>` | Deletes a window | `Site24x7.Operations.Delete` |
| `automations create` | Creates an Invoke URL automation (webhook) | `Site24x7.Operations.Create` |
| `automations update <id>` | Changes an Invoke URL automation | `Site24x7.Operations.Update` |
| `automations map <id> --monitor <id>` | Runs an existing automation when the monitor goes down, up or trouble | `Site24x7.Admin.Update` |
| `apply <plan.json>` | Applies a plan saved with `--plan-out` | per change |

How a write runs:

1. Without `--yes` it only reads: it prints the plan (before, after, diff, payload,
   `plan_hash`) and exits 6 (`needs_confirmation`). Nothing is sent.
2. `--yes --expect <plan_hash>` applies exactly that plan. If live state changed since the
   dry run, it exits 6 again and sends nothing. Agents must pass `--expect`.
3. It needs the write login: `s247cli auth login --write`. That token is stored apart from
   the read token; read commands never load it, and `auth logout --write` removes only it.
   `S247_ACCESS_TOKEN` never authorizes a write (`S247_WRITE_ACCESS_TOKEN` is the CI option).
4. At most 5 changes per run. Delete needs the exact name. All-monitors maintenance is refused.
5. Each applied change is read back and checked (`verify_failed`, exit 1, on a mismatch) and
   logged as one JSON line in `<config dir>/writes.log` (no tokens).

```sh
s247cli maintenance create --name "DB patch" --monitor 123 --type once \
  --start-date 2026-12-20 --start-time 22:00 --end-date 2026-12-20 --end-time 23:00
# review the plan, then:
s247cli maintenance create ... --yes --expect <plan_hash>
```

Endpoint notes, and what has not been verified live yet: [testdata/docs/write_endpoints.md](testdata/docs/write_endpoints.md).

## Commands

| Command | What it shows |
|---|---|
| `status [monitor_id]` | What is down right now: counts plus the monitors that need attention. `--all`, `--status`, `--type`, `--group` |
| `monitors list` / `monitors get <id\|name>` | Monitor configuration. `--type`, `--state`, `--name`, `--full` |
| `monitors groups list` / `get <id>` | Monitor groups and their monitors |
| `dashboards list` / `dashboards get <id>` | Operations Dashboards and which monitors or groups they cover |
| `monitors groups view <group_id>` | A group as a tree: each monitor and subgroup with its status |
| `tags list\|get\|monitors` | Tags and the monitors that carry them |
| `monitor-profiles threshold\|notification\|location list\|get` | Threshold, notification and location profiles |
| `users list\|get`, `users groups list\|get` | Users (email only with `--email`) and user groups |
| `maintenance list\|get`, `automations list\|get\|logs`, `oncall list\|get` | Maintenance windows, IT automations and their runs, on-call schedules |
| `audit list` | Audit log: what changed, when, on which resource |
| `status-pages list\|get\|announcements <id>` | Public status pages and their announcements |
| `reports sla availability\|response\|composite\|summary <group_id>` | Did each monitor meet its SLA |
| `anomalies list\|monitor <id>\|group <id>` | AI-detected anomalies |
| `apm apps\|app\|instances`, `rum apps\|app` | APM Insight and Real User Monitoring applications |
| `msp customers\|monitors\|status\|counts` | MSP accounts: customers and their monitors (needs the `Site24x7.Msp.Read` scope) |
| `investigate <id or name>` | Incident report: dependencies, outage history and probable causes, alerting gaps, recent changes, maintenance and IT automation (recommendations only) |
| `reports availability <id>` | Availability, downtime, MTTR, MTBF. `--locations` adds per-location data |
| `reports performance <id>` | Response time and other metrics (avg, min, max, p95) |
| `reports outages <id>` | Outages in a window |
| `reports alarms [id]` | Alarms across all monitors, or for one |
| `logs monitor <id>` | One row per poll time: how many locations were down, and why (last 30 days only). `--by-location` for per-location rows |
| `logs search --query ...` | AppLogs search. **Experimental**: the endpoint is not in the API reference |
| `api <path>` | Any Site24x7 GET endpoint, as an escape hatch |
| `schema [command]` | Every command, flag, endpoint, scope and output shape, as JSON |
| `auth login\|status\|refresh\|logout`, `version` | Login and housekeeping |

Reports take `--period` (`1h 6h 12h 24h 7d 30d 3mo today yesterday this-week last-week
this-month last-month this-quarter last-quarter this-year last-poll`; default `24h`,
the last 7 days up to now for outages) or
`--from`/`--to`. Those accept RFC3339, `YYYY-MM-DD` or a relative time such as `2h` or `3d`.

Every command has examples in `--help`. The groups of the API reference that have no command are
listed in [docs/coverage.md](docs/coverage.md); read them with `s247cli api <path>`.
The ontology catalog, [docs/ontology/CATALOG.md](docs/ontology/CATALOG.md) and the offline
[catalog.html](docs/ontology/catalog.html), lists every term, metric and endpoint.

```sh
s247cli status
s247cli status --status down,critical -o table
s247cli monitors list --type URL
s247cli reports availability 355000002275036 --from 7d
s247cli dashboards list
s247cli api /monitors/status/count
```

## Output

- On success, stdout gets one JSON document, `{"data":...,"meta":{"count":N,"truncated":false}}`.
  `meta` appears only when the result holds a list (including `status` and the outage and alarm reports).
- On error, stderr gets `{"error":{"code":"...","message":"...","hint":"..."}}`.
- The format is JSON when stdout is piped or an AI agent is detected, and a table in a
  terminal. Override it with `-o json|yaml|table` or `S247_OUTPUT`. `S247_AGENT=1` or
  `S247_AGENT=0` forces agent or human mode.
- JSON is indented by 2 spaces when a person runs it in a terminal (`-o json`), and compact
  when piped or run by an agent. `--pretty` forces indentation. Errors on stderr stay one line.
- Lists return at most 100 items by default. `meta.truncated` tells you when there were more.
  Change the cap with `--limit N`, where `0` means no limit. `meta.total` gives the full count when truncated,
  and tables end with "showing N of M". `logs search` is the exception: it takes 1 to 1000.
- `--full`, on `monitors`, `dashboards` and `logs search`, returns the API's own records unchanged
  instead of the compact form.
- Fields with no value are left out.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | OK |
| 1 | API error or unexpected failure |
| 2 | Usage: bad command, flag or argument |
| 3 | Auth: not logged in, token expired or rejected, missing scope, or the plan has no API access |
| 4 | Not found |
| 5 | Rate limited or temporary Site24x7 failure; retry later |

## Environment

| Variable | Purpose |
|---|---|
| `S247_CLIENT_ID` | Zoho OAuth client ID |
| `S247_CLIENT_SECRET` | Client secret, only for confidential clients (device flow) |
| `S247_CLIENT_FILE` | JSON client file `{"client_id","client_secret"}` (see docs/auth.md) |
| `S247_ACCESS_TOKEN` | Use this access token as-is (CI) |
| `S247_DC` | Data center, same as `--dc` |
| `S247_PROFILE` | Profile name, same as `--profile` |
| `S247_OUTPUT` | Default output format |
| `S247_AGENT` | `1` forces agent mode, `0` forces human mode |
| `S247_CONFIG_DIR` | Config directory |
| `S247_TOKEN_STORE` | Set to `file` to skip the OS keyring |
| `S247_CALLBACK_PORT` | Browser login callback port (default 8765) |
| `S247_NO_BROWSER` | Skip the browser and use the device flow |

## For AI agents

Start with `s247cli schema`. [SKILL.md](SKILL.md) is a ready-made skill file that
explains how to use the CLI. [AGENTS.md](AGENTS.md) is for agents working on this
repository.
