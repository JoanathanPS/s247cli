package ontology

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// checkDoc compares got with a committed generated file under docs/; -update
// rewrites it (the same flag as the other goldens).
func checkDoc(t *testing.T, rel string, got []byte) {
	t.Helper()
	path := filepath.Join("..", filepath.FromSlash(rel))
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, got, 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run: go test ./ontology -run Golden -update)", err)
	}
	if string(want) != string(got) {
		t.Errorf("%s is stale: regenerate it with go test ./ontology -run Golden -update", rel)
	}
}

func deterministic(t *testing.T, name string, gen func() ([]byte, error)) []byte {
	t.Helper()
	a, err := gen()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := gen()
	if string(a) != string(b) {
		t.Errorf("%s export is not deterministic", name)
	}
	return a
}

func TestCoverageGolden(t *testing.T) {
	o := load(t)
	checkDoc(t, "docs/coverage.md", deterministic(t, "coverage", o.ExportCoverage))
}

func TestCatalogGolden(t *testing.T) {
	o := load(t)
	checkDoc(t, "docs/ontology/CATALOG.md", deterministic(t, "catalog", o.ExportCatalog))
}

func TestHTMLGolden(t *testing.T) {
	o := load(t)
	checkDoc(t, "docs/ontology/catalog.html", deterministic(t, "html", o.ExportHTML))
}

// The page must load nothing from outside: no src or href to a resource, no
// CSS url() or @import. Plain links to the docs are allowed.
func TestHTMLSelfContained(t *testing.T) {
	o := load(t)
	b, err := o.ExportHTML()
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, bad := range []string{"<script src", "<link", "<img", "<iframe", "@import", "url(", "fetch(", "XMLHttpRequest"} {
		if strings.Contains(s, bad) {
			t.Errorf("html contains %q", bad)
		}
	}
	for _, want := range []string{`<input id="q" type="search"`, `<label for="q">`, `aria-live="polite"`, `lang="en"`, "Content-Security-Policy", "<style>", "<script>"} {
		if !strings.Contains(s, want) {
			t.Errorf("html lacks %q", want)
		}
	}
	if n := len(regexp.MustCompile(`<tr id="g\d+"`).FindAllString(s, -1)); n != CoverageGroups {
		t.Errorf("html coverage table has %d groups, want %d", n, CoverageGroups)
	}
	st := o.Stats()
	if !strings.Contains(s, st.Line()) {
		t.Error("html lacks the stats line")
	}
	for _, m := range o.Mappings() {
		if !strings.Contains(s, `<tr id="`+m.ID+`"`) {
			t.Errorf("mapping %s missing from html", m.ID)
		}
	}
	for _, m := range o.Metrics() {
		if !strings.Contains(s, `id="m-`+m.ID+`"`) {
			t.Errorf("metric %s missing from html", m.ID)
		}
	}
	for _, c := range o.Concepts() {
		if !strings.Contains(s, `id="c-`+c.ID+`"`) {
			t.Errorf("concept %s missing from html", c.ID)
		}
	}
}

func TestCatalogContent(t *testing.T) {
	o := load(t)
	b, err := o.ExportCatalog()
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	st := o.Stats()
	for _, want := range []string{"**" + st.Line() + ".**", "## Coverage of the API reference", "## Terms by area", "## Metrics", "Pitfalls:", "## Mappings by area", "## Lineage", "## Flags and certification"} {
		if !strings.Contains(s, want) {
			t.Errorf("catalog lacks %q", want)
		}
	}
	for _, g := range o.Coverage {
		if !strings.Contains(s, "| "+strconv.Itoa(g.Number)+" | "+g.Name+" |") {
			t.Errorf("catalog lacks group %d", g.Number)
		}
	}
}

// Stats count the ontology itself, so they stay right as it grows.
func TestStats(t *testing.T) {
	o := load(t)
	st := o.Stats()
	if st.Reads+st.Writes != st.Mappings || st.Mappings != len(o.Mappings()) {
		t.Errorf("mappings %d = %d read + %d write?", st.Mappings, st.Reads, st.Writes)
	}
	if st.WithCommand+st.APIOnly+st.Refused+st.NotImpl != st.Mappings {
		t.Errorf("access counts do not add up: %+v", st)
	}
	if st.Gaps != st.UIOnly+st.APIOnly+st.Refused+st.NotImpl {
		t.Errorf("gaps %d", st.Gaps)
	}
	total := 0
	for _, n := range st.Groups {
		total += n
	}
	if total != CoverageGroups {
		t.Errorf("groups %v", st.Groups)
	}
	if st.Concepts < 150 || st.Writes < 100 || st.Inferred == 0 || st.Pitfalls == 0 {
		t.Errorf("stats look wrong: %+v", st)
	}
}

func TestNotLiveList(t *testing.T) {
	got := notLiveList([]int{8, 23, 29, 30, 31, 33, 34, 36, 37, 38, 70})
	if got != "8, 23, 29 to 31, 33, 34, 36 to 38 and 70" {
		t.Errorf("got %q", got)
	}
}
