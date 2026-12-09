package cli

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JoanathanPS/s247cli/internal/auth"
)

const fakeSecret = "fake-client-secret-for-tests"

func (h *harness) writeClientFile(path, id, secret string) {
	h.t.Helper()
	body := `{"client_id":"` + id + `","client_secret":"` + secret + `"}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		h.t.Fatal(err)
	}
}

// noSecretOnDisk fails when the secret appears in the token store or in config.toml.
func (h *harness) noSecretOnDisk(secret string) {
	h.t.Helper()
	dir := h.env["S247_CONFIG_DIR"]
	for _, name := range []string{"credentials.json", "config.toml"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err == nil && strings.Contains(string(b), secret) {
			h.t.Errorf("secret written to %s", name)
		}
	}
}

func TestLoginClientFileFlagFullCycle(t *testing.T) {
	h := newHarness(t)
	h.zoho.ClientSecret = fakeSecret
	delete(h.env, "S247_CLIENT_ID")
	file := filepath.Join(t.TempDir(), "client.json")
	h.writeClientFile(file, "test-client", fakeSecret)

	if code := h.run("auth", "login", "--client-file", file); code != 0 {
		t.Fatalf("login exit %d: %s", code, h.stderr.String())
	}
	h.noSecretOnDisk(fakeSecret)

	// No file reachable now: refresh needs the secret and Zoho refuses.
	if code := h.run("auth", "refresh"); code == 0 {
		t.Fatal("refresh without the client file should fail for a confidential client")
	}
	// Put the file where auto-load finds it: refresh and revoke read it at use time.
	h.writeClientFile(filepath.Join(h.env["S247_CONFIG_DIR"], auth.ClientFileName), "test-client", fakeSecret)
	if code := h.run("auth", "refresh"); code != 0 {
		t.Fatalf("refresh exit %d: %s", code, h.stderr.String())
	}
	if code := h.run("auth", "logout"); code != 0 || h.json()["data"].(map[string]any)["revoked"] != true {
		t.Fatalf("logout %d %s %s", code, h.stdout.String(), h.stderr.String())
	}
	h.noSecretOnDisk(fakeSecret)
	if strings.Contains(h.stdout.String()+h.stderr.String(), fakeSecret) {
		t.Error("secret printed")
	}
}

func TestLoginAutoLoadsClientFile(t *testing.T) {
	h := newHarness(t)
	delete(h.env, "S247_CLIENT_ID")
	if code := h.run("auth", "login"); code != 3 {
		t.Fatalf("without a file exit %d", code)
	}
	h.writeClientFile(filepath.Join(h.env["S247_CONFIG_DIR"], auth.ClientFileName), "test-client", "")
	if code := h.run("auth", "login"); code != 0 {
		t.Fatalf("auto file exit %d: %s", code, h.stderr.String())
	}
}

func TestClientIDOverridesFile(t *testing.T) {
	h := newHarness(t)
	h.writeClientFile(filepath.Join(h.env["S247_CONFIG_DIR"], auth.ClientFileName), "other-client", "")
	// env S247_CLIENT_ID=test-client beats the file's other-client.
	if code := h.run("auth", "login"); code != 0 {
		t.Fatalf("env override exit %d: %s", code, h.stderr.String())
	}
	if tok, _ := h.store.Load("default"); tok.ClientID != "test-client" {
		t.Errorf("client id %q, want the env one", tok.ClientID)
	}
	// flag beats env.
	delete(h.env, "S247_CLIENT_ID")
	h.writeClientFile(filepath.Join(h.env["S247_CONFIG_DIR"], auth.ClientFileName), "other-client", "")
	if code := h.run("auth", "login", "--client-id", "test-client"); code != 0 {
		t.Fatalf("flag override exit %d: %s", code, h.stderr.String())
	}
}

func TestClientFileErrors(t *testing.T) {
	h := newHarness(t)
	if code := h.run("auth", "login", "--client-file", filepath.Join(t.TempDir(), "missing.json")); code == 0 {
		t.Error("missing explicit file must fail")
	}
	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := h.run("auth", "login", "--client-file", bad); code == 0 {
		t.Error("file without client_id must fail")
	}
}

// fakeProvider is a stand-in for Zoho OAuth. If commands only depend on
// auth.Provider, every auth command works with it and no Zoho code runs.
type fakeProvider struct {
	tok                     *auth.Token
	logins, refreshes, outs int
	lastReq                 auth.LoginRequest
}

func (f *fakeProvider) Login(_ context.Context, r auth.LoginRequest) (*auth.Token, error) {
	f.logins++
	f.lastReq = r
	f.tok = &auth.Token{AccessToken: "fake-access", DC: "us", Flow: "fake"}
	return f.tok, nil
}
func (f *fakeProvider) Current() (*auth.Token, string, error) {
	if f.tok == nil {
		return nil, "", auth.ErrNotLoggedIn
	}
	return f.tok, "fakestore", nil
}
func (f *fakeProvider) Token(context.Context, bool) (*auth.Token, error) {
	if f.tok == nil {
		return nil, auth.ErrNotLoggedIn
	}
	return f.tok, nil
}
func (f *fakeProvider) Refresh(context.Context) (*auth.Token, error) {
	f.refreshes++
	return f.tok, nil
}
func (f *fakeProvider) Logout(context.Context, auth.LogoutRequest) (auth.LogoutResult, error) {
	f.outs++
	was := f.tok != nil
	f.tok = nil
	return auth.LogoutResult{WasLoggedIn: was, Revoked: was}, nil
}
func (f *fakeProvider) StoreName() string { return "fakestore" }

func TestCommandsWorkWithAnotherProvider(t *testing.T) {
	h := newHarness(t)
	fp := &fakeProvider{}
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Zoho-oauthtoken fake-access" {
			w.WriteHeader(401)
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"message":"success","data":{"up":{"count":1}}}`))
	}))
	defer apiSrv.Close()
	run := func(args ...string) int {
		h.stdout.Reset()
		h.stderr.Reset()
		return Execute(context.Background(), &Deps{
			Stdout: &h.stdout, Stderr: &h.stderr, Provider: fp, APIURL: apiSrv.URL,
			Env:   func(k string) string { return h.env[k] },
			IsTTY: func() bool { return false },
		}, args)
	}
	if code := run("auth", "status"); code != 3 {
		t.Fatalf("status before login: %d", code)
	}
	if code := run("auth", "login", "--client-file", "x.json", "--dc", "in"); code != 0 || fp.logins != 1 {
		t.Fatalf("login %d %s", code, h.stderr.String())
	}
	if fp.lastReq.ClientFile != "x.json" || fp.lastReq.DC.Code != "in" {
		t.Errorf("request not passed through: %+v", fp.lastReq)
	}
	if code := run("auth", "status", "--verify"); code != 0 || h.json()["data"].(map[string]any)["token_store"] != "fakestore" {
		t.Fatalf("status %d %s %s", code, h.stdout.String(), h.stderr.String())
	}
	if code := run("auth", "refresh"); code != 0 || fp.refreshes != 1 {
		t.Fatalf("refresh %d", code)
	}
	if code := run("api", "monitors/status/count"); code != 0 {
		t.Fatalf("api %d %s", code, h.stderr.String())
	}
	if code := run("auth", "logout"); code != 0 || fp.outs != 1 {
		t.Fatalf("logout %d", code)
	}
}

// Commands may reach authentication only through auth.Provider. Only root.go
// (the composition root) may name the Zoho implementation or the stores.
func TestCommandsUseOnlyTheProviderInterface(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	banned := []string{"auth.Zoho", "auth.Manager", "auth.Store", "auth.Login(", "auth.FileStore", "auth.KeyringStore", "deps.Store"}
	for _, f := range files {
		if f == "root.go" || strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range banned {
			if strings.Contains(string(b), w) {
				t.Errorf("%s uses %s; go through auth.Provider", f, w)
			}
		}
	}
}
