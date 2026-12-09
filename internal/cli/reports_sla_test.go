package cli

import (
	"net/url"
	"strings"
	"testing"
)

func TestSLAAvailability(t *testing.T) {
	h := t8Harness(t)
	l := h.list("reports", "sla", "availability")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	r := l[0]
	if r["sla_id"] != "113770000005151296" || r["sla"] != "availability_withouthr" || r["monitor"] != "HomePage-zohocorp.com" ||
		r["monitor_id"] != "113770000000027001" || r["type"] != "HOMEPAGE" || r["expected_pct"] != 99.0 || r["achieved_pct"] != 100.0 ||
		r["result"] != "Success" || r["downtime"] != "0 Mins 0 Secs" {
		t.Errorf("first %v", r)
	}
	groups, _ := l[1]["group_ids"].([]any)
	if len(groups) != 2 {
		t.Errorf("second %v", l[1])
	}
	u, _ := url.Parse(h.lastReq().URL)
	if u.Path != "/reports/sla_reports/availability" || u.Query().Get("period") != "5" || h.lastReq().Accept != v20 {
		t.Errorf("req %+v", h.lastReq())
	}
	h.mustRun("reports", "sla", "availability", "--period", "7d")
	if u, _ := url.Parse(h.lastReq().URL); u.Query().Get("period") != "2" {
		t.Errorf("--period 7d: %s", h.lastReq().URL)
	}
	h.mustRun("reports", "sla", "availability", "--from", "2026-12-01", "--to", "2026-12-07")
	if u, _ := url.Parse(h.lastReq().URL); u.Query().Get("period") != "50" || u.Query().Get("start_date") == "" || u.Query().Get("end_date") == "" {
		t.Errorf("custom window: %s", h.lastReq().URL)
	}
}

func TestSLAFilters(t *testing.T) {
	h := t8Harness(t)
	checkEmpty(t, h, "reports", "sla", "availability", "--failed")
	if l := h.list("reports", "sla", "composite", "--failed"); len(l) != 1 || l[0]["result"] != "Poor" || l[0]["achieved_pct"] != 50.0 {
		t.Errorf("--failed: %v", l)
	}
	if l := h.list("reports", "sla", "composite", "--result", "success"); len(l) != 1 || l[0]["monitor"] != "SMTP-MX" {
		t.Errorf("--result: %v", l)
	}
	if l := h.list("reports", "sla", "composite", "--monitor", "113770000000028001"); len(l) != 1 {
		t.Errorf("--monitor: %v", l)
	}
	checkEmpty(t, h, "reports", "sla", "composite", "--monitor", "1")
	checkLimit(t, h, "reports", "sla", "composite")
	checkTable(t, h, "reports", "sla", "availability")
	checkTable(t, h, "reports", "sla", "availability", "--full")
	before := len(h.requests())
	for _, args := range [][]string{{"--monitor", "a/b"}, {"--period", "bogus"}, {"--to", "2026-12-01"}} {
		if code := h.run(append([]string{"reports", "sla", "availability"}, args...)...); code != 2 {
			t.Errorf("%v: exit %d", args, code)
		}
	}
	if len(h.requests()) != before {
		t.Error("a bad flag still reached the API")
	}
}

func TestSLAResponse(t *testing.T) {
	h := t8Harness(t)
	l := h.list("reports", "sla", "response")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	targets, _ := l[0]["targets"].([]any)
	if l[0]["sla"] != "response" || l[0]["result"] != "Failed" || len(targets) != 2 {
		t.Errorf("first %v", l[0])
	}
	if _, has := l[0]["expected_pct"]; has {
		t.Error("response SLA has no expected_pct")
	}
	if tg := targets[1].(map[string]any); tg["name"] != "Failed" || tg["achieved_pct"] != 77.78 {
		t.Errorf("target %v", tg)
	}
	if l := h.list("reports", "sla", "response", "--failed"); len(l) != 2 {
		t.Errorf("--failed: %v", l)
	}
	checkTable(t, h, "reports", "sla", "response")
}

func TestSLASummary(t *testing.T) {
	h := t8Harness(t)
	d := h.object("reports", "sla", "summary", "165519000011756001", "--period", "7d")
	mons, _ := d["monitors"].([]any)
	if d["sla_availability_pct"] != 69.23 || d["sla_response_time_pct"] != 97.27 || len(mons) != 2 {
		t.Fatalf("%v", d)
	}
	m := mons[0].(map[string]any)
	targets, _ := m["response_targets"].([]any)
	if m["id"] != "1454000003797157" || m["name"] != "OldMonitor sequence" || m["availability_pct"] != 100.0 ||
		m["availability_sla"] != "SLA Site24x7" || m["availability_expected_pct"] != 99.0 || m["availability_result"] != "Success" ||
		m["response_time_ms"] != 523.0 || m["response_sla"] != "Site24x7 Response Time SLA" || len(targets) != 3 {
		t.Errorf("monitor %v", m)
	}
	u, _ := url.Parse(h.lastReq().URL)
	if u.Path != "/reports/sla_reports/executive_summary/165519000011756001" || u.Query().Get("period") != "2" {
		t.Errorf("req %+v", h.lastReq())
	}
	h.mustRun("reports", "sla", "summary", "165519000011756001", "-o", "table")
	if out := h.stdout.String(); !strings.Contains(out, "OldMonitor sequence") || !strings.Contains(out, "RBM Site24x7") {
		t.Errorf("table lacks the monitors:\n%s", out)
	}
	checkNotFound(t, h, "reports", "sla", "summary", "999")
	checkBadIDs(t, h, "reports", "sla", "summary")
}
