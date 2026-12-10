package ontology

import (
	"sort"
	"strings"
)

// Match is one lookup hit.
type Match struct {
	ID    string // element id, or the JSON key for a field-only hit
	Kind  string // element kind, or "field"
	Score int
	Via   string // what matched: id, name, synonym, cli_field, json_key
}

// norm folds case and separators so "Availability %", "availability-pct"
// and "availability_pct" compare equal.
func norm(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	r := strings.NewReplacer("-", "_", " ", "_", "%", "pct", "/", "_")
	return strings.Trim(r.Replace(s), "_")
}

// Lookup finds elements for a term: an element id, a name, a synonym, a CLI
// output field (summary.availability_pct or availability_pct) or a JSON key
// (availability_percentage). Best match first.
func (o *Ontology) Lookup(term string) []Match {
	q := norm(term)
	if q == "" {
		return nil
	}
	best := map[string]Match{}
	hit := func(id, kind string, score int, via string) {
		if m, ok := best[id]; !ok || score > m.Score {
			best[id] = Match{ID: id, Kind: kind, Score: score, Via: via}
		}
	}
	o.Each(func(kind string, b *Base, el any) {
		if norm(b.ID) == q || norm(strings.TrimPrefix(b.ID, "map.")) == q {
			hit(b.ID, kind, 100, "id")
		}
		if b.Name != "" && norm(b.Name) == q {
			hit(b.ID, kind, 90, "name")
		}
		if c, ok := el.(*Concept); ok {
			for _, s := range c.Synonyms {
				if norm(s) == q {
					hit(b.ID, kind, 80, "synonym")
				}
			}
		}
		if m, ok := el.(*Metric); ok {
			for _, c := range m.CLI {
				if norm(c.Field) == q {
					hit(b.ID, kind, 85, "cli_field")
				} else if norm(leaf(c.Field)) == q {
					hit(b.ID, kind, 75, "cli_field")
				}
			}
		}
	})
	fieldOnly := false
	for _, m := range o.Mappings() {
		for _, f := range m.Fields {
			key := norm(f.Key())
			cli := norm(f.CLI)
			switch {
			case f.Term != "" && cli == q:
				hit(f.Term, o.Kind(f.Term), 70, "cli_field")
			case f.Term != "" && key == q:
				hit(f.Term, o.Kind(f.Term), 60, "json_key")
			case f.Term == "" && key == q:
				fieldOnly = true
			}
		}
	}
	if len(best) == 0 && fieldOnly {
		return []Match{{ID: term, Kind: "field", Score: 50, Via: "json_key"}}
	}
	out := make([]Match, 0, len(best))
	for _, m := range best {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return kindRank(out[i].Kind) < kindRank(out[j].Kind) || (kindRank(out[i].Kind) == kindRank(out[j].Kind) && out[i].ID < out[j].ID)
	})
	return out
}

func kindRank(k string) int {
	switch k {
	case KindMetric:
		return 0
	case KindConcept:
		return 1
	case KindEnum:
		return 2
	case KindRelationship:
		return 3
	}
	return 4
}

func leaf(s string) string {
	if i := strings.LastIndex(s, "."); i >= 0 {
		return s[i+1:]
	}
	return s
}

// Suggest returns up to n ids whose id or name contains the term, for
// "did you mean" hints.
func (o *Ontology) Suggest(term string, n int) []string {
	q := norm(term)
	var out []string
	o.Each(func(kind string, b *Base, el any) {
		if kind == KindMapping || len(out) >= n {
			return
		}
		if q != "" && (strings.Contains(norm(b.ID), q) || strings.Contains(norm(b.Name), q) || strings.Contains(q, norm(b.ID))) {
			out = append(out, b.ID)
		}
	})
	return out
}

// Entry is one line of the term list.
type Entry struct {
	ID            string `json:"id" yaml:"id"`
	Kind          string `json:"kind" yaml:"kind"`
	Name          string `json:"name" yaml:"name"`
	Certification string `json:"certification" yaml:"certification"`
}

// List returns every concept, metric, enum and relationship whose id, name,
// synonyms or definition contain search (all when search is empty).
func (o *Ontology) List(search string) []Entry {
	q := strings.ToLower(strings.TrimSpace(search))
	var out []Entry
	o.Each(func(kind string, b *Base, el any) {
		if kind == KindMapping {
			return
		}
		if q != "" && !strings.Contains(strings.ToLower(searchText(b, el)), q) {
			return
		}
		name := b.Name
		if name == "" {
			name = b.ID
		}
		out = append(out, Entry{ID: b.ID, Kind: kind, Name: name, Certification: b.Certification.Status})
	})
	return out
}

func searchText(b *Base, el any) string {
	parts := []string{b.ID, b.Name}
	switch e := el.(type) {
	case *Concept:
		parts = append(parts, e.Definition)
		parts = append(parts, e.Synonyms...)
	case *Metric:
		parts = append(parts, e.Definition, e.Formula.Expression)
	case *Enum:
		for _, v := range e.Values {
			parts = append(parts, v.Name, v.Label)
		}
	}
	return strings.Join(parts, " ")
}

// Card is the full explanation of one element, as "s247cli explain" prints it.
type Card struct {
	Kind          string         `json:"kind" yaml:"kind"`
	ID            string         `json:"id" yaml:"id"`
	Name          string         `json:"name,omitempty" yaml:"name,omitempty"`
	Definition    string         `json:"definition,omitempty" yaml:"definition,omitempty"`
	Synonyms      []string       `json:"synonyms,omitempty" yaml:"synonyms,omitempty"`
	NotToConfuse  []Confusion    `json:"not_to_confuse,omitempty" yaml:"not_to_confuse,omitempty"`
	Concept       string         `json:"concept,omitempty" yaml:"concept,omitempty"`
	Formula       *Formula       `json:"formula,omitempty" yaml:"formula,omitempty"`
	Excludes      string         `json:"excludes,omitempty" yaml:"excludes,omitempty"`
	Unit          string         `json:"unit,omitempty" yaml:"unit,omitempty"`
	Grain         string         `json:"grain,omitempty" yaml:"grain,omitempty"`
	Rounding      string         `json:"rounding,omitempty" yaml:"rounding,omitempty"`
	Empty         string         `json:"empty,omitempty" yaml:"empty,omitempty"`
	Pitfalls      []string       `json:"pitfalls,omitempty" yaml:"pitfalls,omitempty"`
	CLI           []CLIRef       `json:"cli,omitempty" yaml:"cli,omitempty"`
	From          string         `json:"from,omitempty" yaml:"from,omitempty"`
	To            string         `json:"to,omitempty" yaml:"to,omitempty"`
	Cardinality   string         `json:"cardinality,omitempty" yaml:"cardinality,omitempty"`
	Traverse      string         `json:"traverse,omitempty" yaml:"traverse,omitempty"`
	Values        []EnumValue    `json:"values,omitempty" yaml:"values,omitempty"`
	Enums         []string       `json:"enums,omitempty" yaml:"enums,omitempty"`
	Metrics       []string       `json:"metrics,omitempty" yaml:"metrics,omitempty"`
	Mappings      []CardMapping  `json:"mappings,omitempty" yaml:"mappings,omitempty"`
	Endpoints     []CardEndpoint `json:"endpoints,omitempty" yaml:"endpoints,omitempty"`
	Relationships []CardRel      `json:"relationships,omitempty" yaml:"relationships,omitempty"`
	Notes         []string       `json:"notes,omitempty" yaml:"notes,omitempty"`
	Flags         []string       `json:"flags,omitempty" yaml:"flags,omitempty"`
	Lineage       []Source       `json:"lineage,omitempty" yaml:"lineage,omitempty"`
	Certification *Certification `json:"certification,omitempty" yaml:"certification,omitempty"`
	Also          []string       `json:"also,omitempty" yaml:"also,omitempty"`
}

// CardMapping is where a term appears in the API and the CLI.
type CardMapping struct {
	Kind       string   `json:"kind" yaml:"kind"`
	Endpoint   string   `json:"endpoint" yaml:"endpoint"`
	APIVersion string   `json:"api_version" yaml:"api_version"`
	Scope      string   `json:"scope" yaml:"scope"`
	Path       string   `json:"path" yaml:"path"`
	Type       string   `json:"type,omitempty" yaml:"type,omitempty"`
	Command    string   `json:"command" yaml:"command"`
	CLIField   string   `json:"cli_field,omitempty" yaml:"cli_field,omitempty"`
	Meaning    string   `json:"meaning,omitempty" yaml:"meaning,omitempty"`
	Flags      []string `json:"flags,omitempty" yaml:"flags,omitempty"`
}

// CardEndpoint is one endpoint of a concept, whether or not s247cli calls it.
type CardEndpoint struct {
	ID         string `json:"id" yaml:"id"`
	Kind       string `json:"kind" yaml:"kind"`
	Endpoint   string `json:"endpoint" yaml:"endpoint"`
	APIVersion string `json:"api_version" yaml:"api_version"`
	Scope      string `json:"scope" yaml:"scope"`
	Group      int    `json:"group,omitempty" yaml:"group,omitempty"`
	Command    string `json:"command,omitempty" yaml:"command,omitempty"`
	Access     string `json:"access" yaml:"access"`
}

// CardRel is a relationship seen from one element.
type CardRel struct {
	ID          string `json:"id" yaml:"id"`
	From        string `json:"from" yaml:"from"`
	To          string `json:"to" yaml:"to"`
	Cardinality string `json:"cardinality" yaml:"cardinality"`
	Traverse    string `json:"traverse,omitempty" yaml:"traverse,omitempty"`
}

func (o *Ontology) cardMapping(m *Mapping, f *Field) CardMapping {
	return CardMapping{Kind: m.Kind, Endpoint: m.Endpoint, APIVersion: m.APIVersion, Scope: m.Scope, Path: f.Path, Type: f.Type,
		Command: m.Command, CLIField: f.CLI, Meaning: f.Meaning, Flags: f.Flags}
}

func (o *Ontology) lineage(ids []string) []Source {
	out := make([]Source, 0, len(ids))
	for _, id := range ids {
		if s := o.Source(id); s != nil {
			out = append(out, *s)
		}
	}
	return out
}

func (o *Ontology) relsOf(id string) []CardRel {
	var out []CardRel
	for _, r := range o.Relationships() {
		if r.From == id || r.To == id {
			out = append(out, CardRel{ID: r.ID, From: r.From, To: r.To, Cardinality: r.Cardinality, Traverse: r.Traverse})
		}
	}
	return out
}

func (o *Ontology) fieldsFor(term string) []CardMapping {
	var out []CardMapping
	for _, m := range o.Mappings() {
		for i := range m.Fields {
			if m.Fields[i].Term == term {
				out = append(out, o.cardMapping(m, &m.Fields[i]))
			}
		}
	}
	return out
}

// Card explains the element with this id. ok is false if there is none.
func (o *Ontology) Card(id string) (Card, bool) {
	el := o.Element(id)
	if el == nil {
		return Card{}, false
	}
	b := base(el)
	cert := b.Certification
	c := Card{Kind: o.Kind(id), ID: b.ID, Name: b.Name, Notes: b.Notes, Flags: b.Flags,
		Lineage: o.lineage(b.Lineage), Certification: &cert}
	switch e := el.(type) {
	case *Concept:
		c.Definition, c.Synonyms, c.NotToConfuse = e.Definition, e.Synonyms, e.NotToConfuse
		for _, en := range o.Enums() {
			if en.Concept == id {
				c.Enums = append(c.Enums, en.ID)
				if c.Values == nil {
					c.Values = en.Values
				}
			}
		}
		for _, m := range o.Metrics() {
			if m.Concept == id {
				c.Metrics = append(c.Metrics, m.ID)
			}
		}
		c.Mappings = o.fieldsFor(id)
		for _, m := range o.Mappings() {
			if m.Concept == id {
				c.Endpoints = append(c.Endpoints, CardEndpoint{ID: m.ID, Kind: m.Kind, Endpoint: m.Endpoint, APIVersion: m.APIVersion,
					Scope: m.Scope, Group: m.Group, Command: m.Command, Access: m.CLIAccess()})
			}
		}
		c.Relationships = o.relsOf(id)
	case *Metric:
		f := e.Formula
		c.Concept, c.Definition, c.Formula = e.Concept, e.Definition, &f
		c.Excludes, c.Unit, c.Grain, c.Rounding, c.Empty = e.Excludes, e.Unit, e.Grain, e.Rounding, e.Empty
		c.Pitfalls, c.CLI = e.Pitfalls, e.CLI
		for _, r := range e.APIFields {
			if m, fl := o.Field(r.Mapping, r.Path); fl != nil {
				c.Mappings = append(c.Mappings, o.cardMapping(m, fl))
			}
		}
		c.Mappings = dedupe(append(c.Mappings, o.fieldsFor(id)...))
	case *Enum:
		c.Concept, c.Values = e.Concept, e.Values
		if d := o.Element(e.Concept); d != nil {
			c.Definition = d.(*Concept).Definition
		}
	case *Mapping:
		c.Concept = e.Concept
		c.Endpoints = []CardEndpoint{{ID: e.ID, Kind: e.Kind, Endpoint: e.Endpoint, APIVersion: e.APIVersion,
			Scope: e.Scope, Group: e.Group, Command: e.Command, Access: e.CLIAccess()}}
		for i := range e.Fields {
			c.Mappings = append(c.Mappings, o.cardMapping(e, &e.Fields[i]))
		}
	case *Relationship:
		c.From, c.To, c.Cardinality, c.Traverse = e.From, e.To, e.Cardinality, e.Traverse
		for _, v := range e.Via {
			if m, f := o.Field(v.Mapping, v.Path); f != nil {
				c.Mappings = append(c.Mappings, o.cardMapping(m, f))
			}
		}
	}
	return c, true
}

func dedupe(ms []CardMapping) []CardMapping {
	seen := map[string]bool{}
	out := ms[:0]
	for _, m := range ms {
		k := m.Endpoint + "|" + m.Path
		if !seen[k] {
			seen[k] = true
			out = append(out, m)
		}
	}
	return out
}

// FieldCard explains a JSON key that no term owns.
func (o *Ontology) FieldCard(key string) (Card, bool) {
	c := Card{Kind: "field", ID: key}
	q := norm(key)
	for _, m := range o.Mappings() {
		for i := range m.Fields {
			if norm(m.Fields[i].Key()) == q {
				c.Mappings = append(c.Mappings, o.cardMapping(m, &m.Fields[i]))
			}
		}
	}
	return c, len(c.Mappings) > 0
}

// EnumValue explains one coded value, e.g. ("status", "2"). It returns the
// enum id and value, and the ids of other enums that also have this code.
func (o *Ontology) EnumValue(term, code string) (*Enum, *EnumValue, []string) {
	var enums []*Enum
	add := func(e *Enum) {
		for _, x := range enums {
			if x == e {
				return
			}
		}
		enums = append(enums, e)
	}
	for _, m := range o.Lookup(term) {
		switch m.Kind {
		case KindEnum:
			add(o.Element(m.ID).(*Enum))
		case KindConcept:
			for _, e := range o.Enums() {
				if e.Concept == m.ID {
					add(e)
				}
			}
		}
	}
	q := norm(term)
	for _, e := range o.Enums() {
		for _, k := range e.JSONKeys {
			if norm(k) == q {
				add(e)
			}
		}
	}
	var found *Enum
	var val *EnumValue
	var also []string
	for _, e := range enums {
		for i := range e.Values {
			v := &e.Values[i]
			if strings.EqualFold(v.Code, code) || (v.Name != "" && norm(v.Name) == norm(code)) {
				if found == nil {
					found, val = e, v
				} else {
					also = append(also, e.ID)
				}
				break
			}
		}
	}
	return found, val, also
}
