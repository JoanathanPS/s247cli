# Progress

- 2026-12-09: workspace and HANDOFF.md created.
- 2026-12-09 (Session A, crawl): plan in notes/PLAN-crawl.md (approved with changes, listed there).

## Step status
| Step | Status | Resume |
|---|---|---|
| 1 API reference | DONE: 904 files in crawl/api/ (86 groups) from the single /help/api/ page | `tools/.venv/Scripts/python tools/crawl.py resplit` rebuilds from crawl/_raw |
| 2 Help docs + KB | RUNNING in background | `tools/.venv/Scripts/python -u tools/crawl.py docs > crawl/_state/docs.log` (resumes from crawl/_state/docs.json) |
| 3 UI walkthrough | NOT STARTED | see list in this file once started |
| 4 INDEX.md | NOT STARTED | |

## Tooling
- tools/crawl.py, venv tools/.venv (requests, beautifulsoup4, markdownify). Outside the repo.
- Raw HTML cache crawl/_raw/, state + redirect log crawl/_state/.
