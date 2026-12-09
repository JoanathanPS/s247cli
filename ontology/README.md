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

Code tables, such as status `2` = trouble, are `enums`.

## Files

| File | Contents |
|---|---|
| `sources.yaml` | The lineage registry. Every element cites ids from here |
| `core.yaml` | Data centers, OAuth, scopes, time windows, output contract, exit codes |
| `monitors.yaml`, `status.yaml`, `groups.yaml` | Monitors, types, state, current status, groups |
| `reports.yaml`, `outages.yaml`, `logs.yaml`, `dashboards.yaml` | Reports and their metrics, outages and alarms, poll logs and AppLogs, dashboards |
| `ossie/site24x7.ossie.yaml` | Generated Apache Ossie export. Do not edit by hand |

## Rules

- **Lineage on everything.** Each element lists source ids. A source has a `kind`:
  `api_doc`, `help_doc`, `kb`, `ui`, `recorded_fixture`, `docs_fixture`, `repo_doc`,
  `code` or `live`. Pages from the docs crawl also carry `crawl_file`. The crawl itself
  stays outside the repo.
- **Fields need a sample.** A mapping's `fixture` is a file under `testdata/fixtures`.
  A `recorded/` fixture is preferred. A `docs/` fixture is allowed only when the
  mapping or field has the `not_recorded` flag. `none` is only for endpoints with
  no sample at all, such as AppLogs.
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
- **Read-only.** Mappings describe GET endpoints only.

## Adding a term

1. Add or reuse a source in `sources.yaml`.
2. Add the element to the right file, with `lineage`, any `flags` and
   `certification: {status: draft}`.
3. For a new response field, add it to the mapping with `path`, `term`, `type`
   and `cli`, and make sure the fixture contains it.
4. Run the tests:

   ```sh
   go test ./ontology ./internal/cli -run 'Ontology|Explain|Schema'
   go test ./ontology -run Ossie -update   # regenerate the Ossie export
   ```

The tests check that every reference resolves, every mapped path exists in its
fixture, code tables match the Go tables, metric formulas reproduce the fixture
values, mappings agree with each command's endpoint, scope and version, and no
fixture data leaks into the ontology.

## Path syntax

Paths are dot-separated from the response root. `[]` means every array element,
or the object itself when the value is an object. `*` means every key of an object.
Example: `data.locations[].availability_percentage`.
