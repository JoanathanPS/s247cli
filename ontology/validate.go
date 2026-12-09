package ontology

import (
	"fmt"
	"strings"
)

// Validate checks the model's integrity: required fields, valid flags,
// kinds and cardinalities, and that every reference (concept, term,
// lineage source, mapping field) resolves. It does not read fixtures.
func (o *Ontology) Validate() []error {
	var errs []error
	bad := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	for _, s := range o.Sources {
		if s.Ref == "" || !contains(SourceKinds, s.Kind) {
			bad("source %s: needs ref and a kind from %v", s.ID, SourceKinds)
		}
	}
	checkFlags := func(where string, flags []string) {
		for _, f := range flags {
			if !contains(KnownFlags, f) {
				bad("%s: unknown flag %q", where, f)
			}
		}
	}
	isConcept := func(id string) bool { return o.Kind(id) == KindConcept }
	isTerm := func(id string) bool {
		k := o.Kind(id)
		return k == KindConcept || k == KindMetric || k == KindEnum
	}
	checkRef := func(where string, r FieldRef) {
		if _, f := o.Field(r.Mapping, r.Path); f == nil {
			bad("%s: no field %q in mapping %q", where, r.Path, r.Mapping)
		}
	}

	o.Each(func(kind string, b *Base, el any) {
		where := kind + " " + b.ID
		if len(b.Lineage) == 0 {
			bad("%s: no lineage", where)
		}
		for _, l := range b.Lineage {
			if o.Source(l) == nil {
				bad("%s: unknown lineage source %q", where, l)
			}
		}
		switch b.Certification.Status {
		case CertDraft, CertReviewed, CertCertified:
		default:
			bad("%s: certification status %q", where, b.Certification.Status)
		}
		if b.Certification.Status != CertDraft && (b.Certification.By == "" || b.Certification.Date == "") {
			bad("%s: a %s element needs certification.by and .date", where, b.Certification.Status)
		}
		checkFlags(where, b.Flags)

		switch e := el.(type) {
		case *Concept:
			if e.Name == "" || e.Definition == "" {
				bad("%s: needs name and definition", where)
			}
			for _, c := range e.NotToConfuse {
				if !isTerm(c.Term) {
					bad("%s: not_to_confuse term %q unknown", where, c.Term)
				}
			}
			if contains(e.Flags, FlagUIOnly) && !o.hasSourceKind(e.Lineage, "ui") {
				bad("%s: ui_only needs a ui source in lineage", where)
			}
		case *Enum:
			if !isConcept(e.Concept) {
				bad("%s: concept %q unknown", where, e.Concept)
			}
			if len(e.Values) == 0 {
				bad("%s: no values", where)
			}
			seen := map[string]bool{}
			for _, v := range e.Values {
				if v.Code == "" || seen[v.Code] {
					bad("%s: empty or duplicate code %q", where, v.Code)
				}
				seen[v.Code] = true
				checkFlags(where+" value "+v.Code, v.Flags)
			}
		case *Mapping:
			if !isConcept(e.Concept) {
				bad("%s: concept %q unknown", where, e.Concept)
			}
			if !strings.HasPrefix(e.Endpoint, "GET /") {
				bad("%s: endpoint %q is not a GET", where, e.Endpoint)
			}
			if e.APIVersion == "" || e.Scope == "" || e.Command == "" {
				bad("%s: needs api_version, scope and command", where)
			}
			switch {
			case strings.HasPrefix(e.Fixture, "recorded/"):
			case strings.HasPrefix(e.Fixture, "docs/") || e.Fixture == "none":
				if !contains(e.Flags, FlagNotRecorded) {
					bad("%s: fixture %q needs flag not_recorded", where, e.Fixture)
				}
			default:
				bad("%s: fixture must be recorded/..., docs/... or none", where)
			}
			paths := map[string]bool{}
			for _, f := range e.Fields {
				fw := where + " field " + f.Path
				if paths[f.Path] {
					bad("%s: duplicate path", fw)
				}
				paths[f.Path] = true
				if f.Type == "" {
					bad("%s: no type", fw)
				}
				if f.Term != "" && !isTerm(f.Term) {
					bad("%s: term %q unknown", fw, f.Term)
				}
				if f.Fixture != "" && (!strings.HasPrefix(f.Fixture, "docs/") || !contains(f.Flags, FlagNotRecorded)) {
					bad("%s: a field fixture must be docs/... with flag not_recorded", fw)
				}
				checkFlags(fw, f.Flags)
			}
		case *Relationship:
			if !isConcept(e.From) || !isConcept(e.To) {
				bad("%s: from/to must be concepts (%q, %q)", where, e.From, e.To)
			}
			if !contains(Cardinalities, e.Cardinality) {
				bad("%s: cardinality %q", where, e.Cardinality)
			}
			if len(e.Via) == 0 && e.Traverse == "" {
				bad("%s: needs via or traverse", where)
			}
			for _, v := range e.Via {
				checkRef(where, v)
			}
			if j := e.Join; j != nil {
				checkRef(where+" join", FieldRef{j.From, j.FromField})
				checkRef(where+" join", FieldRef{j.To, j.ToField})
			}
		case *Metric:
			if !isConcept(e.Concept) {
				bad("%s: concept %q unknown", where, e.Concept)
			}
			if e.Definition == "" || e.Formula.Expression == "" || e.Unit == "" || e.Grain == "" {
				bad("%s: needs definition, formula.expression, unit and grain", where)
			}
			keys := map[string]bool{}
			for _, r := range e.APIFields {
				checkRef(where, r)
				if _, f := o.Field(r.Mapping, r.Path); f != nil {
					keys[f.Key()] = true
				}
			}
			for _, k := range append(append([]string{}, e.Formula.Numerator...), e.Formula.Denominator...) {
				if !keys[k] {
					bad("%s: formula key %q is not among api_fields", where, k)
				}
			}
			if len(e.CLI) == 0 {
				bad("%s: no cli field", where)
			}
		}
	})
	return errs
}

func (o *Ontology) hasSourceKind(ids []string, kind string) bool {
	for _, id := range ids {
		if s := o.Source(id); s != nil && s.Kind == kind {
			return true
		}
	}
	return false
}
