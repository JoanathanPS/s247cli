# Crawl plan (Session A)

Date: 2026-12-09. Read-only. No commits. Output stays in ontology-workspace/.

## Findings that shape the plan
- robots.txt disallows `/api/`, `/app/`, `/search.html` etc. `/help/` and `/help/api/` are allowed.
- The API reference is ONE page (`/help/api/`, ~6 MB HTML): 86 `<h1>` groups, 818 `<h2>` sections,
  1050 `<h3>`. No other `/help/api/*` pages are linked from it.
- Help pages are not in the sitemap. The `/help/` hub links ~190 pages in its left nav.

## Tooling
- `tools/crawl.py` (Python 3.13, venv in `tools/.venv`: requests, beautifulsoup4, markdownify).
- One request at a time, 1.5 s delay (+ jitter), checks robots.txt via `urllib.robotparser`,
  UA `s247-kb-crawler (read-only research)`.
- Resumable: skips any page whose output file exists; keeps `crawl/_state/*.json` (queue, done, failed).
- Raw HTML cached in `crawl/_raw/` (so re-splitting never re-downloads).

## Step 1 – API reference -> crawl/api/
- Fetch `/help/api/` once; split by `<h1>` group into folders and `<h2>` section into files:
  `crawl/api/<NN-group>/<NNN-section>.md`.
- Each file starts with front matter: `url` (with `#anchor`), `fetched` date, `group`, `section`.
- Keep: endpoint lines (method + path), params tables, request/response JSON, error codes,
  constants tables. Tables -> markdown tables; code -> fenced blocks.
- Also follow any other `/help/api/...` link found (none expected).

## Step 2 – Help docs -> crawl/docs/
- BFS from seed pages, only URLs under `/help/` that match the topic prefixes:
  monitors / monitor types (internet-service-metrics, server-metrics, website, synthetic, etc.),
  admin/* (groups, configuration profiles: thresholds, notification, location, user/user groups,
  scheduled maintenance, IT automation, tags), alarms, outages/incident-management, reports,
  log-management, log-collectors, dashboards, getting-started, glossary.
- Depth limit 3, page cap ~800, strip nav/footer, keep tables and code.
- File name = URL path slug, e.g. `crawl/docs/admin__configuration-profiles__threshold.md`.

## Step 3 – UI walkthrough -> crawl/ui/
- Built-in browser, `.in` account (you sign in if needed).
- Visit every left-nav menu, tab, and sub-screen. One file per screen:
  `crawl/ui/<area>-<screen>.md` with nav path, URL pattern (IDs replaced by `<id>`),
  buttons, tabs, filters, columns, fields, what it shows, backing API section / doc page.
- Dialogs: open, read fields, Cancel/close. NEVER click Save, Add, Delete, Suspend, Activate,
  Enable, Disable, Apply, Test, Run now, or anything that submits.
- Real monitor names, IDs, emails replaced with placeholders in the notes.

## Step 4 – crawl/INDEX.md
- Every file with a one-line summary (generated for api/docs, hand-written for ui).
- Gaps: UI features with no API; API fields with no docs; doc-only endpoints (AppLogs).

## Step 5 – notes/PROGRESS.md
- Updated after each step and every ~20 UI screens, with exact resume point.

## Order
1 -> 2 run by script (step 2 can run in background) while 3 is done in the browser. Then 4, 5.

## Changes approved by Jonny (2026-12-09)
- Step 2 crawls ALL of /help/ (no topic filter), cap ~800 pages, resumable.
- Also /kb/ pages: BFS from /kb/, save only pages whose HTML mentions `/api/` or `applog`
  (robots.txt allows /kb/). KB check cap 200. Output: crawl/kb/.
- tools/ lives in ontology-workspace/, never in the repo.
- Every UI screen file gets a `Gaps:` line.
- Redirects followed only within site24x7.com; every redirect chain logged in
  crawl/_state/redirects.json; rebrand/rename redirects called out in INDEX.md.
