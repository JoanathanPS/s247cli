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
