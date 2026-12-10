package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/ontology"
)

// TestOntologyMatchesCommands keeps the ontology in step with the commands:
// each mapping names a real command, one of its endpoints, its scope and its
// API version, and every CLI field the ontology names is in that command's
// documented output.
func TestOntologyMatchesCommands(t *testing.T) {
	o, err := ontology.Load()
	if err != nil {
		t.Fatal(err)
	}
	h := newHarness(t)
	cmds := map[string]schemaCmd{}
	for _, c := range schemaOf(t, h).Commands {
		cmds[c.Command] = c
	}
	disabled := disabledCommands()
	leafInOutput := func(c schemaCmd, field string) bool {
		leaf := field[strings.LastIndex(field, ".")+1:]
		return strings.Contains(c.Output, `"`+leaf+`"`)
	}
	for _, m := range o.Mappings() {
		if m.Command == "" {
			continue // TestOntologyAccessMatchesAPI checks these
		}
		c, ok := cmds[m.Command]
		if !ok && disabled[m.Command] {
			if !slices.ContainsFunc(m.Notes, func(n string) bool { return strings.HasPrefix(n, "Disabled:") }) {
				t.Errorf("mapping %s: command %q is disabled, so its notes must start with \"Disabled:\"", m.ID, m.Command)
			}
			continue
		}
		if !ok {
			t.Errorf("mapping %s: no command %q", m.ID, m.Command)
			continue
		}
		if c.API == nil {
			t.Errorf("mapping %s: command %q has no API doc", m.ID, m.Command)
			continue
		}
		if !slices.Contains(c.API.Endpoints, m.Endpoint) {
			t.Errorf("mapping %s: endpoint %q not in %q endpoints %v", m.ID, m.Endpoint, m.Command, c.API.Endpoints)
		}
		if m.Scope != c.API.Scope {
			t.Errorf("mapping %s: scope %q, command has %q", m.ID, m.Scope, c.API.Scope)
		}
		if m.APIVersion != c.API.Version {
			t.Errorf("mapping %s: api_version %q, command has %q", m.ID, m.APIVersion, c.API.Version)
		}
		for _, f := range m.Fields {
			if f.CLI != "" && !leafInOutput(c, f.CLI) {
				t.Errorf("mapping %s field %s: cli %q not in %q output %s", m.ID, f.Path, f.CLI, m.Command, c.Output)
			}
		}
	}
	for _, mt := range o.Metrics() {
		for _, ref := range mt.CLI {
			c, ok := cmds[ref.Command]
			if !ok {
				t.Errorf("metric %s: no command %q", mt.ID, ref.Command)
				continue
			}
			if !leafInOutput(c, ref.Field) {
				t.Errorf("metric %s: cli %q not in %q output", mt.ID, ref.Field, ref.Command)
			}
		}
	}
}

// TestOntologyAccessMatchesAPI keeps the mappings with no command honest: an
// "api" read is a path that "s247cli api" sends, a "refused" read one that it
// refuses, and no command-less endpoint is one a command already calls. The
// commands named in coverage.yaml must exist.
func TestOntologyAccessMatchesAPI(t *testing.T) {
	o, err := ontology.Load()
	if err != nil {
		t.Fatal(err)
	}
	h := newHarness(t)
	cmds := map[string]schemaCmd{}
	for _, c := range schemaOf(t, h).Commands {
		cmds[c.Command] = c
	}
	params := regexp.MustCompile(`\{[^}]*\}`)
	for _, m := range o.Mappings() {
		if m.Command != "" {
			continue
		}
		method, p, _ := strings.Cut(m.Endpoint, " ")
		p, _, _ = strings.Cut(p, "?")
		path := params.ReplaceAllString(strings.TrimPrefix(p, "/"), "1")
		switch m.Access {
		case ontology.AccessAPI:
			if r := refused(path); r != nil {
				t.Errorf("mapping %s: access api, but s247cli api refuses %s (%s)", m.ID, path, r.code)
			}
		case ontology.AccessRefused:
			if refused(path) == nil {
				t.Errorf("mapping %s: access refused, but s247cli api sends %s", m.ID, path)
			}
		}
		if method != "GET" {
			continue
		}
		for _, c := range cmds {
			if c.API == nil || c.Command == "investigate" || c.Command == "watch" {
				continue
			}
			for _, ep := range c.API.Endpoints {
				if params.ReplaceAllString(ep, "{}") == params.ReplaceAllString(method+" "+p, "{}") {
					t.Errorf("mapping %s: %s is called by %q; name the command", m.ID, m.Endpoint, c.Command)
				}
			}
		}
	}
	for _, g := range o.Coverage {
		for _, c := range g.Commands {
			if _, ok := cmds[c]; !ok && !disabledCommands()[c] {
				t.Errorf("coverage group %d: no command %q", g.Number, c)
			}
		}
	}
}

func TestExplainTerm(t *testing.T) {
	h := newHarness(t) // no login: explain is offline
	for _, term := range []string{"availability_pct", "uptime", "summary.mttr", "monitor status"} {
		if code := h.run("explain", term); code != 0 {
			t.Fatalf("explain %q: exit %d %s", term, code, h.stderr.String())
		}
		data, ok := h.json()["data"].(map[string]any)
		if !ok || data["id"] == "" || data["kind"] == "" {
			t.Errorf("explain %q: %s", term, h.stdout.String())
		}
		if data["certification"] == nil {
			t.Errorf("explain %q: no certification", term)
		}
	}
	if len(h.requests()) != 0 {
		t.Error("explain called the API")
	}

	h.run("explain", "availability_pct")
	data := h.json()["data"].(map[string]any)
	if data["kind"] != ontology.KindMetric || !strings.Contains(h.stdout.String(), "monitored") {
		t.Errorf("availability_pct card does not explain monitored time: %s", h.stdout.String())
	}
}

func TestExplainValue(t *testing.T) {
	h := newHarness(t)
	if code := h.run("explain", "status", "2"); code != 0 {
		t.Fatalf("exit %d %s", code, h.stderr.String())
	}
	data := h.json()["data"].(map[string]any)
	if data["kind"] != "value" || data["code"] != "2" || data["name"] == nil {
		t.Errorf("status 2: %v", data)
	}
	if code := h.run("explain", "status", "99"); code != output.ExitNotFound {
		t.Errorf("status 99: exit %d, want %d", code, output.ExitNotFound)
	}
}

func TestExplainUnknown(t *testing.T) {
	h := newHarness(t)
	if code := h.run("explain", "no-such-term-xyz"); code != output.ExitNotFound {
		t.Fatalf("exit %d, want %d", code, output.ExitNotFound)
	}
	var e struct {
		Error struct{ Code, Message, Hint string } `json:"error"`
	}
	if err := json.Unmarshal(h.stderr.Bytes(), &e); err != nil || e.Error.Code != "unknown_term" || e.Error.Hint == "" {
		t.Errorf("stderr %s", h.stderr.String())
	}
	if h.stdout.Len() != 0 {
		t.Errorf("stdout not empty: %s", h.stdout.String())
	}
}

func TestExplainListAndSearch(t *testing.T) {
	h := newHarness(t)
	if code := h.run("explain"); code != 0 {
		t.Fatalf("exit %d %s", code, h.stderr.String())
	}
	all := h.json()["data"].([]any)
	if len(all) < 20 {
		t.Errorf("only %d terms listed", len(all))
	}
	if code := h.run("explain", "--search", "outage"); code != 0 {
		t.Fatalf("exit %d", code)
	}
	some := h.json()["data"].([]any)
	if len(some) == 0 || len(some) >= len(all) {
		t.Errorf("search outage: %d of %d", len(some), len(all))
	}
	if code := h.run("explain", "x", "--search", "y"); code != output.ExitUsage {
		t.Errorf("term with --search: exit %d", code)
	}
}

func TestExplainExportOssie(t *testing.T) {
	h := newHarness(t)
	if code := h.run("explain", "--export", "ossie"); code != 0 {
		t.Fatalf("exit %d %s", code, h.stderr.String())
	}
	if !strings.Contains(h.stdout.String(), "datasets:") {
		t.Errorf("not an Ossie document: %.200s", h.stdout.String())
	}
	if code := h.run("explain", "--export", "owl"); code != output.ExitUsage {
		t.Errorf("--export owl: exit %d", code)
	}
}

func TestSchemaShowsOntology(t *testing.T) {
	h := newHarness(t)
	doc := schemaOf(t, h)
	if doc.Ontology == nil || doc.Ontology.Concepts == 0 || doc.Ontology.Certification != ontology.CertDraft {
		t.Fatalf("ontology block %+v", doc.Ontology)
	}
	for _, c := range doc.Commands {
		if c.Command == "reports availability" {
			if !slices.Contains(c.Terms, "availability_pct") || !slices.Contains(c.Terms, "mttr") {
				t.Errorf("reports availability terms %v", c.Terms)
			}
			return
		}
	}
	t.Error("no reports availability command")
}

func TestExplainExportOpenAPIAndKB(t *testing.T) {
	h := newHarness(t)
	if code := h.run("explain", "--export", "openapi"); code != 0 {
		t.Fatalf("exit %d %s", code, h.stderr.String())
	}
	if s := h.stdout.String(); !strings.HasPrefix(s, "openapi: 3.0") || !strings.Contains(s, "x-s247cli-kind: read") {
		t.Errorf("not an OpenAPI document: %.200s", s)
	}
	h = newHarness(t)
	if code := h.run("explain", "--export", "kb"); code != 0 {
		t.Fatalf("exit %d %s", code, h.stderr.String())
	}
	if !strings.HasPrefix(h.stdout.String(), "# Site24x7 knowledge base") {
		t.Errorf("not the knowledge base: %.200s", h.stdout.String())
	}
}

func TestExplainExportIncludeWrites(t *testing.T) {
	h := newHarness(t)
	if code := h.run("explain", "--export", "openapi"); code != 0 {
		t.Fatalf("exit %d %s", code, h.stderr.String())
	}
	if strings.Contains(h.stdout.String(), "x-s247cli-kind: write") {
		t.Error("default openapi export has a write operation")
	}
	h = newHarness(t)
	if code := h.run("explain", "--export", "openapi", "--include-writes"); code != 0 {
		t.Fatalf("exit %d %s", code, h.stderr.String())
	}
	if !strings.Contains(h.stdout.String(), "x-s247cli-kind: write") {
		t.Error("--include-writes has no write operation")
	}
	for _, args := range [][]string{{"explain", "--export", "kb", "--include-writes"}, {"explain", "--include-writes"}} {
		h = newHarness(t)
		if code := h.run(args...); code == 0 {
			t.Errorf("%v: want a usage error", args)
		}
	}
}

func TestExplainExportOut(t *testing.T) {
	h := newHarness(t)
	file := filepath.Join(t.TempDir(), "kb.md")
	if code := h.run("explain", "--export", "kb", "--out", file); code != 0 {
		t.Fatalf("exit %d %s", code, h.stderr.String())
	}
	b, err := os.ReadFile(file)
	if err != nil || !strings.Contains(string(b), "## Metrics") {
		t.Errorf("file not written: %v", err)
	}
	if h.stdout.Len() != 0 {
		t.Errorf("stdout not empty: %s", h.stdout.String())
	}
	if !strings.Contains(h.stderr.String(), "bytes") {
		t.Errorf("no confirmation on stderr: %s", h.stderr.String())
	}
}

func TestOutFileMatchesStdout(t *testing.T) {
	cases := [][]string{
		{"explain", "--export", "ossie"}, {"explain", "--export", "openapi"}, {"explain", "--export", "kb"},
		{"explain", "--export", "html"}, {"explain", "--export", "catalog"}, {"explain", "--export", "coverage"},
		{"schema"}, {"completion", "bash"}, {"completion", "zsh"}, {"completion", "powershell"}, {"completion", "fish"},
	}
	for _, args := range cases {
		h := newHarness(t)
		if code := h.run(args...); code != 0 {
			t.Fatalf("%v: exit %d %s", args, code, h.stderr.String())
		}
		want := h.stdout.String()
		file := filepath.Join(t.TempDir(), "new", "sub", "doc.out")
		h2 := newHarness(t)
		if code := h2.run(append(append([]string{}, args...), "--out", file)...); code != 0 {
			t.Fatalf("%v --out: exit %d %s", args, code, h2.stderr.String())
		}
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if bytes.HasPrefix(b, []byte("\xef\xbb\xbf")) || bytes.HasPrefix(b, []byte("\xff\xfe")) {
			t.Errorf("%v: file starts with a BOM", args)
		}
		if bytes.Contains(b, []byte("\r")) {
			t.Errorf("%v: file has CR bytes", args)
		}
		if string(b) != want {
			t.Errorf("%v: file differs from stdout (%d vs %d bytes)", args, len(b), len(want))
		}
		if h2.stdout.Len() != 0 {
			t.Errorf("%v: stdout not empty: %.100s", args, h2.stdout.String())
		}
		if !strings.Contains(h2.stderr.String(), "doc.out") {
			t.Errorf("%v: confirmation does not name the file: %s", args, h2.stderr.String())
		}
	}
}

func TestOutFileReplacesAndFailsClearly(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.md")
	if err := os.WriteFile(file, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t)
	if code := h.run("explain", "--export", "kb", "--out", file); code != 0 {
		t.Fatalf("exit %d %s", code, h.stderr.String())
	}
	if b, _ := os.ReadFile(file); strings.HasPrefix(string(b), "old") {
		t.Error("file not replaced")
	}
	if m, _ := filepath.Glob(filepath.Join(dir, ".s247cli-out-*")); len(m) != 0 {
		t.Errorf("temp files left: %v", m)
	}
	// The parent of the target is a regular file, so it cannot be created.
	h = newHarness(t)
	if code := h.run("explain", "--export", "kb", "--out", filepath.Join(file, "x", "kb.md")); code != output.ExitUsage {
		t.Errorf("exit %d, want %d", code, output.ExitUsage)
	}
	if !strings.Contains(h.stderr.String(), "write_failed") || h.stdout.Len() != 0 {
		t.Errorf("stderr %q stdout %q", h.stderr.String(), h.stdout.String())
	}
	h = newHarness(t)
	if code := h.run("schema", "--out", ""); code != output.ExitUsage {
		t.Errorf("empty --out: exit %d, want %d", code, output.ExitUsage)
	}
}

func TestExplainExportCatalogs(t *testing.T) {
	o, err := ontology.Load()
	if err != nil {
		t.Fatal(err)
	}
	for format, want := range map[string]string{
		"html":     "<!DOCTYPE html>",
		"catalog":  "# Site24x7 ontology catalog",
		"coverage": "# API coverage",
	} {
		h := newHarness(t)
		if code := h.run("explain", "--export", format); code != 0 {
			t.Fatalf("%s: exit %d %s", format, code, h.stderr.String())
		}
		s := h.stdout.String()
		if !strings.HasPrefix(s, want) {
			t.Errorf("%s: starts %.80q", format, s)
		}
		if format != "coverage" && !strings.Contains(s, o.Stats().Line()) {
			t.Errorf("%s: no stats line", format)
		}
		if len(h.requests()) != 0 {
			t.Errorf("%s: called the API", format)
		}
	}
	h := newHarness(t)
	h.run("explain", "--export", "pdf")
	if !strings.Contains(h.stderr.String(), "html") {
		t.Errorf("usage error does not list html: %s", h.stderr.String())
	}
}

// A concept with no command still shows its endpoints and how to reach them.
func TestExplainShowsEndpoints(t *testing.T) {
	h := newHarness(t)
	if code := h.run("explain", "business_hours"); code != 0 {
		t.Fatalf("exit %d %s", code, h.stderr.String())
	}
	eps, _ := h.json()["data"].(map[string]any)["endpoints"].([]any)
	access := map[string]bool{}
	for _, e := range eps {
		access[e.(map[string]any)["access"].(string)] = true
	}
	if !access[ontology.AccessAPI] || !access[ontology.AccessNone] {
		t.Errorf("business_hours endpoints %v", eps)
	}
}

// disabledCommands are hidden commands that are kept in the tree but refuse to
// run, by their schema path.
func disabledCommands() map[string]bool {
	root := NewRootCmd(&Deps{Env: func(string) string { return "" }})
	out := map[string]bool{}
	for _, c := range allCommands(root) {
		if c != root && c.Hidden && c.Runnable() {
			out[strings.Join(cmdPath(root, c), " ")] = true
		}
	}
	return out
}
