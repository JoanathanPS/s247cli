# Loading s247cli into Zia Agents

s247cli can generate two files from its built-in ontology, offline (no login, no API call):

| File | Command | Use in Zia Agents |
|---|---|---|
| OpenAPI 3.0 YAML | `s247cli explain --export openapi --out site24x7.openapi.yaml` | Source for custom tools (one per operation) |
| Markdown knowledge base | `s247cli explain --export kb --out site24x7.kb.md` | Document for the agent's knowledge base |

Without `--out` both go to stdout. The OpenAPI file has read operations only; see
"Write operations" below. The output is sorted, so a regenerated file only differs when the
ontology changed. Both are generated from whatever the ontology holds, so new read groups and write
mappings appear after you regenerate. The committed copies used as test goldens are in
`ontology/export/`.

## What is in the OpenAPI file

- One operation per read mapping: method, path, a one-line summary, the concept definition and the
  matching s247cli command.
- `x-s247cli-kind` is `read` for every operation in the default file. Write mappings (calls that
  change Site24x7) are left out; see "Write operations".
- Each operation's `security` names its OAuth scope, for example `Site24x7.Reports.Read`. The
  `zohoOAuth` scheme lists every scope in use. Its URLs are for the US data center; other data
  centers use their own Zoho accounts host (see `s247cli auth login --help`), and the `servers` list
  has one entry per data center.
- The version header: every operation has a required `Accept` header parameter whose only allowed
  value is `application/json; version=2.0` (or `2.1` for monitor and monitor group retrieval), and
  `x-s247cli-api-version` repeats it. OpenAPI says tools may ignore header parameters named `Accept`.
  If Zia does not send it, add it as a fixed custom header on the tool by hand.
- Auth is `Authorization: Zoho-oauthtoken <access token>`.

Limits: the ontology records endpoints and response fields, not query parameters, so operations
declare only path parameters (and a literal `?name=` in the endpoint). Query parameters such as
`period` are missing; take them from `s247cli <command> --help` or the Site24x7 API reference and add
them by hand. Response schemas are a plain object.

## Write operations

The OpenAPI export leaves out write mappings by default. A tool loaded into an external agent can be
called directly, so the agent could change Site24x7 and skip the dry run and the confirmation that
s247cli puts in front of every write. Keeping writes out of the file means the agent cannot reach
them at all.

`s247cli explain --export openapi --include-writes` adds them back. Those operations are marked
`x-s247cli-kind: write` and carry `x-s247cli-write` (effect, dry-run, confirmation flag,
reversibility). Do not expose them to an agent without a human confirmation step.

The knowledge base always lists write endpoints in its endpoint table. It is a document the agent
reads, not a set of callable tools, so it describes what exists without giving a way to call it, and
an agent that knows a write exists can tell the user it is not available.

## What is in the knowledge base

Concepts, console-only features (no API), code tables, metrics with their formulas, pitfalls,
relationships and an endpoint table. Each entry is a short section under its own heading and shows
its certification (`draft` until a person checks it) and flags (`inferred`, `ui_only`, `undocumented`,
`docs_vs_live`, `not_recorded`). Flagged facts are weaker; an agent should say so when it uses one.

## Loading into Zia Agents

I could not confirm Zia Agents' exact import or upload steps from public documentation, so none are
given here. Check Zoho's current Zia Agents help for these two points and follow what it says:

1. Whether an agent can add a custom tool from an OpenAPI 3.0 file (upload or URL), how it asks for
   OAuth details, and whether it accepts per-operation scopes and a fixed `Accept` header.
2. Whether a knowledge base accepts a markdown upload, and any size or format limit. If it needs
   another format, the file is plain markdown with `##` and `###` headings and can be converted.

Things that hold whatever the screens look like:

- The Site24x7 OAuth client and tokens are yours. Never paste a client secret or token into the
  OpenAPI file or the knowledge base; give them to Zia only through its own connection settings.
- Start with read operations only, and check one tool call against `s247cli <command>` output.
- Regenerate both files after the ontology changes, then upload them again.
