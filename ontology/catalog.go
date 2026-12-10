package ontology

import (
	"fmt"
	"sort"
	"strings"
)

// Stats counts what the ontology holds. The catalogs print it at the top.
type Stats struct {
	Concepts      int `json:"concepts"`
	UIOnly        int `json:"ui_only"`
	Enums         int `json:"enums"`
	Mappings      int `json:"mappings"`
	Reads         int `json:"reads"`
	Writes        int `json:"writes"`
	WithCommand   int `json:"with_command"`
	APIOnly       int `json:"api_only"`
	Refused       int `json:"refused"`
	NotImpl       int `json:"not_implemented"`
	Metrics       int `json:"metrics"`
	Pitfalls      int `json:"pitfalls"`
	Relationships int `json:"relationships"`
	Sources       int `json:"sources"`
	// Inferred counts elements, fields and coded values flagged inferred.
	Inferred int `json:"inferred"`
	// Gaps counts console features with no API plus endpoints with no command.
	Gaps   int            `json:"gaps"`
	Groups map[string]int `json:"groups"`
	Draft  int            `json:"draft"`
}

// Stats counts the ontology.
func (o *Ontology) Stats() Stats {
	s := Stats{Groups: map[string]int{}, Sources: len(o.Sources)}
	o.Each(func(kind string, b *Base, el any) {
		if contains(b.Flags, FlagInferred) {
			s.Inferred++
		}
		if b.Certification.Status == CertDraft {
			s.Draft++
		}
		switch e := el.(type) {
		case *Concept:
			s.Concepts++
			if contains(e.Flags, FlagUIOnly) {
				s.UIOnly++
			}
		case *Enum:
			s.Enums++
			for _, v := range e.Values {
				if contains(v.Flags, FlagInferred) {
					s.Inferred++
				}
			}
		case *Mapping:
			s.Mappings++
			if e.Kind == MappingRead {
				s.Reads++
			} else {
				s.Writes++
			}
			switch e.CLIAccess() {
			case AccessCommand:
				s.WithCommand++
			case AccessAPI:
				s.APIOnly++
			case AccessRefused:
				s.Refused++
			case AccessNone:
				s.NotImpl++
			}
			for _, f := range e.Fields {
				if contains(f.Flags, FlagInferred) {
					s.Inferred++
				}
			}
		case *Relationship:
			s.Relationships++
		case *Metric:
			s.Metrics++
			s.Pitfalls += len(e.Pitfalls)
		}
	})
	s.Gaps = s.UIOnly + s.APIOnly + s.Refused + s.NotImpl
	for _, g := range o.Coverage {
		s.Groups[g.Status]++
	}
	return s
}

// Line is the one-line summary at the top of the catalogs.
func (s Stats) Line() string {
	return fmt.Sprintf("%d concepts, %d mappings (%d read, %d write), %d metrics, %d pitfalls, %d inferred facts, %d gaps",
		s.Concepts, s.Mappings, s.Reads, s.Writes, s.Metrics, s.Pitfalls, s.Inferred, s.Gaps)
}

// statRows are the label and value rows of the stats table.
func (s Stats) rows() [][2]string {
	n := func(v int) string { return fmt.Sprint(v) }
	return [][2]string{
		{"Concepts", fmt.Sprintf("%d (%d console-only, no API)", s.Concepts, s.UIOnly)},
		{"Mappings", fmt.Sprintf("%d: %d read, %d write", s.Mappings, s.Reads, s.Writes)},
		{"Reached by an s247cli command", n(s.WithCommand)},
		{"Reads with no command (s247cli api)", n(s.APIOnly)},
		{"Reads refused by s247cli api", n(s.Refused)},
		{"Writes not implemented", n(s.NotImpl)},
		{"Metrics", n(s.Metrics)},
		{"Pitfalls", n(s.Pitfalls)},
		{"Code tables", n(s.Enums)},
		{"Relationships", n(s.Relationships)},
		{"Inferred facts", n(s.Inferred)},
		{"Gaps", fmt.Sprintf("%d (%d console-only features, %d endpoints with no command)", s.Gaps, s.UIOnly, s.APIOnly+s.Refused+s.NotImpl)},
		{"API reference groups", fmt.Sprintf("%d: %d command, %d api only, %d refused, %d skipped", CoverageGroups,
			s.Groups[CoverageCommand], s.Groups[CoverageAPIOnly], s.Groups[CoverageRefused], s.Groups[CoverageSkipped])},
		{"Lineage sources", n(s.Sources)},
		{"Certification", fmt.Sprintf("%d of %d elements draft", s.Draft, s.Concepts+s.Enums+s.Mappings+s.Relationships+s.Metrics)},
	}
}

// area is one domain file, with its elements sorted for output.
type area struct {
	Name, Description string
	Concepts          []*Concept
	Enums             []*Enum
	Mappings          []*Mapping
}

// areas returns the domains sorted by name, each with its elements sorted:
// concepts and enums by id, mappings by API group, kind and id.
func (o *Ontology) areas() []area {
	var out []area
	for di := range o.Domains {
		d := &o.Domains[di]
		a := area{Name: d.Domain, Description: oneLine(d.Description)}
		for i := range d.Concepts {
			a.Concepts = append(a.Concepts, &d.Concepts[i])
		}
		for i := range d.Enums {
			a.Enums = append(a.Enums, &d.Enums[i])
		}
		for i := range d.Mappings {
			a.Mappings = append(a.Mappings, &d.Mappings[i])
		}
		sort.SliceStable(a.Concepts, func(i, j int) bool { return a.Concepts[i].ID < a.Concepts[j].ID })
		sort.SliceStable(a.Enums, func(i, j int) bool { return a.Enums[i].ID < a.Enums[j].ID })
		sortMappings(a.Mappings)
		out = append(out, a)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func sortMappings(ms []*Mapping) {
	sort.SliceStable(ms, func(i, j int) bool {
		a, b := ms[i], ms[j]
		if a.Group != b.Group {
			return a.Group < b.Group
		}
		if a.Kind != b.Kind {
			return a.Kind == MappingRead
		}
		return a.ID < b.ID
	})
}

func (o *Ontology) sortedMetrics() []*Metric {
	ms := o.Metrics()
	sort.SliceStable(ms, func(i, j int) bool { return ms[i].ID < ms[j].ID })
	return ms
}

// groupCounts returns the read and write mappings per API reference group.
func (o *Ontology) groupCounts() (reads, writes map[int]int) {
	reads, writes = map[int]int{}, map[int]int{}
	for _, m := range o.Mappings() {
		if m.Kind == MappingRead {
			reads[m.Group]++
		} else {
			writes[m.Group]++
		}
	}
	return reads, writes
}

func areaTitle(name string) string {
	if t, ok := areaTitles[name]; ok {
		return t
	}
	return strings.ToUpper(name[:1]) + strings.ReplaceAll(name[1:], "_", " ")
}

var areaTitles = map[string]string{
	"admin": "Account configuration", "anomalies": "Anomalies", "apm": "APM Insight", "audit": "Audit log",
	"automation": "IT automation", "cloud": "Cloud and virtualisation", "core": "Core: data centers, auth and output",
	"dashboards": "Operations dashboards", "groups": "Monitor groups", "integrations": "Integrations and secrets",
	"investigate": "Investigate report", "logs": "Poll logs and AppLogs", "maintenance": "Scheduled maintenance",
	"monitors": "Monitors", "msp": "MSP and business units", "oncall": "On-call schedules", "outages": "Outages and alarms",
	"profiles": "Profiles", "report_types": "Other report types", "reports": "Availability and performance reports",
	"rum": "Real User Monitoring", "sla": "SLA reports", "status": "Current status", "statuspages": "Status pages",
	"tags": "Tags", "ui_only": "Console-only features (no API)", "users": "Users and user groups",
}

// notLiveList writes group numbers as "8, 23, 29 to 31 and 70": runs of three
// or more become ranges.
func notLiveList(ns []int) string {
	var parts []string
	for i := 0; i < len(ns); {
		j := i
		for j+1 < len(ns) && ns[j+1] == ns[j]+1 {
			j++
		}
		if j-i >= 2 {
			parts = append(parts, fmt.Sprintf("%d to %d", ns[i], ns[j]))
		} else {
			for k := i; k <= j; k++ {
				parts = append(parts, fmt.Sprint(ns[k]))
			}
		}
		i = j + 1
	}
	if len(parts) < 2 {
		return strings.Join(parts, "")
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}

func countWord(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// ExportCoverage renders docs/coverage.md from coverage.yaml.
func (o *Ontology) ExportCoverage() ([]byte, error) {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	st := o.Stats()
	reads, writes := o.groupCounts()
	w("# API coverage\n\n")
	w("Every one of the %d groups of the Site24x7 API reference (https://www.site24x7.com/help/api/) and how s247cli covers it.\n\n", CoverageGroups)
	w("Generated from `ontology/coverage.yaml` with `s247cli explain --export coverage`. Do not edit it by hand.\n")
	w("The same data is in the ontology catalog: [CATALOG.md](ontology/CATALOG.md) and [catalog.html](ontology/catalog.html).\n\n")
	w("| Status | Meaning |\n|---|---|\n")
	w("| command | s247cli has a command for it |\n")
	w("| api only | no command; read it with `s247cli api <path>` |\n")
	w("| refused | `s247cli api` refuses the GET: it returns a secret or has a side effect |\n")
	w("| skipped | no GET endpoint, or only a request-body reference |\n\n")
	w("%s, %d api only, %d refused, %d skipped.\n\n", countWord(st.Groups[CoverageCommand], "command", "commands"),
		st.Groups[CoverageAPIOnly], st.Groups[CoverageRefused], st.Groups[CoverageSkipped])
	w("| # | Group | Status | Command(s) or reason | Mappings |\n|---|---|---|---|---|\n")
	var notLive []int
	for _, g := range o.Coverage {
		w("| %d | %s | %s | %s | %d read, %d write |\n", g.Number, mdCell(g.Name), g.StatusLabel(), mdCell(g.Detail), reads[g.Number], writes[g.Number])
		if g.NotLive {
			notLive = append(notLive, g.Number)
		}
	}
	w("\nThe Mappings column counts the endpoints of the group in the ontology. Run `s247cli explain <concept>` for each one's endpoints, scope and command.\n\n")
	w("## Using api only groups\n\n")
	w("```sh\ns247cli api <path> -q key=value\ns247cli api /monitors/status/count\n```\n\n")
	w("`api` takes any documented GET path, relative to the API base, and the same `-q key=value` pairs the reference lists. ")
	w("It sends GET only, always with the same login, and refuses the paths marked refused above with exit 2 and the code `side_effect_get` or `secret_get`. ")
	w("Check `s247cli schema api` for the details.\n\n")
	w("Writes are not in this table. They are the `maintenance`, `automations` and `apply` write commands, which are dry runs unless `--yes` is given. See `docs/STATUS.md`.\n\n")
	if len(notLive) > 0 {
		w("The commands of groups %s were built from the docs samples in `testdata/fixtures/docs` and were not called against a live account. `testdata/docs/t8_endpoints.md` lists them.\n", notLiveList(notLive))
	}
	return []byte(b.String()), nil
}

// ExportCatalog renders docs/ontology/CATALOG.md: stats, the coverage map,
// terms by area, metrics with formulas and pitfalls, mappings, relationships,
// lineage and certification.
func (o *Ontology) ExportCatalog() ([]byte, error) {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	st := o.Stats()
	areas := o.areas()
	reads, writes := o.groupCounts()
	name := o.conceptName

	w("# Site24x7 ontology catalog\n\n")
	w("Generated from the s247cli ontology v%s with `s247cli explain --export catalog`. Do not edit it by hand. ", Version)
	w("The same catalog, with a search box, is [catalog.html](catalog.html) (download it and open it in a browser; it works offline).\n\n")
	w("**%s.**\n\n", st.Line())
	w("Every element is `draft`: no person has checked it yet. Gaps are console features with no API plus endpoints s247cli has no command for.\n\n")
	w("| Stat | Value |\n|---|---|\n")
	for _, r := range st.rows() {
		w("| %s | %s |\n", r[0], r[1])
	}
	w("\n## Contents\n\n")
	w("- [Coverage of the API reference](#coverage-of-the-api-reference)\n- [Terms by area](#terms-by-area)\n- [Metrics](#metrics)\n")
	w("- [Mappings by area](#mappings-by-area)\n- [Relationships](#relationships)\n- [Lineage](#lineage)\n- [Flags and certification](#flags-and-certification)\n\n")

	w("## Coverage of the API reference\n\n")
	w("The %d groups of https://www.site24x7.com/help/api/. Status: command (an s247cli command), api only (`s247cli api <path>`), refused (`s247cli api` refuses it), skipped (no GET).\n\n", CoverageGroups)
	w("| # | Group | Status | Command(s) or reason | Read | Write | Concepts |\n|---|---|---|---|---|---|---|\n")
	for _, g := range o.Coverage {
		cs := make([]string, len(g.Concepts))
		for i, c := range g.Concepts {
			cs[i] = "`" + c + "`"
		}
		w("| %d | %s | %s | %s | %d | %d | %s |\n", g.Number, mdCell(g.Name), g.StatusLabel(), mdCell(g.Detail), reads[g.Number], writes[g.Number], strings.Join(cs, ", "))
	}

	w("\n## Terms by area\n\n")
	for _, a := range areas {
		if len(a.Concepts) == 0 && len(a.Enums) == 0 {
			continue
		}
		w("### %s\n\n%s\n\n", areaTitle(a.Name), a.Description)
		if len(a.Concepts) > 0 {
			w("| Term | Definition | Flags |\n|---|---|---|\n")
			for _, c := range a.Concepts {
				def := oneLine(c.Definition)
				if len(c.Synonyms) > 0 {
					def += " Also: " + strings.Join(c.Synonyms, ", ") + "."
				}
				w("| **%s** (`%s`) | %s | %s |\n", mdCell(c.Name), c.ID, mdCell(def), flagList(c.Flags))
			}
			w("\n")
		}
		if len(a.Enums) > 0 {
			w("Code tables: ")
			var es []string
			for _, e := range a.Enums {
				es = append(es, fmt.Sprintf("`%s` (%d values)", e.ID, len(e.Values)))
			}
			w("%s. Run `s247cli explain <table> <code>` for one value.\n\n", strings.Join(es, ", "))
		}
	}

	w("## Metrics\n\n")
	for _, m := range o.sortedMetrics() {
		w("### %s (`%s`)\n\n%s\n\n", m.Name, m.ID, oneLine(m.Definition))
		w("- Formula: `%s`\n- Unit: %s. Grain: %s.\n", m.Formula.Expression, m.Unit, oneLine(m.Grain))
		if m.Excludes != "" {
			w("- Excludes: %s\n", oneLine(m.Excludes))
		}
		if m.Rounding != "" {
			w("- Rounding: %s\n", oneLine(m.Rounding))
		}
		if m.Empty != "" {
			w("- No data: %s\n", oneLine(m.Empty))
		}
		var refs []string
		for _, c := range m.CLI {
			refs = append(refs, "`"+c.Command+"` `"+c.Field+"`")
		}
		w("- In s247cli: %s\n- Concept: %s. Lineage: %s. Certification: %s.%s\n", strings.Join(refs, "; "), name(m.Concept),
			strings.Join(m.Lineage, ", "), m.Certification.Status, flagSuffix(m.Flags))
		if len(m.Pitfalls) > 0 {
			w("\nPitfalls:\n\n")
			for _, p := range m.Pitfalls {
				w("- %s\n", oneLine(p))
			}
		}
		w("\n")
	}

	w("## Mappings by area\n\n")
	w("Kind read is a GET; write changes Site24x7. The s247cli column names the command, the `s247cli api` path, refused, or not implemented. Group is the API reference group.\n\n")
	for _, a := range areas {
		if len(a.Mappings) == 0 {
			continue
		}
		w("### %s\n\n", areaTitle(a.Name))
		w("| Kind | Endpoint | Scope | Version | s247cli | Concept | Group | Flags |\n|---|---|---|---|---|---|---|---|\n")
		for _, m := range a.Mappings {
			w("| %s | `%s` | %s | %s | %s | `%s` | %s | %s |\n", m.Kind, mdCell(m.Endpoint), m.Scope, m.APIVersion, mdCell(cliCell(m)), m.Concept, groupCell(m.Group), flagList(m.Flags))
		}
		w("\n")
	}

	w("## Relationships\n\n")
	rels := o.Relationships()
	sort.SliceStable(rels, func(i, j int) bool { return rels[i].ID < rels[j].ID })
	for _, r := range rels {
		w("- `%s`: %s to %s, %s.", r.ID, name(r.From), name(r.To), strings.ReplaceAll(r.Cardinality, "_", " "))
		if r.Traverse != "" {
			w(" %s", oneLine(r.Traverse))
		}
		w("\n")
	}

	w("\n## Lineage\n\n")
	w("Every element cites these sources. The crawl files live outside the repository.\n\n")
	w("| Id | Kind | Reference | Section or note | Crawl file |\n|---|---|---|---|---|\n")
	for _, s := range o.Sources {
		sec := s.Section
		if s.Note != "" {
			if sec != "" {
				sec += "; "
			}
			sec += s.Note
		}
		w("| `%s` | %s | %s | %s | %s |\n", s.ID, s.Kind, mdCell(s.Ref), mdCell(sec), mdCell(s.CrawlFile))
	}

	w("\n## Flags and certification\n\n")
	keys := append([]string(nil), KnownFlags...)
	sort.Strings(keys)
	for _, f := range keys {
		w("- `%s`: %s.\n", f, flagMeaning[f])
	}
	w("\nCertification: `draft` until a person checks an element against its sources; then `reviewed`, and `certified` once it is relied on. %d of %d elements are draft.\n", st.Draft, st.Concepts+st.Enums+st.Mappings+st.Relationships+st.Metrics)
	return []byte(b.String()), nil
}

func (o *Ontology) conceptName(id string) string {
	if c, ok := o.byID[id].(*Concept); ok && c.Name != "" {
		return c.Name
	}
	return id
}

func flagList(flags []string) string {
	if len(flags) == 0 {
		return ""
	}
	f := append([]string(nil), flags...)
	sort.Strings(f)
	return strings.Join(f, ", ")
}

func flagSuffix(flags []string) string {
	if len(flags) == 0 {
		return ""
	}
	return " Flags: " + flagList(flags) + "."
}

func groupCell(g int) string {
	if g == 0 {
		return "none"
	}
	return fmt.Sprint(g)
}
