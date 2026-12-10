package cli

import (
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/ontology"
)

// Annotation keys read by "s247cli schema". Every runnable command sets
// annOutput; commands that call Site24x7 also set the API keys.
const (
	annScope     = "s247.scope"
	annVersion   = "s247.api_version"
	annEndpoints = "s247.endpoints" // newline-separated "METHOD /path"
	annOutput    = "s247.output"
	annNote      = "s247.note"
)

const (
	scopeReports = "Site24x7.Reports.Read"
	scopeAdmin   = "Site24x7.Admin.Read"
)

// apiDoc records a command's API use and output shape for "schema".
func apiDoc(cmd *cobra.Command, scope, version, out string, endpoints ...string) *cobra.Command {
	if cmd.Annotations == nil {
		cmd.Annotations = map[string]string{}
	}
	cmd.Annotations[annOutput] = out
	if len(endpoints) > 0 {
		cmd.Annotations[annScope] = scope
		cmd.Annotations[annVersion] = version
		cmd.Annotations[annEndpoints] = strings.Join(endpoints, "\n")
	}
	return cmd
}

// note adds a free-text caveat to a command's schema entry.
func note(cmd *cobra.Command, text string) *cobra.Command {
	if cmd.Annotations == nil {
		cmd.Annotations = map[string]string{}
	}
	cmd.Annotations[annNote] = text
	return cmd
}

type schemaDoc struct {
	Name          string `json:"name" yaml:"name"`
	Version       string `json:"version" yaml:"version"`
	SchemaVersion int    `json:"schema_version" yaml:"schema_version"`
	// ResponseDialect is the JSON Schema draft of every command's "response".
	ResponseDialect string            `json:"response_dialect" yaml:"response_dialect"`
	ReadOnly        bool              `json:"read_only" yaml:"read_only"`
	Writes          string            `json:"writes" yaml:"writes"`
	Output          schemaContract    `json:"output" yaml:"output"`
	ExitCodes       map[string]string `json:"exit_codes" yaml:"exit_codes"`
	Env             map[string]string `json:"env" yaml:"env"`
	GlobalFlags     []schemaFlag      `json:"global_flags" yaml:"global_flags"`
	Commands        []schemaCmd       `json:"commands" yaml:"commands"`
	Ontology        *schemaOntology   `json:"ontology,omitempty" yaml:"ontology,omitempty"`
	// Workflows, BestPractices and AntiPatterns are short guidance for agents.
	Workflows     []schemaWorkflow `json:"workflows" yaml:"workflows"`
	BestPractices []string         `json:"best_practices" yaml:"best_practices"`
	AntiPatterns  []string         `json:"anti_patterns" yaml:"anti_patterns"`
}

// schemaOntology points agents at the built-in ontology (s247cli explain).
type schemaOntology struct {
	Version       string `json:"version" yaml:"version"`
	Concepts      int    `json:"concepts" yaml:"concepts"`
	Metrics       int    `json:"metrics" yaml:"metrics"`
	Certification string `json:"certification" yaml:"certification"`
	Hint          string `json:"hint" yaml:"hint"`
}

type schemaContract struct {
	Success string   `json:"success" yaml:"success"`
	Error   string   `json:"error" yaml:"error"`
	Formats []string `json:"formats" yaml:"formats"`
	Default string   `json:"default" yaml:"default"`
}

type schemaFlag struct {
	Name      string `json:"name" yaml:"name"`
	Shorthand string `json:"shorthand,omitempty" yaml:"shorthand,omitempty"`
	Type      string `json:"type" yaml:"type"`
	Default   string `json:"default,omitempty" yaml:"default,omitempty"`
	Usage     string `json:"usage" yaml:"usage"`
}

type schemaAPI struct {
	Endpoints []string `json:"endpoints" yaml:"endpoints"`
	Scope     string   `json:"scope" yaml:"scope"`
	Version   string   `json:"version" yaml:"version"`
}

// schemaWrite describes how a write command is gated.
type schemaWrite struct {
	Scope    string `json:"scope" yaml:"scope"`
	Login    string `json:"login" yaml:"login"`
	Default  string `json:"default" yaml:"default"`
	Confirm  string `json:"confirm" yaml:"confirm"`
	Expect   string `json:"expect" yaml:"expect"`
	MaxRun   int    `json:"max_changes" yaml:"max_changes"`
	Log      string `json:"log" yaml:"log"`
	ExitCode int    `json:"dry_run_exit" yaml:"dry_run_exit"`
}

type schemaCmd struct {
	Command string       `json:"command" yaml:"command"`
	Usage   string       `json:"usage" yaml:"usage"`
	Summary string       `json:"summary" yaml:"summary"`
	Aliases []string     `json:"aliases,omitempty" yaml:"aliases,omitempty"`
	Flags   []schemaFlag `json:"flags,omitempty" yaml:"flags,omitempty"`
	API     *schemaAPI   `json:"api,omitempty" yaml:"api,omitempty"`
	Output  string       `json:"output" yaml:"output"`
	Note    string       `json:"note,omitempty" yaml:"note,omitempty"`
	// Write is set for commands that change Site24x7.
	Write    *schemaWrite `json:"write,omitempty" yaml:"write,omitempty"`
	Examples []string     `json:"examples,omitempty" yaml:"examples,omitempty"`
	// Terms are the ontology ids for what this command returns: pass them to "s247cli explain".
	Terms []string `json:"terms,omitempty" yaml:"terms,omitempty"`
	// Response is a JSON Schema (draft 2020-12) for the data of a successful run in
	// the default compact output, derived from the Go output type.
	Response map[string]any `json:"response,omitempty" yaml:"response,omitempty"`
	// Documented is true when the endpoint's response is in the Site24x7 API reference.
	Documented bool `json:"documented" yaml:"documented"`
	// Example is one worked run built from the API reference samples.
	Example *schemaExample `json:"example,omitempty" yaml:"example,omitempty"`
}

// exitCodes mirrors the constants in internal/output (a test keeps them in step).
var exitCodes = map[string]string{
	"0": "ok",
	"1": "API error or unexpected failure",
	"2": "usage: bad command, flag or argument",
	"3": "auth: not logged in, token expired or rejected, missing scope, or the plan has no API access",
	"4": "not found",
	"5": "rate limited or temporary Site24x7 failure; retry later",
	"6": "needs_confirmation: a write command ran as a dry run, or its plan no longer matches live state; nothing was sent",
}

// envDocs holds variable names and descriptions, no values.
var envDocs = map[string]string{ //nolint:gosec // G101: names, not credentials
	"S247_ACCESS_TOKEN":       "use this Zoho access token as-is: no login, no refresh (CI/headless); set S247_DC to match its data center",
	"S247_AGENT":              "1 forces agent mode (compact JSON), 0 forces human mode",
	"S247_CACHE":              "1 turns the short-lived response cache on, 0 off. Without it the cache is off for agents and opt-in (--cache, config cache = true) for people",
	"S247_CACHE_DIR":          "cache directory (default: the OS user cache dir)",
	"S247_CACHE_TTL":          "cache entry lifetime, e.g. 60s (default 60s, at most 10m)",
	"S247_CALLBACK_PORT":      "loopback port for browser login (default 8765)",
	"S247_CLIENT_ID":          "Zoho OAuth client ID",
	"S247_CLIENT_SECRET":      "OAuth client secret, only for confidential clients (device flow)",
	"S247_CONFIG_DIR":         "config directory (default: the OS user config dir)",
	"S247_DC":                 "data center code, same as --dc",
	"S247_NO_BROWSER":         "skip the browser and use the device flow",
	"S247_OUTPUT":             "default output format, same as -o",
	"S247_PROFILE":            "profile name, same as --profile",
	"S247_TOKEN_STORE":        "file forces the credentials file instead of the OS keyring",
	"S247_WRITE_ACCESS_TOKEN": "write commands only: use this access token as-is instead of the write login (CI); S247_ACCESS_TOKEN never authorizes a write",
}

func newSchemaCmd(a *app) *cobra.Command {
	var out, search string
	var compact bool
	cmd := &cobra.Command{
		Use:   "schema [command...]",
		Short: "Describe every command as JSON: flags, API endpoint, scope, output shape",
		Long: `Print a machine-readable description of s247cli: every command with its
arguments, flags, the Site24x7 endpoint and OAuth scope it uses, and the shape
of its JSON output, plus exit codes and environment variables.

Give a command path (e.g. "schema reports availability") to describe only the
commands under it. Always JSON unless -o yaml is given. Needs no login.

Each command has "response" (a JSON Schema, draft 2020-12, of its compact output
data), "documented" (the endpoint response is in the Site24x7 API reference) and
one worked "example". The top level has "workflows", "best_practices" and
"anti_patterns".

--compact prints only each command's name, summary and scope (a small first
look). --search <text> keeps the commands whose name, summary or concept
matches every word, ignoring case.
` + "\n" + outNote,
		Example: `  s247cli schema
  s247cli schema monitors
  s247cli schema --compact
  s247cli schema --search "availability"
  s247cli schema --out schema.json
  s247cli schema | jq '.data.commands[].command'`,
		RunE: func(cmd *cobra.Command, args []string) error {
			root := cmd.Root()
			start := root
			if len(args) > 0 {
				c, rest, err := root.Find(args)
				if err != nil || len(rest) > 0 || c == root {
					return output.Errorf(output.ExitNotFound, "unknown_command", `run "s247cli schema" for the full list`, "no command %q", strings.Join(args, " "))
				}
				start = c
			}
			doc := buildSchema(root, start)
			if search != "" {
				o, _ := ontology.Load()
				doc.Commands = filterSearch(o, doc.Commands, search)
			}
			var payload any = doc
			if compact {
				payload = compactOf(doc)
			}
			r := a.renderer(cmd)
			if r.Format == output.Table {
				r.Format = output.JSON
			}
			if !cmd.Flags().Changed("out") {
				return r.Write(payload, nil)
			}
			br, buf := bufferedRenderer(r)
			if err := br.Write(payload, nil); err != nil {
				return err
			}
			return emitDocument(cmd, r, buf.Bytes(), "schema", out)
		},
	}
	cmd.Flags().StringVar(&out, "out", "", outFlagHelp)
	cmd.Flags().BoolVar(&compact, "compact", false, "only each command's name, summary and scope (no schemas or examples)")
	cmd.Flags().StringVar(&search, "search", "", "only commands whose name, summary or concept matches every word (any case)")
	return apiDoc(cmd, "", "", `{"data":{"name","version","schema_version","response_dialect","read_only","writes","output","exit_codes","env","global_flags","commands":[{"command","usage","summary","aliases","flags","api":{"endpoints","scope","version"},"output","note","write":{"scope","login","default","confirm","expect","max_changes","log","dry_run_exit"},"examples","terms","response","documented","example":{"command","output"}}],"workflows","best_practices","anti_patterns"}}; --compact: {"data":{"name","version","schema_version","hint","commands":[{"command","summary","scope","write"}]}}`)
}

func buildSchema(root, start *cobra.Command) schemaDoc {
	doc := schemaDoc{
		Name:     root.Name(),
		Version:  version,
		ReadOnly: false,

		SchemaVersion:   schemaVersion,
		ResponseDialect: responseDialect,
		Workflows:       schemaWorkflows,
		BestPractices:   schemaBestPractices,
		AntiPatterns:    schemaAntiPatterns,
		Writes:          "reads by default; write commands (those with \"write\") dry-run first and exit 6, change Site24x7 only with --yes and the separate write login (auth login --write); api and every read command are GET-only",
		Output: schemaContract{
			Success: `stdout: {"data":...,"meta":{"count","truncated"}} (meta only for lists)`,
			Error:   `stderr: {"error":{"code","message","hint"}}`,
			Formats: output.Formats,
			Default: "json when piped or run by an AI agent, table on a terminal",
		},
		ExitCodes:   exitCodes,
		Env:         envDocs,
		GlobalFlags: flagsOf(root.PersistentFlags()),
		Commands:    []schemaCmd{},
	}
	if o, err := ontology.Load(); err == nil {
		doc.Ontology = &schemaOntology{
			Version: ontology.Version, Concepts: len(o.Concepts()), Metrics: len(o.Metrics()),
			Certification: ontologyCertification(o),
			Hint:          `run "s247cli explain <term>" for what a field or number means`,
		}
	}
	o, _ := ontology.Load()
	for _, c := range allCommands(start) {
		if !c.Runnable() || c.Hidden || c.Name() == "help" || isCompletion(c) {
			continue
		}
		sc := describe(root, c)
		if ex, ok := commandExamples()[sc.Command]; ok {
			sc.Example = &ex
		}
		sc.Response, _ = responseSchema(c, sc.Command, sc.Example)
		if sc.API != nil {
			sc.Documented = documented(o, sc.Command, sc.API.Endpoints)
		}
		doc.Commands = append(doc.Commands, sc)
	}
	sort.Slice(doc.Commands, func(i, j int) bool { return doc.Commands[i].Command < doc.Commands[j].Command })
	return doc
}

func isCompletion(c *cobra.Command) bool {
	for p := c; p != nil; p = p.Parent() {
		if p.Name() == "completion" {
			return true
		}
	}
	return false
}

func describe(root, c *cobra.Command) schemaCmd {
	path := strings.TrimSpace(strings.TrimPrefix(c.CommandPath(), root.Name()))
	sc := schemaCmd{
		Command: path,
		Usage:   c.UseLine(),
		Summary: c.Short,
		Aliases: c.Aliases,
		Flags:   flagsOf(c.LocalNonPersistentFlags()),
		Output:  c.Annotations[annOutput],
		Note:    c.Annotations[annNote],
	}
	if ws := c.Annotations[annWrite]; ws != "" {
		sc.Write = &schemaWrite{Scope: ws, Login: "s247cli auth login --write", Default: "dry run: print the plan, send nothing",
			Confirm: "--yes", Expect: "--expect <plan_hash> (required for agents with --yes)", MaxRun: maxChangesLimit,
			Log: "<config dir>/writes.log", ExitCode: output.ExitConfirm}
	}
	if eps := c.Annotations[annEndpoints]; eps != "" {
		sc.API = &schemaAPI{
			Endpoints: strings.Split(eps, "\n"),
			Scope:     c.Annotations[annScope],
			Version:   c.Annotations[annVersion],
		}
	}
	for _, line := range strings.Split(c.Example, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			sc.Examples = append(sc.Examples, line)
		}
	}
	sc.Terms = commandTerms(path)
	return sc
}

func flagsOf(fs *pflag.FlagSet) []schemaFlag {
	var out []schemaFlag
	fs.VisitAll(func(f *pflag.Flag) {
		if f.Hidden || f.Name == "help" || f.Name == "version" {
			return
		}
		sf := schemaFlag{Name: f.Name, Shorthand: f.Shorthand, Type: f.Value.Type(), Usage: f.Usage}
		if f.DefValue != "" && f.DefValue != "false" && f.DefValue != "[]" && f.DefValue != "0s" {
			sf.Default = f.DefValue
		}
		out = append(out, sf)
	})
	return out
}

// allCommands returns c and every command below it, depth first.
func allCommands(c *cobra.Command) []*cobra.Command {
	out := []*cobra.Command{c}
	for _, sub := range c.Commands() {
		out = append(out, allCommands(sub)...)
	}
	return out
}

// commandTerms lists the ontology ids tied to a command through its mappings
// and metrics, so an agent knows what to "explain" for its output.
func commandTerms(path string) []string {
	o, err := ontology.Load()
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	add := func(id string) {
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	for _, m := range o.Mappings() {
		if m.Command != path {
			continue
		}
		add(m.Concept)
		for _, f := range m.Fields {
			add(f.Term)
		}
	}
	for _, m := range o.Metrics() {
		for _, c := range m.CLI {
			if c.Command == path {
				add(m.ID)
			}
		}
	}
	sort.Strings(out)
	return out
}

// ontologyCertification is "draft" while any element is still draft.
func ontologyCertification(o *ontology.Ontology) string {
	status := ontology.CertCertified
	o.Each(func(_ string, b *ontology.Base, _ any) {
		if b.Certification.Status == ontology.CertDraft {
			status = ontology.CertDraft
		}
	})
	return status
}
