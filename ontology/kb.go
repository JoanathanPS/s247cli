package ontology

import (
	"fmt"
	"sort"
	"strings"
)

// flagMeaning explains each flag in plain words for the knowledge base.
var flagMeaning = map[string]string{
	FlagUndocumented: "not in the official Site24x7 docs",
	FlagUIOnly:       "only seen in the web console, no API",
	FlagInferred:     "derived from data or code, not stated by Site24x7",
	FlagDocsVsLive:   "the docs and the live API disagree",
	FlagNotRecorded:  "no recorded real response shows it",
}

func flagLine(flags []string) string {
	if len(flags) == 0 {
		return ""
	}
	f := append([]string(nil), flags...)
	sort.Strings(f)
	parts := make([]string, 0, len(f))
	for _, x := range f {
		if m, ok := flagMeaning[x]; ok {
			parts = append(parts, x+" ("+m+")")
		} else {
			parts = append(parts, x)
		}
	}
	return "Flags: " + strings.Join(parts, "; ") + ".\n\n"
}

func certLine(c Certification) string {
	s := c.Status
	if s == "" {
		s = CertDraft
	}
	return "Certification: " + s + ".\n\n"
}

func wrapLine(s string) string { return oneLine(s) }

// ExportKB renders the ontology as a markdown knowledge base: concepts,
// console-only terms, code tables, metrics with formulas, pitfalls,
// relationships and the endpoint list. The output is sorted by id and does not
// depend on file order. Each entry is self-contained so that a retrieval
// system can cut the document at headings.
func (o *Ontology) ExportKB() ([]byte, error) {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }

	concepts := o.Concepts()
	sort.SliceStable(concepts, func(i, j int) bool { return concepts[i].ID < concepts[j].ID })
	name := func(id string) string {
		if c, ok := o.byID[id].(*Concept); ok && c.Name != "" {
			return c.Name
		}
		return id
	}

	w("# Site24x7 knowledge base\n\n")
	w("Generated from the s247cli ontology v%s with `s247cli explain --export kb`. ", Version)
	w("It explains what Site24x7 terms, metrics and codes mean and where the traps are. ")
	w("Do not edit it by hand: change the ontology and generate it again.\n\n")
	w("Every entry shows a certification status. `draft` means no person has checked it yet. ")
	w("Flags mark weaker facts:\n\n")
	flagKeys := append([]string(nil), KnownFlags...)
	sort.Strings(flagKeys)
	for _, f := range flagKeys {
		w("- `%s`: %s.\n", f, flagMeaning[f])
	}
	w("\n")

	// Concepts, split into API-backed and console-only.
	var api, ui []*Concept
	for _, c := range concepts {
		if contains(c.Flags, FlagUIOnly) {
			ui = append(ui, c)
		} else {
			api = append(api, c)
		}
	}
	concept := func(c *Concept) {
		n := c.Name
		if n == "" {
			n = c.ID
		}
		w("### %s (`%s`)\n\n", n, c.ID)
		w("%s\n\n", strings.TrimSpace(c.Definition))
		if len(c.Synonyms) > 0 {
			w("Also called: %s.\n\n", strings.Join(c.Synonyms, ", "))
		}
		for _, x := range c.NotToConfuse {
			w("Not the same as %s: %s\n\n", x.Term, wrapLine(x.Difference))
		}
		if c.UI != "" {
			w("In the web console: %s\n\n", wrapLine(c.UI))
		}
		for _, n := range c.Notes {
			w("Note: %s\n\n", wrapLine(n))
		}
		w("%s%s", flagLine(c.Flags), certLine(c.Certification))
	}
	w("## Concepts\n\n")
	for _, c := range api {
		concept(c)
	}
	if len(ui) > 0 {
		w("## Console-only features (no API)\n\n")
		w("These exist in the Site24x7 web console but the API has no section for them, so s247cli cannot read them.\n\n")
		for _, c := range ui {
			concept(c)
		}
	}

	// Code tables.
	enums := o.Enums()
	sort.SliceStable(enums, func(i, j int) bool { return enums[i].ID < enums[j].ID })
	if len(enums) > 0 {
		w("## Code tables\n\n")
		for _, e := range enums {
			n := e.Name
			if n == "" {
				n = e.ID
			}
			w("### %s (`%s`)\n\n", n, e.ID)
			w("Codes for the concept %s.", name(e.Concept))
			if len(e.JSONKeys) > 0 {
				k := append([]string(nil), e.JSONKeys...)
				sort.Strings(k)
				w(" JSON keys: %s.", strings.Join(k, ", "))
			}
			if e.CLIFlag != "" {
				w(" CLI flag: `%s`.", e.CLIFlag)
			}
			w("\n\n| Code | Name | Meaning |\n|---|---|---|\n")
			for _, v := range e.Values {
				label := v.Name
				if v.Label != "" && v.Label != v.Name {
					if label != "" {
						label += " / "
					}
					label += v.Label
				}
				m := wrapLine(v.Meaning)
				if len(v.Flags) > 0 {
					f := append([]string(nil), v.Flags...)
					sort.Strings(f)
					m += " [" + strings.Join(f, ", ") + "]"
				}
				w("| %s | %s | %s |\n", mdCell(v.Code), mdCell(label), mdCell(m))
			}
			w("\n%s%s", flagLine(e.Flags), certLine(e.Certification))
		}
	}

	// Metrics.
	metrics := o.Metrics()
	sort.SliceStable(metrics, func(i, j int) bool { return metrics[i].ID < metrics[j].ID })
	if len(metrics) > 0 {
		w("## Metrics\n\n")
		for _, m := range metrics {
			n := m.Name
			if n == "" {
				n = m.ID
			}
			w("### %s (`%s`)\n\n", n, m.ID)
			w("%s\n\n", wrapLine(m.Definition))
			w("Formula: `%s`.", m.Formula.Expression)
			if m.Unit != "" {
				w(" Unit: %s.", m.Unit)
			}
			if m.Grain != "" {
				w(" Grain: %s.", m.Grain)
			}
			w("\n\n")
			if m.Excludes != "" {
				w("Excludes: %s\n\n", wrapLine(m.Excludes))
			}
			if m.Rounding != "" {
				w("Rounding: %s\n\n", wrapLine(m.Rounding))
			}
			if m.Empty != "" {
				w("When there is no data: %s\n\n", wrapLine(m.Empty))
			}
			w("Concept: %s.\n\n", name(m.Concept))
			if len(m.CLI) > 0 {
				var refs []string
				for _, c := range m.CLI {
					refs = append(refs, "`"+c.Command+"` field `"+c.Field+"`")
				}
				sort.Strings(refs)
				w("In s247cli: %s.\n\n", strings.Join(refs, "; "))
			}
			if len(m.Pitfalls) > 0 {
				w("It has %d pitfall(s); see the Pitfalls section, entry `%s`.\n\n", len(m.Pitfalls), m.ID)
			}
			for _, n := range m.Notes {
				w("Note: %s\n\n", wrapLine(n))
			}
			w("%s%s", flagLine(m.Flags), certLine(m.Certification))
		}

		w("## Pitfalls\n\n")
		w("Mistakes that give a wrong reading of a number. Each entry names the metric it belongs to.\n\n")
		for _, m := range metrics {
			if len(m.Pitfalls) == 0 {
				continue
			}
			n := m.Name
			if n == "" {
				n = m.ID
			}
			w("### %s (`%s`)\n\n", n, m.ID)
			for _, p := range m.Pitfalls {
				w("- %s\n", wrapLine(p))
			}
			w("\n")
		}
	}

	// Relationships.
	rels := o.Relationships()
	sort.SliceStable(rels, func(i, j int) bool { return rels[i].ID < rels[j].ID })
	if len(rels) > 0 {
		w("## Relationships\n\n")
		for _, r := range rels {
			w("- `%s`: %s to %s, %s.", r.ID, name(r.From), name(r.To), strings.ReplaceAll(r.Cardinality, "_", " "))
			if r.Traverse != "" {
				w(" %s", wrapLine(r.Traverse))
			}
			for _, n := range r.Notes {
				w(" %s", wrapLine(n))
			}
			w("\n")
		}
		w("\n")
	}

	// Endpoints.
	maps := o.Mappings()
	sort.SliceStable(maps, func(i, j int) bool { return maps[i].ID < maps[j].ID })
	if len(maps) > 0 {
		w("## Endpoints\n\n")
		w("| Kind | Endpoint | API version | Scope | s247cli | Concept |\n|---|---|---|---|---|---|\n")
		for _, m := range maps {
			w("| %s | `%s` | %s | %s | %s | %s |\n", m.Kind, mdCell(m.Endpoint), m.APIVersion, m.Scope, mdCell(cliCell(m)), mdCell(name(m.Concept)))
		}
		w("\n")
	}
	return []byte(b.String()), nil
}

// cliCell is the command in backticks, or how else s247cli reaches the endpoint.
func cliCell(m *Mapping) string {
	switch m.CLIAccess() {
	case AccessCommand:
		return "`" + m.Command + "`"
	case AccessAPI:
		return "`" + m.CLIText() + "`"
	case AccessRefused:
		return "refused by `api`"
	}
	return "not implemented"
}

func mdCell(s string) string { return strings.ReplaceAll(s, "|", "\\|") }
