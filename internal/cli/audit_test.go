package cli

import (
	"net/url"
	"strings"
	"testing"
)

func TestAuditList(t *testing.T) {
	h := t8Harness(t)
	l := h.list("audit", "list", "--from", "2026-12-09", "--to", "2026-12-10")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	e := l[0]
	keys, _ := e["changed_keys"].([]any)
	if e["time"] != "2017-01-13T18:13:39+0530" || e["resource_type"] != "Monitors, Url" || e["resource"] != "monitor1" ||
		e["resource_id"] != "19013000000006003" || e["action"] != "Created" || len(keys) != 2 || keys[0] != "check_frequency" || keys[1] != "http_method" {
		t.Errorf("first %v", e)
	}
	if _, has := l[1]["changed_keys"]; has || l[1]["action"] != "Login" {
		t.Errorf("second %v", l[1])
	}
	if strings.Contains(h.stdout.String(), "http_method=G") {
		t.Error("parameter values must not be in compact output")
	}
	if strings.Contains(h.stdout.String(), "modified_by") {
		t.Error("who made the change must not be in compact output")
	}
	r := h.lastReq()
	u, _ := url.Parse(r.URL)
	if u.Path != "/audit_logs" || r.Accept != v20 || u.Query().Get("time_greater_than") == "" || u.Query().Get("time_less_than") == "" ||
		!strings.HasPrefix(u.Query().Get("time_greater_than"), "2026-12-09T00:00:00") || !strings.HasPrefix(u.Query().Get("time_less_than"), "2026-12-10T00:00:00") {
		t.Errorf("req %+v", r)
	}
}

func TestAuditListFilters(t *testing.T) {
	h := t8Harness(t)
	if l := h.list("audit", "list", "--resource-type", "users"); len(l) != 1 || l[0]["action"] != "Login" {
		t.Errorf("--resource-type: %v", l)
	}
	if l := h.list("audit", "list", "--resource", "19013000000006003"); len(l) != 1 {
		t.Errorf("--resource: %v", l)
	}
	checkEmpty(t, h, "audit", "list", "--resource-type", "zzz")
	h.mustRun("audit", "list")
	u, _ := url.Parse(h.lastReq().URL)
	if u.Query().Get("time_greater_than") == "" {
		t.Error("default window missing")
	}
	checkLimit(t, h, "audit", "list")
	checkTable(t, h, "audit", "list")
	checkTable(t, h, "audit", "list", "--full")
	h.mustRun("audit", "list", "--full")
	if !strings.Contains(h.stdout.String(), "modified_by") {
		t.Error("--full should keep the API records")
	}
	before := len(h.requests())
	for _, args := range [][]string{{"--from", "yesterdayish"}, {"--to", "nope"}, {"--from", "now", "--to", "3d"}, {"--resource", "a/b"}} {
		if code := h.run(append([]string{"audit", "list"}, args...)...); code != 2 {
			t.Errorf("%v: exit %d", args, code)
		}
	}
	if len(h.requests()) != before {
		t.Error("a bad flag still reached the API")
	}
}
