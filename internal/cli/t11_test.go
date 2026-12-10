package cli

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JoanathanPS/s247cli/internal/auth"
	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/internal/useragent"
)

func checksOf(h *harness) map[string]map[string]any {
	h.t.Helper()
	out := map[string]map[string]any{}
	for _, c := range h.json()["data"].(map[string]any)["checks"].([]any) {
		m := c.(map[string]any)
		out[m["name"].(string)] = m
	}
	return out
}

func TestDoctorAllOK(t *testing.T) {
	h := loggedIn(t)
	h.env["S247_AGENT"] = "1"
	if code := h.run("doctor"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	if h.json()["data"].(map[string]any)["ok"] != true {
		t.Errorf("not ok: %s", h.stdout.String())
	}
	cs := checksOf(h)
	for _, n := range []string{"version", "config", "token_store", "login", "data_center", "network_accounts", "network_api", "api_auth"} {
		if cs[n]["status"] != "ok" {
			t.Errorf("%s: %v", n, cs[n])
		}
	}
	if strings.Contains(h.stdout.String(), "access-") {
		t.Error("doctor leaked a token")
	}
}

func TestDoctorNotLoggedIn(t *testing.T) {
	h := newHarness(t)
	h.env["S247_AGENT"] = "1"
	if code := h.run("doctor"); code != output.ExitAuth {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	cs := checksOf(h)
	if cs["login"]["status"] != "fail" || !strings.Contains(cs["login"]["fix"].(string), "s247cli auth login") {
		t.Errorf("login %v", cs["login"])
	}
	if cs["api_auth"]["status"] != "skip" {
		t.Errorf("api_auth %v", cs["api_auth"])
	}
	if !strings.Contains(h.stderr.String(), "doctor_failed") {
		t.Errorf("stderr %s", h.stderr.String())
	}
	h.env["S247_PROFILE"] = "work"
	h.run("doctor")
	if f := checksOf(h)["login"]["fix"].(string); !strings.Contains(f, "--profile work") {
		t.Errorf("fix %q", f)
	}
}

func TestDoctorNetworkDownAndDCMismatch(t *testing.T) {
	h := loggedIn(t)
	h.env["S247_AGENT"] = "1"
	h.zoho.Close()
	// Accounts server closed: unreachable.
	if code := h.run("doctor", "--timeout", "2s"); code != output.ExitRetry {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	if c := checksOf(h)["network_accounts"]; c["status"] != "fail" || c["fix"] == "" {
		t.Errorf("network_accounts %v", c)
	}

	h2 := loggedIn(t)
	h2.env["S247_AGENT"] = "1"
	h2.env["S247_DC"] = "in" // login was made for "us"
	if code := h2.run("doctor"); code != output.ExitUsage {
		t.Fatalf("exit %d: %s", code, h2.stderr.String())
	}
	if c := checksOf(h2)["data_center"]; c["status"] != "fail" || !strings.Contains(c["fix"].(string), "auth login --dc in") {
		t.Errorf("data_center %v", c)
	}
}

func TestDoctorTableAndSchema(t *testing.T) {
	h := loggedIn(t)
	h.run("-o", "table", "doctor")
	for _, w := range []string{"NAME", "STATUS", "token_store", "api_auth"} {
		if !strings.Contains(h.stdout.String(), w) {
			t.Errorf("table lacks %q:\n%s", w, h.stdout.String())
		}
	}
}

type brokenKeyring struct{}

func (brokenKeyring) Load(string) (*auth.Token, error) { return nil, os.ErrPermission }
func (brokenKeyring) Save(string, *auth.Token) error   { return os.ErrPermission }
func (brokenKeyring) Delete(string) error              { return os.ErrPermission }
func (brokenKeyring) Name() string                     { return "keyring" }

func TestProbeStore(t *testing.T) {
	dir := t.TempDir()
	st := auth.ProbeStore(&auth.AutoStore{Keyring: brokenKeyring{}, File: &auth.FileStore{Path: filepath.Join(dir, "c.json")}})
	if !st.OK || st.Name != "file" || !strings.Contains(st.Detail, "keyring unavailable") {
		t.Errorf("fallback %+v", st)
	}
	blocker := filepath.Join(dir, "f")
	_ = os.WriteFile(blocker, nil, 0o600)
	st = auth.ProbeStore(&auth.AutoStore{Keyring: brokenKeyring{}, File: &auth.FileStore{Path: filepath.Join(blocker, "c.json")}})
	if st.OK {
		t.Errorf("unwritable should fail: %+v", st)
	}
}

func TestWatchRefusesAgentsAndPipes(t *testing.T) {
	h := loggedIn(t)
	for _, tc := range []struct {
		tty   bool
		agent string
	}{{false, "0"}, {true, "1"}} {
		h.tty, h.env["S247_AGENT"] = tc.tty, tc.agent
		if code := h.run("watch"); code != output.ExitUsage || !strings.Contains(h.stderr.String(), "watch_needs_terminal") {
			t.Errorf("tty=%v agent=%s: exit %d %s", tc.tty, tc.agent, code, h.stderr.String())
		}
	}
	h.tty, h.env["S247_AGENT"] = true, "0"
	if code := h.run("watch", "--interval", "1s"); code != output.ExitUsage {
		t.Errorf("short interval: exit %d", code)
	}
}

func TestWatchRefreshesInTerminal(t *testing.T) {
	h := loggedIn(t)
	h.tty, h.env["S247_AGENT"] = true, "0"
	if code := h.run("watch", "--count", "2", "--interval", "5s"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	out := h.stdout.String()
	if strings.Count(out, "\x1b[H\x1b[2J") != 2 || !strings.Contains(out, "Zylker Server") || !strings.Contains(out, "every 5s") {
		t.Errorf("output:\n%s", out)
	}
	if n := len(h.requests()); n != 4 { // counts + current_status, twice
		t.Errorf("%d requests", n)
	}
}

func TestCompletionScripts(t *testing.T) {
	h := newHarness(t)
	for shell, want := range map[string]string{"bash": "_s247cli", "zsh": "#compdef", "powershell": "Register-ArgumentCompleter", "fish": "complete"} {
		if code := h.run("completion", shell); code != 0 || !strings.Contains(h.stdout.String(), want) {
			t.Errorf("%s: exit %d, no %q", shell, code, want)
		}
	}
	h.run("completion", "--help")
	for _, w := range []string{"bash", "zsh", "PowerShell", "$PROFILE", "Invoke-Expression", "compinit"} {
		if !strings.Contains(h.stdout.String(), w) {
			t.Errorf("help lacks %q", w)
		}
	}
	if code := h.run("completion", "tcsh"); code == 0 {
		t.Error("unknown shell accepted")
	}
}

func TestProfilesSeparateLogins(t *testing.T) {
	h := loggedIn(t) // default profile
	h.env["S247_AGENT"] = "1"
	if code := h.run("--profile", "work", "status"); code != output.ExitAuth {
		t.Fatalf("work should not be logged in: exit %d", code)
	}
	if code := h.run("--profile", "work", "auth", "login"); code != 0 {
		t.Fatalf("login exit %d: %s", code, h.stderr.String())
	}
	if _, err := h.store.Load("work"); err != nil {
		t.Errorf("token not stored under work: %v", err)
	}
	if _, err := h.store.Load("default"); err != nil {
		t.Errorf("default login lost: %v", err)
	}
	h.run("--profile", "work", "auth", "logout")
	if _, err := h.store.Load("work"); err == nil {
		t.Error("work still logged in")
	}
	if _, err := h.store.Load("default"); err != nil {
		t.Errorf("logout of work removed default: %v", err)
	}
	// S247_PROFILE and config sections.
	h.env["S247_PROFILE"] = "other"
	h.run("auth", "status")
	if h.stderr.Len() == 0 || !strings.Contains(h.stderr.String(), "not_logged_in") {
		t.Errorf("S247_PROFILE ignored: %s", h.stderr.String())
	}
	if code := h.run("--profile", "bad/name", "status"); code != output.ExitUsage {
		t.Errorf("bad name: exit %d", code)
	}
}

func TestProfilesList(t *testing.T) {
	h := loggedIn(t)
	h.env["S247_AGENT"] = "1"
	cfg := "[profiles.work]\ndc = \"eu\"\n\n[profiles.staging]\ndc = \"in\"\n"
	if err := os.WriteFile(filepath.Join(h.env["S247_CONFIG_DIR"], "config.toml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := h.run("profiles", "list"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	rows := h.json()["data"].([]any)
	got := map[string]map[string]any{}
	for _, r := range rows {
		m := r.(map[string]any)
		got[m["name"].(string)] = m
	}
	if len(got) != 3 || got["default"]["logged_in"] != true || got["default"]["current"] != true || got["work"]["logged_in"] != false {
		t.Errorf("rows %v", rows)
	}
}

func TestConfigProfileSectionUsed(t *testing.T) {
	h := loggedIn(t)
	h.env["S247_AGENT"] = "1"
	cfg := "[profiles.work]\ndc = \"zz\"\n"
	_ = os.WriteFile(filepath.Join(h.env["S247_CONFIG_DIR"], "config.toml"), []byte(cfg), 0o600)
	// "work" has its own (invalid here) dc: proves the section is per profile.
	if code := h.run("--profile", "work", "auth", "login"); code == 0 {
		t.Error("profile dc ignored")
	}
	if code := h.run("status"); code != 0 {
		t.Errorf("default profile affected by work section: %d %s", code, h.stderr.String())
	}
}

func countingAPI(h *harness) *atomic.Int32 {
	n := new(atomic.Int32)
	inner := h.api.Config.Handler
	h.api.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		inner.ServeHTTP(w, r)
	})
	return n
}

func TestCacheOptInAndAgentOff(t *testing.T) {
	h := loggedIn(t)
	h.env["S247_CACHE_DIR"] = t.TempDir()
	h.env["S247_AGENT"] = "0"
	calls := countingAPI(h)

	h.run("status")
	h.run("status")
	if calls.Load() != 4 {
		t.Errorf("cache off by default: %d calls, want 4", calls.Load())
	}
	calls.Store(0)
	h.run("--cache", "status")
	first := h.stdout.String()
	h.run("--cache", "status")
	if calls.Load() != 2 || h.stdout.String() != first {
		t.Errorf("--cache: %d calls (want 2), same output %v", calls.Load(), h.stdout.String() == first)
	}
	// --no-cache bypasses; auth status --verify never uses it.
	calls.Store(0)
	h.run("--cache", "--no-cache", "status")
	h.run("--cache", "auth", "status", "--verify")
	h.run("--cache", "auth", "status", "--verify")
	if calls.Load() != 4 {
		t.Errorf("no-cache/verify: %d calls, want 4", calls.Load())
	}

	// Agents: the flag alone does nothing, S247_CACHE=1 turns it on.
	h.env["S247_AGENT"] = "1"
	calls.Store(0)
	h.run("--cache", "monitors", "list")
	h.run("--cache", "monitors", "list")
	if calls.Load() != 2 {
		t.Errorf("agent with --cache only: %d calls, want 2", calls.Load())
	}
	h.env["S247_CACHE"] = "1"
	calls.Store(0)
	h.run("status", "--all")
	h.run("status", "--all")
	if calls.Load() != 1 { // the status count was cached by the --cache run above; current_status is fetched once
		t.Errorf("agent with S247_CACHE=1: %d calls, want 1", calls.Load())
	}
	h.env["S247_CACHE"] = "0"
	calls.Store(0)
	h.run("--cache", "monitors", "list")
	h.run("--cache", "monitors", "list")
	if calls.Load() != 2 {
		t.Errorf("S247_CACHE=0: %d calls", calls.Load())
	}
}

func TestCacheKeyedByProfileAndExpires(t *testing.T) {
	h := loggedIn(t)
	h.env["S247_CACHE_DIR"] = t.TempDir()
	h.env["S247_AGENT"] = "0"
	h.env["S247_CACHE"] = "1"
	if code := h.run("--profile", "work", "auth", "login"); code != 0 {
		t.Fatal(h.stderr.String())
	}
	calls := countingAPI(h)
	h.run("status", "--all")
	h.run("--profile", "work", "status", "--all")
	if calls.Load() != 4 {
		t.Errorf("profiles must not share entries: %d calls, want 4", calls.Load())
	}
	// Entries are private files.
	files, _ := filepath.Glob(filepath.Join(h.env["S247_CACHE_DIR"], "*.json"))
	if len(files) == 0 {
		t.Fatal("nothing cached")
	}
	if runtimeUnix() {
		if fi, _ := os.Stat(files[0]); fi.Mode().Perm() != 0o600 {
			t.Errorf("mode %v", fi.Mode())
		}
	}
	// Past the TTL the entry is refetched.
	h.env["S247_CACHE_TTL"] = "1s"
	for _, f := range files {
		_ = os.Remove(f)
	}
	calls.Store(0)
	h.run("status", "--all")
	time.Sleep(1100 * time.Millisecond)
	h.run("status", "--all")
	if calls.Load() != 4 {
		t.Errorf("expired entry served: %d calls, want 4", calls.Load())
	}
}

func TestCacheNeverStoresErrors(t *testing.T) {
	h := loggedIn(t)
	h.env["S247_CACHE_DIR"] = t.TempDir()
	h.env["S247_AGENT"] = "0"
	h.env["S247_CACHE"] = "1"
	h.run("monitors", "get", "999")
	h.run("monitors", "get", "999")
	if files, _ := filepath.Glob(filepath.Join(h.env["S247_CACHE_DIR"], "*.json")); len(files) != 0 {
		t.Errorf("error response cached: %v", files)
	}
}

func TestVersionCheck(t *testing.T) {
	run := func(h *harness, handler http.HandlerFunc) map[string]any {
		srv := httptest.NewServer(handler)
		defer srv.Close()
		return runVersionCheck(h, srv.URL)
	}
	h := newHarness(t)
	h.env["S247_AGENT"] = "1"

	old := version
	defer func() { version = old }()
	version = "v0.1.0"
	d := run(h, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v0.2.0","html_url":"https://example.test/r"}`))
	})
	if d["update_available"] != true || d["latest"] != "v0.2.0" {
		t.Errorf("newer: %v", d)
	}
	version = "0.2.0"
	d = run(h, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"tag_name":"v0.2.0"}`)) })
	if d["update_available"] != false || d["note"] != "up to date" {
		t.Errorf("same: %v", d)
	}
	version = "dev"
	d = run(h, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"tag_name":"v0.2.0"}`)) })
	if d["update_available"] != nil || d["latest"] != "v0.2.0" {
		t.Errorf("dev: %v", d)
	}
	d = run(h, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(404) })
	if d["note"] != "no releases published yet" {
		t.Errorf("no releases: %v", d)
	}
	d = run(h, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(403) })
	if !strings.Contains(d["check_error"].(string), "HTTP 403") {
		t.Errorf("rate limit: %v", d)
	}
	// Offline: exit 0 with check_error.
	dead := httptest.NewServer(http.NotFoundHandler())
	url := dead.URL
	dead.Close()
	d = runVersionCheck(h, url)
	if !strings.Contains(d["check_error"].(string), "could not reach GitHub") {
		t.Errorf("offline: %v", d)
	}
	// Plain version makes no network call.
	h.run("version")
	if h.json()["data"].(map[string]any)["latest"] != nil {
		t.Error("version without --check queried GitHub")
	}
}

// runVersionCheck runs "version --check" against a releases URL.
func runVersionCheck(h *harness, url string) map[string]any {
	h.t.Helper()
	deps := &Deps{Stdout: &h.stdout, Stderr: &h.stderr, Env: func(k string) string { return h.env[k] },
		IsTTY: func() bool { return false }, Store: h.store, ReleasesURL: url}
	h.stdout.Reset()
	h.stderr.Reset()
	if code := Execute(h.t.Context(), deps, []string{"version", "--check"}); code != 0 {
		h.t.Fatalf("version --check exit %d: %s", code, h.stderr.String())
	}
	return h.json()["data"].(map[string]any)
}

func TestCompareVersions(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want int
		ok   bool
	}{{"v1.2.3", "1.2.4", -1, true}, {"1.10.0", "1.9.9", 1, true}, {"v1.0.0-rc1", "v1.0.0", 0, true}, {"dev", "v1.0.0", 0, false}} {
		got, ok := compareVersions(tc.a, tc.b)
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s vs %s: %d %v", tc.a, tc.b, got, ok)
		}
	}
}

func runtimeUnix() bool { return filepath.Separator == '/' }

func TestUserAgentOnVersionCheck(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(`{"tag_name":"v0.0.1","html_url":"https://example.invalid/r"}`))
	}))
	defer srv.Close()
	for _, tc := range []struct {
		name   string
		env    map[string]string
		suffix string
	}{
		{"no agent", nil, ""},
		{"detected", map[string]string{"CLAUDECODE": "1"}, " ai-agent claude-code"},
		{"override", map[string]string{"CLAUDECODE": "1", "S247_AGENT_NAME": "My Bot\r\nX: y"}, " ai-agent my-bot-x-y"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			for k, v := range tc.env {
				h.env[k] = v
			}
			got = ""
			runVersionCheck(h, srv.URL)
			want := useragent.Build(version, "")
			if !strings.HasPrefix(got, "s247cli/") || got != want+tc.suffix {
				t.Errorf("User-Agent %q, want %q", got, want+tc.suffix)
			}
		})
	}
}
