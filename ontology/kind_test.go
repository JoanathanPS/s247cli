package ontology

import (
	"strings"
	"testing"
	"testing/fstest"
)

// tinyOntology is one source, one concept and one mapping given as YAML.
func tinyOntology(t *testing.T, mapping string) []error {
	t.Helper()
	fsys := fstest.MapFS{
		"sources.yaml": {Data: []byte("sources:\n  - {id: src, kind: api_doc, ref: \"https://www.site24x7.com/help/api/\"}\n")},
		"x.yaml": {Data: []byte(`domain: x
description: test
concepts:
  - id: monitor
    name: Monitor
    definition: A monitor.
    lineage: [src]
    certification: {status: draft}
mappings:
` + mapping)},
	}
	o, err := parse(fsys)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return o.Validate()
}

const readMapping = `  - id: map.monitors_list
    kind: read
    concept: monitor
    endpoint: GET /monitors
    api_version: "2.0"
    scope: Site24x7.Admin.Read
    group: 4
    command: monitors list
    fixture: none
    flags: [not_recorded]
    fields: []
    lineage: [src]
    certification: {status: draft}
`

const writeMapping = `  - id: write.monitor_suspend
    kind: write
    write:
      effect: Suspends one monitor; it stops polling and alerting.
      dry_run: Prints the PUT request and the monitor it would suspend, sends nothing.
      confirm: "--yes"
      reversible: "yes"
      undo: PUT /monitors/activate/{id}
    concept: monitor
    endpoint: PUT /monitors/suspend/{id}
    api_version: "2.0"
    scope: Site24x7.Operations.Update
    group: 4
    command: monitors suspend
    fixture: none
    flags: [not_recorded]
    fields: []
    lineage: [src]
    certification: {status: draft}
`

func TestMappingKinds(t *testing.T) {
	for _, m := range []string{readMapping, writeMapping} {
		if errs := tinyOntology(t, m); len(errs) != 0 {
			t.Errorf("valid mapping rejected: %v\n%s", errs, m)
		}
	}
	for name, tc := range map[string]struct{ from, to, want string }{
		"read POST":          {"endpoint: GET /monitors", "endpoint: POST /monitors", "read endpoint must be GET"},
		"read write scope":   {"Site24x7.Admin.Read", "Site24x7.Admin.Create", "read needs a .Read scope"},
		"no kind":            {"    kind: read\n", "", "kind must be read or write"},
		"read with write id": {"id: map.monitors_list", "id: write.monitors_list", `read id starts with "map."`},
	} {
		checkRejected(t, name, strings.Replace(readMapping, tc.from, tc.to, 1), tc.want)
	}
	for name, tc := range map[string]struct{ from, to, want string }{
		"write GET":        {"endpoint: PUT", "endpoint: GET", "write endpoint must be POST"},
		"write read scope": {"Site24x7.Operations.Update", "Site24x7.Admin.Read", "own write scope"},
		"write map id":     {"id: write.", "id: map.", `write id starts with "write."`},
		"no --yes":         {`confirm: "--yes"`, `confirm: "--force"`, `confirm must be "--yes"`},
		"no dry run":       {"      dry_run: Prints the PUT request and the monitor it would suspend, sends nothing.\n", "", "effect and dry_run"},
		"bad reversible":   {`reversible: "yes"`, `reversible: "maybe"`, "reversible must be"},
		"no write block": {writeMapping[strings.Index(writeMapping, "    write:"):strings.Index(writeMapping, "    concept:")], "",
			"needs a write block"},
	} {
		checkRejected(t, name, strings.Replace(writeMapping, tc.from, tc.to, 1), tc.want)
	}
}

func checkRejected(t *testing.T, name, mapping, want string) {
	t.Helper()
	for _, e := range tinyOntology(t, mapping) {
		if strings.Contains(e.Error(), want) {
			return
		}
	}
	t.Errorf("%s: no error containing %q", name, want)
}

const notImplementedWrite = `  - id: write.business_hour_create
    kind: write
    write:
      effect: Creates a business hour.
      reversible: "yes"
      undo: DELETE /business_hours/{business_hours_id}
    concept: monitor
    endpoint: POST /business_hours
    api_version: "2.0"
    scope: Site24x7.Admin.Create
    group: 54
    access: none
    fixture: none
    flags: [not_recorded]
    fields: []
    lineage: [src]
    certification: {status: draft}
`

const apiOnlyRead = `  - id: map.business_hours
    kind: read
    concept: monitor
    endpoint: GET /business_hours
    api_version: "2.0"
    scope: Site24x7.Admin.Read
    group: 54
    access: api
    fixture: none
    flags: [not_recorded]
    fields: []
    lineage: [src]
    certification: {status: draft}
`

// Mappings with no command say how s247cli reaches them instead.
func TestMappingAccess(t *testing.T) {
	for _, m := range []string{notImplementedWrite, apiOnlyRead, strings.Replace(apiOnlyRead, "access: api", "access: refused", 1)} {
		if errs := tinyOntology(t, m); len(errs) != 0 {
			t.Errorf("valid mapping rejected: %v\n%s", errs, m)
		}
	}
	for name, tc := range map[string]struct{ m, from, to, want string }{
		"read none":          {apiOnlyRead, "access: api", "access: none", "a read without a command is access api or refused"},
		"no access":          {apiOnlyRead, "    access: api\n", "", "needs a command, or access"},
		"command and access": {apiOnlyRead, "access: api", "access: api\n    command: monitors list", "has a command, so no access"},
		"write api":          {notImplementedWrite, "access: none", "access: api", "a write without a command is access none"},
		"write dry run":      {notImplementedWrite, "      reversible:", "      dry_run: Prints it.\n      reversible:", "no dry_run or confirm"},
		"no group":           {apiOnlyRead, "    group: 54\n", "", "needs group"},
	} {
		checkRejected(t, name, strings.Replace(tc.m, tc.from, tc.to, 1), tc.want)
	}
	// An undocumented endpoint needs no group.
	m := strings.Replace(strings.Replace(apiOnlyRead, "    group: 54\n", "", 1), "[not_recorded]", "[not_recorded, undocumented]", 1)
	if errs := tinyOntology(t, m); len(errs) != 0 {
		t.Errorf("undocumented mapping rejected: %v", errs)
	}
}

func TestCoverageValidation(t *testing.T) {
	fsys := fstest.MapFS{
		"sources.yaml": {Data: []byte("sources:\n  - {id: src, kind: api_doc, ref: \"https://www.site24x7.com/help/api/\"}\n")},
		"coverage.yaml": {Data: []byte(`groups:
  - {number: 4, name: Monitors, status: command, detail: x, concepts: [nope], lineage: [src]}
`)},
		"x.yaml": {Data: []byte("domain: x\ndescription: t\nconcepts:\n  - {id: monitor, name: Monitor, definition: A monitor., lineage: [src], certification: {status: draft}}\n")},
	}
	o, err := parse(fsys)
	if err != nil {
		t.Fatal(err)
	}
	var all string
	for _, e := range o.Validate() {
		all += e.Error() + "\n"
	}
	for _, want := range []string{"1 groups, want 86", "out of order", "commands are listed exactly when", `concept "nope" unknown`, "no mapping with a command"} {
		if !strings.Contains(all, want) {
			t.Errorf("no error %q in:\n%s", want, all)
		}
	}
}
