package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/ontology"
)

func newExplainCmd(a *app) *cobra.Command {
	var (
		search string
		export string
		out    string

		includeWrites bool
	)
	cmd := &cobra.Command{
		Use:   "explain [term] [code]",
		Short: "Explain a Site24x7 term, field, metric or code from the built-in ontology",
		Long: `Explain what a Site24x7 term means and how s247cli reports it, offline: no
login, no API call. Use it before interpreting a number or a code.

The term can be a concept ("monitor status"), a metric ("availability_pct",
"mttr"), a CLI output field ("summary.availability_pct"), a JSON key from the
API ("availability_percentage") or a synonym ("uptime"). With a second
argument it explains one coded value: "explain status 2", "explain period 50".

Output (JSON): {"data":{"kind","id","name","definition","synonyms",
"not_to_confuse","formula","excludes","unit","grain","rounding","pitfalls",
"values","mappings":[{"endpoint","api_version","scope","path","command",
"cli_field"}],"endpoints":[{"id","kind","endpoint","api_version","scope","group",
"command","access"}],"relationships","notes","flags","lineage","certification"}}.
"endpoints" lists every endpoint of a concept, including the ones s247cli has no
command for: "access" is command, api (read it with "s247cli api <path>"),
refused (s247cli api will not send it) or none (a write s247cli does not
implement). "group" is the API reference group (1-86).
"flags" marks facts that are undocumented, inferred, UI-only, different in the
docs and the live API, or not in any recorded sample. "certification" is
"draft" until a person has checked the element.

With no term (or --search TEXT) it lists terms: {"data":[{"id","kind","name",
"certification"}],"meta":{...}}.

--export prints the whole ontology in another format: ossie (Apache Ossie
YAML), openapi (OpenAPI 3.0 YAML), kb (markdown knowledge base), catalog
(markdown catalog with stats, the coverage map of the 86 API reference groups,
terms by area, metrics, mappings and lineage), html (the same catalog as one
self-contained HTML page with a search box; no external requests, works
offline) or coverage (docs/coverage.md). The openapi export leaves out write
operations so an agent cannot call them and skip the dry run; add
--include-writes to keep them. The kb export always lists the write endpoints
in its table (it describes them, it does not expose them as tools).
docs/ontology/CATALOG.md,
docs/ontology/catalog.html and docs/coverage.md are these exports.
` + "\n" + outNote,
		Example: `  s247cli explain availability_pct
  s247cli explain "monitor status"
  s247cli explain status 2
  s247cli explain summary.mttr
  s247cli explain --search outage
  s247cli explain --export ossie --out site24x7.ossie.yaml
  s247cli explain --export openapi --out site24x7.openapi.yaml
  s247cli explain --export openapi --include-writes --out site24x7.openapi.yaml
  s247cli explain --export kb --out site24x7.kb.md
  s247cli explain --export catalog --out CATALOG.md
  s247cli explain --export coverage --out docs/coverage.md
  # In Windows PowerShell 5.1, ">" writes UTF-16: use --out instead
  s247cli explain --export html --out catalog.html`,
		Args: cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			o, err := ontology.Load()
			if err != nil {
				return err
			}
			r := a.renderer(cmd)
			if r.Format == output.Table {
				r.Format = output.JSON
			}
			switch {
			case export != "":
				return runExport(cmd, r, o, export, out, includeWrites)
			case includeWrites:
				return output.Usage("--include-writes needs --export openapi")
			case len(args) == 0 || search != "":
				if len(args) > 0 {
					return output.Usage("use a term or --search, not both")
				}
				list, meta := limitList(o.List(search), 0)
				return r.Write(list, meta, "id", "kind", "name", "certification")
			}

			term := args[0]
			if len(args) == 2 {
				e, v, also := o.EnumValue(term, args[1])
				if v == nil {
					return notFound(o, term+" "+args[1])
				}
				out := map[string]any{"kind": "value", "enum": e.ID, "concept": e.Concept, "code": v.Code,
					"hint": "s247cli explain " + e.Concept}
				for k, val := range map[string]string{"name": v.Name, "label": v.Label, "meaning": v.Meaning} {
					if val != "" {
						out[k] = val
					}
				}
				if len(v.Flags) > 0 {
					out["flags"] = v.Flags
				}
				if len(also) > 0 {
					out["also"] = also
				}
				return r.Write(out, nil)
			}
			ms := o.Lookup(term)
			if len(ms) == 0 {
				return notFound(o, term)
			}
			var card ontology.Card
			if ms[0].Kind == "field" {
				card, _ = o.FieldCard(term)
			} else {
				card, _ = o.Card(ms[0].ID)
			}
			for _, m := range ms[1:] {
				card.Also = append(card.Also, m.ID)
			}
			return r.Write(card, nil)
		},
	}
	cmd.Flags().StringVar(&search, "search", "", "list terms whose id, name, synonyms or definition contain this text")
	cmd.Flags().StringVar(&export, "export", "", "print the whole ontology in another format: "+exportNames)
	cmd.Flags().StringVar(&out, "out", "", outFlagHelp)
	cmd.Flags().BoolVar(&includeWrites, "include-writes", false, "with --export openapi: also include write operations (left out by default)")
	return apiDoc(cmd, "", "", `{"data":{"kind","id","name","definition","synonyms","not_to_confuse","formula","excludes","unit","grain","rounding","pitfalls","values","mappings":[{"endpoint","api_version","scope","path","command","cli_field"}],"endpoints":[{"id","kind","endpoint","api_version","scope","group","command","access"}],"relationships","notes","flags","lineage","certification"}}; "explain <term> <code>": {"data":{"kind":"value","enum","code","name","label","meaning"}}; list: {"data":[{"id","kind","name","certification"}],"meta":{"count","truncated"}}; --export ossie|openapi|kb|catalog|html|coverage: Apache Ossie YAML, OpenAPI 3.0 YAML (reads only unless --include-writes), a markdown knowledge base, the markdown catalog, the self-contained HTML catalog or docs/coverage.md on stdout, or in --out FILE (then nothing on stdout; stderr gets one confirmation line, JSON {"data":{"out","format","bytes"}} for agents)`)
}

func notFound(o *ontology.Ontology, term string) error {
	hint := `run "s247cli explain" for the term list, or "s247cli explain --search <text>"`
	if s := o.Suggest(term, 5); len(s) > 0 {
		hint = "did you mean: " + strings.Join(s, ", ")
	}
	return output.Errorf(output.ExitNotFound, "unknown_term", hint, "no ontology entry for %q", term)
}
