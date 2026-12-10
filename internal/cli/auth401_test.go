package cli

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/JoanathanPS/s247cli/internal/api"
	"github.com/JoanathanPS/s247cli/internal/auth"
	"github.com/JoanathanPS/s247cli/internal/output"
)

// ageLogin makes the stored token look d old, so a 401 may refresh it.
func ageLogin(h *harness, d time.Duration) {
	h.t.Helper()
	tok, err := h.store.Load("default")
	if err != nil {
		h.t.Fatal(err)
	}
	tok.ObtainedAt = tok.ObtainedAt.Add(-d)
	if err := h.store.Save("default", tok); err != nil {
		h.t.Fatal(err)
	}
}

func errParts(h *harness) (code, hint, msg string) {
	h.t.Helper()
	var m map[string]map[string]string
	if err := json.Unmarshal(h.stderr.Bytes(), &m); err != nil {
		h.t.Fatalf("stderr is not one JSON error: %v\n%s", err, h.stderr.String())
	}
	e := m["error"]
	return e["code"], e["hint"], e["message"]
}

func TestInvalidTokenHintsAtLogin(t *testing.T) {
	h := t8Harness(t)
	ageLogin(h, 5*time.Minute)
	h.routes["/tags/1"] = `HTTP 401 {"code":401,"message":"invalid oauth token"}`
	if got := h.run("tags", "get", "1"); got != output.ExitAuth {
		t.Fatalf("exit %d: %s", got, h.stderr.String())
	}
	code, hint, _ := errParts(h)
	if code != "auth_rejected" || hint != "run: s247cli auth login" {
		t.Errorf("code=%q hint=%q", code, hint)
	}
	if n := h.zoho.Calls["token:refresh_token"]; n != 1 {
		t.Errorf("%d refreshes, want 1", n)
	}
}

func TestFreshTokenResourceDeniedHintsAtAccess(t *testing.T) {
	h := t8Harness(t)
	h.routes["/tags/1"] = `HTTP 401 {"code":401,"message":"invalid oauth token"}`
	if got := h.run("tags", "get", "1"); got != output.ExitAuth {
		t.Fatalf("exit %d: %s", got, h.stderr.String())
	}
	code, hint, _ := errParts(h)
	if code != "access_denied" || !strings.Contains(hint, "wrong account, wrong data center, or missing scope") {
		t.Errorf("code=%q hint=%q", code, hint)
	}
	if n := h.zoho.Calls["token:refresh_token"]; n != 0 {
		t.Errorf("%d refreshes for a fresh token, want 0", n)
	}
}

func TestRefreshRateLimitedExitsFiveWithoutLoginHint(t *testing.T) {
	h := t8Harness(t)
	ageLogin(h, 5*time.Minute)
	h.routes["/tags/1"] = `HTTP 401 {"code":401,"message":"invalid oauth token"}`
	h.zoho.SetRateLimit(429, "120")
	if got := h.run("tags", "get", "1"); got != output.ExitRetry {
		t.Fatalf("exit %d: %s", got, h.stderr.String())
	}
	code, hint, msg := errParts(h)
	if code != "rate_limited" || !strings.Contains(msg, "retry-after 120 seconds") || strings.Contains(hint, "auth login") {
		t.Errorf("code=%q hint=%q msg=%q", code, hint, msg)
	}
}

func TestAPIErrorMapping(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantExit int
		wantCode string
		inMsg    string
		inHint   string
	}{
		{"429 with date", &api.Error{HTTPStatus: 429, Message: "Too many", RetryAfter: "Wed, 21 Oct 2026 07:28:00 GMT"},
			output.ExitRetry, "rate_limited", "retry-after Wed, 21 Oct 2026 07:28:00 GMT", "retry after Wed"},
		{"429 plain", &api.Error{HTTPStatus: 429, Message: "Too many"}, output.ExitRetry, "rate_limited", "429", "no token refresh"},
		{"401 denied", &api.Error{HTTPStatus: 401, Code: 1100, Message: "You are not authorized. Use Site24x7.Msp.Read scope", Auth: api.AuthDenied},
			output.ExitAuth, "access_denied", "Site24x7.Msp.Read", "no access to this resource"},
		{"401 invalid", &api.Error{HTTPStatus: 401, Message: "bad", Auth: api.AuthInvalid}, output.ExitAuth, "auth_rejected", "bad", "run: s247cli auth login"},
		{"503", &api.Error{HTTPStatus: 503, Message: "busy"}, output.ExitRetry, "temporary", "busy", "retry later"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := output.AsError(apiError(tt.err))
			if e.Exit != tt.wantExit || e.Code != tt.wantCode || !strings.Contains(e.Message, tt.inMsg) || !strings.Contains(e.Hint, tt.inHint) {
				t.Errorf("%+v", e)
			}
		})
	}
}

func TestAuthErrorMapsAccountsRateLimit(t *testing.T) {
	err := authError(&auth.OAuthError{Code: "Access Denied", Description: "You have made too many requests continuously.", RetryAfter: "45"})
	e := output.AsError(err)
	if e.Exit != output.ExitRetry || e.Code != "rate_limited" || !strings.Contains(e.Message, "45 seconds") {
		t.Errorf("%+v", e)
	}
	// A device-flow denial by the user is still an auth error.
	e = output.AsError(authError(&auth.OAuthError{Code: "access_denied"}))
	if e.Exit != output.ExitAuth {
		t.Errorf("%+v", e)
	}
	if errors.Is(err, auth.ErrNotLoggedIn) {
		t.Error("unexpected")
	}
}

func TestWriteAPIErrorKeepsWriteLoginHint(t *testing.T) {
	e := output.AsError(writeAPIError(&api.Error{HTTPStatus: 401, Message: "bad", Auth: api.AuthInvalid}))
	if e.Code != "auth_rejected" || !strings.Contains(e.Hint, "auth login --write") {
		t.Errorf("%+v", e)
	}
	e = output.AsError(writeAPIError(&api.Error{HTTPStatus: 401, Message: "no", Auth: api.AuthDenied}))
	if e.Code != "access_denied" || strings.Contains(e.Hint, "auth login") {
		t.Errorf("%+v", e)
	}
}
