# Progress

- 2026-12-09: workspace and HANDOFF.md created.
- 2026-12-09 (Session A, crawl): plan in notes/PLAN-crawl.md (approved with changes, listed there).
- 2026-12-09: s247cli moved to https://github.com/JoanathanPS/s247cli (main). HANDOFF, notes and
  tools/crawl.py copied to the repo (docs/ontology/, tools/crawler/). Crawl output never committed.
- 2026-12-09: crawl finished. crawl/INDEX.md built.
- 2026-12-09: docs cap raised; all of /help/ crawled (2003 URLs). INDEX.md rebuilt: api 904, docs 1997, kb 87, ui 357.

## Step status
| Step | Status | Resume / rebuild |
|---|---|---|
| 1 API reference | DONE: 904 files in crawl/api/ (86 groups) from the single /help/api/ page | `tools/.venv/Scripts/python tools/crawl.py resplit` |
| 2 Help docs | DONE: all of /help/. 2003 URLs fetched, 1997 files in crawl/docs/ (some URLs share a file name). 25 failed: broken links on the site (24 x 404, 1 x 403). The first run stopped at 800; a resume bug dropped capped URLs, fixed (seen-but-unfetched URLs are re-queued) | `tools/.venv/Scripts/python -u tools/crawl.py docs` (DOC_CAP 5000) |
| 2b KB | DONE (links from the first 800 help pages): 87 saved in crawl/kb/, 546 skipped (no /api/ or applog in the article body), 1 failed, out of 638 links. 1 rename redirect noted in INDEX | `tools/.venv/Scripts/python -u tools/crawl.py kb` |
| 3 UI walkthrough | DONE: 357 screen files in crawl/ui/ from 25 scan parts (crawl/ui/_scans/part-00..22 + _done) | `tools/.venv/Scripts/python tools/ui_render.py` |
| 4 INDEX.md | DONE: crawl/INDEX.md (every file + one-line summary, gaps, redirects) | `tools/.venv/Scripts/python tools/build_index.py` |

## Notes on the data
- KB lives on support.site24x7.com/portal/en/kb/articles/* (www.site24x7.com/kb/ is 404). Links were
  harvested from the crawled help HTML; the /api/ or applog match is on the article body only,
  because page scripts contain "/api/".
- No rebrand redirects inside www.site24x7.com/help/ were seen. One KB article redirects to a renamed one.
- UI coverage: home, alarms, every left-rail area, reports, all admin screens, 148 add-monitor
  forms and one monitor detail page (Summary and RCA tabs). The account is an evaluation account
  with only web/BGP/SSL monitors, so APM, server, VMware, cloud and network screens are mostly
  empty states, add pages or agent install pages.
- Add forms: only fields visible on load were read (no tab opened inside a form). The shared
  sections every form has (configuration profiles, groups, tags, IT automation, alert settings)
  are described once in a note on each form file instead of listed.
- Nothing was saved, added, deleted or submitted. One "Unsaved Changes" prompt (from leaving an
  untouched form) was answered with "Yes, leave", which discards.
- Placeholders replace monitor names, IDs, emails, hosts, IPs and user alert group names in
  crawl/ui and INDEX.md. Checked with grep before finishing.

## UI walkthrough method
- Built-in browser tab on https://www.site24x7.in/app/client, signed in.
- In-page helpers (saved copy: tools/ui_helpers.js): `__kbScan()` reads headings, tabs, buttons,
  fields, labels, columns and scrubs emails/IPs/hosts/IDs; `__queue` = route list; `__scans` =
  results; `__export` / `__fexport` export chunks; `__wait` is MessageChannel-based because page
  timers are throttled when the Claude window is hidden; `__leave()` answers the unsaved-changes prompt.
- Forms reuse one Angular view, so the queue hops to another route between forms or the scan is stale.
- Page CSP blocks posting to localhost, so chunks pass through the session into
  crawl/ui/_scans/part-NN.json. Compact form chunks use keys h/t/b/f/c; LINUXAGENT and WINAGENT
  stand for the shared agent install pages. ui_render.py expands both.
- Route -> API/doc/gaps mapping: tools/ui_map.py (first match wins).

## Tooling
- tools/crawl.py, venv tools/.venv (requests, beautifulsoup4, markdownify). Outside the repo.
- tools/ui_render.py, tools/ui_map.py, tools/build_index.py, tools/ui_helpers.js.
- Raw HTML cache crawl/_raw/, state + redirect log crawl/_state/.
