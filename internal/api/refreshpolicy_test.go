package api_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JoanathanPS/s247cli/internal/api"
	"github.com/JoanathanPS/s247cli/internal/auth"
	"github.com/JoanathanPS/s247cli/internal/zohotest"
)

const bare401 = `{"code":401,"message":"invalid oauth token"}`
const notAuth401 = `{"error_code":1100,"message":"You are not authorized to perform this operation."}`

// rig is a fake accounts server, a stored token of the given age and an API
// client that gets its tokens through auth.Manager like the real CLI.
type rig struct {
	zoho   *zohotest.Server
	mgr    *auth.Manager
	client *api.Client
	hits   atomic.Int32
}

func newRig(t *testing.T, age time.Duration, handler func(w http.ResponseWriter, r *http.Request)) *rig {
	t.Helper()
	r := &rig{zoho: zohotest.New("cid")}
	t.Cleanup(r.zoho.Close)
	access, refresh := r.zoho.Grant("Site24x7.Account.Read")
	store := &auth.FileStore{Path: filepath.Join(t.TempDir(), "credentials.json")}
	now := time.Now()
	if err := store.Save("default", &auth.Token{
		AccessToken: access, RefreshToken: refresh, ExpiresAt: now.Add(time.Hour - age), ObtainedAt: now.Add(-age),
		ClientID: "cid", AccountsServer: r.zoho.URL, DC: "us",
	}); err != nil {
		t.Fatal(err)
	}
	r.mgr = &auth.Manager{Store: store, Profile: "default", Guard: &auth.RefreshGuard{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.hits.Add(1)
		handler(w, req)
	}))
	t.Cleanup(srv.Close)
	r.client = &api.Client{BaseURL: srv.URL, Retries: 1, Sleep: func(time.Duration) {},
		Token: func(ctx context.Context, force bool) (string, error) {
			tok, err := r.mgr.Token(ctx, force)
			if err != nil {
				return "", err
			}
			return tok.AccessToken, nil
		}}
	return r
}

func (r *rig) refreshCalls() int {
	return r.zoho.Calls["token:refresh_token"]
}

func respond401(body string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(401)
		_, _ = w.Write([]byte(body))
	}
}

func apiErr(t *testing.T, err error) *api.Error {
	t.Helper()
	var ae *api.Error
	if !errors.As(err, &ae) {
		t.Fatalf("want *api.Error, got %v", err)
	}
	return ae
}

func TestRepeated401RefreshesOncePerProcess(t *testing.T) {
	r := newRig(t, 5*time.Minute, respond401(notAuth401))
	for i := 0; i < 10; i++ {
		if _, err := r.client.Get(context.Background(), "monitors/1", nil); err == nil {
			t.Fatal("want 401")
		}
	}
	if got := r.refreshCalls(); got != 1 {
		t.Errorf("sequential: %d refreshes, want 1", got)
	}
}

func TestParallel401sShareOneRefresh(t *testing.T) {
	r := newRig(t, 5*time.Minute, respond401(bare401))
	var wg sync.WaitGroup
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = r.client.Get(context.Background(), "monitors/1", nil)
		}()
	}
	wg.Wait()
	if got := r.refreshCalls(); got != 1 {
		t.Errorf("parallel: %d refreshes, want 1", got)
	}
}

func TestParallel401sRecoverWithTheNewToken(t *testing.T) {
	// The server accepts only the refreshed token. Every parallel request
	// starts with the old one and must end up succeeding after one refresh.
	var r *rig
	r = newRig(t, 5*time.Minute, func(w http.ResponseWriter, req *http.Request) {
		tok := strings.TrimPrefix(req.Header.Get("Authorization"), "Zoho-oauthtoken ")
		if !r.zoho.ValidAccess(tok) || r.refreshCalls() == 0 {
			w.WriteHeader(401)
			_, _ = w.Write([]byte(bare401))
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"data":"ok"}`))
	})
	var wg sync.WaitGroup
	var fails atomic.Int32
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := r.client.Get(context.Background(), "x", nil); err != nil {
				fails.Add(1)
			}
		}()
	}
	wg.Wait()
	if fails.Load() != 0 || r.refreshCalls() != 1 {
		t.Errorf("fails=%d refreshes=%d", fails.Load(), r.refreshCalls())
	}
}

func TestFreshTokenIsNotRefreshed(t *testing.T) {
	r := newRig(t, 5*time.Second, respond401(bare401))
	_, err := r.client.Get(context.Background(), "monitors/1", nil)
	ae := apiErr(t, err)
	if r.refreshCalls() != 0 || r.hits.Load() != 1 {
		t.Errorf("refreshes=%d requests=%d, want 0 and 1 (fail at once)", r.refreshCalls(), r.hits.Load())
	}
	if ae.Auth != api.AuthDenied {
		t.Errorf("auth kind %v, want AuthDenied (token is fresh, resource is the problem)", ae.Auth)
	}
}

func TestInvalidTokenAfterRefreshIsAuthInvalid(t *testing.T) {
	r := newRig(t, 5*time.Minute, respond401(bare401))
	_, err := r.client.Get(context.Background(), "monitors/1", nil)
	ae := apiErr(t, err)
	if ae.Auth != api.AuthInvalid || r.refreshCalls() != 1 || r.hits.Load() != 2 {
		t.Errorf("kind=%v refreshes=%d requests=%d", ae.Auth, r.refreshCalls(), r.hits.Load())
	}
}

func TestNotAuthorizedCodeAfterRefreshIsAuthDenied(t *testing.T) {
	r := newRig(t, 5*time.Minute, respond401(notAuth401))
	_, err := r.client.Get(context.Background(), "monitors/1", nil)
	if ae := apiErr(t, err); ae.Auth != api.AuthDenied {
		t.Errorf("kind %v, want AuthDenied for error_code 1100", ae.Auth)
	}
}

func TestOtherCallsWorkedMeansAuthDenied(t *testing.T) {
	r := newRig(t, 5*time.Minute, func(w http.ResponseWriter, req *http.Request) {
		if strings.HasSuffix(req.URL.Path, "/ok") {
			_, _ = w.Write([]byte(`{"code":0,"data":"ok"}`))
			return
		}
		w.WriteHeader(401)
		_, _ = w.Write([]byte(bare401))
	})
	if _, err := r.client.Get(context.Background(), "ok", nil); err != nil {
		t.Fatal(err)
	}
	_, err := r.client.Get(context.Background(), "bad", nil)
	if ae := apiErr(t, err); ae.Auth != api.AuthDenied {
		t.Errorf("kind %v, want AuthDenied: the token worked on /ok", ae.Auth)
	}
}

func TestRateLimit429NeverRefreshes(t *testing.T) {
	r := newRig(t, 5*time.Minute, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(429)
		_, _ = w.Write([]byte(`{"error_code":429,"message":"Too many requests"}`))
	})
	_, err := r.client.Get(context.Background(), "monitors", nil)
	ae := apiErr(t, err)
	if ae.HTTPStatus != 429 || ae.RetryAfter != "30" {
		t.Errorf("%+v", ae)
	}
	if r.refreshCalls() != 0 || r.hits.Load() != 1 {
		t.Errorf("refreshes=%d requests=%d: a Retry-After 429 must not refresh or retry", r.refreshCalls(), r.hits.Load())
	}
}

func TestRateLimit429WithoutRetryAfterUsesShortBackoffOnly(t *testing.T) {
	r := newRig(t, 5*time.Minute, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(429) })
	_, err := r.client.Get(context.Background(), "monitors", nil)
	if ae := apiErr(t, err); ae.HTTPStatus != 429 || ae.RetryAfter != "" {
		t.Errorf("%+v", ae)
	}
	if r.refreshCalls() != 0 || r.hits.Load() != 2 { // Retries: 1
		t.Errorf("refreshes=%d requests=%d", r.refreshCalls(), r.hits.Load())
	}
}

func TestRefreshEndpointRateLimitedIsReportedAndNotRepeated(t *testing.T) {
	r := newRig(t, 5*time.Minute, respond401(bare401))
	r.zoho.SetRateLimit(429, "17")
	var oe *auth.OAuthError
	for i := 0; i < 3; i++ {
		_, err := r.client.Get(context.Background(), "monitors/1", nil)
		if !errors.As(err, &oe) || !oe.RateLimited() || oe.RetryAfter != "17" {
			t.Fatalf("err=%v", err)
		}
	}
	if r.refreshCalls() != 1 {
		t.Errorf("%d token calls, want 1 (failure is remembered)", r.refreshCalls())
	}
	if r.hits.Load() != 3 { // one request per call, no retry after the failed refresh
		t.Errorf("%d API requests, want 3", r.hits.Load())
	}
}

func TestAccessDeniedAnswerWithoutStatus429IsRateLimited(t *testing.T) {
	r := newRig(t, 5*time.Minute, respond401(bare401))
	r.zoho.SetRateLimit(400, "")
	_, err := r.client.Get(context.Background(), "monitors/1", nil)
	var oe *auth.OAuthError
	if !errors.As(err, &oe) || !oe.RateLimited() {
		t.Fatalf("err=%v", err)
	}
}

func TestExplicitRefreshIgnoresThePolicy(t *testing.T) {
	r := newRig(t, 5*time.Second, respond401(bare401))
	if _, err := r.mgr.RefreshNow(context.Background()); err != nil {
		t.Fatal(err)
	}
	if r.refreshCalls() != 1 {
		t.Errorf("%d refreshes", r.refreshCalls())
	}
}
