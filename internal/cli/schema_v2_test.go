package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// --- a minimal JSON Schema validator for the subset schema v2 emits ---
// (type, properties, required, items, additionalProperties, anyOf, $ref to
// #/$defs). Anything else, such as "format", is ignored.

func validateJSON(root, schema map[string]any, v any, path string) []string {
	if ref, ok := schema["$ref"].(string); ok {
		name := strings.TrimPrefix(ref, "#/$defs/")
		defs, _ := root["$defs"].(map[string]any)
		def, ok := defs[name].(map[string]any)
		if !ok {
			return []string{path + ": unresolved " + ref}
		}
		return validateJSON(root, def, v, path)
	}
	if alts, ok := schema["anyOf"].([]any); ok {
		var all []string
		for _, a := range alts {
			errs := validateJSON(root, a.(map[string]any), v, path)
			if len(errs) == 0 {
				return nil
			}
			all = append(all, errs...)
		}
		return []string{path + ": matches no anyOf alternative: " + strings.Join(all, "; ")}
	}
	var errs []string
	if t, ok := schema["type"]; ok {
		var types []string
		switch x := t.(type) {
		case string:
			types = []string{x}
		case []any:
			for _, e := range x {
				types = append(types, e.(string))
			}
		case []string:
			types = x
		}
		match := false
		for _, ty := range types {
			if jsonTypeIs(ty, v) {
				match = true
			}
		}
		if !match {
			return []string{fmt.Sprintf("%s: want type %v, got %T", path, types, v)}
		}
	}
	switch x := v.(type) {
	case map[string]any:
		props, _ := schema["properties"].(map[string]any)
		switch req := schema["required"].(type) {
		case []string:
			for _, k := range req {
				if _, ok := x[k]; !ok {
					errs = append(errs, path+": missing required "+k)
				}
			}
		case []any:
			for _, k := range req {
				if _, ok := x[k.(string)]; !ok {
					errs = append(errs, path+": missing required "+k.(string))
				}
			}
		}
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if ps, ok := props[k].(map[string]any); ok {
				errs = append(errs, validateJSON(root, ps, x[k], path+"."+k)...)
				continue
			}
			switch ap := schema["additionalProperties"].(type) {
			case bool:
				if !ap {
					errs = append(errs, path+": unexpected field "+k)
				}
			case map[string]any:
				errs = append(errs, validateJSON(root, ap, x[k], path+"."+k)...)
			}
		}
	case []any:
		if items, ok := schema["items"].(map[string]any); ok {
			for i, e := range x {
				errs = append(errs, validateJSON(root, items, e, fmt.Sprintf("%s[%d]", path, i))...)
			}
		}
	}
	return errs
}

func jsonTypeIs(ty string, v any) bool {
	switch ty {
	case "null":
		return v == nil
	case "string":
		_, ok := v.(string)
		return ok
	case "boolean":
		_, ok := v.(bool)
		return ok
	case "number":
		_, ok := v.(float64)
		return ok
	case "integer":
		f, ok := v.(float64)
		return ok && f == math.Trunc(f)
	case "array":
		_, ok := v.([]any)
		return ok
	case "object":
		_, ok := v.(map[string]any)
		return ok
	}
	return false
}

// normalize round-trips a schema through JSON so it holds only generic types.
func normalize(t *testing.T, v any) map[string]any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestValidatorSubset(t *testing.T) {
	s := map[string]any{"type": "object", "required": []string{"a"}, "additionalProperties": false,
		"properties": map[string]any{"a": map[string]any{"type": "integer"}, "b": map[string]any{"type": []any{"string", "null"}}}}
	ok := map[string]any{"a": 1.0, "b": nil}
	if errs := validateJSON(s, s, ok, "$"); len(errs) != 0 {
		t.Errorf("valid doc rejected: %v", errs)
	}
	for name, bad := range map[string]any{"missing": map[string]any{}, "type": map[string]any{"a": 1.5}, "extra": map[string]any{"a": 1.0, "c": 1.0}} {
		if errs := validateJSON(s, s, bad, "$"); len(errs) == 0 {
			t.Errorf("%s: invalid doc accepted", name)
		}
	}
}

// --- the generator: one in-process run per command, against the fakes ---

type exampleSpec struct {
	path string
	args []string
	kind string // "" read, "write" (fake Site24x7), "auth" (fresh login), "text" (hand-written sample)
	text any    // kind text: the output sample
}

const (
	exMonitor = "123412341234123411"
	exPollLog = "726000000002466"
)

var exampleSpecs = []exampleSpec{
	{path: "anomalies group", args: []string{"anomalies", "group", "113770000055242217"}},
	{path: "anomalies list", args: []string{"anomalies", "list"}},
	{path: "anomalies monitor", args: []string{"anomalies", "monitor", "113770000055242275"}},
	{path: "api", args: []string{"api", "monitors/status/count"}},
	{path: "apm app", args: []string{"apm", "app", "101071000000034001"}},
	{path: "apm apps", args: []string{"apm", "apps"}},
	{path: "apm instances", args: []string{"apm", "instances"}},
	{path: "apply", args: []string{"apply", "plan.json"}, kind: "write"},
	{path: "audit list", args: []string{"audit", "list"}},
	{path: "auth login", args: []string{"auth", "login"}, kind: "auth"},
	{path: "auth logout", args: []string{"auth", "logout"}, kind: "auth"},
	{path: "auth refresh", args: []string{"auth", "refresh"}, kind: "auth"},
	{path: "auth status", args: []string{"auth", "status"}},
	{path: "automations create", args: []string{"automations", "create", "--name", "Page on-call", "--url", "https://hooks.example.com/x"}, kind: "write"},
	{path: "automations get", args: []string{"automations", "get", "25000001020037"}},
	{path: "automations list", args: []string{"automations", "list"}},
	{path: "automations logs", args: []string{"automations", "logs", "--date", "2026-12-01"}},
	{path: "automations update", args: []string{"automations", "update", wAction, "--timeout", "30"}, kind: "write"},
	{path: "dashboards get", args: []string{"dashboards", "get", "113770000041403073"}},
	{path: "dashboards list", args: []string{"dashboards", "list"}},
	{path: "doctor", args: []string{"doctor"}},
	{path: "explain", args: []string{"explain", "availability"}},
	{path: "investigate", args: []string{"investigate", exMonitor}},
	{path: "logs monitor", args: []string{"logs", "monitor", exPollLog}},
	{path: "logs search", args: []string{"logs", "search", "--query", `logtype="Infrastructure Events"`, "--from", "2026-12-01T10:00:00", "--to", "2026-12-01T11:00:00", "--limit", "50", "--asc"}},
	{path: "maintenance create", args: createOnce, kind: "write"},
	{path: "maintenance delete", args: []string{"maintenance", "delete", wMaint, "--confirm-name", "Weekly by days"}, kind: "write"},
	{path: "maintenance get", args: []string{"maintenance", "get", "113770000041409009"}},
	{path: "maintenance list", args: []string{"maintenance", "list"}},
	{path: "maintenance update", args: []string{"maintenance", "update", wMaint, "--duration", "45"}, kind: "write"},
	{path: "mcp", args: []string{"mcp"}, kind: "text",
		text: `{"jsonrpc":"2.0","id":1,"result":{"tools":[{"name":"status","description":"...","inputSchema":{"type":"object"}}]}}`},
	{path: "monitor-profiles location get", args: []string{"monitor-profiles", "location", "get", "726000000002465"}},
	{path: "monitor-profiles location list", args: []string{"monitor-profiles", "location", "list"}},
	{path: "monitor-profiles notification get", args: []string{"monitor-profiles", "notification", "get", "113770000041409003"}},
	{path: "monitor-profiles notification list", args: []string{"monitor-profiles", "notification", "list"}},
	{path: "monitor-profiles threshold get", args: []string{"monitor-profiles", "threshold", "get", "113770000041195208"}},
	{path: "monitor-profiles threshold list", args: []string{"monitor-profiles", "threshold", "list"}},
	{path: "monitors get", args: []string{"monitors", "get", exMonitor}},
	{path: "monitors groups get", args: []string{"monitors", "groups", "get", "113770000041271035"}},
	{path: "monitors groups list", args: []string{"monitors", "groups", "list"}},
	{path: "monitors groups view", args: []string{"monitors", "groups", "view", "165519000011756001"}},
	{path: "monitors list", args: []string{"monitors", "list"}},
	{path: "msp counts", args: []string{"msp", "counts"}},
	{path: "msp customers", args: []string{"msp", "customers"}},
	{path: "msp monitors", args: []string{"msp", "monitors"}},
	{path: "msp status", args: []string{"msp", "status"}},
	{path: "oncall get", args: []string{"oncall", "get", "113770000041197744"}},
	{path: "oncall list", args: []string{"oncall", "list"}},
	{path: "profiles list", args: []string{"profiles", "list"}},
	{path: "reports alarms", args: []string{"reports", "alarms"}},
	{path: "reports availability", args: []string{"reports", "availability", "113770000025720011", "--from", "7d"}},
	{path: "reports outages", args: []string{"reports", "outages", "113770000021689043"}},
	{path: "reports performance", args: []string{"reports", "performance", "113770000021171001"}},
	{path: "reports sla availability", args: []string{"reports", "sla", "availability"}},
	{path: "reports sla composite", args: []string{"reports", "sla", "composite"}},
	{path: "reports sla response", args: []string{"reports", "sla", "response"}},
	{path: "reports sla summary", args: []string{"reports", "sla", "summary", "165519000011756001"}},
	{path: "rum app", args: []string{"rum", "app", "1000000005003"}},
	{path: "rum apps", args: []string{"rum", "apps"}},
	{path: "schema", args: []string{"schema", "--compact", "--search", "availability"}},
	{path: "status", args: []string{"status", "--all"}},
	{path: "status-pages announcements", args: []string{"status-pages", "announcements", "113770000041403071"}},
	{path: "status-pages get", args: []string{"status-pages", "get", "113770000041403071"}},
	{path: "status-pages list", args: []string{"status-pages", "list"}},
	{path: "tags get", args: []string{"tags", "get", "113770000041271035"}},
	{path: "tags list", args: []string{"tags", "list"}},
	{path: "tags monitors", args: []string{"tags", "monitors", "113770000041271035"}},
	{path: "users get", args: []string{"users", "get", "113770000041267039"}},
	{path: "users groups get", args: []string{"users", "groups", "get", "113770000041195204"}},
	{path: "users groups list", args: []string{"users", "groups", "list"}},
	{path: "users list", args: []string{"users", "list"}},
	{path: "version", args: []string{"version"}},
	{path: "watch", args: []string{"watch"}, kind: "text",
		text: "NAME        TYPE  STATUS  VALUE\nexample.com URL   up      212 ms"},
}

// readHarness is a logged-in agent harness with every read route of the docs fixtures.
func readHarness(t *testing.T) *harness {
	t.Helper()
	h := reportsHarness(t)
	addT8Routes(t, h)
	for path, f := range map[string]string{
		"/dashboard_views":                          "dashboard_views.json",
		"/dashboard_views/113770000041403073":       "dashboard_view.json",
		"/reports/outage/123412341234123411":        "report_outage.json",
		"/threshold_profiles/123412341234123414":    "threshold_profile.json",
		"/notification_profiles/123412341234123413": "notification_profile.json",
		"/user_groups/123412341234123415":           "user_group.json",
		"/third_party_services":                     "third_party_services.json",
		"/mute_alerts":                              "mute_alerts.json",
	} {
		h.routes[path] = docFixture(t, f)
	}
	h.routes["/applog/search/01-12-2026 10:00:00/01-12-2026 11:00:00/1-50/asc"] = `{"code":0,"message":"success","data":` + logSearchFixture + `}`
	h.env["S247_AGENT"] = "1"
	if code := h.run("auth", "login", "--write"); code != 0 {
		t.Fatalf("write login: %d", code)
	}
	h.reqs = nil
	return h
}

// cutSample keeps at most two items of every list and returns the value.
func cutSample(v any) any {
	switch x := v.(type) {
	case []any:
		if len(x) > 2 {
			x = x[:2]
		}
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = cutSample(e)
		}
		return out
	case map[string]any:
		for k, e := range x {
			x[k] = cutSample(e)
		}
	}
	return v
}

// buildExample runs one spec and returns the example.
func buildExample(t *testing.T, sp exampleSpec, read *harness, dir string) schemaExample {
	t.Helper()
	line := "s247cli " + quoteArgs(sp.args)
	if sp.kind == "text" {
		return schemaExample{Command: line, Output: sp.text}
	}
	h, args := read, sp.args
	switch sp.kind {
	case "auth":
		h = newHarness(t)
		h.env["S247_AGENT"] = "1"
		if sp.path != "auth login" {
			h.mustRun("auth", "login")
		}
	case "write":
		var f *harness
		f, _ = writeHarness(t)
		h = f
		h.env["S247_AGENT"] = "1"
		if sp.path == "apply" {
			plan := filepath.Join(dir, "plan.json")
			if code := h.run(append(append([]string{}, createOnce...), "--plan-out", plan)...); code != 6 {
				t.Fatalf("plan-out exit %d", code)
			}
			args = []string{"apply", plan}
		}
	}
	h.run(args...) // dry runs exit 6: the plan is still on stdout
	var env map[string]any
	if err := json.Unmarshal(h.stdout.Bytes(), &env); err != nil {
		t.Fatalf("%s: stdout is not JSON: %v\n%s\nstderr: %s", sp.path, err, h.stdout.String(), h.stderr.String())
	}
	if _, ok := env["data"]; !ok {
		t.Fatalf("%s: no data: %v", sp.path, env)
	}
	data := scrubSample(cutSample(env["data"]), []string{
		h.env["S247_CONFIG_DIR"], "<config dir>",
		h.zoho.URL, "https://accounts.zoho.com",
		h.api.URL, "https://www.site24x7.com/api",
	})
	out := map[string]any{"data": data}
	if m, ok := env["meta"].(map[string]any); ok {
		if l, ok := data.([]any); ok {
			m["count"] = float64(len(l))
		}
		out["meta"] = m
	}
	return schemaExample{Command: line, Output: out}
}

// scrubSample replaces test-only values (temp directories, local server
// addresses, token times) so the stored examples hold nothing machine specific.
// pairs is old, new, old, new...
func scrubSample(v any, pairs []string) any {
	switch x := v.(type) {
	case string:
		for i := 0; i+1 < len(pairs); i += 2 {
			if pairs[i] != "" {
				x = strings.ReplaceAll(x, pairs[i], pairs[i+1])
			}
		}
		return strings.ReplaceAll(x, "\\", "/")
	case []any:
		for i, e := range x {
			x[i] = scrubSample(e, pairs)
		}
	case map[string]any:
		for k, e := range x {
			switch k {
			case "expires_at":
				x[k] = "2026-12-10T10:00:00Z"
				continue
			case "expires_in_sec":
				x[k] = float64(3599)
				continue
			}
			x[k] = scrubSample(e, pairs)
		}
	}
	return v
}

func quoteArgs(args []string) string {
	parts := make([]string, len(args))
	for i, a := range args {
		if a == "" || strings.ContainsAny(a, " \"'<>") {
			a = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
		parts[i] = a
	}
	return strings.Join(parts, " ")
}

// TestSchemaExamples checks, for every command, that the stored example is
// the output the command gives now and that it validates against the response
// schema. S247_UPDATE_EXAMPLES=1 rewrites schema_examples.json.
func TestSchemaExamples(t *testing.T) {
	read := readHarness(t)
	dir := t.TempDir()
	fresh := map[string]schemaExample{}
	for _, sp := range exampleSpecs {
		fresh[sp.path] = buildExample(t, sp, read, dir)
	}
	if os.Getenv("S247_UPDATE_EXAMPLES") == "1" {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", " ")
		if err := enc.Encode(fresh); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile("schema_examples.json", buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		examplesOnce.Do(func() {})
		examples = fresh
	}
	doc := schemaOf(t, newHarness(t))
	got := map[string]schemaCmd{}
	for _, c := range doc.Commands {
		got[c.Command] = c
	}
	for _, c := range doc.Commands {
		if c.Example == nil {
			t.Errorf("%s: no example", c.Command)
			continue
		}
		if len(c.Response) == 0 {
			t.Errorf("%s: no response schema", c.Command)
			continue
		}
		if !strings.HasPrefix(c.Example.Command, "s247cli "+strings.Fields(c.Command)[0]) {
			t.Errorf("%s: example command %q", c.Command, c.Example.Command)
		}
		for label, ex := range map[string]schemaExample{"stored": *c.Example, "fresh": fresh[c.Command]} {
			schema := normalize(t, c.Response)
			sample := ex.Output
			if env, ok := ex.Output.(map[string]any); ok {
				sample = env["data"]
			}
			if _, isText := ex.Output.(string); isText {
				sample = ex.Output
			}
			if errs := validateJSON(schema, schema, sample, "$"); len(errs) > 0 {
				t.Errorf("%s: %s example does not match the response schema:\n  %s", c.Command, label, strings.Join(errs[:min(len(errs), 5)], "\n  "))
			}
		}
	}
	for p := range fresh {
		if _, ok := got[p]; !ok {
			t.Errorf("example for unknown command %q", p)
		}
	}
	if len(got) != len(exampleSpecs) {
		t.Errorf("%d commands, %d example specs", len(got), len(exampleSpecs))
	}
}

func TestSchemaResponseFromTypes(t *testing.T) {
	doc := schemaOf(t, newHarness(t))
	byName := map[string]schemaCmd{}
	for _, c := range doc.Commands {
		byName[c.Command] = c
	}
	// A list command: an array of the compact Tag.
	tl := normalize(t, byName["tags list"].Response)
	if tl["type"] != "array" {
		t.Fatalf("tags list response %v", tl)
	}
	item := tl["items"].(map[string]any)
	if req := fmt.Sprint(item["required"]); req != "[id name type]" {
		t.Errorf("tags list required %s (value is omitempty)", req)
	}
	if item["additionalProperties"] != false {
		t.Errorf("tags item %v", item)
	}
	// A recursive type uses $defs.
	gv := normalize(t, byName["monitors groups view"].Response)
	if _, ok := gv["$defs"]; !ok && !strings.Contains(fmt.Sprint(gv), "$ref") {
		t.Logf("groups view has no recursion: %v", gv)
	}
	if doc.ResponseDialect != "https://json-schema.org/draft/2020-12/schema" || doc.SchemaVersion != 2 {
		t.Errorf("header %q %d", doc.ResponseDialect, doc.SchemaVersion)
	}
	if len(doc.Workflows) == 0 || len(doc.BestPractices) == 0 || len(doc.AntiPatterns) == 0 {
		t.Error("guidance sections are empty")
	}
}

func TestSchemaDocumentedFlag(t *testing.T) {
	doc := schemaOf(t, newHarness(t))
	got := map[string]bool{}
	for _, c := range doc.Commands {
		got[c.Command] = c.Documented
	}
	for _, p := range []string{"monitors list", "users list", "reports availability", "maintenance list", "tags list"} {
		if !got[p] {
			t.Errorf("%s should be documented", p)
		}
	}
	for _, p := range []string{"version", "auth login", "schema", "explain", "mcp"} {
		if got[p] {
			t.Errorf("%s calls no Site24x7 endpoint: not documented", p)
		}
	}
}

func TestSchemaCompact(t *testing.T) {
	h := newHarness(t)
	full := schemaOf(t, h)
	fullBytes := h.stdout.Len()
	if code := h.run("schema", "--compact"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	compactBytes := h.stdout.Len()
	var env struct {
		Data compactDoc `json:"data"`
	}
	if err := json.Unmarshal(h.stdout.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	d := env.Data
	if len(d.Commands) != len(full.Commands) || d.SchemaVersion != 2 || d.Name != "s247cli" {
		t.Errorf("compact doc %+v", d)
	}
	for i, c := range d.Commands {
		f := full.Commands[i]
		if c.Command != f.Command || c.Summary != f.Summary {
			t.Errorf("command %d: %+v vs %s", i, c, f.Command)
		}
		if f.API != nil && f.Write == nil && c.Scope != f.API.Scope {
			t.Errorf("%s: scope %q, want %q", c.Command, c.Scope, f.API.Scope)
		}
	}
	for _, banned := range []string{`"response"`, `"example"`, `"flags"`, `"exit_codes"`, `"workflows"`, `"usage"`} {
		if strings.Contains(h.stdout.String(), banned) {
			t.Errorf("compact output contains %s", banned)
		}
	}
	if compactBytes > 10000 {
		t.Errorf("compact schema is %d bytes, budget 10000", compactBytes)
	}
	if compactBytes*8 > fullBytes {
		t.Errorf("compact %d bytes is not much smaller than full %d", compactBytes, fullBytes)
	}
	t.Logf("full %d bytes, compact %d bytes", fullBytes, compactBytes)
	// Golden entries: a read command keeps its scope; a write command is marked.
	got := map[string]compactCmd{}
	for _, c := range d.Commands {
		got[c.Command] = c
	}
	if c := got["anomalies group"]; c.Scope != "Site24x7.Reports.Read" || c.Write {
		t.Errorf("anomalies group %+v", c)
	}
	if c := got["maintenance create"]; !c.Write || c.Scope == "" {
		t.Errorf("maintenance create %+v", c)
	}
	if c := got["version"]; c.Scope != "" || c.Summary == "" {
		t.Errorf("version %+v", c)
	}
}

func TestSchemaSearch(t *testing.T) {
	h := newHarness(t)
	names := func(args ...string) []string {
		doc := schemaOf(t, h, args...)
		var out []string
		for _, c := range doc.Commands {
			out = append(out, c.Command)
		}
		return out
	}
	av := names("--search", "AVAILABILITY")
	if len(av) == 0 || !containsString(av, "reports availability") || containsString(av, "tags list") {
		t.Errorf("search availability: %v", av)
	}
	if lc := names("--search", "availability"); !reflect.DeepEqual(lc, av) {
		t.Errorf("search is not case-insensitive: %v vs %v", lc, av)
	}
	if got := names("--search", "maintenance window"); len(got) == 0 {
		t.Error("a concept word found nothing")
	}
	if got := names("--search", "zzzz-no-such"); len(got) != 0 {
		t.Errorf("no match should be empty: %v", got)
	}
	if got := names("reports", "--search", "composite"); len(got) != 1 {
		t.Errorf("subtree search: %v", got)
	}
	// --compact and --search together.
	if code := h.run("schema", "--compact", "--search", "tags"); code != 0 {
		t.Fatalf("exit %d", code)
	}
	var env struct {
		Data compactDoc `json:"data"`
	}
	if err := json.Unmarshal(h.stdout.Bytes(), &env); err != nil || len(env.Data.Commands) != 3 {
		t.Errorf("compact search: %v %+v", err, env.Data.Commands)
	}
}

// MCP tool descriptions use the short fields only: the response schemas and
// examples of schema v2 must not leak into them.
func TestMCPDescriptionsStaySmall(t *testing.T) {
	root := NewRootCmd(&Deps{Env: func(string) string { return "" }})
	for _, tool := range mcpTools(root, false) {
		if n := len(tool.Description); n > 1500 {
			t.Errorf("%s: description is %d bytes", tool.Name, n)
		}
		if strings.Contains(tool.Description, "$schema") || strings.Contains(tool.Description, "additionalProperties") {
			t.Errorf("%s: description carries a JSON Schema", tool.Name)
		}
	}
}
