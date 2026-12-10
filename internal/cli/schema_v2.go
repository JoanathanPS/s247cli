package cli

import (
	_ "embed"
	"encoding/json"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/ontology"
)

// Schema v2 adds, per command, a JSON Schema for the compact output data
// ("response"), whether the endpoint is in the API reference ("documented")
// and one worked "example". It also adds top-level workflows, best practices
// and anti-patterns, and the --compact and --search flags.

// schemaVersion is the schema document revision. 2 added response,
// documented, example, workflows, best_practices and anti_patterns.
const schemaVersion = 2

// responseDialect is the JSON Schema draft of every "response" value.
const responseDialect = "https://json-schema.org/draft/2020-12/schema"

// schemaExample is one worked run of a command, built from a docs fixture.
type schemaExample struct {
	// Command is the command line.
	Command string `json:"command" yaml:"command"`
	// Output is a short sample of stdout: the {"data","meta"} document with
	// lists cut to two items. Text-only commands give a string.
	Output any `json:"output" yaml:"output"`
}

type schemaWorkflow struct {
	Goal  string   `json:"goal" yaml:"goal"`
	Steps []string `json:"steps" yaml:"steps"`
}

// schemaWorkflows are the top-level recipes in the schema document.
var schemaWorkflows = []schemaWorkflow{
	{"Why is a monitor down?", []string{
		"s247cli status --status down,critical,trouble (find the monitor and its reason)",
		"s247cli investigate <monitor_id | name> (dependencies, history, alerting, recent changes, one conclusion)",
		"s247cli reports outages <monitor_id> --from 7d (outage list with reasons)"}},
	{"Availability over the last 7 days", []string{
		"s247cli reports availability <monitor_id> --from 7d (7d as --from means up to now; --period 7d ends at midnight)",
		"s247cli explain availability (what the number counts)"}},
	{"What happened across the account lately?", []string{
		"s247cli reports alarms --from 24h",
		"s247cli audit list --from 24h (who changed what)",
		"s247cli anomalies list"}},
	{"Audit the alert setup of a monitor", []string{
		"s247cli monitors get <monitor_id> (threshold, notification and location profile IDs, user groups)",
		"s247cli monitor-profiles threshold get <id>; monitor-profiles notification get <id>",
		"s247cli users groups get <id> and s247cli oncall list (who is told)",
		"s247cli automations list (what runs on alerts)"}},
	{"Plan a maintenance window", []string{
		"s247cli maintenance list (check for an overlapping window)",
		"s247cli maintenance create --name ... --monitor <id> --type once --start-date ... (dry run: prints the plan and plan_hash, exit 6, sends nothing)",
		"show the plan to the user; after approval repeat the same command with --yes --expect <plan_hash>"}},
	{"Check one SLA report", []string{
		"s247cli reports sla availability",
		"s247cli reports sla summary <group_id>"}},
}

var schemaBestPractices = []string{
	"Run \"s247cli schema --compact\" first, then \"s247cli schema <command>\" for the one command you need.",
	"Read the compact output of list commands; each list already carries the common fields, so filter it instead of calling get per item.",
	"Use --from 7d (up to now) for a rolling window; use --period only for calendar windows such as today or last-month.",
	"Use \"s247cli explain <term>\" for what a field or number means before you report it.",
	"Check stderr and the exit code: errors are {\"error\":{code,message,hint}} and the exit codes are a stable contract.",
	"Writes: run the command without --yes, show the plan, then repeat it with --yes --expect <plan_hash> after the user agrees.",
	"Set --limit on lists you only need a sample of; meta.truncated says when you got a cut list.",
}

var schemaAntiPatterns = []string{
	"Do not use --period 7d for \"the last 7 days up to now\": Nd periods end at midnight. Use --from 7d.",
	"Do not scrape -o table output; use the JSON (the default for agents) and its documented fields.",
	"Do not use --full by default: it returns the API's raw records. Use it only for a field the compact output lacks.",
	"Do not apply a write without --expect <plan_hash> as an agent; the plan can change between the dry run and the apply.",
	"Do not loop \"monitors get\" or \"status <id>\" over every monitor when the list command already returns the field.",
	"Do not assume automations map works: it is disabled. Map automations in the Site24x7 console.",
}

//go:embed schema_examples.json
var schemaExamplesJSON []byte

var (
	examplesOnce sync.Once
	examples     map[string]schemaExample
)

func commandExamples() map[string]schemaExample {
	examplesOnce.Do(func() {
		examples = map[string]schemaExample{}
		_ = json.Unmarshal(schemaExamplesJSON, &examples)
	})
	return examples
}

// responseTypes records the Go type a command prints as data. Commands built
// from the listCmd and getCmd kits register themselves; the rest are in
// pathResponseTypes.
var responseTypes sync.Map // *cobra.Command -> reflect.Type

func registerResponse(cmd *cobra.Command, t reflect.Type) { responseTypes.Store(cmd, t) }

// responseSchema returns the JSON Schema of the command's data. The source is
// "type" when it comes from the compact Go type and "example" when it was
// inferred from the sample output.
func responseSchema(c *cobra.Command, path string, ex *schemaExample) (map[string]any, string) {
	var t reflect.Type
	if v, ok := responseTypes.Load(c); ok {
		t = v.(reflect.Type)
	} else if v, ok := pathResponseTypes[path]; ok {
		if shapes, ok := v.(anyOf); ok {
			b := newSchemaBuilder()
			var alts []any
			for _, sh := range shapes {
				alts = append(alts, b.of(reflect.TypeOf(sh)))
			}
			s := map[string]any{"anyOf": alts}
			if len(b.defs) > 0 {
				s["$defs"] = b.defs
			}
			return s, "type"
		}
		t = reflect.TypeOf(v)
	}
	if t != nil {
		return newSchemaBuilder().root(t), "type"
	}
	if s, ok := textResponses[path]; ok {
		return s, "text"
	}
	if ex != nil {
		if env, ok := ex.Output.(map[string]any); ok {
			return inferSchema(env["data"]), "example"
		}
	}
	return map[string]any{}, "none"
}

type schemaBuilder struct {
	defs  map[string]any
	stack map[reflect.Type]bool
}

func newSchemaBuilder() *schemaBuilder {
	return &schemaBuilder{defs: map[string]any{}, stack: map[reflect.Type]bool{}}
}

func (b *schemaBuilder) root(t reflect.Type) map[string]any {
	s := b.of(t)
	if len(b.defs) > 0 {
		s["$defs"] = b.defs
	}
	return s
}

var timeType = reflect.TypeFor[time.Time]()

func (b *schemaBuilder) of(t reflect.Type) map[string]any {
	switch {
	case t == timeType:
		return map[string]any{"type": "string", "format": "date-time"}
	case t == reflect.TypeFor[json.RawMessage]():
		return map[string]any{}
	}
	switch t.Kind() {
	case reflect.Pointer:
		s := b.of(t.Elem())
		if ty, ok := s["type"].(string); ok {
			s["type"] = []any{ty, "null"}
			return s
		}
		return map[string]any{"anyOf": []any{s, map[string]any{"type": "null"}}}
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Slice, reflect.Array:
		return map[string]any{"type": "array", "items": b.of(t.Elem())}
	case reflect.Map:
		return map[string]any{"type": "object", "additionalProperties": b.of(t.Elem())}
	case reflect.Struct:
		return b.structSchema(t)
	}
	return map[string]any{} // interface{} and anything else: any JSON value
}

func (b *schemaBuilder) structSchema(t reflect.Type) map[string]any {
	name := t.Name()
	if b.stack[t] {
		return map[string]any{"$ref": "#/$defs/" + name}
	}
	b.stack[t] = true
	defer delete(b.stack, t)
	props := map[string]any{}
	var required []string
	b.fields(t, props, &required)
	s := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		sort.Strings(required)
		s["required"] = required
	}
	// A type that refers to itself is described once under $defs.
	if b.selfRef(t, s) && name != "" {
		b.defs[name] = s
		return map[string]any{"$ref": "#/$defs/" + name}
	}
	return s
}

func (b *schemaBuilder) selfRef(t reflect.Type, s map[string]any) bool {
	return strings.Contains(refString(s), `"#/$defs/`+t.Name()+`"`)
}

func refString(v any) string {
	j, _ := json.Marshal(v)
	return string(j)
}

func (b *schemaBuilder) fields(t reflect.Type, props map[string]any, required *[]string) {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		if f.Anonymous && name == "" && f.Type.Kind() == reflect.Struct {
			b.fields(f.Type, props, required)
			continue
		}
		if !f.IsExported() {
			continue
		}
		if name == "" {
			name = f.Name
		}
		props[name] = b.of(f.Type)
		if !strings.Contains(opts, "omitempty") && !strings.Contains(opts, "omitzero") {
			*required = append(*required, name)
		}
	}
}

// inferSchema describes a sample value. It is the fallback for commands whose
// output is not a registered Go type: nothing is required.
func inferSchema(v any) map[string]any {
	switch x := v.(type) {
	case nil:
		return map[string]any{}
	case bool:
		return map[string]any{"type": "boolean"}
	case float64:
		if x == float64(int64(x)) {
			return map[string]any{"type": "integer"}
		}
		return map[string]any{"type": "number"}
	case string:
		return map[string]any{"type": "string"}
	case []any:
		s := map[string]any{"type": "array"}
		if len(x) > 0 {
			s["items"] = inferSchema(x[0])
		}
		return s
	case map[string]any:
		props := map[string]any{}
		for k, val := range x {
			props[k] = inferSchema(val)
		}
		return map[string]any{"type": "object", "properties": props}
	}
	return map[string]any{}
}

// documented reports whether the command's endpoint response is in the Site24x7
// API reference. A mapping counts when it is not flagged undocumented or
// ui_only and has an API reference group, an api_doc source or a docs fixture.
// A command counts when it has such a mapping, or, for a command with no
// mapping of its own (investigate), when every endpoint it calls has one.
// Commands that call no endpoint are not documented.
func documented(o *ontology.Ontology, path string, endpoints []string) bool {
	if len(endpoints) == 0 || o == nil {
		return false
	}
	known := map[string]bool{}
	own := false
	for _, m := range o.Mappings() {
		if containsString(m.Flags, ontology.FlagUndocumented) || containsString(m.Flags, ontology.FlagUIOnly) || !inReference(o, m) {
			continue
		}
		known[endpointKey(m.Endpoint)] = true
		if m.Command == path {
			own = true
		}
	}
	if own {
		return true
	}
	for _, m := range o.Mappings() {
		if m.Command == path {
			return false // it has a mapping, and that one is not documented
		}
	}
	for _, ep := range endpoints {
		if !known[endpointKey(ep)] {
			return false
		}
	}
	return true
}

func inReference(o *ontology.Ontology, m *ontology.Mapping) bool {
	if m.Group > 0 || strings.HasPrefix(m.Fixture, "docs/") {
		return true
	}
	for _, id := range m.Lineage {
		if s := o.Source(id); s != nil && s.Kind == "api_doc" {
			return true
		}
	}
	return false
}

var endpointParam = regexp.MustCompile(`\{[^}]*\}|%s`)

// endpointKey reduces "GET /monitors/{monitor_id}?x=1" to "GET /monitors/{}".
func endpointKey(ep string) string {
	ep, _, _ = strings.Cut(ep, "?")
	return endpointParam.ReplaceAllString(strings.TrimSpace(ep), "{}")
}

// compactCmd is a command in "schema --compact": name, summary and scope.
type compactCmd struct {
	Command string `json:"command" yaml:"command"`
	Summary string `json:"summary" yaml:"summary"`
	Scope   string `json:"scope,omitempty" yaml:"scope,omitempty"`
	Write   bool   `json:"write,omitempty" yaml:"write,omitempty"`
}

type compactDoc struct {
	Name          string       `json:"name" yaml:"name"`
	Version       string       `json:"version" yaml:"version"`
	SchemaVersion int          `json:"schema_version" yaml:"schema_version"`
	Hint          string       `json:"hint" yaml:"hint"`
	Commands      []compactCmd `json:"commands" yaml:"commands"`
}

func compactOf(d schemaDoc) compactDoc {
	out := compactDoc{
		Name: d.Name, Version: d.Version, SchemaVersion: schemaVersion,
		Hint:     `run "s247cli schema <command>" for flags, response schema and an example; "s247cli schema" for workflows and rules`,
		Commands: []compactCmd{},
	}
	for _, c := range d.Commands {
		cc := compactCmd{Command: c.Command, Summary: c.Summary, Write: c.Write != nil}
		if c.Write != nil {
			cc.Scope = c.Write.Scope
		} else if c.API != nil {
			cc.Scope = c.API.Scope
		}
		out.Commands = append(out.Commands, cc)
	}
	return out
}

// filterSearch keeps the commands that match every word of text (case
// insensitive) in their name, summary, aliases, ontology terms or the names
// and synonyms of those terms.
func filterSearch(o *ontology.Ontology, cmds []schemaCmd, text string) []schemaCmd {
	words := strings.Fields(strings.ToLower(text))
	out := []schemaCmd{}
	for _, c := range cmds {
		hay := strings.ToLower(strings.Join(append([]string{c.Command, c.Summary}, c.Aliases...), " ") + " " + strings.Join(c.Terms, " ") + " " + conceptWords(o, c.Terms))
		ok := true
		for _, w := range words {
			if !strings.Contains(hay, w) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, c)
		}
	}
	return out
}

func conceptWords(o *ontology.Ontology, terms []string) string {
	if o == nil {
		return ""
	}
	var b strings.Builder
	for _, id := range terms {
		switch e := o.Element(id).(type) {
		case *ontology.Concept:
			b.WriteString(e.Name + " " + strings.Join(e.Synonyms, " ") + " ")
		case *ontology.Metric:
			b.WriteString(e.Name + " ")
		}
	}
	return b.String()
}
