// Package apiwrite is the only code in s247cli that changes Site24x7.
//
// It is kept apart from internal/api, whose Client stays GET-only. The client
// here has one method per allowed write and no generic Post/Put/Delete: every
// request is checked against Allowed (method plus path template) and every ID
// must be all digits. Only the write commands in internal/cli/write_*.go may
// import this package; a test enforces it.
//
// Docs: https://www.site24x7.com/help/api/ (notes in testdata/docs/write_endpoints.md).
package apiwrite

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/JoanathanPS/s247cli/internal/api"
)

// Endpoint is one allowed write: an HTTP method, a path template with {id}
// for the one ID segment, the API version and the OAuth scope it needs.
type Endpoint struct {
	Method  string
	Path    string
	Version string
	Scope   string
}

func (e Endpoint) String() string { return e.Method + " " + e.Path }

// The allowed writes. Adding one is a reviewed change: TestAllowlist and
// TestClientMethods list them exactly.
var (
	CreateMaintenanceEP = Endpoint{http.MethodPost, "/maintenance", "2.0", "Site24x7.Operations.Create"}
	UpdateMaintenanceEP = Endpoint{http.MethodPut, "/maintenance/{id}", "2.0", "Site24x7.Operations.Update"}
	DeleteMaintenanceEP = Endpoint{http.MethodDelete, "/maintenance/{id}", "2.0", "Site24x7.Operations.Delete"}
	CreateAutomationEP  = Endpoint{http.MethodPost, "/it_automation", "2.0", "Site24x7.Operations.Create"}
	UpdateAutomationEP  = Endpoint{http.MethodPut, "/it_automation/{id}", "2.0", "Site24x7.Operations.Update"}
	UpdateMonitorEP     = Endpoint{http.MethodPut, "/monitors/{id}", "2.1", "Site24x7.Admin.Update"}
)

// Allowed lists every request this package can send.
var Allowed = []Endpoint{CreateMaintenanceEP, UpdateMaintenanceEP, DeleteMaintenanceEP, CreateAutomationEP, UpdateAutomationEP, UpdateMonitorEP}

// Client sends the allowed writes to one data center. Token must return a
// token from the write login, never the read login.
type Client struct {
	BaseURL   string
	HTTP      *http.Client
	Token     api.TokenFunc
	UserAgent string

	renewer api.Renewer
}

// CreateMaintenance sends POST /maintenance.
func (c *Client) CreateMaintenance(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	return c.send(ctx, CreateMaintenanceEP, "", body)
}

// UpdateMaintenance sends PUT /maintenance/{id} with the full body.
func (c *Client) UpdateMaintenance(ctx context.Context, id string, body map[string]any) (json.RawMessage, error) {
	return c.send(ctx, UpdateMaintenanceEP, id, body)
}

// DeleteMaintenance sends DELETE /maintenance/{id}.
func (c *Client) DeleteMaintenance(ctx context.Context, id string) (json.RawMessage, error) {
	return c.send(ctx, DeleteMaintenanceEP, id, nil)
}

// CreateAutomation sends POST /it_automation.
func (c *Client) CreateAutomation(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	return c.send(ctx, CreateAutomationEP, "", body)
}

// UpdateAutomation sends PUT /it_automation/{id} with the full body.
func (c *Client) UpdateAutomation(ctx context.Context, id string, body map[string]any) (json.RawMessage, error) {
	return c.send(ctx, UpdateAutomationEP, id, body)
}

// UpdateMonitor sends PUT /monitors/{id} (version 2.1) with the full body.
// s247cli uses it only to change action_ids (automations map).
func (c *Client) UpdateMonitor(ctx context.Context, id string, body map[string]any) (json.RawMessage, error) {
	return c.send(ctx, UpdateMonitorEP, id, body)
}

// allowed reports whether ep is in Allowed.
func allowed(ep Endpoint) bool {
	for _, a := range Allowed {
		if a == ep {
			return true
		}
	}
	return false
}

// validID accepts only digits, so an ID can never change the path.
func validID(id string) bool {
	if id == "" || len(id) > 30 {
		return false
	}
	for _, r := range id {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// Path fills ep's {id}. It fails on a bad ID or a template/ID mismatch.
func Path(ep Endpoint, id string) (string, error) {
	hasID := strings.Contains(ep.Path, "{id}")
	switch {
	case hasID && !validID(id):
		return "", fmt.Errorf("invalid ID %q: must be digits", id)
	case !hasID && id != "":
		return "", fmt.Errorf("%s takes no ID", ep)
	}
	return strings.Replace(ep.Path, "{id}", id, 1), nil
}

// send makes one write request. After a 401 it follows the same refresh rules
// as the read client (api.Renewer: at most one refresh per process, none for a
// fresh token) and retries once; a 401 means the write was not applied. It never
// retries otherwise, and never on 429: a write that may have reached the server
// is not sent twice.
func (c *Client) send(ctx context.Context, ep Endpoint, id string, body map[string]any) (json.RawMessage, error) {
	if !allowed(ep) {
		return nil, fmt.Errorf("write %s is not allowed", ep)
	}
	p, err := Path(ep, id)
	if err != nil {
		return nil, err
	}
	var payload []byte
	if body != nil {
		if payload, err = json.Marshal(body); err != nil {
			return nil, err
		}
	}
	u := strings.TrimRight(c.BaseURL, "/") + p
	tok, err := c.Token(ctx, false)
	if err != nil {
		return nil, err
	}
	refreshTried, skipped, rejected := false, false, ""
	for {
		status, resp, hdr, err := c.do(ctx, ep, u, tok, payload)
		if err != nil {
			return nil, err
		}
		if status == http.StatusUnauthorized && !refreshTried {
			refreshTried, rejected = true, tok
			next, retry, err := c.renewer.Handle401(ctx, c.Token, tok)
			if err != nil {
				return nil, err
			}
			if retry {
				tok = next
				continue
			}
			skipped = true
		}
		var env struct {
			Code      int             `json:"code"`
			ErrorCode int             `json:"error_code"`
			Message   string          `json:"message"`
			Data      json.RawMessage `json:"data"`
		}
		ra := api.RetryAfterOf(hdr)
		if err := json.Unmarshal(resp, &env); err != nil {
			e := &api.Error{HTTPStatus: status, Code: -1, Message: "response is not JSON", RetryAfter: ra}
			if status == http.StatusUnauthorized {
				e.Auth = c.renewer.Classify(0, skipped, tok, rejected)
			}
			return nil, e
		}
		if env.Code == 0 {
			env.Code = env.ErrorCode
		}
		if status >= 300 || env.Code != 0 {
			msg := env.Message
			if msg == "" {
				msg = http.StatusText(status)
			}
			e := &api.Error{HTTPStatus: status, Code: env.Code, Message: msg, RetryAfter: ra}
			if status == http.StatusUnauthorized {
				e.Auth = c.renewer.Classify(env.Code, skipped, tok, rejected)
			}
			return nil, e
		}
		c.renewer.Success(tok)
		return env.Data, nil
	}
}

func (c *Client) do(ctx context.Context, ep Endpoint, u, token string, payload []byte) (int, []byte, http.Header, error) {
	var rd io.Reader
	if payload != nil {
		rd = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, ep.Method, u, rd)
	if err != nil {
		return 0, nil, nil, err
	}
	req.Header.Set("Authorization", "Zoho-oauthtoken "+token)
	req.Header.Set("Accept", "application/json; version="+ep.Version)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json;charset=UTF-8")
	}
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 60 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return 0, nil, nil, fmt.Errorf("calling Site24x7: %w", err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	return resp.StatusCode, b, resp.Header, err
}
