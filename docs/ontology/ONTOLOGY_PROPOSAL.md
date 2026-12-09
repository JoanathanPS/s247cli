# Site24x7 ontology for s247cli: proposal (Phase 1)

Status: waiting for approval. Written 2026-12-09.
Inputs read: NVIDIA/auto-ontology @076d916 (README, AGENTS.md, docs/, skills/),
Apache Ossie core-spec 0.3.0.dev0 + the NVIDIA converter, s247cli sources
(internal/cli, internal/site24x7, internal/dc, internal/timeutil), all
testdata/fixtures/recorded, testdata/docs. crawl/ had no INDEX.md yet.

## 1. What we copy from auto-ontology, and what we don't

Copy: the six elements, "every fact has lineage", "everything starts draft",
read-only agent access, skills that teach workflow not API catalogs, and
"return an explicit gap instead of inventing" (their modeling.md rule).
Also their measure contract: every metric records numerator, denominator,
population filters, unit, grain, rounding, null/zero behaviour.

Don't copy: Postgres, pgvector, LLM compilation, MCP server. Our source is a
REST API, the ontology is small (~100 elements), hand-written and reviewed.
It ships inside the binary (go:embed) and is served by `s247cli explain`.

## 2. File format

Hand-written native YAML (one schema, six element kinds), plus a generated
Apache Ossie export for portability.

Why not pure Ossie: Ossie is SQL-shaped. Datasets need a `source` table,
field expressions must be SQL in a named dialect, and there is no place for
enums, scopes, API versions, CLI commands, lineage or certification except
`nonportable_extensions`. Writing the core there would hide most of what we
need inside an opaque vendor blob. The NVIDIA converter does the same in
reverse: native format first, Ossie on import/export.

Ossie export (generated, golden-tested, never hand-edited):
- dataset = one API resource (e.g. `availability_report`), `source` = endpoint path
- field = one JSON key; expression = key name (dialect ANSI_SQL, as a flattened column);
  full JSON path, enum values, command and lineage go in
  `nonportable_extensions: [{vendor_name: s247cli, data: {...}}]`
- relationship = our relationships with `from_columns`/`to_columns` and `cardinality`
- metric = our metrics; formula as ANSI_SQL over the flattened fields
- `ai_context.synonyms` / `instructions` = our synonyms and pitfalls

## 3. Layout in s247cli/ontology/

```
ontology/
  README.md          format, how to add a term, lineage kinds, certification rules
  ontology.go        //go:embed *.yaml; loader + lookup used by `explain` and tests
  sources.yaml       lineage registry: id -> kind, ref (URL or repo path), checked date
  core.yaml          data center, OAuth flow, scope, token, API version header,
                     report period, custom window, date format, error/exit codes
  monitors.yaml      monitor, monitor type, state, check frequency, target,
                     location, location profile, threshold/notification profile, user group
  status.yaml        monitor status enum, current status, status count, poll,
                     primary attribute, down reason, status duration
  groups.yaml        monitor group, subgroup, group status
  reports.yaml       report window, availability/downtime/maintenance/unmanaged,
                     monitored time, down count, alarm count, MTTR, MTBF,
                     performance metric (avg/min/max/p95), aggregate location "0"
  outages.yaml       outage, alarm, outage type enum, RCA, comment
  logs.yaml          log report (poll log), collection time, AppLogs search,
                     log type, query language, ErrorCode 1701
  ossie/site24x7.ossie.yaml   generated
```

(Dashboards exist in the CLI; I'd add a small dashboards.yaml in v1 too. Your call.)

## 4. The six elements, adapted to a REST API

Every element carries `lineage: [source ids]` and `certification: {status: draft}`.
Optional `flags`: `undocumented`, `ui_only`, `inferred`, `docs_vs_live`
(the docs and live API disagree), `not_recorded` (no recorded fixture yet).

| Element | Auto-ontology | Here |
|---|---|---|
| Concept | term, description, synonyms | `concepts:` id, name, definition, synonyms, `not_to_confuse` (e.g. status vs state, outage vs alarm), UI location if known |
| Mapping | term -> table.column | `mappings:` concept -> endpoint, API version, scope, JSON path, type, CLI command, CLI output field, fixture file. Enums (status, state, outage type, period, monitor type, DC) are mappings with `values:` |
| Relationship | joins | `relationships:` from/to concept, cardinality, via which JSON fields on each side (e.g. `monitor.monitor_groups[]` <-> `monitor_group.monitors[]`), and how to traverse with the CLI |
| Metric | reviewed SQL attribute | `metrics:` definition, formula over named source fields (machine-readable numerator/denominator), unit, grain, rounding, exclusions, pitfalls, the CLI field that carries it |
| Lineage | source tables/columns | `sources.yaml` ids. Kinds: `api_doc` (URL + section), `recorded_fixture`, `docs_fixture`, `repo_doc` (testdata/docs), `code` (Go file), `live` (dated observation), `help_doc`/`kb`/`ui` (crawl page: canonical URL + crawl file name) |
| Certification | name/description certified flags | `status: draft | reviewed | certified`, `by`, `date`, `note`. v1: all draft; a test enforces it until you lift it |

Example (abridged):

```yaml
metrics:
  - id: availability_pct
    name: Availability %
    definition: Share of monitored time in which the monitor was up.
    formula:
      numerator: [availability_duration]
      denominator: [availability_duration, downtime_duration, maintenance_duration]
      scale: 100
    excludes: unmanaged (suspended) time and time the monitor was not monitored,
      e.g. before it was created. The denominator is NOT the report window.
    unit: percent
    grain: monitor x report window (x location with --locations)
    rounding: API 2 decimals; web UI 3; s247cli recomputes 3 from durations
      (durations themselves are rounded down to the minute)
    cli: {command: reports availability, field: summary.availability_pct}
    pitfalls:
      - A monitor polled for 2h of a 24h window can show 0.03% available with
        21h41m down; compare summary.monitored with the window.
    lineage: [api.reports.availability, fx.rec.report_availability, code.durationShares, live.2026-12-08]
    certification: {status: draft}
```

## 5. v1 coverage (Phase 2, from repo sources only)

About 45 concepts, 15 enums, 12 relationships, 13 metrics:
- Concepts: everything in the layout above.
- Enums: monitor status (8 values), state (2), outage/alarm type (4), report
  period (17 + custom 50), monitor type (22 known + codes seen in fixtures:
  BGP, BRANDREPUTATION, DOMAINEXPIRY, ISP, WEBSITEDEFACEMENT), data center (10),
  exit code (6), dashboard selection type (3), performance granularity.
- Relationships: monitor-group (m:n), group-subgroup (1:n), monitor-location
  via location profile, monitor-threshold/notification profile, monitor-user group,
  outage-monitor, alarm-monitor, poll-location, poll-monitor, report-monitor,
  status-location, dashboard-monitor/group.
- Metrics: availability %, downtime %, maintenance %, unmanaged %, monitored
  time, downtime duration, down count, alarm count, MTTR, MTBF, response time
  avg/min/max/p95, status counts. MTTR/MTBF definitions stay `inferred` until
  the crawl gives the doc text.

Crawl pass (every 30-60 min): read crawl/INDEX.md, add terms from new pages
with `help_doc`/`kb`/`ui` lineage (canonical URL + crawl file name), flag
`ui_only`/`undocumented`. Crawl files themselves never enter the repo.

## 6. How agents use it

1. `s247cli explain <term>` (new command, offline, no login, no API call)
   - matches id, name, synonym, CLI field (`summary.availability_pct`), JSON key
     (`availability_percentage`) or enum value (`explain status 2`)
   - stdout: `{"data":{"kind","id","name","definition","synonyms","formula",
     "excludes","pitfalls","mappings":[{"endpoint","field","command","cli_field"}],
     "values","relationships","lineage","certification"}}`
   - `explain` alone lists terms; `explain --search <text>` searches; `-o yaml` works
   - unknown term: exit 4 with `did you mean` hint
   - `explain --export ossie` prints the Ossie document
2. `s247cli schema`: each command gains `terms: [ids]` (derived from mappings),
   and the top level gains `ontology: {version, terms, certification: "draft",
   hint: "s247cli explain <term>"}`. Report notes point to the metric id.
3. SKILL.md: a short "Meaning of numbers" section: run `explain` before
   interpreting a field, plus the top pitfalls (availability over monitored
   time, status vs state, outage vs alarm, location "0" = all, durations rounded
   down, log reports only 30 days back, AppLogs is experimental and undocumented).

## 7. Tests (Go, in CI)

1. Load and integrity: YAML parses, ids unique, every reference resolves
   (concepts, lineage ids, relationship ends), required fields present,
   every element is `draft`.
2. Field existence: every mapped JSON path resolves in the recorded fixture it
   names. A field with no recorded sample must say `fixture: docs/<file>` plus
   flag `not_recorded`; the test lists these so the gap stays visible.
   (Example: outage fields of `/reports/outage/{id}`, whose recorded fixture is empty.)
3. CLI parity: every mapped command exists; its endpoint, scope and API version
   match the command's `apiDoc` annotation; every `cli_field` appears in the
   command's output shape.
4. Enum parity: status = `site24x7.statusNames`, outage type = `outageTypes`,
   period = `timeutil.periods`, DC = `dc.All()`, monitor types include `MonitorTypes`.
5. Metric check: evaluate the availability formula on the recorded fixture
   durations and compare with what `ParseAvailability` returns.
6. Leak check: `scrub.Leaks` over ontology/*.yaml (no real names, IDs, emails, hosts).
7. `explain`: known term, synonym, enum value, unknown -> exit 4, JSON contract;
   covered by `TestSchemaCoversEveryCommand` and `TestEveryCommandIsGETOnly`.
8. Ossie export: golden file is up to date; required Ossie keys present.

## 8. Decisions needed

1. Native YAML + generated Ossie export (recommended), or Ossie-only with everything in extensions?
2. Field rule: recorded fixture required, docs fixture allowed only with `not_recorded` (recommended), or strictly recorded only?
3. Dashboards in v1: yes or later?
4. Phase 2 writes files into s247cli/ (ontology/, internal/cli/explain.go,
   schema.go, SKILL.md) but commits nothing. OK?

## 9. Open questions to settle with the UI/TL (will be flagged in the files)

- Is time before a monitor's first poll counted as unmanaged, or just absent?
  (The live 24h case shows monitored < window with unmanaged 0.)
- Exact MTTR/MTBF definitions (down events only, or trouble/critical too?).
- Does `alarm_count` count trouble and critical alarms, or only down?
- AppLogs ErrorCode 1701 = "no results" is inferred.
