// Package ontology holds the Site24x7 ontology that ships with s247cli: what
// each term means (concepts), where it lives in the API and the CLI output
// (mappings and enums), how terms connect (relationships), how numbers are
// computed (metrics), where each fact comes from (lineage) and whether a
// person has checked it (certification). The model follows NVIDIA
// auto-ontology's six elements; see README.md for the format.
package ontology

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

//go:embed *.yaml
var files embed.FS

// Version is the ontology format version.
const Version = "0.1.0"

// Kinds of element.
const (
	KindConcept      = "concept"
	KindEnum         = "enum"
	KindMapping      = "mapping"
	KindRelationship = "relationship"
	KindMetric       = "metric"
)

// Flags an element or field may carry.
const (
	FlagUndocumented = "undocumented" // not in the official docs
	FlagUIOnly       = "ui_only"      // only seen in the web UI
	FlagInferred     = "inferred"     // derived from data or code, not stated by Site24x7
	FlagDocsVsLive   = "docs_vs_live" // the docs and the live API disagree
	FlagNotRecorded  = "not_recorded" // no recorded fixture shows it
)

// KnownFlags lists every valid flag.
var KnownFlags = []string{FlagUndocumented, FlagUIOnly, FlagInferred, FlagDocsVsLive, FlagNotRecorded}

// Certification statuses.
const (
	CertDraft     = "draft"
	CertReviewed  = "reviewed"
	CertCertified = "certified"
)

// Certification records whether a person has checked an element.
type Certification struct {
	Status string `yaml:"status" json:"status"`
	By     string `yaml:"by,omitempty" json:"by,omitempty"`
	Date   string `yaml:"date,omitempty" json:"date,omitempty"`
	Note   string `yaml:"note,omitempty" json:"note,omitempty"`
}

// Base holds what every element has.
type Base struct {
	ID            string        `yaml:"id" json:"id"`
	Name          string        `yaml:"name,omitempty" json:"name,omitempty"`
	Notes         []string      `yaml:"notes,omitempty" json:"notes,omitempty"`
	Flags         []string      `yaml:"flags,omitempty" json:"flags,omitempty"`
	Lineage       []string      `yaml:"lineage" json:"lineage"`
	Certification Certification `yaml:"certification" json:"certification"`
}

// Confusion names a term that is often mixed up with this one.
type Confusion struct {
	Term       string `yaml:"term" json:"term"`
	Difference string `yaml:"difference" json:"difference"`
}

// Concept is a business term.
type Concept struct {
	Base         `yaml:",inline"`
	Definition   string      `yaml:"definition" json:"definition"`
	Synonyms     []string    `yaml:"synonyms,omitempty" json:"synonyms,omitempty"`
	NotToConfuse []Confusion `yaml:"not_to_confuse,omitempty" json:"not_to_confuse,omitempty"`
	UI           string      `yaml:"ui,omitempty" json:"ui,omitempty"`
}

// EnumValue is one coded value.
type EnumValue struct {
	Code    string   `yaml:"code" json:"code"`
	Name    string   `yaml:"name,omitempty" json:"name,omitempty"`
	Label   string   `yaml:"label,omitempty" json:"label,omitempty"`
	Meaning string   `yaml:"meaning,omitempty" json:"meaning,omitempty"`
	Flags   []string `yaml:"flags,omitempty" json:"flags,omitempty"`
}

// Enum is a set of coded values, e.g. the monitor status constants.
type Enum struct {
	Base     `yaml:",inline"`
	Concept  string      `yaml:"concept" json:"concept"`
	JSONKeys []string    `yaml:"json_keys,omitempty" json:"json_keys,omitempty"`
	CLIFlag  string      `yaml:"cli_flag,omitempty" json:"cli_flag,omitempty"`
	Values   []EnumValue `yaml:"values" json:"values"`
}

// Field maps one JSON path of an API response to a term and a CLI field.
// Paths are dot-separated from the response root; "[]" means every array
// element (or the object itself) and "*" means every key of an object.
type Field struct {
	Path    string   `yaml:"path" json:"path"`
	Term    string   `yaml:"term,omitempty" json:"term,omitempty"`
	Type    string   `yaml:"type" json:"type"` // Apache Ossie DataType
	CLI     string   `yaml:"cli,omitempty" json:"cli_field,omitempty"`
	Meaning string   `yaml:"meaning,omitempty" json:"meaning,omitempty"`
	Fixture string   `yaml:"fixture,omitempty" json:"fixture,omitempty"`
	Flags   []string `yaml:"flags,omitempty" json:"flags,omitempty"`
}

// Key returns the last path segment that names a key.
func (f Field) Key() string {
	parts := strings.Split(strings.ReplaceAll(f.Path, "[]", ""), ".")
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] != "" && parts[i] != "*" {
			return parts[i]
		}
	}
	return f.Path
}

// Mapping kinds. A read mapping is a GET whose response fields map to terms.
// A write mapping changes Site24x7 through a write command (dry run by default),
// and must carry a Write spec (dry-run, --yes, its own write scope).
const (
	MappingRead  = "read"
	MappingWrite = "write"
)

// ID prefixes keep the two kinds apart wherever an id is quoted.
const (
	ReadIDPrefix  = "map."
	WriteIDPrefix = "write."
)

// WriteSpec is what a write mapping must state before a command may use it.
type WriteSpec struct {
	// Effect says what changes in Site24x7, in one sentence.
	Effect string `yaml:"effect" json:"effect"`
	// DryRun says what --dry-run prints instead of sending the request.
	DryRun string `yaml:"dry_run" json:"dry_run"`
	// Confirm is the flag that must be passed to send it: always "--yes".
	Confirm string `yaml:"confirm" json:"confirm"`
	// Reversible is yes, no or partly; Undo says how, when it can be undone.
	Reversible string `yaml:"reversible" json:"reversible"`
	Undo       string `yaml:"undo,omitempty" json:"undo,omitempty"`
}

// ConfirmFlag is the only accepted WriteSpec.Confirm.
const ConfirmFlag = "--yes"

// Reversibilities a write may have.
var Reversibilities = []string{"yes", "no", "partly"}

// Ways s247cli can reach a mapping's endpoint. A mapping with a command is
// AccessCommand; one without names how else it can (or cannot) be reached.
const (
	AccessCommand = "command" // an s247cli command calls it
	AccessAPI     = "api"     // no command; "s247cli api <path>" reads it
	AccessRefused = "refused" // no command; "s247cli api" refuses it (secret or side effect)
	AccessNone    = "none"    // no command and no way: a write s247cli does not implement
)

// Accesses lists the values Mapping.Access may take when there is no command.
var Accesses = []string{AccessAPI, AccessRefused, AccessNone}

// Mapping ties a concept to an endpoint, its response fields and the CLI
// command that calls it.
type Mapping struct {
	Base       `yaml:",inline"`
	Kind       string     `yaml:"kind" json:"kind"` // read or write
	Write      *WriteSpec `yaml:"write,omitempty" json:"write,omitempty"`
	Concept    string     `yaml:"concept" json:"concept"`
	Endpoint   string     `yaml:"endpoint" json:"endpoint"`
	APIVersion string     `yaml:"api_version" json:"api_version"`
	Scope      string     `yaml:"scope" json:"scope"`
	// Group is the number (1-86) of the API reference group the endpoint is
	// documented in, as in coverage.yaml; 0 for an undocumented endpoint.
	Group int `yaml:"group,omitempty" json:"group,omitempty"`
	// Command is the s247cli command that calls the endpoint. When there is
	// none, Access says how else it can be reached (api, refused or none).
	Command string  `yaml:"command,omitempty" json:"command,omitempty"`
	Access  string  `yaml:"access,omitempty" json:"access,omitempty"`
	Fixture string  `yaml:"fixture" json:"fixture"` // relative to testdata/fixtures, or "none"
	Fields  []Field `yaml:"fields" json:"fields"`
}

// CLIAccess is AccessCommand when a command calls the endpoint, else Access.
func (m *Mapping) CLIAccess() string {
	if m.Command != "" {
		return AccessCommand
	}
	return m.Access
}

// CLIText says in a few words how s247cli reaches the endpoint: the command,
// "s247cli api <path>", or why it cannot.
func (m *Mapping) CLIText() string {
	switch m.CLIAccess() {
	case AccessCommand:
		return "s247cli " + m.Command
	case AccessAPI:
		_, p, _ := strings.Cut(m.Endpoint, " ")
		p, _, _ = strings.Cut(p, "?")
		return "s247cli api " + strings.TrimPrefix(p, "/")
	case AccessRefused:
		return "refused by s247cli api (secret or side effect)"
	case AccessNone:
		return "not implemented (s247cli does not send this write)"
	}
	return ""
}

// FieldRef points at one field of one mapping.
type FieldRef struct {
	Mapping string `yaml:"mapping" json:"mapping"`
	Path    string `yaml:"path" json:"path"`
}

// Join is an equality join between two mapping fields (exported to Ossie).
type Join struct {
	From      string `yaml:"from" json:"from"`
	FromField string `yaml:"from_field" json:"from_field"`
	To        string `yaml:"to" json:"to"`
	ToField   string `yaml:"to_field" json:"to_field"`
}

// Relationship connects two concepts.
type Relationship struct {
	Base        `yaml:",inline"`
	From        string     `yaml:"from" json:"from"`
	To          string     `yaml:"to" json:"to"`
	Cardinality string     `yaml:"cardinality" json:"cardinality"`
	Via         []FieldRef `yaml:"via,omitempty" json:"via,omitempty"`
	Traverse    string     `yaml:"traverse,omitempty" json:"traverse,omitempty"`
	Join        *Join      `yaml:"join,omitempty" json:"join,omitempty"`
}

// Cardinalities a relationship may have.
var Cardinalities = []string{"one_to_one", "one_to_many", "many_to_one", "many_to_many"}

// Formula says how a metric is computed from response fields. Numerator and
// Denominator name JSON keys; Expression is the readable form.
type Formula struct {
	Numerator   []string `yaml:"numerator,omitempty" json:"numerator,omitempty"`
	Denominator []string `yaml:"denominator,omitempty" json:"denominator,omitempty"`
	Scale       float64  `yaml:"scale,omitempty" json:"scale,omitempty"`
	Expression  string   `yaml:"expression" json:"expression"`
}

// CLIRef names a field of a command's output, e.g. summary.availability_pct.
type CLIRef struct {
	Command string `yaml:"command" json:"command"`
	Field   string `yaml:"field" json:"field"`
}

// Metric is a reusable measure with an exact definition.
type Metric struct {
	Base       `yaml:",inline"`
	Concept    string     `yaml:"concept" json:"concept"`
	Definition string     `yaml:"definition" json:"definition"`
	Formula    Formula    `yaml:"formula" json:"formula"`
	Excludes   string     `yaml:"excludes,omitempty" json:"excludes,omitempty"`
	Unit       string     `yaml:"unit" json:"unit"`
	Grain      string     `yaml:"grain" json:"grain"`
	Rounding   string     `yaml:"rounding,omitempty" json:"rounding,omitempty"`
	Empty      string     `yaml:"empty,omitempty" json:"empty,omitempty"`
	Pitfalls   []string   `yaml:"pitfalls,omitempty" json:"pitfalls,omitempty"`
	CLI        []CLIRef   `yaml:"cli,omitempty" json:"cli,omitempty"`
	APIFields  []FieldRef `yaml:"api_fields,omitempty" json:"api_fields,omitempty"`
}

// Source is one lineage entry.
type Source struct {
	ID        string `yaml:"id" json:"id"`
	Kind      string `yaml:"kind" json:"kind"`
	Ref       string `yaml:"ref" json:"ref"`
	Section   string `yaml:"section,omitempty" json:"section,omitempty"`
	Checked   string `yaml:"checked,omitempty" json:"checked,omitempty"`
	CrawlFile string `yaml:"crawl_file,omitempty" json:"crawl_file,omitempty"`
	Note      string `yaml:"note,omitempty" json:"note,omitempty"`
}

// SourceKinds lists the valid lineage kinds.
var SourceKinds = []string{"api_doc", "help_doc", "kb", "ui", "recorded_fixture", "docs_fixture", "repo_doc", "code", "live"}

// Coverage statuses of an API reference group (see docs/coverage.md).
const (
	CoverageCommand = "command"  // s247cli has a command for it
	CoverageAPIOnly = "api_only" // no command; s247cli api reads it
	CoverageRefused = "refused"  // s247cli api refuses its GETs
	CoverageSkipped = "skipped"  // no GET endpoint, or only a request-body reference
)

// CoverageStatuses lists the valid statuses, in display order.
var CoverageStatuses = []string{CoverageCommand, CoverageAPIOnly, CoverageRefused, CoverageSkipped}

// CoverageGroups is the number of groups in the Site24x7 API reference.
const CoverageGroups = 86

// CoverageGroup is one group of the Site24x7 API reference and how s247cli
// covers it. coverage.yaml holds all of them; docs/coverage.md and the
// catalogs are generated from it.
type CoverageGroup struct {
	Number   int      `yaml:"number" json:"number"`
	Name     string   `yaml:"name" json:"name"`
	Status   string   `yaml:"status" json:"status"`
	Commands []string `yaml:"commands,omitempty" json:"commands,omitempty"`
	// Detail is the "Command(s) or reason" text of docs/coverage.md (markdown).
	Detail   string   `yaml:"detail" json:"detail"`
	Concepts []string `yaml:"concepts" json:"concepts"`
	// NotLive is true when the commands were built from docs samples only.
	NotLive bool     `yaml:"not_live,omitempty" json:"not_live,omitempty"`
	Lineage []string `yaml:"lineage" json:"lineage"`
}

// StatusLabel is the status as docs/coverage.md writes it.
func (g CoverageGroup) StatusLabel() string { return strings.ReplaceAll(g.Status, "_", " ") }

// Domain is one YAML file.
type Domain struct {
	Domain        string         `yaml:"domain"`
	Description   string         `yaml:"description"`
	Concepts      []Concept      `yaml:"concepts"`
	Enums         []Enum         `yaml:"enums"`
	Mappings      []Mapping      `yaml:"mappings"`
	Relationships []Relationship `yaml:"relationships"`
	Metrics       []Metric       `yaml:"metrics"`
}

// Ontology is the whole model.
type Ontology struct {
	Domains  []Domain
	Sources  []Source
	Coverage []CoverageGroup

	ids     map[string]string // id -> kind
	byID    map[string]any    // id -> *Concept, *Enum, ...
	sources map[string]*Source
}

var (
	loadOnce sync.Once
	loaded   *Ontology
	loadErr  error
)

// Load parses the embedded ontology once. Unknown YAML keys are errors.
func Load() (*Ontology, error) {
	loadOnce.Do(func() { loaded, loadErr = parse(files) })
	return loaded, loadErr
}

func strictUnmarshal(data []byte, v any) error {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	return dec.Decode(v)
}

func parse(fsys fs.FS) (*Ontology, error) {
	names, err := fs.Glob(fsys, "*.yaml")
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	o := &Ontology{}
	for _, n := range names {
		data, err := fs.ReadFile(fsys, n)
		if err != nil {
			return nil, err
		}
		if n == "sources.yaml" {
			var s struct {
				Sources []Source `yaml:"sources"`
			}
			if err := strictUnmarshal(data, &s); err != nil {
				return nil, fmt.Errorf("%s: %w", n, err)
			}
			o.Sources = s.Sources
			continue
		}
		if n == "coverage.yaml" {
			var c struct {
				Groups []CoverageGroup `yaml:"groups"`
			}
			if err := strictUnmarshal(data, &c); err != nil {
				return nil, fmt.Errorf("%s: %w", n, err)
			}
			o.Coverage = c.Groups
			continue
		}
		var d Domain
		if err := strictUnmarshal(data, &d); err != nil {
			return nil, fmt.Errorf("%s: %w", n, err)
		}
		o.Domains = append(o.Domains, d)
	}
	if err := o.index(); err != nil {
		return nil, err
	}
	return o, nil
}

func (o *Ontology) index() error {
	o.ids = map[string]string{}
	o.byID = map[string]any{}
	o.sources = map[string]*Source{}
	add := func(id, kind string, el any) error {
		if id == "" {
			return fmt.Errorf("a %s has no id", kind)
		}
		if k, dup := o.ids[id]; dup {
			return fmt.Errorf("duplicate id %q (%s and %s)", id, k, kind)
		}
		o.ids[id] = kind
		o.byID[id] = el
		return nil
	}
	for i := range o.Sources {
		s := &o.Sources[i]
		if _, dup := o.sources[s.ID]; dup {
			return fmt.Errorf("duplicate source %q", s.ID)
		}
		o.sources[s.ID] = s
	}
	for di := range o.Domains {
		d := &o.Domains[di]
		for i := range d.Concepts {
			if err := add(d.Concepts[i].ID, KindConcept, &d.Concepts[i]); err != nil {
				return err
			}
		}
		for i := range d.Enums {
			if err := add(d.Enums[i].ID, KindEnum, &d.Enums[i]); err != nil {
				return err
			}
		}
		for i := range d.Mappings {
			if err := add(d.Mappings[i].ID, KindMapping, &d.Mappings[i]); err != nil {
				return err
			}
		}
		for i := range d.Relationships {
			if err := add(d.Relationships[i].ID, KindRelationship, &d.Relationships[i]); err != nil {
				return err
			}
		}
		for i := range d.Metrics {
			if err := add(d.Metrics[i].ID, KindMetric, &d.Metrics[i]); err != nil {
				return err
			}
		}
	}
	return nil
}

// Group returns the coverage entry for an API reference group, or nil.
func (o *Ontology) Group(n int) *CoverageGroup {
	for i := range o.Coverage {
		if o.Coverage[i].Number == n {
			return &o.Coverage[i]
		}
	}
	return nil
}

// Kind returns the kind of the element with this id, or "".
func (o *Ontology) Kind(id string) string { return o.ids[id] }

// Element returns the element with this id (*Concept, *Enum, *Mapping,
// *Relationship or *Metric), or nil.
func (o *Ontology) Element(id string) any { return o.byID[id] }

// Source returns a lineage source, or nil.
func (o *Ontology) Source(id string) *Source { return o.sources[id] }

// Concepts returns every concept, in file order.
func (o *Ontology) Concepts() []*Concept {
	var out []*Concept
	for di := range o.Domains {
		for i := range o.Domains[di].Concepts {
			out = append(out, &o.Domains[di].Concepts[i])
		}
	}
	return out
}

// Enums returns every enum.
func (o *Ontology) Enums() []*Enum {
	var out []*Enum
	for di := range o.Domains {
		for i := range o.Domains[di].Enums {
			out = append(out, &o.Domains[di].Enums[i])
		}
	}
	return out
}

// Mappings returns every mapping.
func (o *Ontology) Mappings() []*Mapping {
	var out []*Mapping
	for di := range o.Domains {
		for i := range o.Domains[di].Mappings {
			out = append(out, &o.Domains[di].Mappings[i])
		}
	}
	return out
}

// Relationships returns every relationship.
func (o *Ontology) Relationships() []*Relationship {
	var out []*Relationship
	for di := range o.Domains {
		for i := range o.Domains[di].Relationships {
			out = append(out, &o.Domains[di].Relationships[i])
		}
	}
	return out
}

// Metrics returns every metric.
func (o *Ontology) Metrics() []*Metric {
	var out []*Metric
	for di := range o.Domains {
		for i := range o.Domains[di].Metrics {
			out = append(out, &o.Domains[di].Metrics[i])
		}
	}
	return out
}

// Field finds a mapping's field by path.
func (o *Ontology) Field(mapping, path string) (*Mapping, *Field) {
	m, _ := o.byID[mapping].(*Mapping)
	if m == nil {
		return nil, nil
	}
	for i := range m.Fields {
		if m.Fields[i].Path == path {
			return m, &m.Fields[i]
		}
	}
	return m, nil
}

// base returns the shared part of any element.
func base(el any) *Base {
	switch e := el.(type) {
	case *Concept:
		return &e.Base
	case *Enum:
		return &e.Base
	case *Mapping:
		return &e.Base
	case *Relationship:
		return &e.Base
	case *Metric:
		return &e.Base
	}
	return nil
}

// Each calls fn for every element with its kind.
func (o *Ontology) Each(fn func(kind string, b *Base, el any)) {
	for _, c := range o.Concepts() {
		fn(KindConcept, &c.Base, c)
	}
	for _, e := range o.Enums() {
		fn(KindEnum, &e.Base, e)
	}
	for _, m := range o.Mappings() {
		fn(KindMapping, &m.Base, m)
	}
	for _, r := range o.Relationships() {
		fn(KindRelationship, &r.Base, r)
	}
	for _, m := range o.Metrics() {
		fn(KindMetric, &m.Base, m)
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
