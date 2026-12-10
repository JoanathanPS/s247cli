# Site24x7 ontology

What Site24x7 terms, fields, codes and numbers mean, and where s247cli shows them.
It is built into the binary: `s247cli explain <term>` reads it offline, and
`s247cli schema` lists the terms each command returns.

The model follows NVIDIA auto-ontology's six elements:

| Element | File key | What it holds |
|---|---|---|
| Concept | `concepts` | A term with its definition, synonyms and "not to confuse with" |
| Mapping | `mappings` | One endpoint: version, scope, command, fixture, and each JSON path with its term and CLI field |
| Relationship | `relationships` | How two concepts connect, through which fields |
| Metric | `metrics` | A number with its exact formula, exclusions, unit, rounding and pitfalls |
| Lineage | `sources.yaml` | Where each fact comes from |
| Certification | `certification` on every element | Whether a person has checked it |

Code tables, such as status `2` = trouble, are `enums`. `coverage.yaml` lists the 86 groups of
the Site24x7 API reference and how s247cli covers each one.

## Files

| File | Contents |
|---|---|
| `sources.yaml` | The lineage registry. Every element cites ids from here |
| `core.yaml` | Data centers, OAuth, scopes, time windows, output contract, exit codes |
| `monitors.yaml`, `status.yaml`, `groups.yaml` | Monitors, types, state, current status, groups |
| `maintenance.yaml`, `automation.yaml` | Scheduled maintenance and IT automation, with the write mappings |
| `tags.yaml`, `profiles.yaml`, `users.yaml` | Tags, threshold, notification and location profiles, users, roles and user groups |
| `oncall.yaml`, `audit.yaml`, `statuspages.yaml` | On-call schedules, the audit log, status pages and their announcements |
| `sla.yaml`, `anomalies.yaml` | SLA reports and AI-detected anomalies |
| `apm.yaml`, `rum.yaml`, `msp.yaml` | APM Insight, Real User Monitoring and MSP customer accounts |
| `reports.yaml`, `outages.yaml`, `logs.yaml`, `dashboards.yaml` | Reports and their metrics, outages and alarms, poll logs and AppLogs, dashboards |
| `report_types.yaml`, `cloud.yaml` | Report types with no command (summary, trend, top N, security and others); VMware and Azure |
| `admin.yaml`, `integrations.yaml` | Account configuration (business hours, email templates, pollers and so on); OAuth providers, web tokens and third-party integrations |
| `investigate.yaml`, `ui_only.yaml` | Terms of the investigate report; console features with no API (`ui_only`) |
| `coverage.yaml` | The 86 API reference groups: status, commands, concepts. `docs/coverage.md` is generated from it |
| `ossie/site24x7.ossie.yaml` | Generated Apache Ossie export. Do not edit by hand |
| `export/` | Generated OpenAPI (reads only) and knowledge-base exports. Do not edit by hand |

Generated from the ontology, and checked by golden tests:

| File | Export |
|---|---|
| `docs/ontology/CATALOG.md` | `s247cli explain --export catalog`: stats, coverage map, terms by area, metrics, mappings, lineage |
| `docs/ontology/catalog.html` | `s247cli explain --export html`: the same as one offline HTML page with a search box |
| `docs/coverage.md` | `s247cli explain --export coverage` |

## Rules

- **Lineage on everything.** Each element lists source ids. A source has a `kind`:
  `api_doc`, `help_doc`, `kb`, `ui`, `recorded_fixture`, `docs_fixture`, `repo_doc`,
  `code` or `live`. Pages from the docs crawl also carry `crawl_file`. The crawl itself
  stays outside the repo.
- **Fields need a sample.** A mapping's `fixture` is a file under `testdata/fixtures`.
  A `recorded/` fixture is preferred. A `docs/` fixture is allowed only when the
  mapping or field has the `not_recorded` flag. `none` is for endpoints with
  no sample in the repo, such as AppLogs. Most mappings with no command use `none`
  and list no fields: field paths are never written without a sample to check them.
- **Flags say how sure we are.**

  | Flag | Meaning |
  |---|---|
  | `undocumented` | Not in the official docs |
  | `ui_only` | Only seen in the web UI |
  | `inferred` | Derived from data or code, not stated by Site24x7 |
  | `docs_vs_live` | The docs and the live API disagree |
  | `not_recorded` | No recorded fixture shows it |

- **Certification.** New elements are `draft`. A person who checks an element against
  its sources sets `reviewed`, and `certified` once it is relied on, with `by` and `date`.
  Never certify an element with the `inferred` flag without a source that states it.
- **Every endpoint of the API reference.** Every mapping names its API reference `group`
  (1-86, as in `coverage.yaml`); an endpoint outside the reference (AppLogs search) has no
  group and the `undocumented` flag. Every group lists its concepts, and every group that is
  not `skipped` has at least one read mapping.
- **Reads and writes.** Every mapping has a `kind`. Write mappings (`maintenance.yaml`,
  `automation.yaml`) describe the write commands, which dry-run first and need `--yes`.
  See [Read and write mappings](#read-and-write-mappings).

## Read and write mappings

| | `kind: read` | `kind: write` |
|---|---|---|
| Id | `map.<name>` | `write.<name>` |
| Endpoint | `GET /...` | `POST`, `PUT`, `PATCH` or `DELETE /...` |
| Scope | ends in `.Read` (e.g. `Site24x7.Reports.Read`) | a separate write scope, never `.Read` (e.g. `Site24x7.Admin.Update`) |
| `write` block | not allowed | required |

The `write` block says what the command must show and ask before it changes anything:

```yaml
  - id: write.monitor_suspend
    kind: write
    write:
      effect: Suspends one monitor; it stops polling and alerting.
      dry_run: Prints the request and the monitor it would suspend; sends nothing.
      confirm: "--yes"          # the only accepted value
      reversible: "yes"         # yes, no or partly
      undo: PUT /monitors/activate/{id}
    concept: monitor
    endpoint: PUT /monitors/suspend/{id}
    scope: Site24x7.Admin.Update
    ...
```

A mapping with a `command` must match that command's `apiDoc` exactly (endpoint, scope,
version). A mapping with no command has an `access` instead:

| `access` | Meaning |
|---|---|
| `api` | a read with no command; `s247cli api <path>` sends it |
| `refused` | a read that `s247cli api` refuses (it returns a secret or has a side effect) |
| `none` | a write s247cli does not implement |

A write with no command has a `write` block with `effect`, `reversible` and, when known,
`undo`, but no `dry_run` or `confirm`: there is no command to dry-run. Its `reversible`
is judged from the endpoint list (a create can be deleted, a delete cannot be undone);
when that is unclear the mapping is flagged `inferred`. `TestOntologyAccessMatchesAPI`
checks `api` and `refused` against the refusal list of `s247cli api`.

`Validate` enforces every rule in the table and the `write` block (`kind_test.go`). Put write
mappings after the reads in each file, under a `# --- writes ---` comment, so they stand out.
Adding a write mapping does not make the CLI write. The command still needs its own
`--dry-run` and `--yes` handling and tests, and the GET-only tests in `internal/cli` must
change on purpose.

## Adding a term

1. Add or reuse a source in `sources.yaml`.
2. Add the element to the right file, with `lineage`, any `flags` and
   `certification: {status: draft}`.
3. For a new response field, add it to the mapping with `path`, `term`, `type`
   and `cli`, and make sure the fixture contains it.
4. Run the tests:

   ```sh
   go test ./ontology ./internal/cli -run 'Ontology|Explain|Schema'
   go test ./ontology -run Golden -update  # regenerate every export and catalog
   ```

The tests check that every reference resolves, every mapped path exists in its
fixture, code tables match the Go tables, metric formulas reproduce the fixture
values, mappings agree with each command's endpoint, scope and version, no
fixture data leaks into the ontology, and the committed exports, catalogs and
`docs/coverage.md` are up to date.

## Path syntax

Paths are dot-separated from the response root. `[]` means every array element,
or the object itself when the value is an object. `*` means every key of an object.
Example: `data.locations[].availability_percentage`.
