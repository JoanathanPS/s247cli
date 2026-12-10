package cli

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/JoanathanPS/s247cli/internal/output"
)

// mcpLines encodes messages as newline-delimited JSON-RPC.
func mcpLines(msgs ...any) string {
	var b strings.Builder
	for _, m := range msgs {
		if s, ok := m.(string); ok {
			b.WriteString(s + "\n")
			continue
		}
		j, _ := json.Marshal(m)
		b.Write(j)
		b.WriteByte('\n')
	}
	return b.String()
}

func rpcCall(id int, method string, params any) map[string]any {
	m := map[string]any{"jsonrpc": "2.0", "id": id, "method": method}
	if params != nil {
		m["params"] = params
	}
	return m
}

func toolCall(id int, name string, args map[string]any) map[string]any {
	return rpcCall(id, "tools/call", map[string]any{"name": name, "arguments": args})
}

// mcpSession runs the server over msgs and returns the responses by id.
// Every stdout line must be one JSON-RPC 2.0 message.
func mcpSession(t *testing.T, h *harness, flags []string, msgs ...any) map[float64]map[string]any {
	t.Helper()
	h.stdin = mcpLines(msgs...)
	defer func() { h.stdin = "" }()
	if code := h.run(append([]string{"mcp"}, flags...)...); code != 0 {
		t.Fatalf("mcp exit %d: %s", code, h.stderr.String())
	}
	out := map[float64]map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(h.stdout.String()), "\n") {
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil || m["jsonrpc"] != "2.0" {
			t.Fatalf("stdout line is not a JSON-RPC message: %q", line)
		}
		id, _ := m["id"].(float64)
		out[id] = m
	}
	return out
}

// toolText returns a tools/call result's first text and its isError flag.
func toolText(t *testing.T, resp map[string]any) (string, bool) {
	t.Helper()
	res, ok := resp["result"].(map[string]any)
	if !ok {
		t.Fatalf("no result: %v", resp)
	}
	content := res["content"].([]any)
	isErr, _ := res["isError"].(bool)
	return content[0].(map[string]any)["text"].(string), isErr
}

func toolErr(t *testing.T, resp map[string]any) (code string, exit int) {
	t.Helper()
	text, isErr := toolText(t, resp)
	if !isErr {
		t.Fatalf("want a tool error, got %s", text)
	}
	var doc struct {
		Error struct{ Code, Message, Hint string } `json:"error"`
		Exit  int                                  `json:"exit"`
	}
	if err := json.Unmarshal([]byte(text), &doc); err != nil || doc.Error.Code == "" || doc.Error.Message == "" {
		t.Fatalf("tool error is not {error,exit}: %s", text)
	}
	return doc.Error.Code, doc.Exit
}

func TestMCPHandshake(t *testing.T) {
	h := newHarness(t) // no login needed to talk the protocol
	r := mcpSession(t, h, nil,
		rpcCall(1, "initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test", "version": "1"}}),
		map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"},
		rpcCall(2, "ping", nil),
		rpcCall(3, "initialize", map[string]any{"protocolVersion": "1999-01-01"}),
		rpcCall(4, "resources/list", nil),
		`{"jsonrpc":"2.0","id":5,"method":`,
	)
	init := r[1]["result"].(map[string]any)
	if init["protocolVersion"] != "2025-06-18" {
		t.Errorf("version %v", init["protocolVersion"])
	}
	if ins, _ := init["instructions"].(string); !strings.Contains(ins, "from=Nd") || !strings.Contains(ins, "ends at midnight") {
		t.Errorf("instructions lack the from=Nd guidance: %q", ins)
	}
	if init["serverInfo"].(map[string]any)["name"] != "s247cli" || init["capabilities"].(map[string]any)["tools"] == nil {
		t.Errorf("initialize %v", init)
	}
	if r[2]["result"] == nil || r[2]["error"] != nil {
		t.Errorf("ping %v", r[2])
	}
	if v := r[3]["result"].(map[string]any)["protocolVersion"]; v != mcpVersions[0] {
		t.Errorf("unknown version should fall back to %s, got %v", mcpVersions[0], v)
	}
	if e := r[4]["error"].(map[string]any); e["code"] != float64(rpcMethodNotFound) {
		t.Errorf("unknown method %v", e)
	}
	if e := r[0]["error"].(map[string]any); e["code"] != float64(rpcParseError) {
		t.Errorf("parse error %v", e)
	}
	if len(r) != 5 { // the notification gets no answer
		t.Errorf("%d responses, want 5", len(r))
	}
	if !strings.Contains(h.stderr.String(), "tools on stdio") {
		t.Errorf("startup log should go to stderr: %q", h.stderr.String())
	}
}

func listTools(t *testing.T, h *harness, flags ...string) map[string]map[string]any {
	t.Helper()
	r := mcpSession(t, h, flags, rpcCall(1, "tools/list", nil))
	tools := map[string]map[string]any{}
	for _, x := range r[1]["result"].(map[string]any)["tools"].([]any) {
		tl := x.(map[string]any)
		tools[tl["name"].(string)] = tl
	}
	return tools
}

func TestMCPToolsList(t *testing.T) {
	h := newHarness(t)
	tools := listTools(t, h)
	for _, want := range []string{"investigate", "status", "monitors_list", "monitors_get", "reports_availability", "reports_sla_summary", "dashboards_list", "explain", "maintenance_create", "apply", "status-pages_list"} {
		if tools[want] == nil {
			t.Errorf("tools/list lacks %s", want)
		}
	}
	for name := range tools {
		for _, bad := range []string{"auth", "watch", "completion", "mcp", "profiles", "version", "help"} {
			if name == bad || strings.HasPrefix(name, bad+"_") {
				t.Errorf("tools/list exposes %s", name)
			}
		}
	}
	// Generated from the tree: every other runnable command is a tool.
	root := NewRootCmd(&Deps{Env: func(string) string { return "" }})
	for _, c := range allCommands(root) {
		if c == root || !c.Runnable() || c.Hidden || mcpSkip(root, c) {
			continue
		}
		if name := strings.Join(cmdPath(root, c), "_"); tools[name] == nil {
			t.Errorf("command %q has no tool", name)
		}
	}
	pp := tools["reports_availability"]["inputSchema"].(map[string]any)["properties"].(map[string]any)
	if d, _ := pp["period"].(map[string]any)["description"].(string); !strings.Contains(d, "midnight") || !strings.Contains(d, "--from") {
		t.Errorf("period description lacks the midnight note: %q", d)
	}
	if d, _ := pp["from"].(map[string]any)["description"].(string); !strings.Contains(d, "7d = last 7 days up to now") {
		t.Errorf("from description lacks the up-to-now note: %q", d)
	}
	inv := tools["investigate"]
	schema := inv["inputSchema"].(map[string]any)
	props := schema["properties"].(map[string]any)
	if schema["type"] != "object" || props["monitor_id"] == nil || props["days"].(map[string]any)["type"] != "integer" ||
		props["sections"].(map[string]any)["type"] != "array" {
		t.Errorf("investigate schema %v", schema)
	}
	if req := schema["required"].([]any); len(req) != 1 || req[0] != "monitor_id" {
		t.Errorf("required %v", req)
	}
	if !strings.Contains(tools["monitors_get"]["description"].(string), "Terms (s247cli explain") {
		t.Errorf("monitors_get description lacks ontology terms: %v", tools["monitors_get"]["description"])
	}
	if p := tools["explain"]["inputSchema"].(map[string]any)["properties"].(map[string]any); p["out"] != nil || p["export"] != nil {
		t.Errorf("explain exposes file/export flags: %v", p)
	}
	if tools["automations_map"] != nil {
		t.Error("tools/list exposes the disabled automations_map")
	}
	for _, w := range []string{"maintenance_create", "maintenance_update", "maintenance_delete", "automations_create", "automations_update", "apply"} {
		tl := tools[w]
		p := tl["inputSchema"].(map[string]any)["properties"].(map[string]any)
		for _, hidden := range []string{"yes", "expect", "plan-out"} {
			if p[hidden] != nil {
				t.Errorf("%s exposes %s without --allow-writes", w, hidden)
			}
		}
		if !strings.HasPrefix(tl["description"].(string), "WRITE, dry run only") || tl["annotations"].(map[string]any)["readOnlyHint"] != false {
			t.Errorf("%s not marked as a dry-run write: %v", w, tl["description"])
		}
	}
	if tools["status"]["annotations"].(map[string]any)["readOnlyHint"] != true {
		t.Error("status should be read-only")
	}

	allow := listTools(t, h, "--allow-writes")
	p := allow["maintenance_update"]["inputSchema"].(map[string]any)["properties"].(map[string]any)
	if p["expect"] == nil || p["yes"] != nil {
		t.Errorf("--allow-writes schema %v", p)
	}
}

func TestMCPToolsCallReads(t *testing.T) {
	h := dashboardsHarness(t)
	r := mcpSession(t, h, nil,
		rpcCall(1, "initialize", map[string]any{"protocolVersion": "2025-11-25"}),
		// A long ID sent as a JSON number keeps every digit.
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"monitors_get","arguments":{"monitor_id":123412341234123411}}}`,
		toolCall(3, "dashboards_list", map[string]any{"limit": 1}),
		toolCall(4, "status", nil),
		toolCall(5, "investigate", map[string]any{"monitor_id": "355000002275036", "sections": []string{"history"}}),
	)
	text, isErr := toolText(t, r[2])
	if isErr {
		t.Fatalf("monitors_get: %s", text)
	}
	var got struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(text), &got); err != nil || got.Data["id"] != "123412341234123411" {
		t.Errorf("monitors_get %s", text)
	}
	text, _ = toolText(t, r[3])
	var list struct {
		Data []any       `json:"data"`
		Meta output.Meta `json:"meta"`
	}
	if err := json.Unmarshal([]byte(text), &list); err != nil || len(list.Data) != 1 || !list.Meta.Truncated {
		t.Errorf("dashboards_list limit 1: %s", text)
	}
	if text, isErr := toolText(t, r[4]); isErr || !strings.Contains(text, `"data"`) {
		t.Errorf("status: %s", text)
	}
	if text, isErr := toolText(t, r[5]); isErr || !strings.Contains(text, `"data"`) {
		t.Errorf("investigate: %s", text)
	}
	seen := false
	for _, q := range h.requests() {
		if q.URL == "/monitors/123412341234123411" {
			seen = true
		}
		if q.Method != http.MethodGet {
			t.Errorf("non-GET %s %s", q.Method, q.URL)
		}
	}
	if !seen {
		t.Error("monitors_get did not request the full ID")
	}
}

func TestMCPErrorMapping(t *testing.T) {
	h := dashboardsHarness(t)
	r := mcpSession(t, h, nil,
		toolCall(1, "dashboards_get", map[string]any{"dashboard_id": "999"}),
		toolCall(2, "dashboards_get", map[string]any{"dashboard_id": "../monitors"}),
		toolCall(3, "dashboards_list", map[string]any{"nope": true}),
		toolCall(4, "dashboards_get", nil),
		toolCall(5, "auth_logout", nil),
		toolCall(6, "dashboards_list", map[string]any{"full": "yes"}),
		toolCall(7, "monitors_list", map[string]any{"name": "--full"}),
	)
	if code, exit := toolErr(t, r[1]); exit != output.ExitNotFound || code == "" {
		t.Errorf("missing dashboard: %s exit %d", code, exit)
	}
	for _, id := range []float64{2, 3, 4, 6} {
		if code, exit := toolErr(t, r[id]); exit != output.ExitUsage {
			t.Errorf("call %v: %s exit %d, want 2", id, code, exit)
		}
	}
	text, _ := toolText(t, r[3])
	if !strings.Contains(text, "inputSchema") {
		t.Errorf("usage hint should point at the schema: %s", text)
	}
	if e, ok := r[5]["error"].(map[string]any); !ok || e["code"] != float64(rpcInvalidParams) {
		t.Errorf("auth_logout must be an unknown tool: %v", r[5])
	}
	if text, isErr := toolText(t, r[7]); isErr || strings.Contains(text, `"check_frequency"`) {
		t.Errorf("a value starting with -- must stay a value: %s", text)
	}
	for _, q := range h.requests() {
		if strings.Contains(q.URL, "..") || strings.HasPrefix(q.URL, "/dashboard_views/..") {
			t.Errorf("rejected input reached the API: %s", q.URL)
		}
	}

	// Not logged in: an auth tool error, exit 3.
	h2 := newHarness(t)
	r = mcpSession(t, h2, nil, toolCall(1, "status", nil))
	if code, exit := toolErr(t, r[1]); exit != output.ExitAuth || code != "not_logged_in" {
		t.Errorf("not logged in: %s exit %d", code, exit)
	}
}

func TestMCPWritesAreDryRunOnly(t *testing.T) {
	h, f := writeHarness(t)
	r := mcpSession(t, h, nil,
		toolCall(1, "maintenance_update", map[string]any{"maintenance_id": wMaint, "duration": 45}),
		toolCall(2, "maintenance_update", map[string]any{"maintenance_id": wMaint, "duration": 45, "expect": "abc"}),
		toolCall(3, "maintenance_delete", map[string]any{"maintenance_id": wMaint, "confirm-name": "Weekly by days"}),
		toolCall(4, "maintenance_update", map[string]any{"maintenance_id": wMaint, "yes": true}),
	)
	text, isErr := toolText(t, r[1])
	if isErr || !strings.Contains(text, `"plan_hash"`) || !strings.Contains(text, `"dry_run":true`) {
		t.Fatalf("dry run: %s", text)
	}
	note := r[1]["result"].(map[string]any)["content"].([]any)[1].(map[string]any)["text"].(string)
	if !strings.Contains(note, "writes are disabled") || !strings.Contains(note, `"sent":false`) {
		t.Errorf("dry-run note %s", note)
	}
	if code, exit := toolErr(t, r[2]); code != "writes_disabled" || exit != output.ExitUsage {
		t.Errorf("expect without --allow-writes: %s exit %d", code, exit)
	}
	if _, isErr := toolText(t, r[3]); isErr {
		t.Errorf("delete dry run should succeed")
	}
	if code, _ := toolErr(t, r[4]); code != "usage" {
		t.Errorf("yes is not an input: %s", code)
	}
	if w := f.Writes(); len(w) != 0 {
		t.Fatalf("dry-run-only server sent %d writes: %+v", len(w), w)
	}
}

func TestMCPAllowWritesNeedsExpect(t *testing.T) {
	h, f := writeHarness(t)
	allow := []string{"--allow-writes"}
	r := mcpSession(t, h, allow, toolCall(1, "maintenance_update", map[string]any{"maintenance_id": wMaint, "duration": 45}))
	text, isErr := toolText(t, r[1])
	if isErr {
		t.Fatalf("dry run: %s", text)
	}
	var plan struct {
		Data struct {
			PlanHash string `json:"plan_hash"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(text), &plan); err != nil || plan.Data.PlanHash == "" {
		t.Fatalf("no plan_hash: %s", text)
	}
	if len(f.Writes()) != 0 {
		t.Fatal("a call without expect sent a write")
	}

	r = mcpSession(t, h, allow, toolCall(1, "maintenance_update", map[string]any{"maintenance_id": wMaint, "duration": 45, "expect": "0000"}))
	if code, exit := toolErr(t, r[1]); code != "plan_changed" || exit != output.ExitConfirm {
		t.Errorf("stale expect: %s exit %d", code, exit)
	}
	if text, _ := toolText(t, r[1]); !strings.Contains(text, "expect=") {
		t.Errorf("hint should name expect=: %s", text)
	}
	if len(f.Writes()) != 0 {
		t.Fatal("a stale expect sent a write")
	}

	r = mcpSession(t, h, allow, toolCall(1, "maintenance_update", map[string]any{"maintenance_id": wMaint, "duration": 45, "expect": plan.Data.PlanHash}))
	if text, isErr := toolText(t, r[1]); isErr || !strings.Contains(text, `"applied":true`) {
		t.Fatalf("apply with expect: %s", text)
	}
	if w := f.Writes(); len(w) != 1 || w[0].Method != http.MethodPut {
		t.Errorf("writes %+v", w)
	}
}
