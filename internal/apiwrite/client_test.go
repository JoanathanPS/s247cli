package apiwrite

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/JoanathanPS/s247cli/internal/api"
)

// TestClientMethods fails on any new method: each write is a reviewed change.
func TestClientMethods(t *testing.T) {
	typ := reflect.TypeOf(&Client{})
	var got []string
	for i := 0; i < typ.NumMethod(); i++ {
		got = append(got, typ.Method(i).Name)
	}
	want := "CreateAutomation,CreateMaintenance,DeleteMaintenance,UpdateAutomation,UpdateMaintenance,UpdateMonitor"
	if strings.Join(got, ",") != want {
		t.Fatalf("Client methods %v, want %s (no generic Post/Put/Delete)", got, want)
	}
}

func TestAllowlist(t *testing.T) {
	var got []string
	for _, e := range Allowed {
		got = append(got, e.String()+" "+e.Version+" "+e.Scope)
	}
	want := []string{
		"POST /maintenance 2.0 Site24x7.Operations.Create",
		"PUT /maintenance/{id} 2.0 Site24x7.Operations.Update",
		"DELETE /maintenance/{id} 2.0 Site24x7.Operations.Delete",
		"POST /it_automation 2.0 Site24x7.Operations.Create",
		"PUT /it_automation/{id} 2.0 Site24x7.Operations.Update",
		"PUT /monitors/{id} 2.1 Site24x7.Admin.Update",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("allowlist\n got %v\nwant %v", got, want)
	}
	if allowed(Endpoint{http.MethodDelete, "/it_automation/{id}", "2.0", "Site24x7.Operations.Delete"}) {
		t.Error("delete automation must not be allowed")
	}
}

type seen struct {
	method, path, accept, ctype, auth string
	body                              map[string]any
}

func server(t *testing.T, status int, resp string) (*httptest.Server, *[]seen) {
	t.Helper()
	var mu sync.Mutex
	var reqs []seen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		s := seen{method: r.Method, path: r.URL.Path, accept: r.Header.Get("Accept"), ctype: r.Header.Get("Content-Type"), auth: r.Header.Get("Authorization")}
		if len(b) > 0 {
			_ = json.Unmarshal(b, &s.body)
		}
		mu.Lock()
		reqs = append(reqs, s)
		mu.Unlock()
		w.WriteHeader(status)
		_, _ = w.Write([]byte(resp))
	}))
	t.Cleanup(srv.Close)
	return srv, &reqs
}

func tok(context.Context, bool) (string, error) { return "w1", nil }

func TestEachWriteSendsItsEndpoint(t *testing.T) {
	srv, reqs := server(t, 200, `{"code":0,"message":"success","data":{"ok":true}}`)
	c := &Client{BaseURL: srv.URL + "/api", Token: tok}
	ctx := context.Background()
	body := map[string]any{"display_name": "x"}
	calls := []func() (json.RawMessage, error){
		func() (json.RawMessage, error) { return c.CreateMaintenance(ctx, body) },
		func() (json.RawMessage, error) { return c.UpdateMaintenance(ctx, "11", body) },
		func() (json.RawMessage, error) { return c.DeleteMaintenance(ctx, "12") },
		func() (json.RawMessage, error) { return c.CreateAutomation(ctx, body) },
		func() (json.RawMessage, error) { return c.UpdateAutomation(ctx, "13", body) },
		func() (json.RawMessage, error) { return c.UpdateMonitor(ctx, "14", body) },
	}
	for _, f := range calls {
		if data, err := f(); err != nil || string(data) != `{"ok":true}` {
			t.Fatalf("data=%s err=%v", data, err)
		}
	}
	want := []string{"POST /api/maintenance 2.0", "PUT /api/maintenance/11 2.0", "DELETE /api/maintenance/12 2.0",
		"POST /api/it_automation 2.0", "PUT /api/it_automation/13 2.0", "PUT /api/monitors/14 2.1"}
	for i, r := range *reqs {
		if got := r.method + " " + r.path + " " + strings.TrimPrefix(r.accept, "application/json; version="); got != want[i] {
			t.Errorf("request %d: %s, want %s", i, got, want[i])
		}
		if r.auth != "Zoho-oauthtoken w1" {
			t.Errorf("auth %q", r.auth)
		}
		if r.method == http.MethodDelete {
			if r.body != nil || r.ctype != "" {
				t.Error("delete sent a body")
			}
		} else if r.body["display_name"] != "x" || !strings.HasPrefix(r.ctype, "application/json") {
			t.Errorf("body %v ctype %q", r.body, r.ctype)
		}
	}
}

func TestBadIDsNeverReachTheServer(t *testing.T) {
	srv, reqs := server(t, 200, `{"code":0,"data":{}}`)
	c := &Client{BaseURL: srv.URL, Token: tok}
	for _, id := range []string{"", "../monitors", "1/2", "12a", "1?x=1", "%2e%2e"} {
		if _, err := c.DeleteMaintenance(context.Background(), id); err == nil {
			t.Errorf("id %q accepted", id)
		}
	}
	if len(*reqs) != 0 {
		t.Errorf("%d requests sent", len(*reqs))
	}
	if _, err := Path(CreateMaintenanceEP, "1"); err == nil {
		t.Error("create with an ID accepted")
	}
}

func TestNoRetryOn5xx(t *testing.T) {
	srv, reqs := server(t, 503, `{"code":1,"message":"busy"}`)
	c := &Client{BaseURL: srv.URL, Token: tok}
	_, err := c.CreateMaintenance(context.Background(), map[string]any{})
	var ae *api.Error
	if !errors.As(err, &ae) || ae.HTTPStatus != 503 || len(*reqs) != 1 {
		t.Fatalf("err=%v requests=%d", err, len(*reqs))
	}
}

func TestRefreshOnceOn401(t *testing.T) {
	srv, reqs := server(t, 401, `{"code":401,"message":"invalid oauth token"}`)
	forced := 0
	c := &Client{BaseURL: srv.URL, Token: func(_ context.Context, force bool) (string, error) {
		if force {
			forced++
		}
		return "w", nil
	}}
	if _, err := c.DeleteMaintenance(context.Background(), "1"); err == nil {
		t.Fatal("want error")
	}
	if len(*reqs) != 2 || forced != 1 {
		t.Errorf("requests=%d forced=%d", len(*reqs), forced)
	}
}
