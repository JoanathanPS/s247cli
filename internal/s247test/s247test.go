// Package s247test is an in-memory fake of the Site24x7 endpoints the write
// commands touch: maintenance (list, get, create, update, delete), IT
// automation (get, create, update) and monitors (get, update). It checks the
// OAuth scope of every request, so tests can prove reads use the read token
// and writes the write token. It never talks to Site24x7.
package s247test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

// Request is one request the fake saw.
type Request struct {
	Method string
	Path   string
	Accept string
	Scope  string // scope string of the token used
	Body   map[string]any
}

// Server is an http.Handler. Mount it behind something that checks tokens,
// or set ScopeOf so it can look them up itself.
type Server struct {
	// ScopeOf returns the scope string granted to an access token.
	ScopeOf func(token string) string
	// DropOnWrite lists body keys the fake silently ignores on create and
	// update, to simulate a write the read-back does not confirm.
	DropOnWrite []string

	mu       sync.Mutex
	seq      int
	data     map[string]map[string]map[string]any // kind -> id -> record
	requests []Request
}

// Kinds of stored records.
const (
	Maintenance = "maintenance"
	Automation  = "it_automation"
	Monitor     = "monitors"
)

// New returns an empty fake.
func New(scopeOf func(string) string) *Server {
	return &Server{ScopeOf: scopeOf, seq: 900000000000000, data: map[string]map[string]map[string]any{
		Maintenance: {}, Automation: {}, Monitor: {},
	}}
}

// Seed stores a record under id (a deep copy).
func (s *Server) Seed(kind, id string, rec map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[kind][id] = clone(rec)
}

// Record returns a copy of a stored record, or nil.
func (s *Server) Record(kind, id string) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.data[kind][id]; ok {
		return clone(r)
	}
	return nil
}

// Count is how many records of kind exist.
func (s *Server) Count(kind string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.data[kind])
}

// Requests returns every request so far.
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.requests...)
}

// Writes returns the non-GET requests so far.
func (s *Server) Writes() []Request {
	var out []Request
	for _, r := range s.Requests() {
		if r.Method != http.MethodGet {
			out = append(out, r)
		}
	}
	return out
}

func clone(m map[string]any) map[string]any {
	b, _ := json.Marshal(m)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	return out
}

func reply(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json;charset=UTF-8")
	w.WriteHeader(status)
	if status >= 300 {
		_ = json.NewEncoder(w).Encode(data)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "message": "success", "data": data})
}

func fail(w http.ResponseWriter, status, code int, msg string) {
	reply(w, status, map[string]any{"code": code, "message": msg})
}

// writeScope is the scope each method needs per kind.
func writeScope(kind, method string) string {
	switch {
	case kind == Monitor && method == http.MethodPut:
		return "Site24x7.Admin.Update"
	case method == http.MethodPost:
		return "Site24x7.Operations.Create"
	case method == http.MethodPut:
		return "Site24x7.Operations.Update"
	case method == http.MethodDelete:
		return "Site24x7.Operations.Delete"
	}
	return ""
}

func hasScope(granted, want string) bool {
	for _, s := range strings.FieldsFunc(granted, func(r rune) bool { return r == ',' || r == ' ' }) {
		if s == want {
			return true
		}
	}
	return false
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Zoho-oauthtoken ")
	scope := ""
	if s.ScopeOf != nil {
		scope = s.ScopeOf(tok)
	}
	req := Request{Method: r.Method, Path: r.URL.Path, Accept: r.Header.Get("Accept"), Scope: scope}
	if b, _ := io.ReadAll(r.Body); len(b) > 0 {
		if err := json.Unmarshal(b, &req.Body); err != nil {
			s.log(req)
			fail(w, 400, 1001, "body is not a JSON object")
			return
		}
	}
	s.log(req)

	segs := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(segs) > 0 && segs[0] == "api" {
		segs = segs[1:]
	}
	if len(segs) == 0 || len(segs) > 2 {
		fail(w, 404, 1002, "Invalid URL")
		return
	}
	kind, id := segs[0], ""
	if len(segs) == 2 {
		id = segs[1]
	}
	if _, ok := s.data[kind]; !ok {
		fail(w, 404, 1002, "Invalid URL")
		return
	}
	if r.Method == http.MethodGet {
		// A write-only token has no read scope and cannot read.
		if !strings.Contains(scope, ".Read") {
			fail(w, 403, 401, "OAuth scope does not allow this operation")
			return
		}
		s.get(w, kind, id)
		return
	}
	if !hasScope(scope, writeScope(kind, r.Method)) {
		fail(w, 403, 401, "OAuth scope does not allow this operation")
		return
	}
	switch {
	case r.Method == http.MethodPost && id == "" && kind != Monitor:
		s.create(w, kind, req.Body)
	case r.Method == http.MethodPut && id != "":
		s.update(w, kind, id, req.Body)
	case r.Method == http.MethodDelete && id != "" && kind == Maintenance:
		s.delete(w, kind, id)
	default:
		fail(w, 405, 1003, "method not allowed")
	}
}

func (s *Server) log(r Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, r)
}

func (s *Server) get(w http.ResponseWriter, kind, id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == "" {
		list := []map[string]any{}
		for _, rec := range s.data[kind] {
			list = append(list, clone(rec))
		}
		reply(w, 200, list)
		return
	}
	rec, ok := s.data[kind][id]
	if !ok {
		fail(w, 404, 1150, "Resource not found.")
		return
	}
	reply(w, 200, clone(rec))
}

func idKey(kind string) string {
	switch kind {
	case Maintenance:
		return "maintenance_id"
	case Automation:
		return "action_id"
	}
	return "monitor_id"
}

func (s *Server) drop(body map[string]any) map[string]any {
	out := clone(body)
	for _, k := range s.DropOnWrite {
		delete(out, k)
	}
	return out
}

func (s *Server) create(w http.ResponseWriter, kind string, body map[string]any) {
	if body["display_name"] == nil && body["action_name"] == nil {
		fail(w, 400, 1001, "display name is mandatory")
		return
	}
	if kind == Maintenance && fmt.Sprint(body["selection_type"]) == "0" {
		fail(w, 400, 1001, "All Monitors resource segmentation not supported")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	id := fmt.Sprint(s.seq)
	rec := s.drop(body)
	rec[idKey(kind)] = id
	if kind == Maintenance {
		rec["maintenance_status"] = "V"
	}
	s.data[kind][id] = rec
	reply(w, 200, clone(rec))
}

func (s *Server) update(w http.ResponseWriter, kind, id string, body map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[kind][id]; !ok {
		fail(w, 404, 1150, "Resource not found.")
		return
	}
	// PUT replaces the record, as the docs describe (full body).
	rec := s.drop(body)
	rec[idKey(kind)] = id
	s.data[kind][id] = rec
	reply(w, 200, clone(rec))
}

func (s *Server) delete(w http.ResponseWriter, kind, id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.data[kind][id]
	if !ok {
		fail(w, 404, 1150, "Resource not found.")
		return
	}
	delete(s.data[kind], id)
	reply(w, 200, map[string]any{"resource_name": rec["display_name"]})
}
