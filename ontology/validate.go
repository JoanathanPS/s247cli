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
			o.checkMappingKind(e, bad)
			if e.APIVersion == "" || e.Scope == "" {
				bad("%s: needs api_version and scope", where)
			}
			o.checkMappingAccess(e, bad)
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
	if o.Coverage != nil {
		o.validateCoverage(bad)
	}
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

// checkMappingAccess checks the command or access of a mapping and its API
// reference group. A mapping has a command, or an access saying how else it
// is reached: a read is "api" or "refused", a write without a command is
// "none". Group 0 is only for an endpoint flagged undocumented.
func (o *Ontology) checkMappingAccess(e *Mapping, bad func(string, ...any)) {
	where := "mapping " + e.ID
	switch {
	case e.Command != "" && e.Access != "":
		bad("%s: has a command, so no access (got %q)", where, e.Access)
	case e.Command == "" && !contains(Accesses, e.Access):
		bad("%s: needs a command, or access api, refused or none", where)
	case e.Command == "" && e.Kind == MappingRead && e.Access == AccessNone:
		bad("%s: a read without a command is access api or refused", where)
	case e.Command == "" && e.Kind == MappingWrite && e.Access != AccessNone:
		bad("%s: a write without a command is access none (s247cli api only reads)", where)
	}
	if e.Group == 0 {
		if !contains(e.Flags, FlagUndocumented) {
			bad("%s: needs group (its API reference group), or flag undocumented", where)
		}
	} else if len(o.Coverage) > 0 && o.Group(e.Group) == nil {
		bad("%s: group %d is not in coverage.yaml", where, e.Group)
	}
}

// validateCoverage checks coverage.yaml: every API reference group once, in
// order, with a known status, its concepts and lineage, and at least one
// mapping unless it is skipped and has no endpoints.
func (o *Ontology) validateCoverage(bad func(string, ...any)) {
	if len(o.Coverage) != CoverageGroups {
		bad("coverage: %d groups, want %d", len(o.Coverage), CoverageGroups)
	}
	reads, writes, cmds, refusedReads := map[int]int{}, map[int]int{}, map[int]int{}, map[int]int{}
	for _, m := range o.Mappings() {
		if m.Kind == MappingRead {
			reads[m.Group]++
		} else {
			writes[m.Group]++
		}
		switch m.CLIAccess() {
		case AccessCommand:
			cmds[m.Group]++
		case AccessRefused:
			refusedReads[m.Group]++
		}
	}
	for i, g := range o.Coverage {
		where := fmt.Sprintf("coverage group %d", g.Number)
		if g.Number != i+1 {
			bad("%s: out of order, want number %d", where, i+1)
		}
		if g.Name == "" || g.Detail == "" {
			bad("%s: needs name and detail", where)
		}
		if !contains(CoverageStatuses, g.Status) {
			bad("%s: status %q, want one of %v", where, g.Status, CoverageStatuses)
		}
		if (g.Status == CoverageCommand) != (len(g.Commands) > 0) {
			bad("%s: commands are listed exactly when the status is command", where)
		}
		if len(g.Concepts) == 0 {
			bad("%s: no concepts", where)
		}
		for _, c := range g.Concepts {
			if o.Kind(c) != KindConcept {
				bad("%s: concept %q unknown", where, c)
			}
		}
		if len(g.Lineage) == 0 {
			bad("%s: no lineage", where)
		}
		for _, l := range g.Lineage {
			if o.Source(l) == nil {
				bad("%s: unknown lineage source %q", where, l)
			}
		}
		switch g.Status {
		case CoverageCommand:
			if cmds[g.Number] == 0 && g.Number != 2 { // Getting Started: auth commands call Zoho, not Site24x7
				bad("%s: status command but no mapping with a command", where)
			}
		case CoverageAPIOnly:
			if reads[g.Number] == 0 {
				bad("%s: status api_only but no read mapping", where)
			}
		case CoverageRefused:
			if refusedReads[g.Number] == 0 {
				bad("%s: status refused but no refused read mapping", where)
			}
		case CoverageSkipped:
			if reads[g.Number] > 0 {
				bad("%s: status skipped but it has read mappings", where)
			}
		}
	}
}

// writeMethods are the HTTP methods a write mapping may use.
var writeMethods = []string{"POST", "PUT", "PATCH", "DELETE"}

// checkMappingKind keeps reads and writes apart. A read is a GET with a
// ".Read" scope and a "map." id. A write uses another method and a scope that
// is not ".Read", has a "write." id, and states its effect, dry-run output,
// reversibility and the --yes confirmation.
func (o *Ontology) checkMappingKind(e *Mapping, bad func(string, ...any)) {
	where := "mapping " + e.ID
	method, _, _ := strings.Cut(e.Endpoint, " ")
	readScope := strings.HasSuffix(e.Scope, ".Read")
	switch e.Kind {
	case MappingRead:
		if method != "GET" || !strings.HasPrefix(e.Endpoint, "GET /") {
			bad("%s: a read endpoint must be GET /..., got %q", where, e.Endpoint)
		}
		if !readScope {
			bad("%s: a read needs a .Read scope, got %q", where, e.Scope)
		}
		if !strings.HasPrefix(e.ID, ReadIDPrefix) {
			bad("%s: a read id starts with %q", where, ReadIDPrefix)
		}
		if e.Write != nil {
			bad("%s: a read has no write block", where)
		}
	case MappingWrite:
		if !contains(writeMethods, method) || !strings.HasPrefix(e.Endpoint, method+" /") {
			bad("%s: a write endpoint must be POST, PUT, PATCH or DELETE /..., got %q", where, e.Endpoint)
		}
		if readScope {
			bad("%s: a write needs its own write scope, not %q", where, e.Scope)
		}
		if !strings.HasPrefix(e.ID, WriteIDPrefix) {
			bad("%s: a write id starts with %q", where, WriteIDPrefix)
		}
		w := e.Write
		if w == nil {
			bad("%s: a write needs a write block (effect, dry_run, confirm, reversible)", where)
			return
		}
		if !contains(Reversibilities, w.Reversible) {
			bad("%s: write reversible must be yes, no or partly, got %q", where, w.Reversible)
		}
		if e.Command == "" {
			// Not implemented: there is no command to dry-run or confirm.
			if w.Effect == "" {
				bad("%s: write needs effect", where)
			}
			if w.DryRun != "" || w.Confirm != "" {
				bad("%s: a write with no command has no dry_run or confirm", where)
			}
			return
		}
		if w.Effect == "" || w.DryRun == "" {
			bad("%s: write needs effect and dry_run", where)
		}
		if w.Confirm != ConfirmFlag {
			bad("%s: write confirm must be %q, got %q", where, ConfirmFlag, w.Confirm)
		}
	default:
		bad("%s: kind must be read or write, got %q", where, e.Kind)
	}
}
