package ontology

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// checkGolden compares got with ontology/export/<name>; -update rewrites it
// (the same flag as the Ossie golden).
func checkGolden(t *testing.T, name string, got []byte) {
	t.Helper()
	golden := filepath.Join("export", name)
	if *update {
		if err := os.MkdirAll("export", 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, got, 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run: go test ./ontology -run Golden -update)", err)
	}
	if string(want) != string(got) {
		t.Errorf("export/%s is out of date (run: go test ./ontology -run Golden -update)", name)
	}
}

func TestOpenAPIGolden(t *testing.T) {
	o := load(t)
	got, err := o.ExportOpenAPI()
	if err != nil {
		t.Fatal(err)
	}
	again, _ := o.ExportOpenAPI()
	if string(got) != string(again) {
		t.Error("openapi export is not deterministic")
	}
	checkGolden(t, "site24x7.openapi.yaml", got)
}

func TestKBGolden(t *testing.T) {
	o := load(t)
	got, err := o.ExportKB()
	if err != nil {
		t.Fatal(err)
	}
	again, _ := o.ExportKB()
	if string(got) != string(again) {
		t.Error("kb export is not deterministic")
	}
	checkGolden(t, "site24x7.kb.md", got)
}

// TestOpenAPIShape checks the document from the ontology itself, so it holds
// when mappings are added: one operation per mapping, the kind, a scope and
// the version on every operation.
func TestOpenAPIShape(t *testing.T) {
	o := load(t)
	b, err := o.ExportOpenAPI()
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		OpenAPI string `yaml:"openapi"`
		Paths   map[string]map[string]struct {
			OperationID string                `yaml:"operationId"`
			Security    []map[string][]string `yaml:"security"`
			Kind        string                `yaml:"x-s247cli-kind"`
			Version     string                `yaml:"x-s247cli-api-version"`
			Mappings    []string              `yaml:"x-s247cli-mappings"`
		} `yaml:"paths"`
		Components struct {
			SecuritySchemes map[string]any `yaml:"securitySchemes"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.OpenAPI != OpenAPIVersion {
		t.Errorf("openapi = %q", doc.OpenAPI)
	}
	if doc.Components.SecuritySchemes["zohoOAuth"] == nil {
		t.Error("no zohoOAuth scheme")
	}
	kindOf := map[string]string{}
	for _, m := range o.Mappings() {
		kindOf[m.ID] = m.Kind
	}
	covered := map[string]bool{}
	ids := map[string]bool{}
	for p, ms := range doc.Paths {
		for method, op := range ms {
			if ids[op.OperationID] {
				t.Errorf("duplicate operationId %s", op.OperationID)
			}
			ids[op.OperationID] = true
			if len(op.Security) != 1 || len(op.Security[0]["zohoOAuth"]) == 0 {
				t.Errorf("%s %s: no scope", method, p)
			}
			if op.Version == "" {
				t.Errorf("%s %s: no api version", method, p)
			}
			for _, id := range op.Mappings {
				covered[id] = true
				if kindOf[id] != op.Kind && op.Mappings[0] == id {
					t.Errorf("%s: kind %q, mapping says %q", id, op.Kind, kindOf[id])
				}
				if (kindOf[id] == MappingRead) != (method == "get") {
					t.Errorf("%s: kind %s with method %s", id, kindOf[id], method)
				}
			}
			if strings.Contains(p, "|") || strings.Contains(p, "?") {
				t.Errorf("path not normalised: %s", p)
			}
		}
	}
	for id, kind := range kindOf {
		switch {
		case kind == MappingWrite && covered[id]:
			t.Errorf("write mapping %s is in the default openapi", id)
		case kind != MappingWrite && !covered[id]:
			t.Errorf("mapping %s missing from openapi", id)
		}
	}
	if strings.Contains(string(b), "x-s247cli-kind: write") {
		t.Error("default openapi has a write operation")
	}
}

func TestOpenAPIIncludeWrites(t *testing.T) {
	o := load(t)
	all, err := o.ExportOpenAPIWithWrites()
	if err != nil {
		t.Fatal(err)
	}
	def, _ := o.ExportOpenAPI()
	if !strings.Contains(string(all), "x-s247cli-kind: write") {
		t.Error("--include-writes export has no write operation")
	}
	if len(all) <= len(def) {
		t.Error("--include-writes export is not larger than the default")
	}
}

func TestOpenAPIEndpointParsing(t *testing.T) {
	m, p, params, q := oaEndpoint("GET /applog/search/{start}/{end}/1-{limit}/{desc|asc}?query=")
	if m != "get" || p != "/applog/search/{start}/{end}/1-{limit}/{order}" || len(params) != 4 || len(q) != 1 || q[0] != "query" {
		t.Errorf("got %s %s %d %v", m, p, len(params), q)
	}
	if _, p, _, _ := oaEndpoint("PUT /monitors/suspend/{id}"); p != "/monitors/suspend/{id}" {
		t.Errorf("path %s", p)
	}
}

func TestKBContent(t *testing.T) {
	o := load(t)
	b, err := o.ExportKB()
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{"## Concepts", "## Metrics", "## Pitfalls", "## Code tables", "Formula:", "Flags:", "ui_only"} {
		if !strings.Contains(s, want) {
			t.Errorf("kb lacks %q", want)
		}
	}
	for _, m := range o.Metrics() {
		if !strings.Contains(s, "`"+m.ID+"`") {
			t.Errorf("metric %s missing", m.ID)
		}
	}
	for _, c := range o.Concepts() {
		if !strings.Contains(s, "(`"+c.ID+"`)") {
			t.Errorf("concept %s missing", c.ID)
		}
	}
}

// TestExportsWriteMapping builds a small ontology with a read and a write
// mapping to check that both carry their kind and that scopes become
// security requirements.
func TestExportsWriteMapping(t *testing.T) {
	o := &Ontology{Domains: []Domain{{
		Concepts: []Concept{{Base: Base{ID: "monitor", Name: "Monitor"}, Definition: "A check."}},
		Mappings: []Mapping{
			{Base: Base{ID: "map.monitors_list"}, Kind: MappingRead, Concept: "monitor", Endpoint: "GET /monitors",
				APIVersion: "2.0", Scope: "Site24x7.Admin.Read", Command: "monitors list"},
			{Base: Base{ID: "write.monitor_suspend"}, Kind: MappingWrite, Concept: "monitor", Endpoint: "PUT /monitors/suspend/{id}",
				APIVersion: "2.0", Scope: "Site24x7.Operations.Update", Command: "monitors suspend",
				Write: &WriteSpec{Effect: "Suspends one monitor.", DryRun: "Prints it.", Confirm: ConfirmFlag, Reversible: "yes"}},
		},
	}}}
	if err := o.index(); err != nil {
		t.Fatal(err)
	}
	def, err := o.ExportOpenAPI()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(def), "put:") || strings.Contains(string(def), "x-s247cli-kind: write") {
		t.Errorf("default openapi has the write operation: %s", def)
	}
	b, err := o.ExportOpenAPIWithWrites()
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{"x-s247cli-kind: write", "x-s247cli-kind: read", "- Site24x7.Operations.Update", "Site24x7.Admin.Read", "put:", "get:", "WRITE. Suspends one monitor."} {
		if !strings.Contains(s, want) {
			t.Errorf("openapi lacks %q", want)
		}
	}
	kb, _ := o.ExportKB()
	if !strings.Contains(string(kb), "| write | `PUT /monitors/suspend/{id}`") {
		t.Errorf("kb lacks the write endpoint:\n%s", kb)
	}
}
