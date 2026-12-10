# s247cli status

Go/Cobra CLI for Site24x7, for agents (compact JSON) and humans (tables). Reads by default;
writes dry-run first and need `--yes`.
Repo: https://github.com/JoanathanPS/s247cli, branch `main`. Commit and push each finished piece there; never force-push.

## Milestones
- M1 auth: done. Zoho OAuth browser login (PKCE, no secret), status, refresh, logout/revoke.
  Device flow verified live 2026-12-08 (IN DC, Zoho "Non-browser" client plus its secret):
  login, `auth status --verify` and logout/revoke all worked.
  `S247_ACCESS_TOKEN` (headless/CI) verified live by `TestLiveEnvToken`.
- M2 status + monitors: done. `status`, `monitors list|get`, `monitors groups list|get`, `api`.
- M3 reports + logs: done (ddf90bf). `reports availability|performance|outages|alarms`,
  `logs monitor`, `logs search` (EXPERIMENTAL).
- M4: done (cf0de0d). `dashboards list|get` (Operations Dashboards), `schema`,
  README.md, AGENTS.md, SKILL.md, `scripts/agent-test.sh`, GET-only guard tests.
  Details: `testdata/docs/m4_endpoints.md`.
- Investigate (2026-12-09): `investigate <monitor>`, read-only, six sections plus API gaps.
  Package `internal/investigate`; plan in `docs/investigate-plan.md`; endpoints in
  `testdata/docs/investigate_endpoints.md`. Write commands wait for the TL's written sign-off.
- Writes (2026-12-10, branch `writes`): `maintenance create|update|delete`,
  `automations create|update`, `apply <plan.json>`, `auth login|logout --write`.
  `automations map` is disabled (hidden, `not_enabled`, exit 2) until it is live-tested on a test
  monitor; flip `automationsMapEnabled` in `internal/cli/automations_write.go` to enable it.
  Separate `internal/apiwrite` client with an allowlist of six method+path pairs; only
  `internal/cli/write_*.go` and `*_write.go` import it. Dry run by default (exit 6
  `needs_confirmation`), `--yes` applies, `--expect <plan_hash>` refuses a stale plan
  (required for agents), at most 5 changes per run, delete needs `--confirm-name`,
  read-back after each write, `<config dir>/writes.log`. Write token under
  `<profile>#write` in the same store; read commands never load it. Tested only against
  fakes (`internal/zohotest`, `internal/s247test`); no live write has been sent.
  Endpoint notes and open live checks: `testdata/docs/write_endpoints.md`.
- `api` refuses side-effect GETs (`monitor/poll_now`, `aws/external_id`) and the secret `device_key` with exit 2.
- Investigate review (2026-12-09): `conclusion` (inferred top cause from locations down, same-host
  DNS/SSL/domain checks, changes before, reason text), relevant peers with why, changes after the
  incident not counted, overlap = start within 10 min, `-o markdown`, JSON no longer HTML-escaped.
- Fixes from manual testing (2026-12-08, uncommitted):
  - `reports outages` defaults to a rolling 7 days up to now (custom period 50), because
    `--period 7d` is Site24x7's "Last 7 days (till yesterday)" and hid a monitor that was down
    today. Every report command warns on stderr (`window_ends_before_now`) when the window ends
    over an hour before now, unless `--to` was given. Alarms, availability and performance default
    to "Last 24 Hours", which ends now.
  - Tables: `status <id>` shows one row per location; `status --type` shows rows plus the
    counts line (JSON gains `counts`). No raw JSON in tables.
  - `logs monitor` groups by poll time: `{"time","status","locations","down","down_at",
    "response_ms","reasons"}`, about 5x smaller live. Location names come from
    `GET /location_template` (Admin.Read); IDs show if that call fails. `--by-location` keeps
    the per-location rows (named), and `--metrics` implies it.
  - Truncated tables end with "showing N of M, use --limit 0 for all"; JSON `meta` adds
    `total` when truncated.
  - GoReleaser stamps `version`, `commit` and `date` via ldflags into `internal/cli`.

- Auth provider (T3): `auth.Provider` interface (login, token, refresh, logout, store name); commands use only it,
  `ZohoProvider` is the Zoho OAuth implementation. `auth login --client-file`, `S247_CLIENT_FILE`, auto-load of
  `s247cli-client.json` from the config folder. See `docs/auth.md`. The client file JSON layout is assumed.

- T11 (2026-12-10): `doctor` (8 checks, ok/fail/skip with a fix, first failure picks the exit code),
  `watch` (human TTY only, refuses agents/pipes with `watch_needs_terminal`), `completion
  bash|zsh|powershell|fish` with install help, `profiles list` (per-profile config section and
  token key; "default" keeps old tokens), opt-in response cache (`--cache`, `cache = true`,
  `S247_CACHE`; off for agents unless `S247_CACHE=1`; 60s, max 10m; keyed by profile, DC, path,
  query, version; GET data only, never OAuth), `version --check` (GitHub latest release, never fails).
- T8 API coverage (2026-12-10): `docs/coverage.md` maps all 86 groups of the API reference to a
  command, `api` only, refused or skipped. New read commands, built from docs samples
  (`testdata/fixtures/docs`) and **not yet called against a live account**: `tags`,
  `monitor-profiles threshold|notification|location`, `users` and `users groups`,
  `maintenance list|get`, `automations list|get|logs`, `audit list`, `oncall`, `status-pages`
  (with `announcements`), `monitors groups view`, `reports sla`, `anomalies`, `apm`, `rum`, `msp`.
  Shared helpers are in `internal/cli/readkit.go` (`listCmd`, `getCmd`); secrets go through
  `site24x7.Redact`. Endpoint table, notes and gaps: `testdata/docs/t8_endpoints.md`.
  `api` now also refuses the secret GETs `oauth2_providers`, `jwt`, `integration` and
  `msp/integration`. The threshold comparison operators are now sourced from the constants (1 to 4).
- T12 ontology coverage (2026-12-10): the ontology covers all 86 API reference groups
  (`ontology/coverage.yaml`, now the source of `docs/coverage.md`). Every documented endpoint has a
  read or write mapping with its group; mappings with no command carry `access` api, refused or
  none (writes s247cli does not implement). Command-less mappings have no fields and no fixture.
  `explain --export catalog|html|coverage` writes `docs/ontology/CATALOG.md`,
  `docs/ontology/catalog.html` (offline, with search) and `docs/coverage.md`; golden tests keep them
  fresh. Corrections from the crawl: Monitor Parameters has one GET (`monitors/steps/{monitor_id}`),
  so it is api only; Custom Reports has no GET, so it is skipped.
  MSP commands need the `Site24x7.Msp.Read` scope, not in the default login (`auth login --scopes`).
- F1 export writes (2026-12-10): `explain --export openapi` leaves out write mappings unless
  `--include-writes` is given, so an external agent cannot call a write and skip the dry run. The kb
  export keeps write endpoints in its table (it describes, it does not expose). Golden is reads only.
- T9 MCP (2026-12-10): `s247cli mcp`, a stdio MCP server (hand-written JSON-RPC 2.0, no new
  dependency). Tools are generated from the command tree (name = path joined by `_`, inputs
  from args and flags, ontology concept in the description) and run in-process. Writes are
  dry runs; with `--allow-writes` a write tool applies only with `expect=<plan_hash>`. Auth,
  watch, completion, profiles and version are never tools. See `docs/mcp.md`.

## Decisions and why
- `api.Client`, `api` and every read command are GET only. Writes go only through `internal/apiwrite`. The `api` escape hatch rejects `://` and `..`, and IDs must be numeric, so input never changes the path.
- Output: `{"data":...,"meta":{count,truncated}}` on stdout; errors as JSON on stderr.
  JSON for agents and pipes, a table on a TTY; `-o json|yaml|table` or `S247_OUTPUT` overrides.
- Exit codes: 0 ok, 1 API error, 2 usage, 3 auth (`auth_rejected`, `access_denied`) or plan has no API, 4 not found, 5 rate limit (`rate_limited`) or 5xx,
  6 needs confirmation (write dry run, or its plan changed; nothing sent).
- 401 and 429 (branch h1-auth401): a 401 refreshes the token at most once per process (shared lock,
  none for a token under 60 s old), then retries once. 429 and Zoho's too-many-requests answer exit 5
  `rate_limited` and never refresh. A final 401 is `auth_rejected` (log in again) or `access_denied`
  (resource problem). Policy and table in `docs/auth.md`. Not yet checked live; tested on the fakes.
- Lists default to `--limit 100`; `--full` returns raw API records.
- Login uses a Zoho "Mobile-based" client: loopback redirect `http://127.0.0.1:8765/callback` plus PKCE.
- The client ID comes from `--client-id`, `S247_CLIENT_ID`, a client file, or config.toml (in that order).
  Nothing is committed; client secrets are read from the client file at use time and never stored.
- Fixtures: `testdata/fixtures/docs` holds docs samples (typos fixed).
  `testdata/fixtures/recorded` holds real responses scrubbed by `internal/scrub`.
  `scrub.Leaks` gates both writing and CI, and a human reviews every file before commit.
- `logs search` is experimental: its endpoint is not in the API reference. It has no live test.
- `schema` reads per-command annotations set by `apiDoc(...)`; a test fails if a command lacks them.
- Dashboards' compact output drops `permalink`/`embed_code` (public share links); `--full` keeps them.
  The same goes for status pages (and their `domain_verification.key` is redacted in `--full`).
- Users: no email address unless `--email`; no phone number at all. Automations: no URL, user name
  or password. APM and RUM: no keys. `--full` redacts the secrets (`REDACTED`).

## API quirks (verified live, IN DC)
- Revoke: `POST /oauth/v2/revoke/token`, header `Authorization: Basic base64("client_id:")`.
  Form body: `token=...&token_type=refresh_token`. Send the token once and no client_id parameter.
- Version header: `Accept: application/json; version=2.0` by default. Version 2.1 for
  Retrieve Monitor (by ID and by name) and Monitor Groups.
- `/monitors` records use `type`, not `monitor_type`; BGP monitors keep their target in `prefix`.
- Location status in `current_status` can be missing before the first poll (we omit it).
- Scopes: everything uses the four read scopes. Reports use `Site24x7.Reports.Read`;
  `/monitors` and `/monitor_groups` use `Site24x7.Admin.Read`.
- Operations Dashboards: `/dashboard_views` uses `Site24x7.Reports.Read`, v2.0. IDs are
  `dashboard_viewid` strings. With `selection_type` 0, live omits the monitors/groups keys.
- Device flow (IN): Zoho returns `verification_uri_complete` with the code in `devcode`
  (base64), so the page asks for no code. The prompt says so (`code_in_url` in agent JSON).
- Report periods: "Last 7 Days" (2) and "Last 30 Days" (5) end at midnight (live label
  "Last 7 days (till yesterday)"); "Last 24 Hours" (1) ends now.
- An ongoing outage's `end_time` is the window end, not empty.
- `GET /availability/monitor/{id}` (basic availability) is wrong when an outage is still open and the
  window ends before now: for "Last 7 days" it said 100% up, 0 down, while
  `GET /reports/availability_summary/{id}` said 0.086% and 7h41m down (the outage start matches the UI).
  A custom 7d window ending now gave 28.8% / 18h40m down against 0.025% / 26h13m. Windows inside the
  outage (24h, Today) agree. `reports availability` calls only the summary endpoint, and works out
  `--maintenance-as-up` from the durations instead of sending `maintenance_required`.
  Fixtures: `report_availability_basic_7d.json` vs `report_availability_7d.json`.
- `GET /location_template` maps `location_id` to `display_name` (locations, on-premise and
  mobile pollers). Log reports carry only IDs.
- Get Alarms is `/reports/alarm`. The docs heading says `/reports/alarms`, which returns Invalid URL.
- Log reports: live uses `collection_time`/`con_time`; the docs say `collectiontime`/`connection_time`.
  Values are strings; only the last 30 days are kept.
- Performance: `table_data` location `"0"` is the aggregate; units are i18n keys
  (`alerts.time.milliseconds` becomes `ms`).
- Custom window: `period=50` plus `start_date`/`end_date` (`yyyy-MM-dd'T'HH:mm:ssZ`).
- AppLogs: `GET /applog/search/{DD-MM-YYYY HH:mm:ss}/{same}/1-{n}/{desc|asc}?query=`.
  - At most 1000 per call; times are in account time; spaces are sent as `%20`.
  - `ErrorCode "1701"` means no matches (inferred) and is treated as zero results.
  - A 30-day window failed once with a 5xx "Invalid data provided" error, then worked on retry.
    It is still mapped to temporary (exit 5).
  - `_zlf__zl_logtype` comes back as `s247oneindex`; names are in `sourcename` and `monitorid`.
- Availability: `availability_percentage` is up / (up + down + maintenance) and rounded to
  2 decimals. Time before the monitor existed and unmanaged time are left out, so a monitor
  created 1h32m into a 24h window and down since showed 0.03% with 22h28m down (UI: 0.029%).
  We recompute the shares from the durations to 3 decimals and add `monitored` plus a `note`
  when it is more than 5 minutes short of the window (ended at `generated_time` if earlier).
  Durations come rounded down to the minute, so the third decimal can differ from the UI by 0.001.
- Network: from this network about 1 call in 4 to `site24x7.in` timed out at dial
  (Windows WSAETIMEDOUT). Timeouts now exit 5 with code `network_timeout`.
- Plans without API access return "not supported for this pack", mapped to `plan_no_api` (exit 3).
- Full details: `testdata/docs/m3_endpoints.md`, `testdata/docs/site24x7_constants.txt`.

## Open questions for the TL
1. Final binary name (currently `s247cli`).
2. License.
3. Official Zoho client ID to ship (currently a personal client via env var).
4. Per-DC clients vs one client with DC toggles (no DCs enabled yet besides IN).
5. Is the undocumented AppLogs endpoint acceptable to ship, even marked experimental?

## Commands (Git Bash, repo root)
    export PATH="/c/Program Files/Go/bin:$PATH"
    S247_TOKEN_STORE=file go test -race -count=1 ./...
    go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...
    ./scripts/check-secrets.sh
    ./scripts/agent-test.sh                                                # add --live for the real API
    S247_LIVE_TEST=1 go test ./internal/cli -run Live -count=1 -v          # needs a login
    S247_LIVE_TEST=1 S247_RECORD=1 go test ./internal/cli -run Live -count=1 # re-record fixtures
- Login: `S247_CLIENT_ID=... go run ./cmd/s247cli auth login`.
- Git Bash rewrites a leading `/` in arguments: use `api monitors` or `MSYS_NO_PATHCONV=1`.
- CI is `.github/workflows/go-ci.yml`: tests on 3 OSes, lint, gitleaks over full history, release check.

## Not committed
- Local agent definitions for doc checks, fixture leak review and test runs (git-excluded).
- `testdata/raw/` (unscrubbed live probes, gitignored), `s247cli.exe` build output.
- Reference clones and local tooling listed in `.git/info/exclude`.
