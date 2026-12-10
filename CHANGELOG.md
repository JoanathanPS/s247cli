# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added

- `plugin.json` (Agent Plugins 1.0.0) bundling the root skill, the task skills and the area guides, with the `s247cli mcp` server and install commands.
- An npm wrapper under `npm/s247cli` that downloads the release binary and checks its SHA-256. Planned, not published: it is marked private.

### Changed

- `investigate` JSON and YAML output is smaller. `sections.dependencies.peers` (every group member) is only given with the new `--full` flag; `peers_by_type` still has the counts. A monitor listed in `dependencies.relevant` is no longer repeated in full in `dependencies.affected` (id, status and edge only) or in `history.related` (no name). **Breaking** for anything that reads `peers` or those names. `-o table` and `-o markdown` are unchanged.
- Write dry runs are smaller. A create prints only `after` (no `diff`, no `payload`); an update prints only `diff` with the changed paths (nested maps as dotted paths) and no `before`, `after` or `payload`; a delete prints `before`. `--full` prints everything. `plan_hash` still covers the full payload.
- `maintenance create|update --tz` is checked before any request: an IANA name, or an abbreviation mapped to one (IST to Asia/Kolkata, PST to America/Los_Angeles, ...). Unknown values exit 2 with `bad_timezone` and close matches. The accepted list is IANA's; the API reference has none, so it is not verified against the API.

- `reports sla summary` now returns `{info, summary, sla_details}`, following the API reference. It replaces the earlier top-level `monitors` list. **Breaking** for anything that parses the old output.
- `explain --export openapi` leaves out write endpoints unless `--include-writes` is given.
- `automations map` is disabled until it is live-tested on a test monitor.
- A 401 refreshes the token at most once per process (parallel requests share that refresh), and never for a token under 60 seconds old. The request is then retried once.
- A final 401 is now one of two errors, both exit 3: `auth_rejected` (log in again) or `access_denied` (no access to this resource: wrong account, wrong data center or missing scope). The write client follows the same rules.

### Fixed

- `reports availability` no longer reports MTBF as a number with fewer than 2 outages (it showed "23 secs" for one), nor MTTR with none. `mtbf` and `mttr` are `null`, with `mtbf_note` ("needs 2+ outages") or `mttr_note` ("needs 1+ outage"); the table view prints `n/a (...)`. The ontology metrics list this as a pitfall.
- Write plans could never be applied with `--yes --expect <plan_hash>`: the default maintenance description held a timestamp, so `plan_hash` changed on every run. The default is now the fixed text `created by s247cli`, so the hash covers only user-given values and the live state, and a dry run followed by `--yes --expect` (or `apply plan.json`) works at any later time.
- HTTP 429 from Site24x7, and Zoho Accounts' "too many requests" answer (including on token refresh), exit 5 with code `rate_limited`, show the `Retry-After` value when sent, and never trigger a token refresh.
- Unknown IDs now exit 4 (`not_found`) for `automations get`, `users get`, `logs monitor`, `status-pages announcements`, `anomalies monitor` and `anomalies group`, `tags monitors`, `rum app`, and `status --group`.
