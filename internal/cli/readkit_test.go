package cli

import (
	"strings"
	"testing"

	"github.com/JoanathanPS/s247cli/internal/output"
)

// TestAPIRefusesSecretGETs: the GETs that return keys, tokens or client
// secrets must never reach the server through `api`.
func TestAPIRefusesSecretGETs(t *testing.T) {
	h := loggedIn(t)
	before := len(h.requests())
	for _, p := range []string{
		"jwt", "/jwt", "/api/jwt", "/JWT/",
		"/oauth2_providers/1", "oauth2_providers", "oauth2%5Fproviders/1",
		"integration/slack/1", "/integration", "/Integration/Webhooks/9",
		"msp/integration/webhooks/1", "/api/msp/integration/slack",
	} {
		if code := h.run("api", p, "-o", "json"); code != output.ExitUsage {
			t.Errorf("%s: exit %d, want 2", p, code)
		}
		if !strings.Contains(h.stderr.String(), "secret_get") {
			t.Errorf("%s: stderr %s", p, h.stderr.String())
		}
	}
	if n := len(h.requests()); n != before {
		t.Fatalf("%d secret requests reached the server", n-before)
	}
	// Neighbours with a similar prefix stay allowed.
	for _, p := range []string{"/integrations_report", "/msp/monitors/status", "/jwt_info_report"} {
		if r := refused(p); r != nil {
			t.Errorf("%s refused: %s", p, r.why)
		}
	}
}

func TestApmWindow(t *testing.T) {
	for _, tc := range []struct{ window, date, want string }{
		{"", "", "H"}, {"H3", "", "H3"}, {"hD", "", "hD"}, {"D", "", "D"},
		{"", "2026-12-01", "SD/01.12.2026"}, {"D", "2026-01-31", "SD/31.01.2026"},
	} {
		got, err := apmWindow(tc.window, tc.date)
		if err != nil || got != tc.want {
			t.Errorf("apmWindow(%q,%q) = %q, %v; want %q", tc.window, tc.date, got, err, tc.want)
		}
	}
	for _, tc := range []struct{ window, date string }{{"H/../x", ""}, {"h", ""}, {"3", ""}, {"", "01-12-2026"}, {"", "2026-13-01"}} {
		if _, err := apmWindow(tc.window, tc.date); err == nil || output.AsError(err).Exit != output.ExitUsage {
			t.Errorf("apmWindow(%q,%q): want usage error, got %v", tc.window, tc.date, err)
		}
	}
}

func TestDecodeRecords(t *testing.T) {
	recs, err := decodeRecords([]byte(`[{"a":1},{"a":2}]`), "")
	if err != nil || len(recs) != 2 {
		t.Fatalf("array: %v %v", recs, err)
	}
	recs, err = decodeRecords([]byte(`{"app_list":[{"a":1}]}`), "app_list")
	if err != nil || len(recs) != 1 {
		t.Fatalf("keyed: %v %v", recs, err)
	}
	recs, err = decodeRecords([]byte(`{}`), "app_list")
	if err != nil || recs == nil || len(recs) != 0 {
		t.Fatalf("missing key should be an empty list: %v %v", recs, err)
	}
	if _, err = decodeRecords([]byte(`"x"`), ""); err == nil {
		t.Fatal("a string is not a list")
	}
}
