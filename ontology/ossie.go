package ontology

import (
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// OssieVersion is the Apache Ossie spec version the export targets.
const OssieVersion = "0.3.0.dev0"

// VendorName names s247cli's block in nonportable_extensions.
const VendorName = "s247cli"

// The export follows https://github.com/apache/ossie core-spec: one dataset
// per API response (source = endpoint), one field per JSON path, relationships
// where a join is declared, and one model-scoped metric per metric. Ossie is
// SQL-shaped, so JSON paths and metric formulas go in nonportable dialects
// ("JSON_PATH", "S247CLI_FORMULA"); concepts, enums, lineage and
// certification are carried, not interpreted, in nonportable_extensions.

type ossieDoc struct {
	Version     string         `yaml:"version"`
	Name        string         `yaml:"name"`
	Description string         `yaml:"description"`
	AIContext   map[string]any `yaml:"ai_context,omitempty"`
	Datasets    []ossieDataset `yaml:"datasets"`
	Rels        []ossieRel     `yaml:"relationships,omitempty"`
	Metrics     []ossieMetric  `yaml:"metrics,omitempty"`
	Extensions  []ossieVendor  `yaml:"nonportable_extensions"`
}

type ossieDataset struct {
	Name        string         `yaml:"name"`
	Source      string         `yaml:"source"`
	Description string         `yaml:"description"`
	AIContext   map[string]any `yaml:"ai_context,omitempty"`
	Fields      []ossieField   `yaml:"fields"`
	Extensions  []ossieVendor  `yaml:"nonportable_extensions"`
}

type ossieField struct {
	Name        string         `yaml:"name"`
	Expression  ossieExpr      `yaml:"expression"`
	Dimension   map[string]any `yaml:"dimension"`
	Description string         `yaml:"description,omitempty"`
	DataType    string         `yaml:"datatype,omitempty"`
	AIContext   map[string]any `yaml:"ai_context,omitempty"`
	Extensions  []ossieVendor  `yaml:"nonportable_extensions,omitempty"`
}

type ossieExpr struct {
	Dialects []ossieDialect `yaml:"nonportable_dialects"`
}

type ossieDialect struct {
	Dialect    string `yaml:"dialect"`
	Expression string `yaml:"expression"`
}

type ossieRel struct {
	Name        string   `yaml:"name"`
	From        string   `yaml:"from"`
	To          string   `yaml:"to"`
	FromColumns []string `yaml:"from_columns"`
	ToColumns   []string `yaml:"to_columns"`
	Cardinality string   `yaml:"cardinality,omitempty"`
}

type ossieMetric struct {
	Name        string         `yaml:"name"`
	Description string         `yaml:"description"`
	Expression  ossieExpr      `yaml:"expression"`
	AIContext   map[string]any `yaml:"ai_context,omitempty"`
	Extensions  []ossieVendor  `yaml:"nonportable_extensions"`
}

type ossieVendor struct {
	VendorName string         `yaml:"vendor_name"`
	Data       map[string]any `yaml:"data"`
}

var nonWord = regexp.MustCompile(`[^a-z0-9]+`)

func slug(s string) string {
	return strings.Trim(nonWord.ReplaceAllString(strings.ToLower(s), "_"), "_")
}

func datasetName(m *Mapping) string { return slug(strings.TrimPrefix(m.ID, "map.")) }

// fieldNames gives every field of a mapping a unique Ossie name.
func fieldNames(m *Mapping) map[string]string {
	names := map[string]string{}
	used := map[string]bool{}
	for _, f := range m.Fields {
		n := slug(strings.TrimPrefix(f.Path, "data"))
		if n == "" {
			n = "data"
		}
		base := n
		for i := 2; used[n]; i++ {
			n = base + "_" + string(rune('0'+i))
		}
		used[n] = true
		names[f.Path] = n
	}
	return names
}

var ossieCardinality = map[string]string{"many_to_one": "ManyToOne", "one_to_many": "OneToMany", "one_to_one": "OneToOne"}

func certMap(c Certification) map[string]any {
	m := map[string]any{"status": c.Status}
	if c.By != "" {
		m["by"] = c.By
	}
	if c.Date != "" {
		m["date"] = c.Date
	}
	if c.Note != "" {
		m["note"] = c.Note
	}
	return m
}

// ExportOssie renders the ontology as an Apache Ossie YAML document.
func (o *Ontology) ExportOssie() ([]byte, error) {
	doc := ossieDoc{
		Version:     OssieVersion,
		Name:        "site24x7",
		Description: "Site24x7 REST API as read by s247cli (read-only). Everything is draft.",
		AIContext: map[string]any{
			"instructions": "Generated from s247cli ontology v" + Version + ". Datasets are API responses and fields are JSON paths, not SQL tables and columns. Availability percentages are shares of monitored time, not of the report window. Run `s247cli explain <term>` for exact definitions.",
		},
	}

	allNames := map[string]map[string]string{}
	for _, m := range o.Mappings() {
		names := fieldNames(m)
		allNames[m.ID] = names
		ds := ossieDataset{
			Name:        datasetName(m),
			Source:      m.Endpoint,
			Description: o.Element(m.Concept).(*Concept).Definition,
			AIContext:   map[string]any{"instructions": "s247cli: " + m.CLIText()},
			Extensions: []ossieVendor{{VendorName: VendorName, Data: map[string]any{
				"id": m.ID, "kind": m.Kind, "concept": m.Concept, "api_version": m.APIVersion, "scope": m.Scope,
				"command": m.Command, "access": m.CLIAccess(), "group": m.Group, "fixture": m.Fixture, "flags": m.Flags,
				"lineage": m.Lineage, "certification": certMap(m.Certification),
			}}},
		}
		if m.Write != nil {
			ds.Extensions[0].Data["write"] = writeMap(m.Write)
		}
		for _, f := range m.Fields {
			of := ossieField{
				Name:        names[f.Path],
				Expression:  ossieExpr{Dialects: []ossieDialect{{Dialect: "JSON_PATH", Expression: f.Path}}},
				Dimension:   map[string]any{"is_time": f.Type == "DateTimeTz"},
				Description: f.Meaning,
				DataType:    f.Type,
			}
			data := map[string]any{}
			if f.Term != "" {
				data["term"] = f.Term
			}
			if f.CLI != "" {
				data["cli_field"] = f.CLI
			}
			if f.Fixture != "" {
				data["fixture"] = f.Fixture
			}
			if len(f.Flags) > 0 {
				data["flags"] = f.Flags
			}
			if len(data) > 0 {
				of.Extensions = []ossieVendor{{VendorName: VendorName, Data: data}}
			}
			ds.Fields = append(ds.Fields, of)
		}
		doc.Datasets = append(doc.Datasets, ds)
	}

	for _, r := range o.Relationships() {
		if r.Join == nil {
			continue
		}
		card, ok := ossieCardinality[r.Cardinality]
		if !ok {
			continue
		}
		fm, tm := o.Element(r.Join.From).(*Mapping), o.Element(r.Join.To).(*Mapping)
		doc.Rels = append(doc.Rels, ossieRel{
			Name: r.ID, From: datasetName(fm), To: datasetName(tm),
			FromColumns: []string{allNames[fm.ID][r.Join.FromField]},
			ToColumns:   []string{allNames[tm.ID][r.Join.ToField]},
			Cardinality: card,
		})
	}

	for _, m := range o.Metrics() {
		om := ossieMetric{
			Name:        m.ID,
			Description: m.Definition,
			Expression:  ossieExpr{Dialects: []ossieDialect{{Dialect: "S247CLI_FORMULA", Expression: m.Formula.Expression}}},
		}
		ctx := map[string]any{}
		if len(m.Pitfalls) > 0 {
			ctx["instructions"] = strings.Join(m.Pitfalls, " ")
		}
		if m.Excludes != "" {
			ctx["excludes"] = m.Excludes
		}
		if len(ctx) > 0 {
			om.AIContext = ctx
		}
		data := map[string]any{
			"concept": m.Concept, "unit": m.Unit, "grain": m.Grain, "rounding": m.Rounding,
			"empty": m.Empty, "cli": m.CLI, "api_fields": m.APIFields,
			"lineage": m.Lineage, "flags": m.Flags, "certification": certMap(m.Certification),
		}
		om.Extensions = []ossieVendor{{VendorName: VendorName, Data: cleanMap(data)}}
		doc.Metrics = append(doc.Metrics, om)
	}

	concepts := []any{}
	for _, c := range o.Concepts() {
		concepts = append(concepts, map[string]any{
			"id": c.ID, "name": c.Name, "definition": c.Definition, "synonyms": c.Synonyms,
			"not_to_confuse": c.NotToConfuse, "flags": c.Flags, "lineage": c.Lineage,
			"certification": certMap(c.Certification),
		})
	}
	enums := []any{}
	for _, e := range o.Enums() {
		enums = append(enums, map[string]any{
			"id": e.ID, "name": e.Name, "concept": e.Concept, "json_keys": e.JSONKeys,
			"values": e.Values, "lineage": e.Lineage, "certification": certMap(e.Certification),
		})
	}
	rels := []any{}
	for _, r := range o.Relationships() {
		rels = append(rels, map[string]any{
			"id": r.ID, "from": r.From, "to": r.To, "cardinality": r.Cardinality,
			"traverse": r.Traverse, "lineage": r.Lineage, "certification": certMap(r.Certification),
		})
	}
	doc.Extensions = []ossieVendor{{VendorName: VendorName, Data: map[string]any{
		"ontology_version": Version, "concepts": concepts, "enums": enums,
		"relationships": rels, "sources": o.Sources,
	}}}

	return yaml.Marshal(&doc)
}

// cleanMap drops empty values so the export stays small.
func cleanMap(m map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		switch x := v.(type) {
		case string:
			if x == "" {
				continue
			}
		case []string:
			if len(x) == 0 {
				continue
			}
		case []CLIRef:
			if len(x) == 0 {
				continue
			}
		case []FieldRef:
			if len(x) == 0 {
				continue
			}
		}
		out[k] = v
	}
	return out
}

// writeMap is a write spec for the export, or nil for a read.
func writeMap(w *WriteSpec) map[string]any {
	if w == nil {
		return nil
	}
	return cleanMap(map[string]any{"effect": w.Effect, "dry_run": w.DryRun, "confirm": w.Confirm,
		"reversible": w.Reversible, "undo": w.Undo})
}
