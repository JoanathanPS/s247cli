// Paste into the Site24x7 console tab (DevTools or javascript_tool). Read-only: only changes location.hash.
window.__scrub = s => (s || '')
  .replace(/[\w.+-]+@[\w-]+\.[\w.]+/g, '<email>')
  .replace(/\b(?:\d{1,3}\.){3}\d{1,3}(?:\/\d+)?\b/g, '<ip>')
  .replace(/\b[0-9a-f]{1,4}(?::[0-9a-f]{0,4}){3,7}(?:\/\d+)?|\b[0-9a-f]{1,4}::[0-9a-f:]*(?:\/\d+)?/gi, '<ip6>')
  .replace(/\b\d{6,}\b/g, '<id>')
  .replace(/\b(?:[a-z0-9-]+\.)+(?:com|in|org|net|io|invalid|dev|app|co)\.?(?![\w])/gi, '<host>')
  .replace(/^(.+?)( <checkbox>)?$/, (m, n, c) => (window.__alertGroups || []).includes(n) ? '<user alert group>' + (c || '') : m);
// Set window.__alertGroups = ['<name>', ...] to the account's user alert group names before scanning.

window.__kbScan = () => {
  const S = window.__scrub, vis = e => e.offsetParent !== null;
  const main = document.querySelector('main') || document.body;
  const m = document.querySelector('nav[aria-label^="Main menu"]');
  const bad = /Wrap or unwrap|drag to reorder|^Sort |^\|$|^\+$|Availability :|Total : |^\d+$|^<host>|^<ip|tag icon|Last updated on/;
  const inRow = e => { const r = e.closest('tbody tr,[role=row]'); return r && !r.querySelector('th,[role=columnheader]'); };
  const uniq = a => [...new Set(a.map(x => S((x || '').trim().replace(/\s+/g, ' ')).slice(0, 80)).filter(x => x && !bad.test(x)))];
  const q = sel => [...main.querySelectorAll(sel)].filter(vis).filter(e => !(m && m.contains(e)) && !inRow(e));
  const r = { title: document.title.replace(' - Site24x7', ''), hash: S(location.hash) };
  r.headings = uniq(q('h1,h2,h3,h4,.page-title,[class*=header-title]').map(e => e.innerText)).slice(0, 30);
  r.tabs = uniq(q('[role=tab],[class*=tab-item],[class*=tabs] li,[class*=nav-tabs] a').map(e => e.innerText)).slice(0, 50);
  r.buttons = uniq(q('button,[role=button],a[class*=btn],input[type=button],input[type=submit]').map(e => e.innerText || e.value || e.getAttribute('aria-label') || e.title || '')).filter(x => !r.tabs.includes(x)).slice(0, 60);
  r.fields = uniq(q('input:not([type=hidden]),select,textarea').map(e => {
    const id = e.id;
    const lab = (id && document.querySelector('label[for="' + CSS.escape(id) + '"]')?.innerText) || e.closest('label')?.innerText || e.getAttribute('aria-label') || e.placeholder || e.name || '';
    let o = ''; if (e.tagName == 'SELECT') o = ' [' + [...e.options].slice(0, 15).map(x => x.text.trim()).join(' / ') + ']';
    return lab + ' <' + (e.type || e.tagName.toLowerCase()) + '>' + o;
  })).slice(0, 100);
  r.labels = uniq(q('label,[class*=form-label],[class*=field-label],[class*=lbl],dt').map(e => e.innerText)).filter(x => !r.fields.some(f => f.startsWith(x))).slice(0, 120);
  r.columns = uniq(q('th,[role=columnheader]').map(e => e.innerText)).slice(0, 60);
  r.rows = [...main.querySelectorAll('tbody tr,[role=row]')].filter(vis).length;
  r.empty = uniq(q('[class*=empty],[class*=no-data],[class*=nodata]').map(e => e.innerText)).slice(0, 3);
  for (const k of Object.keys(r)) if ((Array.isArray(r[k]) && !r[k].length) || !r[k]) delete r[k];
  return r;
};

// setTimeout is throttled when the window is not in view; MessageChannel is not.
window.__wait = ms => new Promise(res => { const end = Date.now() + ms; const ch = new MessageChannel(); ch.port1.onmessage = () => { if (Date.now() >= end) res(); else ch.port2.postMessage(0); }; ch.port2.postMessage(0); });

window.__scans = window.__scans || {};
// Answers the "Unsaved Changes" prompt with "Yes, leave" (discards an untouched form; never saves).
window.__leave = () => { const b = [...document.querySelectorAll('button')].find(b => /^\s*yes,?\s*leave\s*$/i.test(b.textContent) && b.offsetParent); if (b) { b.click(); return true; } return false; };
// Add forms reuse one view, so hop to a neutral route between screens or the scan is stale.
window.__runQueue = (hop = '#/admin/tags/tags') => {
  window.__loopId = (window.__loopId || 0) + 1; const my = window.__loopId; window.__done = false;
  (async () => {
    for (const r of window.__queue) {
      if (window.__loopId !== my) return; if (window.__scans[r]) continue;
      try {
        location.hash = hop; await window.__wait(1200); window.__leave(); await window.__wait(600);
        location.hash = '#' + r; await window.__wait(4000);
        for (let i = 0; i < 8; i++) { const busy = [...document.querySelectorAll('[class*=loader],[class*=spinner],[class*=loading]')].some(e => e.offsetParent); if (!busy) break; await window.__wait(1000); }
        await window.__wait(800);
        window.__scans[r] = window.__kbScan(); window.__scans[r].at = window.__scrub(location.hash);
      } catch (e) { window.__scans[r] = { error: String(e) }; }
    }
    window.__done = true;
  })();
};
window.__export = (from, to) => JSON.stringify(Object.fromEntries(Object.entries(window.__scans).slice(from, to)));
// Compact export for add forms: h=headings t=tabs b=buttons f=fields c=columns, shared sections dropped.
window.__CF = /^(Select Tags|Select Automation|Select the status when|Execute IT Automation during|<user alert group>)/;
window.__CB = new Set(['Save', 'Cancel', 'edit', 'Add', 'Add Tag', 'Add User Alert Group']);
window.__fexport = (from, to) => JSON.stringify(Object.fromEntries(Object.entries(window.__scans).slice(from, to).map(([k, s]) => {
  const o = { h: (s.headings || []).join(' | ') };
  if (s.tabs && s.tabs.length) o.t = s.tabs.join(' | ');
  const b = (s.buttons || []).filter(x => !window.__CB.has(x)); if (b.length) o.b = b.join(' | ');
  const f = (s.fields || []).filter(x => !window.__CF.test(x)).map(x => { const m = x.match(/^([^:<]{2,60}):/); const t = x.match(/<[a-z-]+>?(\s*\[.*)?$/); return m ? (m[1] + ' ' + (t ? t[0] : '')).trim() : x; });
  if (f.length) o.f = f.join(' | ');
  if (s.columns) o.c = s.columns.join(' | ');
  if (s.at && s.at !== '#' + k) o.at = s.at;
  return [k.replace('/admin/inventory/', ''), o];
})));
