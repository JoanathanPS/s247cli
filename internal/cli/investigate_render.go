package cli

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/JoanathanPS/s247cli/internal/investigate"
)

// maxHumanRows caps the relevant-monitor table in the human report.
const maxHumanRows = 20

// doc writes the human report as plain text (-o table) or Markdown
// (-o markdown) from the same calls.
type doc struct {
	w  io.Writer
	md bool
}

func (d doc) raw(s string) { fmt.Fprintln(d.w, s) }

func (d doc) heading(level int, s string) {
	if d.md {
		d.raw("")
		d.raw(strings.Repeat("#", level) + " " + s)
		d.raw("")
		return
	}
	if level > 1 {
		d.raw("")
		d.raw("== " + s)
		return
	}
	d.raw(s)
}

// text is a line of prose.
func (d doc) text(format string, a ...any) {
	s := fmt.Sprintf(format, a...)
	if d.md {
		d.raw(s + "  ") // hard line break
		return
	}
	d.raw("  " + s)
}

// item is a list item; sub is a nested one.
func (d doc) item(format string, a ...any) {
	s := fmt.Sprintf(format, a...)
	if d.md {
		d.raw("- " + s)
		return
	}
	d.raw("  - " + s)
}

func (d doc) sub(format string, a ...any) {
	s := fmt.Sprintf(format, a...)
	if d.md {
		d.raw("  - " + s)
		return
	}
	d.raw("      " + s)
}

// strong marks a label: bold in Markdown, plain in text.
func (d doc) strong(s string) string {
	if d.md {
		return "**" + s + "**"
	}
	return s
}

// code marks an ID or key.
func (d doc) code(s string) string {
	if d.md && s != "" {
		return "`" + s + "`"
	}
	return s
}

func (d doc) table(head []string, rows [][]string) {
	if len(rows) == 0 {
		return
	}
	if d.md {
		d.raw("")
		d.raw("| " + strings.Join(head, " | ") + " |")
		d.raw("|" + strings.Repeat(" --- |", len(head)))
		for _, r := range rows {
			cells := make([]string, len(r))
			for i, c := range r {
				cells[i] = strings.NewReplacer("|", `\|`, "\n", " ").Replace(c)
			}
			d.raw("| " + strings.Join(cells, " | ") + " |")
		}
		d.raw("")
		return
	}
	tw := tabwriter.NewWriter(d.w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "    "+strings.Join(head, "\t"))
	for _, r := range rows {
		fmt.Fprintln(tw, "    "+strings.Join(r, "\t"))
	}
	_ = tw.Flush()
}

// writeInvestigation prints the human form of the report.
func writeInvestigation(w io.Writer, rep *investigate.Report, md bool) {
	d := doc{w: w, md: md}
	pl := investigate.Plural
	t := rep.Target
	d.heading(1, "Investigation: "+t.Name)
	d.text("%s %s (%s, %s), status %s", d.strong("Monitor:"), t.Name, d.code(t.ID), t.Type, d.strong(dash(t.Status)))
	d.text("%s %s to %s (%s); incident at %s (%s)", d.strong("Window:"), rep.Window.From, rep.Window.To, pl(rep.Window.Days, "day"),
		rep.Window.IncidentAt, incidentFrom(rep.Window.IncidentFrom))

	d.heading(2, "Summary")
	for i, s := range rep.Summary {
		if i == 0 && rep.Conclusion != nil {
			if label, rest, ok := strings.Cut(s, ": "); ok {
				s = d.strong(label+":") + " " + rest
			}
		}
		d.item("%s", s)
		if i == 0 && rep.Conclusion != nil {
			for _, e := range rep.Conclusion.Evidence {
				if strings.HasPrefix(e, "outage reason: ") {
					d.sub("%s", e)
				}
			}
			d.sub("inferred by s247cli from the data below; not a Site24x7 root cause analysis")
		}
	}

	sec := rep.Sections
	head := func(title string, b investigate.Base) {
		d.heading(2, fmt.Sprintf("%s [%s]", title, b.Status))
		for _, e := range b.Errors {
			d.item("error: %s", e)
		}
	}
	if dep := sec.Dependencies; dep != nil {
		head("1. Dependencies", dep.Base)
		shownStatus := map[string]bool{}
		if len(dep.Groups) > 0 {
			d.text("%s %s", d.strong("Groups:"), strings.Join(dep.Groups, ", "))
		}
		d.text("%s %s in the same groups: %s. Full list in JSON with --full (sections.dependencies.peers).",
			d.strong("Peers:"), pl(len(dep.Peers), "monitor"), byType(dep.PeersByType))
		if len(dep.Relevant) == 0 {
			d.text("No dependency and no other monitor of the same host or domain.")
		} else {
			d.text("%s", d.strong("Relevant to this monitor:"))
			shown := dep.Relevant
			if len(shown) > maxHumanRows {
				shown = shown[:maxHumanRows]
			}
			name := nameWithShortID(shown)
			var rows [][]string
			for _, r := range shown {
				rows = append(rows, []string{dash(r.Status), name(r.ID, r.Name), r.Type, r.Why})
				shownStatus[r.Status] = true
			}
			d.table([]string{"Status", "Monitor", "Type", "Why it matters"}, rows)
			if n := len(dep.Relevant); n > maxHumanRows {
				d.text("%d more in JSON (sections.dependencies.relevant); not-up ones are listed first.", n-maxHumanRows)
			}
		}
		d.text("%s %s.", d.strong("Not up now:"), pl(len(dep.Affected), "related monitor"))
		name := nameWithShortID(dep.Affected)
		for _, r := range dep.Affected {
			d.item("%s %s (%s)", r.Status, name(r.ID, r.Name), r.Edge)
			shownStatus[r.Status] = true
		}
		// Explain only statuses printed above; the JSON legend covers peers too.
		for _, k := range sortedKeys(dep.StatusLegend) {
			if shownStatus[k] {
				d.item("status %q: %s", k, dep.StatusLegend[k])
			}
		}
	}
	if h := sec.History; h != nil {
		head("2. Outage history", h.Base)
		pt := h.Patterns
		line := fmt.Sprintf("%s, %s in maintenance", pl(pt.Outages, "outage"), pl(pt.Maintenance, "outage"))
		if pt.Downtime != "" {
			line += fmt.Sprintf("; down %s, MTTR %s, longest %s", pt.Downtime, dash(pt.MTTR), dash(pt.Longest))
		}
		if pt.Flaps > 0 {
			line += "; " + pl(pt.Flaps, "flap")
		}
		d.text("%s", line+".")
		if pt.Recurring != "" {
			d.text("Recurring: %s.", pt.Recurring)
		}
		if l := h.Locations; l != nil {
			d.text("Locations down now: %d of %d%s.", l.Down, l.Total, joinParen(l.Names))
		}
		var rows [][]string
		for _, o := range h.Outages {
			rows = append(rows, []string{o.Type, o.Start, dash(o.Duration), dash(o.Reason)})
		}
		d.table([]string{"Type", "Start", "Duration", "Reason"}, rows)
		var overlapping []investigate.RelatedHistory
		for _, r := range h.Related {
			if r.Overlap > 0 {
				overlapping = append(overlapping, r)
			}
		}
		switch {
		case len(overlapping) > 0:
			d.text("Related monitors with an outage starting within 10 min of one of this monitor's (all %s with outages in JSON, sections.history.related):",
				pl(len(h.Related), "monitor"))
			ids := make([]investigate.Related, len(overlapping))
			for i, r := range overlapping {
				ids[i] = investigate.Related{ID: r.ID, Name: r.Name}
			}
			name := nameWithShortID(ids)
			rows = nil
			for _, r := range overlapping {
				rows = append(rows, []string{name(r.ID, r.Name), r.Edge, fmt.Sprint(r.Outages), fmt.Sprint(r.Overlap)})
			}
			d.table([]string{"Monitor", "Edge", "Outages", "Overlapping"}, rows)
		case len(h.Related) > 0:
			d.text("%s had outages in the window; none started within 10 min of this monitor's (list in JSON, sections.history.related).",
				pl(len(h.Related), "related monitor"))
		}
		if h.RelatedChecked < h.RelatedTotal {
			d.text("Outages checked for %d of %s (--max-related).", h.RelatedChecked, pl(h.RelatedTotal, "related monitor"))
		}
		for _, c := range h.ProbableCauses {
			d.item("probable cause (inferred, %s): %s", c.Confidence, c.Cause)
			for _, e := range c.Evidence {
				d.sub("%s", e)
			}
		}
	}
	findings := func(l []investigate.Finding) {
		for _, f := range l {
			d.item("[%s] %s", f.Severity, f.Finding)
			if f.FixHint != "" {
				d.sub("fix: %s", f.FixHint)
			}
		}
	}
	if al := sec.Alerting; al != nil {
		head("3. Alerting", al.Base)
		if al.ThresholdProfile != nil {
			d.text("%s %s", d.strong("Threshold profile:"), dash(al.ThresholdProfile.Name))
		}
		if al.NotificationProfile != nil {
			d.text("%s %s", d.strong("Notification profile:"), dash(al.NotificationProfile.Name))
		}
		for _, g := range al.UserGroups {
			d.text("%s %s (%s)", d.strong("User group:"), dash(g.Name), pl(g.Members, "member"))
		}
		for _, i := range al.Integrations {
			d.text("%s %s", d.strong("Integration:"), dash(i.Name))
		}
		findings(al.Gaps)
		findings(al.PossibleMissed)
	}
	if ac := sec.Activity; ac != nil {
		head("4. Activity", ac.Base)
		d.text("%s to %s; %s elsewhere in the account.", ac.From, ac.To, pl(ac.OtherChanges, "other change"))
		var rows [][]string
		for _, e := range ac.Internal {
			mark := "no (after the incident)"
			if e.Relevant {
				mark = "yes"
			}
			rows = append(rows, []string{e.When, e.Source, strings.TrimSpace(e.Action + " " + e.ResourceType + " " + e.Resource), mark})
		}
		d.table([]string{"When", "Source", "Change", "Could be the cause"}, rows)
		d.text("%s", ac.Verdict)
	}
	recs := func(l []investigate.Recommendation) {
		for _, r := range l {
			d.item("%s %s %s: %s", d.code(r.ID), r.Action, r.Object, r.Why)
			d.sub("how: %s", r.How)
		}
	}
	if m := sec.Maintenance; m != nil {
		head("5. Maintenance", m.Base)
		d.text("%s in the account, %d cover this monitor; %s in maintenance.", pl(m.Total, "maintenance"), len(m.Covering), pl(m.OutagesAsMaint, "outage"))
		for _, c := range m.Covering {
			d.item("%s (%s, %s, via %s) %s", c.Name, c.Type, c.Status, c.Via, c.Schedule)
		}
		recs(m.Recommendations)
	}
	if au := sec.Automation; au != nil {
		head("6. IT automation", au.Base)
		for _, m := range au.Mapped {
			d.item("mapped: %s (%s, on %s)", dash(m.Name), m.Type, dash(m.On))
		}
		for _, f := range au.Failing {
			d.item("failing: %s, %s, last: %s", dash(f.Name), pl(f.Failures, "failure"), f.LastError)
		}
		d.text("%s unmapped in the account.", pl(au.UnmappedTotal, "automation"))
		recs(au.Recommendations)
	}
	if len(rep.Gaps) > 0 {
		d.heading(2, "Not covered by the API")
		for _, g := range rep.Gaps {
			d.item("%s: %s. Instead: %s. Console: %s.", d.strong(g.What), g.Reason, g.Instead, dash(g.ConsolePath))
		}
	}
	d.raw("")
	d.text("%s, %d failed. Recommendations are not applied: investigate is read-only.", pl(rep.Stats.Calls, "API call"), rep.Stats.Errors)
}

func incidentFrom(s string) string {
	switch s {
	case "latest_outage":
		return "start of the latest outage"
	case "flag":
		return "--at"
	case "now":
		return "no outage in the window, so now"
	}
	return s
}

// byType writes {"BGP":12,"DNS":6} as "12 BGP, 6 DNS", largest first.
func byType(m map[string]int) string {
	if len(m) == 0 {
		return "none"
	}
	keys := sortedKeys(m)
	sort.SliceStable(keys, func(i, j int) bool { return m[keys[i]] > m[keys[j]] })
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%d %s", m[k], k)
	}
	return strings.Join(parts, ", ")
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func joinParen(l []string) string {
	if len(l) == 0 {
		return ""
	}
	return " (" + strings.Join(l, ", ") + ")"
}

// nameWithShortID returns a namer that adds the last 4 digits of the ID
// when two monitors in l share a name.
func nameWithShortID(l []investigate.Related) func(id, name string) string {
	count := map[string]int{}
	for _, r := range l {
		count[r.Name]++
	}
	return func(id, name string) string {
		if count[name] < 2 {
			return dash(name)
		}
		short := id
		if len(short) > 4 {
			short = short[len(short)-4:]
		}
		return fmt.Sprintf("%s (…%s)", dash(name), short)
	}
}
