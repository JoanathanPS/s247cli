package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetSendsHeadersAndUnwrapsEnvelope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Zoho-oauthtoken tok1" {
			t.Errorf("auth header %q", got)
		}
		if got := r.Header.Get("Accept"); got != "application/json; version=2.0" {
			t.Errorf("accept header %q", got)
		}
		if r.URL.Path != "/api/monitors/status/count" || r.URL.Query().Get("x") != "1" {
			t.Errorf("url %s", r.URL)
		}
		_, _ = w.Write([]byte(`{"code":0,"message":"success","data":{"up":{"count":3}}}`))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL + "/api", Token: func(context.Context, bool) (string, error) { return "tok1", nil }}
	data, err := c.Get(context.Background(), "/monitors/status/count", url.Values{"x": {"1"}})
	if err != nil || string(data) != `{"up":{"count":3}}` {
		t.Fatalf("data=%s err=%v", data, err)
	}
}

func TestGetRefreshesOnceOn401(t *testing.T) {
	var calls, forced int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		if r.Header.Get("Authorization") != "Zoho-oauthtoken new" {
			w.WriteHeader(401)
			_, _ = w.Write([]byte(`{"code":401,"message":"invalid oauth token"}`))
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"data":[]}`))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Token: func(_ context.Context, force bool) (string, error) {
		if force {
			atomic.AddInt32(&forced, 1)
			return "new", nil
		}
		return "old", nil
	}}
	if _, err := c.Get(context.Background(), "x", nil); err != nil {
		t.Fatal(err)
	}
	if calls != 2 || forced != 1 {
		t.Errorf("calls=%d forced=%d", calls, forced)
	}
}

func TestGetErrors(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		wantCode int
		wantHTTP int
	}{
		{"api error code", 200, `{"code":1002,"message":"Monitor does not exist."}`, 1002, 200},
		{"not found", 404, `{"code":1002,"message":"Monitor does not exist."}`, 1002, 404},
		{"not json", 502, `<html>bad gateway</html>`, -1, 502},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()
			c := &Client{BaseURL: srv.URL, Retries: -1, Token: func(context.Context, bool) (string, error) { return "t", nil }}
			_, err := c.Get(context.Background(), "x", nil)
			var ae *Error
			if !errors.As(err, &ae) || ae.Code != tt.wantCode || ae.HTTPStatus != tt.wantHTTP {
				t.Errorf("err=%v", err)
			}
		})
	}
}

func TestGetRetriesOn429(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) < 3 {
			w.WriteHeader(429)
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"data":"ok"}`))
	}))
	defer srv.Close()
	var slept []time.Duration
	c := &Client{BaseURL: srv.URL, Sleep: func(d time.Duration) { slept = append(slept, d) },
		Token: func(context.Context, bool) (string, error) { return "t", nil }}
	data, err := c.Get(context.Background(), "x", nil)
	if err != nil || string(data) != `"ok"` || len(slept) != 2 {
		t.Fatalf("data=%s err=%v slept=%v", data, err, slept)
	}
}

// TestClientIsGETOnly guards the read-only promise: the client exposes only
// GET helpers, and they send only GET with no body.
func TestClientIsGETOnly(t *testing.T) {
	typ := reflect.TypeOf(&Client{})
	var methods []string
	for i := 0; i < typ.NumMethod(); i++ {
		methods = append(methods, typ.Method(i).Name)
	}
	if strings.Join(methods, ",") != "Get,GetVersion" {
		t.Fatalf("Client methods %v: only Get and GetVersion are allowed (s247cli is read-only)", methods)
	}
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method)
		if r.ContentLength > 0 || r.Header.Get("Content-Type") != "" {
			t.Errorf("request has a body or content type")
		}
		_, _ = w.Write([]byte(`{"code":0,"data":{}}`))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Token: func(context.Context, bool) (string, error) { return "t", nil }}
	if _, err := c.Get(context.Background(), "a", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetVersion(context.Background(), "b", url.Values{"q": {"1"}}, "2.1"); err != nil {
		t.Fatal(err)
	}
	if strings.Join(seen, ",") != "GET,GET" {
		t.Errorf("methods sent %v", seen)
	}
}

type memCache map[string]json.RawMessage

func (m memCache) Get(k string) (json.RawMessage, bool) { d, ok := m[k]; return d, ok }
func (m memCache) Put(k string, d json.RawMessage)      { m[k] = d }

func TestClientCacheKeyAndErrors(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path == "/bad" {
			w.WriteHeader(500)
			_, _ = w.Write([]byte(`{"code":1,"message":"x"}`))
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"message":"success","data":{"n":1}}`))
	}))
	defer srv.Close()
	mc := memCache{}
	c := &Client{BaseURL: srv.URL, Retries: 1, Sleep: func(time.Duration) {}, Cache: mc, CacheScope: "p|us",
		Token: func(context.Context, bool) (string, error) { return "tok", nil }}
	for range 2 {
		if _, err := c.Get(context.Background(), "/m", url.Values{"a": {"1"}}); err != nil {
			t.Fatal(err)
		}
	}
	if hits != 1 {
		t.Errorf("hits %d, want 1", hits)
	}
	_, _ = c.Get(context.Background(), "/m", url.Values{"a": {"2"}})
	_, _ = c.GetVersion(context.Background(), "/m", url.Values{"a": {"1"}}, "2.1")
	c.CacheScope = "q|us"
	_, _ = c.Get(context.Background(), "/m", url.Values{"a": {"1"}})
	if hits != 4 || len(mc) != 4 {
		t.Errorf("query, version and scope must change the key: hits %d entries %d", hits, len(mc))
	}
	for k := range mc {
		if strings.Contains(k, "tok") || strings.Contains(k, "/m") {
			t.Errorf("key not a digest: %s", k)
		}
	}
	n := len(mc)
	_, _ = c.Get(context.Background(), "/bad", nil)
	if len(mc) != n {
		t.Error("error response cached")
	}
}

// Error bodies name the code "error_code", and an invalid-data answer (HTTP 500,
// code 1000) is final: it is not retried, while other 5xx answers are.
func TestErrorCodeAndInvalidDataNotRetried(t *testing.T) {
	for _, tt := range []struct {
		name      string
		status    int
		body      string
		wantCode  int
		wantCalls int32
	}{
		{"not found", 404, `{"error_code":1001,"message":"Resource not found."}`, 1001, 1},
		{"invalid data", 500, `{"error_code":1000,"message":"Invalid data provided for the resource - /api/users/1."}`, CodeInvalidData, 1},
		{"other 5xx retried", 500, `{"error_code":9999,"message":"boom"}`, 9999, 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var calls int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()
			c := &Client{BaseURL: srv.URL, Sleep: func(time.Duration) {}, Token: func(context.Context, bool) (string, error) { return "t", nil }}
			_, err := c.Get(context.Background(), "x", nil)
			var ae *Error
			if !errors.As(err, &ae) || ae.Code != tt.wantCode || ae.HTTPStatus != tt.status {
				t.Fatalf("err=%v", err)
			}
			if calls != tt.wantCalls {
				t.Errorf("calls %d, want %d", calls, tt.wantCalls)
			}
		})
	}
}

func TestGetSendsUserAgent(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(`{"code":0,"message":"success","data":{}}`))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, UserAgent: "s247cli/9.9.9 (linux/amd64) ai-agent codex",
		Token: func(context.Context, bool) (string, error) { return "t", nil }}
	if _, err := c.Get(context.Background(), "/monitors", nil); err != nil {
		t.Fatal(err)
	}
	if got != "s247cli/9.9.9 (linux/amd64) ai-agent codex" {
		t.Errorf("User-Agent %q", got)
	}
}
