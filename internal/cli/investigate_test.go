package cli

import (
	"net/http"
	"strings"
	"testing"

	"github.com/JoanathanPS/s247cli/internal/investigate"
)

// investigateHarness routes every endpoint investigate reads to its docs fixture.
func investigateHarness(t *testing.T) *harness {
	h := loggedIn(t)
	for path, f := range map[string]string{
		"/reports/outage/123412341234123411":        "report_outage.json",
		"/threshold_profiles/123412341234123414":    "threshold_profile.json",
		"/notification_profiles/123412341234123413": "notification_profile.json",
		"/user_groups/123412341234123415":           "user_group.json",
		"/third_party_services":                     "third_party_services.json",
		"/mute_alerts":                              "mute_alerts.json",
		"/audit_logs":                               "audit_logs.json",
		"/it_automation":                            "it_automation.json",
		"/it_automation/log_report":                 "it_automation_log_report.json",
		"/maintenance":                              "maintenance.json",
	} {
		h.routes[path] = docFixture(t, f)
	}
	h.env["S247_AGENT"] = "1"
	return h
}

func TestInvestigateJSON(t *testing.T) {
	h := investigateHarness(t)
	if code := h.run("investigate", "123412341234123411"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	data := h.json()["data"].(map[string]any)
	if tg := data["target"].(map[string]any); tg["name"] != "DNS" || tg["type"] != "DNS" {
		t.Errorf("target %v", tg)
	}
	secs := data["sections"].(map[string]any)
	for _, s := range []string{"dependencies", "history", "alerting", "activity", "maintenance", "automation"} {
		sec, ok := secs[s].(map[string]any)
		if !ok {
			t.Errorf("section %s missing", s)
			continue
		}
		if st := sec["status"]; st != "ok" {
			t.Errorf("%s status %v errors %v", s, st, sec["errors"])
		}
	}
	if len(data["gaps"].([]any)) < 6 || len(data["summary"].([]any)) == 0 {
		t.Errorf("gaps/summary %v %v", data["gaps"], data["summary"])
	}
	if terms, _ := data["terms"].([]any); len(terms) == 0 {
		t.Error("no ontology terms")
	}
	for _, leak := range []string{"REDACTED", "password", "service_key", `"Admin"`, "192.168.", "modified_by"} {
		if strings.Contains(h.stdout.String(), leak) {
			t.Errorf("output contains %q", leak)
		}
	}
	for _, r := range h.requests() {
		if r.Method != http.MethodGet {
			t.Errorf("non-GET %s %s", r.Method, r.URL)
		}
		if strings.HasPrefix(r.URL, "/monitors/123412341234123411") && !strings.Contains(r.Accept, "version=2.1") {
			t.Errorf("retrieve monitor sent %s", r.Accept)
		}
	}
}

func TestInvestigateTableAndSections(t *testing.T) {
	h := investigateHarness(t)
	if code := h.run("investigate", "My Site", "-o", "table", "--sections", "deps,alerting"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	out := h.stdout.String()
	for _, want := range []string{"Investigation: DNS", "== 1. Dependencies", "== 3. Alerting", "Not covered by the API", "read-only"} {
		if !strings.Contains(out, want) {
			t.Errorf("table lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "== 2. Outage history") {
		t.Error("history printed though not selected")
	}
}

func TestInvestigateErrors(t *testing.T) {
	h := investigateHarness(t)
	if code := h.run("investigate", "999"); code != 4 {
		t.Errorf("not found exit %d: %s", code, h.stderr.String())
	}
	for _, args := range [][]string{
		{"investigate", "1", "--days", "91"},
		{"investigate", "1", "--days", "0"},
		{"investigate", "1", "--sections", "deps,bogus"},
		{"investigate", "1", "--lookback", "forever"},
		{"investigate", "1", "--at", "not-a-time"},
		{"investigate", " "},
		{"investigate"},
	} {
		if code := h.run(args...); code != 2 {
			t.Errorf("%v exit %d", args, code)
		}
	}
	// A failing endpoint makes its section partial, not the command.
	h.routes["/audit_logs"] = `HTTP 500 {"code":500,"message":"down"}`
	if code := h.run("investigate", "123412341234123411", "--sections", "activity"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	act := h.json()["data"].(map[string]any)["sections"].(map[string]any)["activity"].(map[string]any)
	if act["status"] != "partial" {
		t.Errorf("activity %v", act)
	}
}

func TestInvestigateMarkdown(t *testing.T) {
	h := investigateHarness(t)
	if code := h.run("investigate", "123412341234123411", "-o", "markdown"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	out := h.stdout.String()
	for _, want := range []string{"# Investigation: DNS", "## Summary", "## 1. Dependencies [ok]", "## 2. Outage history [ok]",
		"| Type | Start | Duration | Reason |", "## Not covered by the API", "- **dependency_tree**:", "`123412341234123411`"} {
		if !strings.Contains(out, want) {
			t.Errorf("markdown lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "== ") || strings.HasPrefix(out, "{") {
		t.Errorf("not markdown:\n%s", out)
	}
	// md is an alias; other commands refuse markdown.
	if code := h.run("investigate", "123412341234123411", "-o", "md", "--sections", "deps"); code != 0 || !strings.Contains(h.stdout.String(), "# Investigation") {
		t.Errorf("-o md exit %d", code)
	}
	if code := h.run("monitors", "list", "-o", "markdown"); code != 2 || !strings.Contains(h.stderr.String(), "only supported by investigate") {
		t.Errorf("monitors list -o markdown exit %d: %s", code, h.stderr.String())
	}
}

func TestInvestigateTextPlurals(t *testing.T) {
	h := investigateHarness(t)
	if code := h.run("investigate", "123412341234123411", "-o", "table"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	out := h.stdout.String()
	for _, bad := range []string{"1 outages", "1 days", "1 members", "1 recommendations", "1 monitors", "1 changes", "min before  audit"} {
		if strings.Contains(out, bad) {
			t.Errorf("output has %q:\n%s", bad, out)
		}
	}
}

func TestInvestigateRenderPolish(t *testing.T) {
	ok := investigate.Base{Status: investigate.StatusOK}
	rep := &investigate.Report{
		Target: investigate.Target{ID: "1", Name: "home", Type: "HOMEPAGE", Status: "down"},
		Sections: investigate.Sections{
			Dependencies: &investigate.Dependencies{Base: ok,
				Relevant: []investigate.Related{
					{ID: "79510000000004101", Name: "SSL - example.com", Type: "SSL_CERT", Status: "up", Edge: "same_host", Why: "cert"},
					{ID: "79510000000004202", Name: "SSL - example.com", Type: "SSL_CERT", Status: "up", Edge: "same_host", Why: "cert"},
					{ID: "3", Name: "DNS - example.com", Type: "DNS", Status: "up", Edge: "same_host", Why: "dns"},
				},
				PeersByType:  map[string]int{"BGP": 2},
				StatusLegend: map[string]string{"suspended": "suspended legend", "not_polled": "not polled legend"},
			},
			History: &investigate.History{Base: ok, Related: []investigate.RelatedHistory{
				{ID: "5", Name: "BGP near", Edge: "same_group", Outages: 2, Overlap: 1},
				{ID: "6", Name: "BGP far", Edge: "same_group", Outages: 3},
			}},
		},
	}
	var b strings.Builder
	writeInvestigation(&b, rep, false)
	out := b.String()
	for _, want := range []string{"SSL - example.com (…4101)", "SSL - example.com (…4202)", "Outages  Overlapping", "BGP near", "all 2 monitors with outages in JSON"} {
		if !strings.Contains(out, want) {
			t.Errorf("lacks %q:\n%s", want, out)
		}
	}
	for _, bad := range []string{"DNS - example.com (…", "BGP far", "suspended legend", "not polled legend"} {
		if strings.Contains(out, bad) {
			t.Errorf("has %q:\n%s", bad, out)
		}
	}
	// A suspended monitor in the table brings its legend; none overlapping
	// gives a one-line note instead of the table.
	rep.Sections.Dependencies.Relevant[2].Status = "suspended"
	rep.Sections.History.Related = rep.Sections.History.Related[1:]
	b.Reset()
	writeInvestigation(&b, rep, true)
	out = b.String()
	if !strings.Contains(out, "suspended legend") || strings.Contains(out, "not polled legend") {
		t.Errorf("legend:\n%s", out)
	}
	if strings.Contains(out, "| Overlapping |") || !strings.Contains(out, "1 related monitor had outages in the window; none started within 10 min") {
		t.Errorf("related:\n%s", out)
	}
}
