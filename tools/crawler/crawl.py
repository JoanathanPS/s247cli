"""Polite, resumable crawler for the Site24x7 knowledge base.

Usage (from ontology-workspace/):
  tools/.venv/Scripts/python tools/crawl.py api     # /help/api/ -> crawl/api/
  tools/.venv/Scripts/python tools/crawl.py docs    # all of /help/ -> crawl/docs/, plus matching /kb/
  tools/.venv/Scripts/python tools/crawl.py resplit # rebuild crawl/api/ from cached raw HTML

One request at a time, 1-2 s delay, robots.txt respected, redirects followed only within
site24x7.com (all logged). Resume: state in crawl/_state/, raw HTML in crawl/_raw/,
pages with an existing output file are skipped.
"""
import datetime
import hashlib
import json
import random
import re
import sys
import time
import urllib.robotparser
from pathlib import Path
from urllib.parse import urldefrag, urljoin, urlparse, urlunparse

import requests
from bs4 import BeautifulSoup
from markdownify import markdownify

ROOT = Path(__file__).resolve().parent.parent
CRAWL = ROOT / "crawl"
RAW = CRAWL / "_raw"
STATE = CRAWL / "_state"
BASE = "https://www.site24x7.com"
UA = "s247-kb-crawler/1.0 (read-only research; one request at a time)"
DELAY = (1.0, 2.0)
DOC_CAP = 5000
KB_CAP = 2000
TODAY = datetime.date.today().isoformat()

for d in (RAW, STATE, CRAWL / "api", CRAWL / "docs", CRAWL / "kb"):
    d.mkdir(parents=True, exist_ok=True)

session = requests.Session()
session.headers["User-Agent"] = UA
_robots = {}
_last = [0.0]


class _Robots:
    """robots.txt per host."""

    def can_fetch(self, ua, url):
        host = urlparse(url).scheme + "://" + urlparse(url).netloc
        if host not in _robots:
            rp = urllib.robotparser.RobotFileParser(host + "/robots.txt")
            rp.read()
            _robots[host] = rp
        return _robots[host].can_fetch(ua, url)


robots = _Robots()


def load(name, default):
    p = STATE / name
    return json.loads(p.read_text(encoding="utf-8")) if p.exists() else default


def save(name, obj):
    p = STATE / name
    tmp = p.with_suffix(".tmp")
    tmp.write_text(json.dumps(obj, indent=1, ensure_ascii=False), encoding="utf-8")
    for i in range(10):  # Windows: indexer/AV can hold the target briefly
        try:
            tmp.replace(p)
            return
        except PermissionError:
            time.sleep(0.5 * (i + 1))
    tmp.replace(p)


redirects = load("redirects.json", {})


def on_site(url):
    host = urlparse(url).hostname or ""
    return host == "site24x7.com" or host.endswith(".site24x7.com")


def norm(url):
    """Drop fragment, query and trailing index.html; force https www host."""
    url, _ = urldefrag(url)
    p = urlparse(url)
    path = p.path or "/"
    return urlunparse(("https", "www.site24x7.com", path, "", "", ""))


def raw_path(url):
    return RAW / (hashlib.sha1(url.encode()).hexdigest()[:16] + ".html")


def fetch(url):
    """GET with polite delay; follow redirects only on site24x7.com. Returns (final_url, html) or raises."""
    cache = raw_path(url)
    if cache.exists():
        meta = cache.with_suffix(".json")
        final = json.loads(meta.read_text())["final"] if meta.exists() else url
        return final, cache.read_text(encoding="utf-8")
    cur, chain = url, []
    for _ in range(6):
        if not robots.can_fetch(UA, cur):
            raise PermissionError(f"robots.txt disallows {cur}")
        wait = random.uniform(*DELAY) - (time.time() - _last[0])
        if wait > 0:
            time.sleep(wait)
        r = session.get(cur, allow_redirects=False, timeout=40)
        _last[0] = time.time()
        if r.is_redirect or r.status_code in (301, 302, 303, 307, 308):
            nxt = urljoin(cur, r.headers.get("Location", ""))
            chain.append({"from": cur, "to": nxt, "status": r.status_code})
            if not on_site(nxt):
                redirects[url] = {"chain": chain, "stopped": "off-site"}
                save("redirects.json", redirects)
                raise ValueError(f"off-site redirect to {nxt}")
            cur = nxt
            continue
        if chain:
            redirects[url] = {"chain": chain, "final": cur}
            save("redirects.json", redirects)
        if r.status_code != 200:
            raise ValueError(f"HTTP {r.status_code}")
        r.encoding = r.encoding if r.encoding and r.encoding.lower() != "iso-8859-1" else "utf-8"
        cache.write_text(r.text, encoding="utf-8")
        cache.with_suffix(".json").write_text(json.dumps({"url": url, "final": cur, "fetched": TODAY}))
        return cur, r.text
    raise ValueError("too many redirects")


def to_md(nodes_html):
    md = markdownify(nodes_html, heading_style="ATX", bullets="-", code_language="")
    md = re.sub(r"\n{3,}", "\n\n", md)
    return md.strip() + "\n"


def slug(text, n=60):
    s = re.sub(r"[^a-z0-9]+", "-", text.lower()).strip("-")
    return s[:n].rstrip("-") or "x"


def front(**kv):
    lines = ["---"]
    for k, v in kv.items():
        if v is None or v == "":
            continue
        v = str(v).replace("\n", " ")
        lines.append(f"{k}: {json.dumps(v, ensure_ascii=False)}")
    lines.append("---\n")
    return "\n".join(lines)


# ---------------------------------------------------------------- API reference

def split_api(html, url, fetched):
    soup = BeautifulSoup(html, "html.parser")
    heads = soup.select("div.content > h1, div.content > h2")
    content = heads[0].parent
    out = CRAWL / "api"
    g_idx, s_idx, group, gdir = 0, 0, None, None
    written, other_links = [], set()
    children = [c for c in content.children if getattr(c, "name", None)]
    i = 0
    preface = []
    while i < len(children) and children[i].name not in ("h1", "h2"):
        preface.append(children[i]); i += 1
    while i < len(children):
        h = children[i]
        body = []
        i += 1
        while i < len(children) and children[i].name not in ("h1", "h2"):
            body.append(children[i]); i += 1
        for b in body:
            for a in b.find_all("a", href=True):
                full = urljoin(url, a["href"])
                if on_site(full) and "/help/api/" in full and urldefrag(full)[0].rstrip("/") != url.rstrip("/"):
                    other_links.add(norm(full))
        title = h.get_text(" ", strip=True)
        anchor = h.get("id", "")
        if h.name == "h1":
            g_idx += 1; s_idx = 0; group = title
            gdir = out / f"{g_idx:02d}-{slug(title, 40)}"
            gdir.mkdir(exist_ok=True)
            if not body:
                continue
            fname = gdir / "000-overview.md"
            section = title
        else:
            s_idx += 1
            if gdir is None:
                g_idx += 1; group = "Preface"; gdir = out / f"{g_idx:02d}-preface"; gdir.mkdir(exist_ok=True)
            fname = gdir / f"{s_idx:03d}-{slug(title)}.md"
            section = title
        md = front(url=f"{url}#{anchor}" if anchor else url, fetched=fetched, group=group, section=section)
        md += f"# {section}\n\n" + to_md("".join(str(b) for b in body))
        fname.write_text(md, encoding="utf-8")
        written.append(str(fname.relative_to(CRAWL)))
    return written, sorted(other_links)


def run_api(resplit=False):
    url = BASE + "/help/api/"
    final, html = fetch(url)
    fetched = json.loads(raw_path(url).with_suffix(".json").read_text())["fetched"]
    written, others = split_api(html, final, fetched)
    print(f"api: wrote {len(written)} section files; other /help/api/ links: {len(others)}")
    done = load("api_extra.json", {})
    for o in others:
        if o in done:
            continue
        try:
            f2, h2 = fetch(o)
            p = save_doc_page(o, f2, h2, CRAWL / "api" / "extra")
            done[o] = p
        except Exception as e:  # noqa: BLE001
            done[o] = f"FAILED: {e}"
        save("api_extra.json", done)
    save("api_files.json", written)


# ---------------------------------------------------------------- help docs + kb

def doc_name(url):
    path = urlparse(url).path.strip("/")
    path = re.sub(r"\.html?$", "", path)
    return (path.replace("/", "__") or "index") + ".md"


def extract(html):
    soup = BeautifulSoup(html, "html.parser")
    title = (soup.find("h1") or soup.find("title"))
    title = title.get_text(" ", strip=True) if title else ""
    crumbs = soup.select_one("nav.breadcrumbs")
    crumbs = " > ".join(x.get_text(" ", strip=True) for x in crumbs.find_all(["a", "span", "li"]) if x.get_text(strip=True)) if crumbs else ""
    main = soup.select_one("section.article") or soup.select_one("div.content") or soup.find("main") or soup.body
    for t in main.find_all(["script", "style", "noscript", "iframe", "form"]):
        t.decompose()
    return soup, title, crumbs, main


def save_doc_page(url, final, html, outdir):
    soup, title, crumbs, main = extract(html)
    outdir.mkdir(parents=True, exist_ok=True)
    fname = outdir / doc_name(final)
    md = front(url=url, final_url=final if final != url else "", fetched=TODAY, title=title, breadcrumbs=crumbs)
    md += to_md(str(main))
    fname.write_text(md, encoding="utf-8")
    return str(fname.relative_to(CRAWL))


def links_of(soup, base):
    for a in soup.find_all("a", href=True):
        href = a["href"].strip()
        if href.startswith(("mailto:", "javascript:", "tel:")):
            continue
        full = urljoin(base, href)
        if on_site(full):
            yield norm(full)


def is_help(u):
    p = urlparse(u).path
    return p.startswith("/help/") and not p.startswith("/help/api") and p.endswith((".html", "/")) \
        and not re.search(r"/help/(images|css|js|pdf)/", p)


def is_kb(u):
    p = urlparse(u).path
    return p.startswith("/kb/") and p.endswith((".html", "/"))


def run_docs():
    st = load("docs.json", None) or {"queue": [BASE + "/help/", BASE + "/help/home.html", BASE + "/kb/"],
                                     "seen": [], "done": {}, "failed": {}, "kb_done": {}, "kb_skipped": []}
    seen = set(st["seen"]) | set(st["queue"])
    # resume: re-queue pages seen but never fetched (older runs dropped them once the cap was hit)
    handled = set(st["done"]) | set(st["failed"]) | set(st["kb_done"]) | set(st["kb_skipped"])
    st["queue"] += [u for u in sorted(seen) if u not in handled and u not in st["queue"] and is_help(u)]
    n = 0
    while st["queue"]:
        doc_count = sum(1 for v in st["done"].values() if v)
        kb_count = len(st["kb_done"]) + len(st["kb_skipped"])
        url = st["queue"].pop(0)
        kb = is_kb(url)
        if url in st["done"] or url in st["failed"] or url in st["kb_done"] or url in st["kb_skipped"]:
            continue
        if not kb and doc_count >= DOC_CAP:
            st["queue"].insert(0, url)  # keep it for the next run
            break
        if kb and kb_count >= KB_CAP:
            continue
        try:
            final, html = fetch(url)
        except Exception as e:  # noqa: BLE001
            st["failed"][url] = str(e)
            save("docs.json", st); continue
        soup = BeautifulSoup(html, "html.parser")
        if kb:
            text = html.lower()
            hit = ("/api/" in text) or ("applog" in text)
            if hit and urlparse(url).path not in ("/kb/", "/kb/index.html"):
                st["kb_done"][url] = save_doc_page(url, final, html, CRAWL / "kb")
            else:
                st["kb_skipped"].append(url)
        else:
            st["done"][url] = save_doc_page(url, final, html, CRAWL / "docs")
        for l in links_of(soup, final):
            if l not in seen and (is_help(l) or is_kb(l)):
                seen.add(l); st["queue"].append(l)
        st["seen"] = sorted(seen)
        n += 1
        if n % 10 == 0:
            save("docs.json", st)
            print(f"docs={len(st['done'])} kb_saved={len(st['kb_done'])} kb_checked={kb_count} queue={len(st['queue'])} failed={len(st['failed'])}", flush=True)
    save("docs.json", st)
    print(f"DONE docs={len(st['done'])} kb_saved={len(st['kb_done'])} failed={len(st['failed'])} queue_left={len(st['queue'])}")


KB_RX = re.compile(r'https://support\.site24x7\.com/portal/(?:en/)?kb/articles/[a-z0-9-]+')


def kb_body(html):
    soup = BeautifulSoup(html, "html.parser")
    for t in soup(["script", "style", "noscript", "header", "footer", "nav", "form"]):
        t.decompose()
    h1 = soup.find("h1")
    title = h1.get_text(" ", strip=True) if h1 else (soup.title.get_text(strip=True) if soup.title else "")
    node = h1
    while node is not None and node.parent is not None and len(node.get_text(" ", strip=True)) < 800:
        node = node.parent
    return title, (node or soup.body)


def run_kb():
    """KB articles linked from crawled help pages; keep those that mention /api/ or applog."""
    urls = set()
    for f in RAW.glob("*.html"):
        urls.update(KB_RX.findall(f.read_text(encoding="utf-8", errors="ignore")))
    urls = sorted(u.replace("/portal/kb/", "/portal/en/kb/") for u in urls)
    st = load("kb.json", {"saved": {}, "skipped": [], "failed": {}})
    print(f"kb: {len(urls)} article links found in help pages", flush=True)
    for i, url in enumerate(urls):
        if url in st["saved"] or url in st["skipped"] or url in st["failed"]:
            continue
        if len(st["saved"]) + len(st["skipped"]) >= KB_CAP:
            break
        try:
            final, html = fetch(url)
        except Exception as e:  # noqa: BLE001
            st["failed"][url] = str(e); save("kb.json", st); continue
        title, body = kb_body(html)
        low = str(body).lower()  # article body only; page chrome has /api/ in scripts
        if "/api/" in low or "applog" in low:
            name = urlparse(final).path.rstrip("/").split("/")[-1] + ".md"
            md = front(url=url, final_url=final if final != url else "", fetched=TODAY, title=title,
                       matched=",".join(k for k in ("/api/", "applog") if k in low))
            (CRAWL / "kb" / name).write_text(md + to_md(str(body)), encoding="utf-8")
            st["saved"][url] = "kb/" + name
        else:
            st["skipped"].append(url)
        save("kb.json", st)
        if i % 10 == 0:
            print(f"kb saved={len(st['saved'])} skipped={len(st['skipped'])} failed={len(st['failed'])}", flush=True)
    print(f"DONE kb saved={len(st['saved'])} skipped={len(st['skipped'])} failed={len(st['failed'])}")


if __name__ == "__main__":
    mode = sys.argv[1] if len(sys.argv) > 1 else "api"
    if mode in ("api", "resplit"):
        run_api()
    elif mode == "docs":
        run_docs()
    elif mode == "kb":
        run_kb()
    else:
        sys.exit(__doc__)
