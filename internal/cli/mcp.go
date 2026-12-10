package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/ontology"
)

// mcpExcluded are command paths (and everything under them) that are never
// MCP tools: logins, interactive or terminal-only commands, local setup.
var mcpExcluded = []string{"auth", "watch", "completion", "mcp", "profiles", "version", "help"}

// mcpHiddenFlags are never tool inputs. yes and expect are handled by the
// write gate; plan-out, out and export write files or dump the whole ontology.
var mcpHiddenFlags = map[string]bool{"help": true, "yes": true, "expect": true, "plan-out": true, "out": true, "export": true}

func newMCPCmd(a *app) *cobra.Command {
	var allowWrites bool
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Run as a local MCP server over stdio (read tools; writes are dry runs)",
		Long: `Run s247cli as a Model Context Protocol server on stdin/stdout (JSON-RPC 2.0,
one message per line). Each read command, and investigate, becomes a tool whose
name is the command path joined by "_" (monitors_list, reports_availability).
Tool inputs are the command's arguments and flags; results are the same compact
{"data":...,"meta":...} JSON. Errors come back as tool errors carrying the
error code, message, hint and exit code.

Writes (maintenance, automations, apply) are dry runs only: they return the
plan and its plan_hash and send nothing. With --allow-writes a write tool
applies its change only when called again with expect=<plan_hash>.

Never exposed: auth, watch, completion, profiles, version and mcp itself.
Stdout carries only protocol messages; logs go to stderr. Uses the stored login
(s247cli auth login) and the global --profile, --dc and cache flags.`,
		Example: `  s247cli mcp
  s247cli mcp --profile prod --dc in
  claude mcp add s247 -- s247cli mcp`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			srv := newMCPServer(a, allowWrites)
			return srv.serve(cmd.Context(), cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr())
		},
	}
	cmd.Flags().BoolVar(&allowWrites, "allow-writes", false, "let write tools apply a change when given expect=<plan_hash> from their dry run (default: dry runs only)")
	cmd = apiDoc(cmd, "", "", `stdout: JSON-RPC 2.0 messages (MCP over stdio). tools/call results: content[0].text is the command's {"data":...,"meta":...} JSON; errors set isError with {"error":{"code","message","hint"},"exit"}`)
	return note(cmd, "Tools run the read commands in-process (GET only). Write tools are dry runs unless the server has --allow-writes and the call passes expect=<plan_hash>.")
}

// mcpTool is one exposed command.
type mcpTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations map[string]any `json:"annotations,omitempty"`

	path  []string  // command path below the root
	args  []mcpArg  // positional arguments in order
	flags []mcpFlag // tool inputs that map to flags
	write bool      // a write command (dry run unless allowed)
}

type mcpArg struct {
	name     string
	required bool
	variadic bool
}

type mcpFlag struct {
	name string
	kind string // pflag type
}

var useArgRe = regexp.MustCompile(`<[^>]+>|\[[^\]]+\]`)

// mcpTools builds the tool list from the command tree.
func mcpTools(root *cobra.Command, allowWrites bool) []*mcpTool {
	o, _ := ontology.Load()
	var tools []*mcpTool
	for _, c := range allCommands(root) {
		if c == root || !c.Runnable() || c.Hidden || mcpSkip(root, c) {
			continue
		}
		tools = append(tools, buildTool(root, c, o, allowWrites))
	}
	sort.Slice(tools, func(i, j int) bool { return tools[i].Name < tools[j].Name })
	return tools
}

func cmdPath(root, c *cobra.Command) []string {
	return strings.Fields(strings.TrimPrefix(c.CommandPath(), root.Name()))
}

func mcpSkip(root, c *cobra.Command) bool {
	p := cmdPath(root, c)
	if len(p) == 0 {
		return true
	}
	for _, ex := range mcpExcluded {
		if p[0] == ex {
			return true
		}
	}
	return isCompletion(c)
}

func buildTool(root, c *cobra.Command, o *ontology.Ontology, allowWrites bool) *mcpTool {
	path := cmdPath(root, c)
	t := &mcpTool{Name: strings.Join(path, "_"), path: path, write: c.Annotations[annWrite] != ""}
	props := map[string]any{}
	var required []string

	for _, tok := range useArgRe.FindAllString(strings.TrimPrefix(c.Use, c.Name()), -1) {
		inner := strings.Trim(tok, "<>[]")
		variadic := strings.HasSuffix(inner, "...")
		inner = strings.TrimSuffix(inner, "...")
		name := argName(inner)
		if name == "" || name == "flags" {
			continue
		}
		a := mcpArg{name: name, required: strings.HasPrefix(tok, "<"), variadic: variadic}
		desc := "argument " + strings.TrimSpace(inner)
		if variadic {
			props[name] = map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": desc}
		} else {
			props[name] = map[string]any{"type": "string", "description": desc}
		}
		if a.required {
			required = append(required, name)
		}
		t.args = append(t.args, a)
	}

	c.LocalNonPersistentFlags().VisitAll(func(f *pflag.Flag) {
		if f.Hidden || mcpHiddenFlags[f.Name] {
			return
		}
		if _, clash := props[f.Name]; clash {
			return
		}
		props[f.Name] = flagSchema(f)
		t.flags = append(t.flags, mcpFlag{name: f.Name, kind: f.Value.Type()})
	})

	desc := c.Short
	if t.write {
		if allowWrites {
			props["expect"] = map[string]any{"type": "string", "description": "plan_hash from this tool's dry run. When set, the change is applied (only if live state still matches); omit it for a dry run"}
			desc = "WRITE: dry run by default (returns the plan and plan_hash, sends nothing); pass expect=<plan_hash> to apply. " + desc
		} else {
			desc = "WRITE, dry run only on this server: returns the plan and plan_hash and sends nothing. " + desc
		}
	}
	if out := c.Annotations[annOutput]; out != "" && len(out) <= 300 {
		desc += "\nOutput: " + out
	}
	if n := c.Annotations[annNote]; n != "" && !t.write && len(n) <= 300 {
		desc += "\nNote: " + n
	}
	if cs := conceptLines(o, strings.Join(path, " ")); cs != "" {
		desc += "\n" + cs
	}
	t.Description = desc

	schema := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		schema["required"] = required
	}
	t.InputSchema = schema
	t.Annotations = map[string]any{"readOnlyHint": !t.write}
	if t.write {
		t.Annotations["destructiveHint"] = strings.HasSuffix(t.Name, "delete") || t.Name == "apply"
	}
	return t
}

// argName turns "monitor_id | name" or "plan.json" into a property name.
func argName(s string) string {
	s = strings.TrimSpace(strings.SplitN(s, "|", 2)[0])
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	return strings.Trim(b.String(), "_")
}

func flagSchema(f *pflag.Flag) map[string]any {
	s := map[string]any{"description": f.Usage}
	switch f.Value.Type() {
	case "bool":
		s["type"] = "boolean"
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "count":
		s["type"] = "integer"
	case "float32", "float64":
		s["type"] = "number"
	case "stringSlice", "stringArray", "intSlice", "uintSlice":
		s["type"] = "array"
		s["items"] = map[string]any{"type": "string"}
	default: // string, duration and anything else cobra parses from text
		s["type"] = "string"
	}
	if d := f.DefValue; d != "" && d != "false" && d != "[]" && d != "0s" {
		s["description"] = f.Usage + " (default " + d + ")"
	}
	return s
}

// conceptLines describes, in a line or two, the ontology concepts a command
// returns: the mapping's own concepts first, then other concept terms.
func conceptLines(o *ontology.Ontology, path string) string {
	if o == nil {
		return ""
	}
	var ids []string
	seen := map[string]bool{}
	add := func(id string) {
		if id != "" && !seen[id] && o.Kind(id) == ontology.KindConcept {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	for _, m := range o.Mappings() {
		if m.Command == path {
			add(m.Concept)
		}
	}
	for _, id := range commandTerms(path) {
		add(id)
	}
	if len(ids) == 0 {
		first := strings.Fields(path)[0]
		add(first + "_report")
		add(strings.ReplaceAll(first, "-", "_"))
	}
	var parts []string
	for _, id := range ids {
		if len(parts) == 1 {
			break
		}
		c, ok := o.Element(id).(*ontology.Concept)
		if !ok || c.Definition == "" {
			continue
		}
		parts = append(parts, id+": "+firstSentence(c.Definition))
	}
	if len(parts) == 0 {
		return ""
	}
	return "Terms (s247cli explain <term>): " + strings.Join(parts, " ")
}

func firstSentence(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if i := strings.Index(s, ". "); i >= 0 {
		s = s[:i+1]
	}
	if len(s) > 160 {
		s = s[:157] + "..."
	}
	return s
}

// mcpResult is a tools/call result.
type mcpResult struct {
	Content []mcpContent `json:"content"`
	IsError bool         `json:"isError,omitempty"`
}

type mcpContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func textResult(isErr bool, texts ...string) *mcpResult {
	r := &mcpResult{IsError: isErr}
	for _, t := range texts {
		if t != "" {
			r.Content = append(r.Content, mcpContent{Type: "text", Text: t})
		}
	}
	if len(r.Content) == 0 {
		r.Content = []mcpContent{{Type: "text", Text: "{}"}}
	}
	return r
}

func toolError(e *output.Error) *mcpResult {
	e.Hint = mcpHint(e.Hint)
	b, _ := output.Marshal(map[string]any{"error": e, "exit": e.Exit}, false)
	return textResult(true, strings.TrimSpace(string(b)))
}

// argv turns tool arguments into a command line: path, server-wide global
// flags, --flag=value pairs, then "--" and the positional arguments (so an
// argument can never be read as a flag).
func (t *mcpTool) argv(in map[string]any, global []string, allowWrites bool) ([]string, error) {
	out := append(append([]string{}, t.path...), global...)
	known := map[string]bool{}
	for _, a := range t.args {
		known[a.name] = true
	}
	for _, f := range t.flags {
		known[f.name] = true
	}
	keys := make([]string, 0, len(in))
	for k := range in {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if k == "expect" && t.write {
			continue
		}
		if !known[k] {
			return nil, output.Usage("unknown argument %q for tool %s", k, t.Name)
		}
	}
	if exp, ok := in["expect"]; ok && t.write {
		if !allowWrites {
			return nil, output.Errorf(output.ExitUsage, "writes_disabled", "start the server with s247cli mcp --allow-writes to apply changes; without expect the tool returns a dry run",
				"this MCP server only runs write tools as dry runs; nothing was sent")
		}
		s, err := scalar(exp)
		if err != nil || strings.TrimSpace(s) == "" {
			return nil, output.Usage("expect must be the plan_hash string from the dry run")
		}
		out = append(out, "--yes", "--expect="+s)
	}
	for _, f := range t.flags {
		v, ok := in[f.name]
		if !ok || v == nil {
			continue
		}
		switch f.kind {
		case "bool":
			b, isBool := v.(bool)
			if !isBool {
				return nil, output.Usage("%s must be true or false", f.name)
			}
			out = append(out, "--"+f.name+"="+strconv.FormatBool(b))
		case "stringSlice", "stringArray", "intSlice", "uintSlice":
			list, isList := v.([]any)
			if !isList {
				list = []any{v}
			}
			for _, item := range list {
				s, err := scalar(item)
				if err != nil {
					return nil, output.Usage("%s: %s", f.name, err)
				}
				out = append(out, "--"+f.name+"="+s)
			}
		default:
			s, err := scalar(v)
			if err != nil {
				return nil, output.Usage("%s: %s", f.name, err)
			}
			out = append(out, "--"+f.name+"="+s)
		}
	}
	var pos []string
	missing := false
	for _, a := range t.args {
		v, ok := in[a.name]
		if !ok || v == nil {
			if a.required {
				return nil, output.Usage("missing required argument %q", a.name)
			}
			missing = true
			continue
		}
		if missing {
			return nil, output.Usage("argument %q needs the arguments before it", a.name)
		}
		if a.variadic {
			list, isList := v.([]any)
			if !isList {
				list = []any{v}
			}
			for _, item := range list {
				s, err := scalar(item)
				if err != nil {
					return nil, output.Usage("%s: %s", a.name, err)
				}
				pos = append(pos, s)
			}
			continue
		}
		s, err := scalar(v)
		if err != nil {
			return nil, output.Usage("%s: %s", a.name, err)
		}
		pos = append(pos, s)
	}
	if len(pos) > 0 {
		out = append(out, "--")
		out = append(out, pos...)
	}
	return out, nil
}

// scalar renders a JSON scalar as command-line text. Numbers stay as sent
// (json.Number), so long IDs keep every digit.
func scalar(v any) (string, error) {
	switch x := v.(type) {
	case string:
		return x, nil
	case json.Number:
		return x.String(), nil
	case bool:
		return strconv.FormatBool(x), nil
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), nil
	}
	return "", fmt.Errorf("want a string or number, got %T", v)
}

// run executes the command in-process with buffers for stdout and stderr,
// in agent mode with JSON output.
func (s *mcpServer) run(ctx context.Context, t *mcpTool, in map[string]any) *mcpResult {
	argv, err := t.argv(in, s.global, s.allowWrites)
	if err != nil {
		return toolError(output.AsError(err))
	}
	var stdout, stderr bytes.Buffer
	deps := *s.deps
	deps.Stdout, deps.Stderr, deps.Stdin = &stdout, &stderr, bytes.NewReader(nil)
	deps.IsTTY = func() bool { return false }
	parent := s.deps.Env
	deps.Env = func(k string) string {
		switch k {
		case "S247_AGENT":
			return "1"
		case "S247_OUTPUT":
			return "json"
		}
		return parent(k)
	}
	code := Execute(ctx, &deps, argv)
	body := strings.TrimSpace(stdout.String())
	errLines := strings.TrimSpace(stderr.String())
	if code == output.ExitOK {
		return textResult(false, body, errLines)
	}
	e := lastError(errLines, code)
	if code == output.ExitConfirm && e.Code == "needs_confirmation" && t.write {
		return textResult(false, body, s.dryRunNote(t, body))
	}
	return toolError(e)
}

func (s *mcpServer) dryRunNote(t *mcpTool, body string) string {
	var doc struct {
		Data struct {
			PlanHash string `json:"plan_hash"`
		} `json:"data"`
	}
	_ = json.Unmarshal([]byte(body), &doc)
	note := map[string]any{"dry_run": true, "sent": false, "plan_hash": doc.Data.PlanHash}
	if s.allowWrites {
		note["next"] = fmt.Sprintf("review the plan; to apply it call %s again with the same arguments and expect=%q", t.Name, doc.Data.PlanHash)
	} else {
		note["next"] = "writes are disabled on this MCP server (dry runs only); to apply, run the shown command yourself with --yes --expect, or restart the server with --allow-writes"
	}
	b, _ := output.Marshal(note, false)
	return strings.TrimSpace(string(b))
}

// lastError reads the {"error":...} document from the last stderr line.
func lastError(stderr string, code int) *output.Error {
	lines := strings.Split(stderr, "\n")
	var doc struct {
		Error *output.Error `json:"error"`
	}
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &doc); err == nil && doc.Error != nil {
		doc.Error.Exit = code
		return doc.Error
	}
	msg := stderr
	if msg == "" {
		msg = fmt.Sprintf("command failed with exit code %d", code)
	}
	return &output.Error{Code: "error", Message: msg, Exit: code}
}

// mcpHint rewrites command-line hints into tool terms.
func mcpHint(h string) string {
	switch {
	case h == "run with --help":
		return "check the tool's inputSchema"
	case strings.Contains(h, "--yes --expect "):
		return strings.Replace(h, "re-run with --yes --expect ", "call the tool again with expect=", 1)
	case strings.Contains(h, "--expect "):
		return strings.Replace(h, "re-run with --expect ", "call the tool again with expect=", 1)
	}
	return h
}
