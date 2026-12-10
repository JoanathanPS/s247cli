package ontology

import (
	"fmt"
	"html"
	"regexp"
	"sort"
	"strings"
)

// ExportHTML renders the catalog as one self-contained HTML page: inline CSS
// and JavaScript, no external requests, so it works offline. The search box
// filters every term, metric, mapping, group and source; without JavaScript
// the page still shows everything.
func (o *Ontology) ExportHTML() ([]byte, error) {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	e := html.EscapeString
	st := o.Stats()
	areas := o.areas()
	reads, writes := o.groupCounts()

	w("<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n")
	w("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	w("<meta http-equiv=\"Content-Security-Policy\" content=\"default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'\">\n")
	w("<title>Site24x7 ontology catalog</title>\n<style>\n%s</style>\n</head>\n<body>\n", htmlCSS)
	w("<a class=\"skip\" href=\"#main\">Skip to content</a>\n")
	w("<header>\n<h1>Site24x7 ontology catalog</h1>\n")
	w("<p>Generated from the s247cli ontology v%s with <code>s247cli explain --export html</code>. Every element is <span class=\"b draft\">draft</span>: no person has checked it yet.</p>\n", e(Version))
	w("<p class=\"line\"><strong>%s.</strong></p>\n<dl class=\"stats\">\n", e(st.Line()))
	for _, r := range st.rows() {
		w("<div><dt>%s</dt><dd>%s</dd></div>\n", e(r[0]), e(r[1]))
	}
	w("</dl>\n</header>\n")

	w("<nav aria-label=\"Sections\"><ul>")
	for _, s := range [][2]string{{"coverage", "Coverage"}, {"terms", "Terms by area"}, {"metrics", "Metrics"}, {"mappings", "Mappings"}, {"relationships", "Relationships"}, {"lineage", "Lineage"}, {"flags", "Flags and certification"}} {
		w("<li><a href=\"#%s\">%s</a></li>", s[0], s[1])
	}
	w("</ul></nav>\n")

	w("<div class=\"search\" role=\"search\">\n<label for=\"q\">Search the catalog</label>\n")
	w("<input id=\"q\" type=\"search\" autocomplete=\"off\" spellcheck=\"false\" placeholder=\"term, endpoint, scope, command or flag\" aria-describedby=\"qhelp qs\">\n")
	w("<p id=\"qhelp\" class=\"hint\">Press / to search, Esc to clear. Every word must match.</p>\n")
	w("<p id=\"qs\" class=\"hint\" role=\"status\" aria-live=\"polite\"></p>\n</div>\n")
	w("<main id=\"main\">\n")

	// Coverage map.
	w("<section id=\"coverage\" class=\"sec\">\n<h2>Coverage of the API reference</h2>\n")
	w("<p>The %d groups of the Site24x7 API reference and how s247cli covers them: %d command, %d api only, %d refused, %d skipped.</p>\n",
		CoverageGroups, st.Groups[CoverageCommand], st.Groups[CoverageAPIOnly], st.Groups[CoverageRefused], st.Groups[CoverageSkipped])
	w("<ul class=\"legend\"><li><span class=\"b command\">command</span> an s247cli command</li><li><span class=\"b api_only\">api only</span> <code>s247cli api &lt;path&gt;</code></li><li><span class=\"b refused\">refused</span> secret or side effect</li><li><span class=\"b skipped\">skipped</span> no GET endpoint</li></ul>\n")
	w("<ol class=\"grid\" aria-label=\"Coverage map\">")
	for _, g := range o.Coverage {
		w("<li class=\"cell %s f\" data-s=\"%s\"><a href=\"#g%d\" title=\"%s: %s\"><span class=\"n\">%d</span> %s</a></li>",
			g.Status, e(strings.ToLower(fmt.Sprintf("%d %s %s", g.Number, g.Name, g.StatusLabel()))), g.Number, e(g.Name), e(g.StatusLabel()), g.Number, e(g.Name))
	}
	w("</ol>\n<div class=\"tw\"><table>\n<caption>API reference groups</caption>\n<thead><tr><th scope=\"col\">#</th><th scope=\"col\">Group</th><th scope=\"col\">Status</th><th scope=\"col\">Command(s) or reason</th><th scope=\"col\">Read</th><th scope=\"col\">Write</th><th scope=\"col\">Concepts</th></tr></thead>\n<tbody>\n")
	for _, g := range o.Coverage {
		var cs []string
		for _, c := range g.Concepts {
			cs = append(cs, "<a href=\"#c-"+e(c)+"\"><code>"+e(c)+"</code></a>")
		}
		search := strings.Join(append([]string{fmt.Sprint(g.Number), g.Name, g.StatusLabel(), g.Detail}, g.Concepts...), " ")
		w("<tr id=\"g%d\" class=\"f\" data-s=\"%s\"><td>%d</td><th scope=\"row\">%s</th><td><span class=\"b %s\">%s</span></td><td>%s</td><td>%d</td><td>%d</td><td>%s</td></tr>\n",
			g.Number, e(strings.ToLower(search)), g.Number, e(g.Name), g.Status, e(g.StatusLabel()), mdInline(g.Detail), reads[g.Number], writes[g.Number], strings.Join(cs, ", "))
	}
	w("</tbody></table></div>\n</section>\n")

	// Terms by area.
	w("<section id=\"terms\" class=\"sec\">\n<h2>Terms by area</h2>\n")
	for _, a := range areas {
		if len(a.Concepts) == 0 && len(a.Enums) == 0 {
			continue
		}
		w("<section class=\"area\" aria-labelledby=\"t-%s\">\n<h3 id=\"t-%s\">%s</h3>\n<p class=\"desc\">%s</p>\n", a.Name, a.Name, e(areaTitle(a.Name)), e(a.Description))
		for _, c := range a.Concepts {
			search := strings.Join(append([]string{c.ID, c.Name, c.Definition, c.UI, a.Name, strings.Join(c.Flags, " ")}, c.Synonyms...), " ")
			w("<article id=\"c-%s\" class=\"item f\" data-s=\"%s\">\n<h4>%s <code>%s</code></h4>\n<p>%s</p>\n", e(c.ID), e(strings.ToLower(oneLine(search))), e(c.Name), e(c.ID), e(oneLine(c.Definition)))
			if len(c.Synonyms) > 0 {
				w("<p class=\"meta\">Also called: %s</p>\n", e(strings.Join(c.Synonyms, ", ")))
			}
			for _, x := range c.NotToConfuse {
				w("<p class=\"meta\">Not the same as <a href=\"#c-%s\"><code>%s</code></a>: %s</p>\n", e(x.Term), e(x.Term), e(oneLine(x.Difference)))
			}
			if c.UI != "" {
				w("<p class=\"meta\">In the console: %s</p>\n", e(oneLine(c.UI)))
			}
			for _, n := range c.Notes {
				w("<p class=\"meta\">Note: %s</p>\n", e(oneLine(n)))
			}
			o.htmlFooter(&b, c.Base)
			w("</article>\n")
		}
		for _, en := range a.Enums {
			search := en.ID + " " + en.Name + " " + en.Concept + " " + strings.Join(en.JSONKeys, " ")
			for _, v := range en.Values {
				search += " " + v.Code + " " + v.Name + " " + v.Label
			}
			w("<article id=\"e-%s\" class=\"item f\" data-s=\"%s\">\n<h4>%s <code>%s</code> <span class=\"kind\">code table</span></h4>\n", e(en.ID), e(strings.ToLower(oneLine(search))), e(en.Name), e(en.ID))
			w("<details><summary>%d values</summary><div class=\"tw\"><table><thead><tr><th scope=\"col\">Code</th><th scope=\"col\">Name</th><th scope=\"col\">Meaning</th></tr></thead><tbody>", len(en.Values))
			for _, v := range en.Values {
				label := v.Name
				if v.Label != "" && v.Label != v.Name {
					if label != "" {
						label += " / "
					}
					label += v.Label
				}
				w("<tr><td><code>%s</code></td><td>%s</td><td>%s</td></tr>", e(v.Code), e(label), e(oneLine(v.Meaning)))
			}
			w("</tbody></table></div></details>\n")
			o.htmlFooter(&b, en.Base)
			w("</article>\n")
		}
		w("</section>\n")
	}
	w("</section>\n")

	// Metrics.
	w("<section id=\"metrics\" class=\"sec\">\n<h2>Metrics</h2>\n")
	for _, m := range o.sortedMetrics() {
		search := strings.Join(append([]string{m.ID, m.Name, m.Definition, m.Formula.Expression, m.Unit, m.Concept}, m.Pitfalls...), " ")
		for _, c := range m.CLI {
			search += " " + c.Command + " " + c.Field
		}
		w("<article id=\"m-%s\" class=\"item f\" data-s=\"%s\">\n<h3>%s <code>%s</code></h3>\n<p>%s</p>\n", e(m.ID), e(strings.ToLower(oneLine(search))), e(m.Name), e(m.ID), e(oneLine(m.Definition)))
		w("<dl class=\"kv\"><dt>Formula</dt><dd><code>%s</code></dd><dt>Unit</dt><dd>%s</dd><dt>Grain</dt><dd>%s</dd>", e(m.Formula.Expression), e(m.Unit), e(oneLine(m.Grain)))
		if m.Excludes != "" {
			w("<dt>Excludes</dt><dd>%s</dd>", e(oneLine(m.Excludes)))
		}
		if m.Rounding != "" {
			w("<dt>Rounding</dt><dd>%s</dd>", e(oneLine(m.Rounding)))
		}
		if m.Empty != "" {
			w("<dt>No data</dt><dd>%s</dd>", e(oneLine(m.Empty)))
		}
		var refs []string
		for _, c := range m.CLI {
			refs = append(refs, "<code>"+e(c.Command)+"</code> <code>"+e(c.Field)+"</code>")
		}
		w("<dt>In s247cli</dt><dd>%s</dd><dt>Concept</dt><dd><a href=\"#c-%s\">%s</a></dd></dl>\n", strings.Join(refs, "; "), e(m.Concept), e(o.conceptName(m.Concept)))
		if len(m.Pitfalls) > 0 {
			w("<h4>Pitfalls</h4>\n<ul class=\"pit\">")
			for _, p := range m.Pitfalls {
				w("<li>%s</li>", e(oneLine(p)))
			}
			w("</ul>\n")
		}
		o.htmlFooter(&b, m.Base)
		w("</article>\n")
	}
	w("</section>\n")

	// Mappings.
	w("<section id=\"mappings\" class=\"sec\">\n<h2>Mappings by area</h2>\n")
	w("<p>One row per endpoint. <span class=\"b read\">read</span> is a GET; <span class=\"b write\">write</span> changes Site24x7. The s247cli column names the command, the <code>s247cli api</code> path, refused, or not implemented.</p>\n")
	for _, a := range areas {
		if len(a.Mappings) == 0 {
			continue
		}
		w("<section class=\"area\" aria-labelledby=\"ma-%s\">\n<h3 id=\"ma-%s\">%s</h3>\n<div class=\"tw\"><table>\n", a.Name, a.Name, e(areaTitle(a.Name)))
		w("<thead><tr><th scope=\"col\">Kind</th><th scope=\"col\">Endpoint</th><th scope=\"col\">Scope</th><th scope=\"col\">Version</th><th scope=\"col\">s247cli</th><th scope=\"col\">Concept</th><th scope=\"col\">Group</th><th scope=\"col\">Flags</th><th scope=\"col\">Status</th></tr></thead>\n<tbody>\n")
		for _, m := range a.Mappings {
			search := strings.Join([]string{m.ID, m.Name, m.Kind, m.Endpoint, m.Scope, m.APIVersion, m.CLIText(), m.CLIAccess(), m.Concept, groupCell(m.Group), strings.Join(m.Flags, " "), a.Name}, " ")
			title := m.ID
			if m.Name != "" {
				title = m.Name + " (" + m.ID + ")"
			}
			if m.Write != nil {
				title += ". " + oneLine(m.Write.Effect) + " Reversible: " + m.Write.Reversible + "."
				search += " " + m.Write.Effect
			}
			cli := e(m.CLIText())
			if m.CLIAccess() == AccessCommand || m.CLIAccess() == AccessAPI {
				cli = "<code>" + cli + "</code>"
			}
			w("<tr id=\"%s\" class=\"f\" data-s=\"%s\"><td><span class=\"b %s\">%s</span></td><td><code title=\"%s\">%s</code></td><td>%s</td><td>%s</td><td>%s</td><td><a href=\"#c-%s\">%s</a></td><td>%s</td><td>%s</td><td><span class=\"b draft\">%s</span></td></tr>\n",
				e(m.ID), e(strings.ToLower(oneLine(search))), m.Kind, m.Kind, e(title), e(m.Endpoint), e(m.Scope), e(m.APIVersion), cli, e(m.Concept), e(m.Concept), groupLink(m.Group), e(flagList(m.Flags)), e(m.Certification.Status))
		}
		w("</tbody></table></div>\n</section>\n")
	}
	w("</section>\n")

	// Relationships.
	w("<section id=\"relationships\" class=\"sec\">\n<h2>Relationships</h2>\n<ul class=\"rels\">\n")
	rels := o.Relationships()
	sort.SliceStable(rels, func(i, j int) bool { return rels[i].ID < rels[j].ID })
	for _, r := range rels {
		search := r.ID + " " + r.From + " " + r.To + " " + r.Traverse
		w("<li class=\"f\" data-s=\"%s\"><code>%s</code>: <a href=\"#c-%s\">%s</a> to <a href=\"#c-%s\">%s</a>, %s. %s</li>\n", e(strings.ToLower(oneLine(search))), e(r.ID),
			e(r.From), e(o.conceptName(r.From)), e(r.To), e(o.conceptName(r.To)), e(strings.ReplaceAll(r.Cardinality, "_", " ")), e(oneLine(r.Traverse)))
	}
	w("</ul>\n</section>\n")

	// Lineage.
	w("<section id=\"lineage\" class=\"sec\">\n<h2>Lineage</h2>\n<p>Every element cites these sources. Crawl files live outside the repository.</p>\n<div class=\"tw\"><table>\n")
	w("<thead><tr><th scope=\"col\">Id</th><th scope=\"col\">Kind</th><th scope=\"col\">Reference</th><th scope=\"col\">Section or note</th><th scope=\"col\">Crawl file</th></tr></thead>\n<tbody>\n")
	for _, s := range o.Sources {
		sec := s.Section
		if s.Note != "" {
			if sec != "" {
				sec += "; "
			}
			sec += s.Note
		}
		search := strings.Join([]string{s.ID, s.Kind, s.Ref, sec, s.CrawlFile}, " ")
		w("<tr id=\"s-%s\" class=\"f\" data-s=\"%s\"><td><code>%s</code></td><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>\n", e(s.ID), e(strings.ToLower(search)), e(s.ID), e(s.Kind), refCell(s.Ref), e(sec), e(s.CrawlFile))
	}
	w("</tbody></table></div>\n</section>\n")

	// Flags and certification.
	w("<section id=\"flags\" class=\"sec\">\n<h2>Flags and certification</h2>\n<dl class=\"kv\">")
	keys := append([]string(nil), KnownFlags...)
	sort.Strings(keys)
	for _, f := range keys {
		w("<dt><code>%s</code></dt><dd>%s</dd>", f, e(flagMeaning[f]))
	}
	w("</dl>\n<p>Certification is <span class=\"b draft\">draft</span> until a person checks an element against its sources, then <code>reviewed</code>, and <code>certified</code> once it is relied on. %d of %d elements are draft.</p>\n</section>\n",
		st.Draft, st.Concepts+st.Enums+st.Mappings+st.Relationships+st.Metrics)
	w("</main>\n<script>\n%s</script>\n</body>\n</html>\n", htmlJS)
	return []byte(b.String()), nil
}

// htmlFooter writes an element's flags, lineage links and certification.
func (o *Ontology) htmlFooter(b *strings.Builder, base Base) {
	e := html.EscapeString
	b.WriteString("<p class=\"foot\">")
	for _, f := range sortedCopy(base.Flags) {
		fmt.Fprintf(b, "<span class=\"b flag\">%s</span> ", e(f))
	}
	fmt.Fprintf(b, "<span class=\"b draft\">%s</span> Lineage: ", e(base.Certification.Status))
	for i, l := range base.Lineage {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(b, "<a href=\"#s-%s\">%s</a>", e(l), e(l))
	}
	b.WriteString("</p>\n")
}

func sortedCopy(s []string) []string {
	c := append([]string(nil), s...)
	sort.Strings(c)
	return c
}

func groupLink(g int) string {
	if g == 0 {
		return "none"
	}
	return fmt.Sprintf("<a href=\"#g%d\">%d</a>", g, g)
}

// refCell links http(s) references; others (repo paths, menu routes) are text.
func refCell(ref string) string {
	e := html.EscapeString(ref)
	if strings.HasPrefix(ref, "https://") {
		return "<a href=\"" + e + "\" rel=\"noreferrer\">" + e + "</a>"
	}
	return "<code>" + e + "</code>"
}

var backticks = regexp.MustCompile("`([^`]+)`")

// mdInline escapes text and turns `code` spans into <code>.
func mdInline(s string) string {
	return backticks.ReplaceAllString(html.EscapeString(s), "<code>$1</code>")
}

const htmlCSS = `:root{--bg:#fff;--fg:#1b1b1b;--mut:#4a4a4a;--line:#d0d0d0;--acc:#0b57a4;--soft:#f4f6f8;
--cmd-bg:#d9f2df;--cmd-fg:#0d4a1c;--api-bg:#dce8fb;--api-fg:#0c3670;--ref-bg:#fde0d6;--ref-fg:#7a1d00;
--skp-bg:#e8e8e8;--skp-fg:#2e2e2e;--wr-bg:#fdedc0;--wr-fg:#5a4100;--fl-bg:#efe3fa;--fl-fg:#4b1f73}
@media (prefers-color-scheme:dark){:root{--bg:#141414;--fg:#ececec;--mut:#bdbdbd;--line:#3a3a3a;--acc:#8cc4ff;--soft:#1f1f1f;
--cmd-bg:#173d22;--cmd-fg:#c9f2d3;--api-bg:#16304f;--api-fg:#d3e5ff;--ref-bg:#4a1e10;--ref-fg:#ffd9cc;
--skp-bg:#333;--skp-fg:#e6e6e6;--wr-bg:#43350c;--wr-fg:#ffeab0;--fl-bg:#35204a;--fl-fg:#ead8ff}}
*{box-sizing:border-box}
body{margin:0;background:var(--bg);color:var(--fg);font:16px/1.5 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}
header,nav,main,.search{max-width:72rem;margin:0 auto;padding:0 1rem}
h1{font-size:1.8rem;margin:1.2rem 0 .4rem}h2{font-size:1.45rem;margin:2.2rem 0 .6rem;border-bottom:2px solid var(--line);padding-bottom:.2rem}
h3{font-size:1.15rem;margin:1.4rem 0 .4rem}h4{font-size:1rem;margin:0 0 .3rem}
a{color:var(--acc)}a:focus-visible,input:focus-visible,summary:focus-visible{outline:3px solid var(--acc);outline-offset:2px}
code{font:.88em/1.4 ui-monospace,SFMono-Regular,Consolas,monospace;overflow-wrap:anywhere}
.skip{position:absolute;left:-999px}.skip:focus{left:1rem;top:1rem;background:var(--bg);padding:.4rem;z-index:2}
.line{font-size:1.05rem}
.stats{display:grid;grid-template-columns:repeat(auto-fill,minmax(15rem,1fr));gap:.5rem;margin:1rem 0;padding:0}
.stats div{background:var(--soft);border:1px solid var(--line);border-radius:6px;padding:.5rem .7rem}
.stats dt{font-size:.85rem;color:var(--mut)}.stats dd{margin:0;font-weight:600}
nav ul{list-style:none;display:flex;flex-wrap:wrap;gap:.3rem 1rem;padding:0;margin:.6rem 0}
.search{position:sticky;top:0;background:var(--bg);border-bottom:1px solid var(--line);padding-top:.6rem;padding-bottom:.3rem;z-index:1}
.search label{font-weight:600;display:block}
.search input{width:100%;font-size:1rem;padding:.55rem .7rem;border:2px solid var(--mut);border-radius:6px;background:var(--bg);color:var(--fg)}
.hint{margin:.25rem 0;font-size:.85rem;color:var(--mut)}
.b{display:inline-block;padding:0 .4rem;border-radius:4px;font-size:.8rem;font-weight:600;white-space:nowrap}
.command{background:var(--cmd-bg);color:var(--cmd-fg)}.api_only,.read{background:var(--api-bg);color:var(--api-fg)}
.refused{background:var(--ref-bg);color:var(--ref-fg)}.skipped,.draft{background:var(--skp-bg);color:var(--skp-fg)}
.write{background:var(--wr-bg);color:var(--wr-fg)}.flag{background:var(--fl-bg);color:var(--fl-fg)}
.legend{list-style:none;padding:0;display:flex;flex-wrap:wrap;gap:.3rem 1.2rem}
.grid{list-style:none;padding:0;display:grid;grid-template-columns:repeat(auto-fill,minmax(10.5rem,1fr));gap:.3rem}
.cell a{display:block;height:100%;padding:.3rem .45rem;border-radius:5px;text-decoration:none;color:inherit;font-size:.85rem;line-height:1.25}
.cell.command a{background:var(--cmd-bg);color:var(--cmd-fg)}.cell.api_only a{background:var(--api-bg);color:var(--api-fg)}
.cell.refused a{background:var(--ref-bg);color:var(--ref-fg)}.cell.skipped a{background:var(--skp-bg);color:var(--skp-fg)}
.n{font-weight:700;margin-right:.2rem}
.tw{overflow-x:auto}table{border-collapse:collapse;width:100%;font-size:.9rem;margin:.4rem 0 1rem}
caption{text-align:left;font-weight:600;padding:.3rem 0}
th,td{border-bottom:1px solid var(--line);padding:.3rem .45rem;text-align:left;vertical-align:top}thead th{background:var(--soft)}
.item{border:1px solid var(--line);border-radius:6px;padding:.6rem .8rem;margin:.5rem 0}
.item p{margin:.2rem 0}.meta,.desc{color:var(--mut);font-size:.92rem}.foot{font-size:.85rem;color:var(--mut)}
.kind{font-size:.8rem;color:var(--mut);font-weight:400}
.kv{display:grid;grid-template-columns:max-content 1fr;gap:.2rem .8rem;margin:.4rem 0}.kv dt{font-weight:600}.kv dd{margin:0}
.pit li{margin:.15rem 0}
[hidden]{display:none!important}
`

const htmlJS = `(function(){
var q=document.getElementById('q'),out=document.getElementById('qs');
var items=Array.prototype.slice.call(document.querySelectorAll('.f'));
var boxes=Array.prototype.slice.call(document.querySelectorAll('.area,section > .tw,.sec,.grid'));
function run(){
  var words=q.value.toLowerCase().split(/\s+/).filter(Boolean),n=0;
  items.forEach(function(el){
    var s=el.getAttribute('data-s')||'',ok=words.every(function(w){return s.indexOf(w)>=0});
    el.hidden=!ok;if(ok)n++;
  });
  boxes.forEach(function(b){b.hidden=words.length>0&&!b.querySelector('.f:not([hidden])')});
  out.textContent=words.length?n+' of '+items.length+' entries match':'';
}
q.addEventListener('input',run);
q.addEventListener('keydown',function(ev){if(ev.key==='Escape'){q.value='';run();}});
document.addEventListener('keydown',function(ev){
  var t=ev.target.tagName;
  if(ev.key==='/'&&t!=='INPUT'&&t!=='TEXTAREA'){ev.preventDefault();q.focus();}
});
})();
`
