# s247cli

A command line for [Site24x7](https://www.site24x7.com/). It is built for
AI coding agents first and people second: compact JSON when piped or run by an
agent, a table in a terminal, and stable exit codes.

It reads by default; writes dry-run first and need `--yes`. Every read command and
`api` only send GET. The few write commands (maintenance windows and IT automations,
see [Changing Site24x7](#changing-site24x7)) print a plan and change nothing unless
you pass `--yes`, and they use a separate write login.

## Install

Pick one. No admin rights are needed.

**Install script.** It finds your OS and CPU, downloads the latest release from
[GitHub Releases](https://github.com/JoanathanPS/s247cli/releases), checks its SHA-256
against `checksums.txt`, and installs `s247cli` to a user folder
(`~/.local/bin`, or `%LOCALAPPDATA%\s247cli\bin` on Windows). It prints how to add that
folder to your `PATH` when it is not there yet.

```sh
# Linux and macOS
curl -fsSL https://raw.githubusercontent.com/JoanathanPS/s247cli/main/scripts/install.sh | sh
```

```powershell
# Windows (PowerShell)
irm https://raw.githubusercontent.com/JoanathanPS/s247cli/main/scripts/install.ps1 | iex
```

To pin a version, pass it: `sh install.sh v0.1.0`, or `.\install.ps1 -Version v0.1.0`
(save the script first; `S247_VERSION` works too). `S247_INSTALL_DIR` or `-InstallDir`
changes the folder.

**Manual download.** Take the archive for your system from the latest release:
`s247cli_<version>_<os>_<arch>.tar.gz` (`.zip` on Windows), with `os` one of `linux`,
`darwin`, `windows` and `arch` one of `amd64`, `arm64`. Check it against `checksums.txt`
(`sha256sum -c --ignore-missing checksums.txt`), unpack it, and put `s247cli` on your `PATH`.

**From source.** Needs Go 1.27.4 or later (see `go.mod`).

```sh
go install github.com/JoanathanPS/s247cli/cmd/s247cli@latest
```

Or build from a checkout: `go build -o s247cli ./cmd/s247cli`.

**npm and agent plugin.** Planned: npm, not published yet (wrapper in [npm/s247cli](npm/s247cli/README.md)).
The agent plugin manifest is [plugin.json](plugin.json); it lists the skills and guides and an `s247cli mcp` server.

Check it works with `s247cli version`. `s247cli version --check` asks GitHub whether a newer
release exists; it never installs anything.

## Log in

s247cli uses Zoho OAuth with PKCE. You need a Zoho API client
([api-console.zoho.com](https://api-console.zoho.com/)) of type "Mobile-based"
with the redirect URI `http://127.0.0.1:8765/callback`.

```sh
export S247_CLIENT_ID=1000.XXXXXXXX
s247cli auth login --dc in      # opens the browser
s247cli auth status             # data center, scopes, expiry (never the token)
```

- Client file: `s247cli auth login --client-file client.json` (a JSON file with `client_id` and,
  for the device flow, `client_secret`), or leave `s247cli-client.json` in the config
  directory. Format and rules: [docs/auth.md](docs/auth.md). Never commit that file.
- `s247cli doctor` checks the login, data center, network and token store, and says how to fix each problem.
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

## Five commands to start

```sh
s247cli status                                   # what is down right now
s247cli monitors list --type URL                 # monitor configuration
s247cli reports availability 355000002275036 --from 7d
s247cli reports outages 355000002275036          # outages in a window
s247cli api /monitors/status/count               # any Site24x7 GET endpoint
```

Every command has examples in `--help`.

## Investigate

`investigate` builds an incident report for one monitor, read-only: dependencies, outage
history and probable causes, alerting gaps, recent changes, maintenance and IT automation.
Recommendations are text only; nothing is changed. Causes are inferred by rules and marked
"likely" or "possible".

```sh
s247cli investigate "Checkout API" -o table
s247cli investigate 355000002275036 --sections deps,history
s247cli investigate 355000002275036 -o markdown > incident.md
```

Details and limits: [docs/investigate-plan.md](docs/investigate-plan.md).

## Explain

`explain` defines a Site24x7 term, metric, output field or coded value from a built-in
ontology. It works offline, with no login.

```sh
s247cli explain availability_pct
s247cli explain status 2
s247cli explain --search outage
```

`explain --export` prints the whole ontology as `ossie`, `openapi`, `kb`, `catalog`, `html`
or `coverage`, to stdout or a file with `--out`. The `openapi` export has read operations only; `--include-writes`
adds the write operations (see [docs/zia.md](docs/zia.md)). The browsable results are checked in:
[docs/ontology/CATALOG.md](docs/ontology/CATALOG.md), the offline search page
[docs/ontology/catalog.html](docs/ontology/catalog.html), and
[docs/coverage.md](docs/coverage.md), which lists the groups of the API reference that have no
command.

## Changing Site24x7

| Command | What it changes | Scope |
|---|---|---|
| `maintenance create` | Schedules a once, daily or weekly maintenance window for monitors, groups or tags | `Site24x7.Operations.Create` |
| `maintenance update <id>` | Changes a window (only the flags you pass) | `Site24x7.Operations.Update` |
| `maintenance delete <id> --confirm-name <name>` | Deletes a window | `Site24x7.Operations.Delete` |
| `automations create` | Creates an Invoke URL automation (webhook) | `Site24x7.Operations.Create` |
| `automations update <id>` | Changes an Invoke URL automation | `Site24x7.Operations.Update` |
| `apply <plan.json>` | Applies a plan saved with `--plan-out` | per change |

Mapping an automation to a monitor (`automations map`) is disabled until it has been tested on a
test monitor. It is hidden, and it and any plan with a map change exit 2 (`not_enabled`) before
any request. Map automations in the Site24x7 console.

How a write runs:

1. Without `--yes` it only reads: it prints the plan and exits 6 (`needs_confirmation`).
   Nothing is sent. A create shows only the new object (`after`); an update shows only
   the changed keys (`diff`, nested maps as dotted paths with before and after); a delete
   shows the object (`before`). `--full` adds before, after, payload and the whole diff.
   `plan_hash` always covers the full payload, even where it is not printed, and nothing
   generated (no timestamp), so a dry run followed by `--yes --expect <plan_hash>` matches
   at any later time unless an input or the live state changed.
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

`--tz` on `maintenance create|update` takes an IANA name (`Asia/Kolkata`) or an abbreviation
(`IST`, `UTC`, `PST`, `EST`, `CET`, `JST`, ...) that is mapped to one IANA name. Abbreviations
are ambiguous (IST is also Irish and Israel time), so use the IANA name to be exact. An unknown
value exits 2 (`bad_timezone`) before any request, with close matches in the hint. The API
reference gives no list of accepted zones, so the check uses the IANA database and is not
verified against the API. See `s247cli explain timezone`.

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
| `schema [command]` | Every command, flag, endpoint, scope, output JSON Schema and example, as JSON. `--compact` lists names, summaries and scopes only; `--search <text>` filters |
| `auth login\|status\|refresh\|logout`, `version` | Login and housekeeping |

Reports take `--period` (`1h 6h 12h 24h 7d 30d 3mo today yesterday this-week last-week
this-month last-month this-quarter last-quarter this-year last-poll`; default `24h`,
the last 7 days up to now for outages) or
`--from`/`--to`. Those accept RFC3339, `YYYY-MM-DD` or a relative time such as `2h` or `3d`.

Every command has examples in `--help`. The groups of the API reference that have no command are
listed in [docs/coverage.md](docs/coverage.md); read them with `s247cli api <path>`.
The ontology catalog, [docs/ontology/CATALOG.md](docs/ontology/CATALOG.md) and the offline
[catalog.html](docs/ontology/catalog.html), lists every term, metric and endpoint.

## Output

- On success, stdout gets one JSON document, `{"data":...,"meta":{"count":N,"truncated":false}}`.
  `meta` appears only when the result holds a list (including `status` and the outage and alarm reports).
- On error, stderr gets `{"error":{"code":"...","message":"...","hint":"..."}}`.
- The format is JSON when stdout is piped or an AI agent is detected, and a table in a
  terminal. Override it with `-o json|yaml|table` or `S247_OUTPUT`. `S247_AGENT=1` or
  `S247_AGENT=0` forces agent or human mode.
- JSON is indented by 2 spaces when a person runs it in a terminal (`-o json`), and compact
  when piped or run by an agent. `--pretty` forces indentation. Errors on stderr stay one line.
- `--jq EXPR` applies a jq expression (gojq) to the whole `{"data":...,"meta":...}` document and
  prints each result on its own line, compact. Example:
  `s247cli status --jq '.data[] | select(.status=="down") | .name'`. `--jq-raw` prints strings
  unquoted. It needs JSON output (`-o yaml|table` is a usage error; terminal and `S247_OUTPUT` defaults
  are forced to JSON) and does not apply to `mcp`, `watch` or `completion`. A bad expression exits 2
  with `bad_jq` before any request; a runtime error exits 2 with `jq_error`. Runs stop after 10 seconds,
  100000 values or 32 MiB. `env` and `$ENV` are empty. Errors on stderr are not filtered.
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
| 3 | Auth: not logged in, token rejected (`auth_rejected`, log in again), no access to this resource (`access_denied`: wrong account, data center or scope), or the plan has no API access |
| 4 | Not found |
| 5 | Rate limited (`rate_limited`, with the retry-after time when sent) or temporary Site24x7 failure; retry later |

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
| `S247_AGENT_NAME` | Agent name for the User-Agent header; replaces the detected name (see below) |
| `S247_CONFIG_DIR` | Config directory |
| `S247_TOKEN_STORE` | Set to `file` to skip the OS keyring |
| `S247_CALLBACK_PORT` | Browser login callback port (default 8765) |
| `S247_NO_BROWSER` | Skip the browser and use the device flow |

## What s247cli sends

Every HTTP request (Site24x7 API, Zoho accounts token, refresh and revoke, and the
`version --check` call to GitHub) carries one User-Agent header:

```
s247cli/0.1.0 (windows/amd64) ai-agent claude-code
```

The `ai-agent` part appears only when an AI agent is detected or `S247_AGENT_NAME` is set.
The name is lowercased and cut to `[a-z0-9-]`, at most 32 characters. The header holds
the version, OS, CPU architecture and agent name only. It never holds your profile,
account, email or hostname.

## For AI agents

- `s247cli schema --compact` lists every command in about 8 KB. `s247cli schema <command>`
  describes one: flags, endpoint, scope, a JSON Schema (draft 2020-12) of its output, whether
  the endpoint is in the API reference, and a worked example. Start there.
- [SKILL.md](SKILL.md) is a ready-made skill file that explains how to use the CLI.
- [skills/](skills/README.md) has task playbooks and [agents/](agents/README.md) has one guide per API area.
- Agent mode is automatic: when an AI agent is detected, output is compact JSON and errors
  are JSON on stderr. `S247_AGENT=1` or `S247_AGENT=0` forces it either way.
- `s247cli mcp` runs a local MCP server over stdio. Each read command is a tool; writes are
  dry runs unless the server starts with `--allow-writes` and the call carries the
  `plan_hash`. Setup for Claude Code and Claude Desktop: [docs/mcp.md](docs/mcp.md).
  Quick start: `claude mcp add s247 -- s247cli mcp`.
- Writes always dry-run first. An agent must pass `--yes --expect <plan_hash>` to apply one
  (see [Changing Site24x7](#changing-site24x7)).
- [AGENTS.md](AGENTS.md) is for agents working on this repository.

## More documentation

- [docs/auth.md](docs/auth.md): login, client file, profiles, token stores
- [docs/mcp.md](docs/mcp.md): the MCP server
- [docs/coverage.md](docs/coverage.md): which API groups have commands
- [docs/ontology/CATALOG.md](docs/ontology/CATALOG.md): terms, metrics and endpoints
- [docs/investigate-plan.md](docs/investigate-plan.md): how `investigate` works
- [docs/STATUS.md](docs/STATUS.md): current state, decisions and known API quirks
- [testdata/docs/write_endpoints.md](testdata/docs/write_endpoints.md): write endpoint notes
