# Site24x7 ontology – handoff

Written 2026-12-09 for the next coding sessions, updated the same day. Read this first.

## Goal (agreed with Jonny)
Build a Site24x7 ontology modelled on NVIDIA/auto-ontology and ship it with s247cli,
so AI agents get Site24x7 terms, fields and metrics right. The TL wants it complete:
every step, every page, every known fact recorded.

## Scope: reads now, writes planned
- Now: read-only. Every command is a GET, using the four read scopes
  (`Site24x7.Reports.Read`, `Site24x7.Admin.Read`, ...). `TestClientIsGETOnly` and
  `TestEveryCommandIsGETOnly` enforce it, and `api` refuses side-effect GETs
  (`monitor/poll_now`, `aws/external_id`).
- Planned, not built: write commands, only after the TL's written sign-off. Each one must
  - default to a dry run that prints the exact request (method, path, body) and changes nothing;
  - send only with an explicit `--yes`;
  - use separate write scopes in a separate login, so a read-only token can never write;
  - live in its own clearly marked command group and ontology section, with its own tests.

Motivating example: `reports availability` showed 0.03% available with 21h41m down in a
24h window. Correct, because Site24x7 computes availability over *monitored* time only
(monitor started polling 1h32m into the window). The UI shows 0.029%. Agents and humans
read this as a contradiction. An ontology with exact metric definitions fixes this.

## What NVIDIA/auto-ontology is (reference, not a dependency)
- Repo: https://github.com/NVIDIA/auto-ontology (Apache-2.0, Python).
- Builds a semantic ontology from database metadata so agents write accurate SQL.
- Pipeline: catalog ingest -> per-table compilation -> cross-table compilation -> expert certification.
- Six elements: Concept (terms, descriptions, synonyms), Mapping (terms -> columns),
  Relationship (joins), Metric (reviewed reusable SQL), Lineage (source of each fact),
  Certification (expert review status).
- Export format: Apache Ossie YAML. Agent access via MCP server (read-only tools),
  REST API, and skills (AGENTS.md, skills/).
- It targets SQL databases, so we do NOT run it. We reuse its model for a REST API source.

## Mapping the six elements to Site24x7
- Concept: monitor, monitor type, monitor group, location, status, alarm, outage,
  maintenance, threshold profile, notification profile, user group, report, log, etc.
- Mapping: term -> API endpoint + JSON field + s247cli command (+ UI page).
  Status codes, monitor type codes, period codes go here.
- Relationship: monitor <-> group, monitor <-> location, outage <-> monitor, etc.
- Metric: availability, downtime, MTTR, response time, with exact formulas and caveats.
- Lineage: doc URL, recorded fixture path, or UI page for every fact. Flag undocumented
  ones (e.g. AppLogs endpoints only appear in help/KB pages).
- Certification: everything "draft" until checked against the UI by Jonny/TL.

## Known facts already gathered (s247cli work)
- Auth: Zoho OAuth, PKCE S256, loopback http://127.0.0.1:8765/callback, Mobile-based client
  (no secret). Device flow needs a Non-browser client with secret (untested).
  Non-browser client gives "Invalid Redirect Uri" in browser flow.
- Headers: Authorization: Zoho-oauthtoken; Accept: application/json; version=2.0
  (Retrieve Monitor and monitor groups need 2.1).
- DCs: us, eu, cn, in, au, jp, ca, uk, ae, sa (see s247cli/internal/dc/dc.go).
- /api/reports/availability_summary/{id}?period= exists; `reports availability` now uses it
  (ontology: `map.availability`, which replaced `map.availability_summary`).
- AppLogs /api/applog/search/... and /api/applog/saved_searches/download/... only in help/KB.
- Error 1701 treated as zero results (guess, unverified).
- Availability % is over monitored time; UI rounds to 3 decimals.
- Network to site24x7.in times out ~1 in 4 calls (~21s). Should be exit 5 + retry hint.
- Sources in repo: s247cli/testdata/fixtures/recorded/*.json, s247cli/testdata/docs/
  (m3_endpoints.md, site24x7_constants.txt), s247cli/internal/cli/*.go.

## Folder layout here
- crawl/docs/  Site24x7 help docs, saved as markdown (one file per page, URL in front matter).
- crawl/api/   API reference pages (https://www.site24x7.com/help/api/), markdown.
- crawl/ui/    UI walkthrough: one markdown per screen, with path, every button/tab/field,
               what it shows, which API backs it. Screenshots optional.
- notes/       Session notes, open questions, decisions.
- Final ontology files go in the repo later (proposed: s247cli/ontology/*.yaml).

## Rules for every session
- Read-only. In the UI, NEVER click Save, Add, Delete, Suspend, Activate, Enable, Disable,
  Test/Run now, Apply, or anything that submits. Open, look, cancel/close.
- No real monitor names, IDs, emails, tokens, client IDs in ontology files or git.
  Crawl output stays here, outside the repo, and is not committed.
- Be polite when crawling: one request at a time, a short delay, respect robots.txt.
- No commits unless Jonny says. No Claude attribution lines in commits.
- Log progress in notes/PROGRESS.md so the next session can resume.

## Plan
1. Session A (crawl): DONE. Knowledge base in crawl/ (outside the repo): API reference 904
   files, help docs 1997, KB 87, UI 357 screens, crawl/INDEX.md. Gaps: docs/ontology/CRAWL-GAPS.md.
   Status and resume commands: docs/ontology/PROGRESS.md. Tools: tools/crawler/.
2. Session B (ontology): v1 is in the repo: ontology/*.yaml, Ossie export
   (ontology/ossie/site24x7.ossie.yaml, golden-tested), `s247cli explain <term>`, SKILL.md
   section. Notes such as the groups pitfall are concept notes. Progress:
   docs/ontology/ONTOLOGY_PROGRESS.md.
