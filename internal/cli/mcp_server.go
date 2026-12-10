package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
)

// MCP protocol versions this server speaks, newest first. A client asking
// for one of these gets it back; any other request gets the newest.
var mcpVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}

// JSON-RPC 2.0 error codes.
const (
	rpcParseError     = -32700
	rpcInvalidRequest = -32600
	rpcMethodNotFound = -32601
	rpcInvalidParams  = -32602
)

// mcpMaxParallel bounds tool calls running at once.
const mcpMaxParallel = 4

const mcpInstructions = `s247cli reads Site24x7 monitoring data. Tools mirror the CLI commands: names are command paths joined by "_" (status, monitors_list, reports_availability, investigate). Results are compact JSON {"data":...,"meta":{"count","truncated"}}; lists default to limit 100. Errors are tool errors with {"error":{"code","message","hint"},"exit"}. For "last N days/hours up to now" pass from=Nd (e.g. 7d) and omit to; period=Nd ends at midnight and misses today. Start with status or monitors_list; use investigate <monitor> for a root-cause summary and explain <term> for what a field means. Write tools return a dry-run plan and send nothing unless the server was started with --allow-writes and the call passes expect=<plan_hash>.`

type mcpServer struct {
	deps        *Deps
	allowWrites bool
	global      []string // --profile, --dc, cache flags of the server invocation
	tools       []*mcpTool
	byName      map[string]*mcpTool

	mu  sync.Mutex // guards writes to out
	out io.Writer
	log io.Writer
}

func newMCPServer(a *app, allowWrites bool) *mcpServer {
	var global []string
	if a.flags.profile != "" {
		global = append(global, "--profile="+a.flags.profile)
	}
	if a.flags.dc != "" {
		global = append(global, "--dc="+a.flags.dc)
	}
	if a.flags.cache {
		global = append(global, "--cache")
	}
	if a.flags.noCache {
		global = append(global, "--no-cache")
	}
	// Walk a separate tree: every call builds its own fresh command tree.
	d := *a.deps
	tools := mcpTools(NewRootCmd(&d), allowWrites)
	s := &mcpServer{deps: a.deps, allowWrites: allowWrites, global: global, tools: tools, byName: map[string]*mcpTool{}}
	for _, t := range tools {
		s.byName[t.Name] = t
	}
	return s
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// serve reads newline-delimited JSON-RPC messages until EOF.
func (s *mcpServer) serve(ctx context.Context, in io.Reader, out, logw io.Writer) error {
	s.out, s.log = out, logw
	mode := "dry runs only"
	if s.allowWrites {
		mode = "applied with expect=<plan_hash>"
	}
	s.logf("s247cli mcp: %d tools on stdio; writes: %s", len(s.tools), mode)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	sem := make(chan struct{}, mcpMaxParallel)
	r := bufio.NewReaderSize(in, 64*1024)
	for {
		line, err := r.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			s.dispatch(ctx, bytes.TrimSpace(line), &wg, sem)
		}
		if err != nil {
			wg.Wait()
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

func (s *mcpServer) dispatch(ctx context.Context, msg []byte, wg *sync.WaitGroup, sem chan struct{}) {
	if msg[0] == '[' { // a batch (protocol 2025-03-26): answer as one array
		var batch []json.RawMessage
		if err := json.Unmarshal(msg, &batch); err != nil || len(batch) == 0 {
			s.send(rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{rpcParseError, "parse error"}})
			return
		}
		var out []rpcResponse
		for _, m := range batch {
			if resp := s.handle(ctx, m); resp != nil {
				out = append(out, *resp)
			}
		}
		if len(out) > 0 {
			s.send(out)
		}
		return
	}
	var peek rpcRequest
	if err := json.Unmarshal(msg, &peek); err == nil && peek.Method == "tools/call" && peek.ID != nil {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; wg.Done() }()
			if resp := s.handle(ctx, msg); resp != nil {
				s.send(*resp)
			}
		}()
		return
	}
	if resp := s.handle(ctx, msg); resp != nil {
		s.send(*resp)
	}
}

// handle answers one message; nil for notifications and responses.
func (s *mcpServer) handle(ctx context.Context, msg []byte) *rpcResponse {
	var req rpcRequest
	if err := json.Unmarshal(msg, &req); err != nil {
		return &rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{rpcParseError, "parse error: " + err.Error()}}
	}
	if req.Method == "" {
		if req.ID != nil && !hasKey(msg, "result") && !hasKey(msg, "error") {
			return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{rpcInvalidRequest, "missing method"}}
		}
		return nil // a response to a server request; we send none
	}
	if req.ID == nil { // notification: initialized, cancelled, ...
		return nil
	}
	resp := &rpcResponse{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &p)
		resp.Result = map[string]any{
			"protocolVersion": negotiateVersion(p.ProtocolVersion),
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "s247cli", "version": version},
			"instructions":    mcpInstructions,
		}
	case "ping":
		resp.Result = map[string]any{}
	case "tools/list":
		resp.Result = map[string]any{"tools": s.tools}
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil || p.Name == "" {
			resp.Error = &rpcError{rpcInvalidParams, "tools/call needs a tool name"}
			return resp
		}
		t := s.byName[p.Name]
		if t == nil {
			resp.Error = &rpcError{rpcInvalidParams, fmt.Sprintf("unknown tool %q", p.Name)}
			return resp
		}
		args := map[string]any{}
		if len(p.Arguments) > 0 && string(p.Arguments) != "null" {
			dec := json.NewDecoder(bytes.NewReader(p.Arguments))
			dec.UseNumber()
			if err := dec.Decode(&args); err != nil {
				resp.Error = &rpcError{rpcInvalidParams, "arguments must be a JSON object"}
				return resp
			}
		}
		resp.Result = s.run(ctx, t, args)
	default:
		resp.Error = &rpcError{rpcMethodNotFound, "method not found: " + req.Method}
	}
	return resp
}

func hasKey(msg []byte, key string) bool {
	var m map[string]json.RawMessage
	if json.Unmarshal(msg, &m) != nil {
		return false
	}
	_, ok := m[key]
	return ok
}

func negotiateVersion(asked string) string {
	for _, v := range mcpVersions {
		if v == asked {
			return v
		}
	}
	return mcpVersions[0]
}

// send writes one message as a single line. Only protocol messages go to out.
func (s *mcpServer) send(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		s.logf("s247cli mcp: cannot encode a response: %v", err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, _ = s.out.Write(append(b, '\n'))
}

func (s *mcpServer) logf(format string, args ...any) {
	if s.log != nil {
		_, _ = fmt.Fprintln(s.log, strings.TrimSpace(fmt.Sprintf(format, args...)))
	}
}
