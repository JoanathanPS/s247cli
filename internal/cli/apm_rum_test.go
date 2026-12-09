package cli

import (
	"strings"
	"testing"

	"github.com/JoanathanPS/s247cli/ontology"
)

func TestAPMApps(t *testing.T) {
	h := t8Harness(t)
	l := h.list("apm", "apps")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	a := l[0]
	if a["id"] != "101071000000034001" || a["name"] != "Site24x7" || a["availability"] != "available" || a["response_ms"] != 5112.5 ||
		a["throughput"] != 1108.88 || a["requests"] != 66533.0 || a["errors"] != 0.0 || a["apdex"] != 0.875 ||
		a["instance_count"] != 1.0 || a["host_count"] != 1.0 {
		t.Errorf("first %v", a)
	}
	if l[1]["errors"] != 12.0 || l[1]["availability"] != "unavailable" {
		t.Errorf("second %v", l[1])
	}
	for _, leak := range []string{"rumAppKey", "rum_info", "REDACTED", "availability_url", "reportsinfo", "192.168"} {
		if strings.Contains(h.stdout.String(), leak) {
			t.Errorf("compact output contains %q", leak)
		}
	}
	if r := h.lastReq(); r.URL != "/apminsight/app/H" || r.Accept != v20 {
		t.Errorf("req %+v", r)
	}
	h.mustRun("apm", "apps", "--date", "2026-12-01")
	if r := h.lastReq(); r.URL != "/apminsight/app/SD/01.12.2026" {
		t.Errorf("--date: %s", r.URL)
	}
	h.mustRun("apm", "apps", "--full")
	if out := h.stdout.String(); !strings.Contains(out, "application_info") || !strings.Contains(out, "rumAppKey") ||
		!strings.Contains(out, "REDACTED") || strings.Contains(out, "\"rumAppKey\":\"15698") {
		t.Errorf("--full should keep the record with keys redacted: %s", out)
	}
	if l := h.list("apm", "apps", "--name", "CHECK"); len(l) != 1 {
		t.Errorf("--name: %v", l)
	}
	checkLimit(t, h, "apm", "apps")
	checkTable(t, h, "apm", "apps")
	checkTable(t, h, "apm", "apps", "--full")
}

func TestAPMAppAndInstances(t *testing.T) {
	h := t8Harness(t)
	d := h.object("apm", "app", "101071000000034001", "--window", "H")
	ids, _ := d["instance_ids"].([]any)
	if d["name"] != "Site24x7" || d["instance_count"] != 2.0 || len(ids) != 2 {
		t.Errorf("%v", d)
	}
	if r := h.lastReq(); r.URL != "/apminsight/app/101071000000034001/H" {
		t.Errorf("req %+v", r)
	}
	checkTable(t, h, "apm", "app", "101071000000034001")
	checkNotFound(t, h, "apm", "app", "999")
	checkBadIDs(t, h, "apm", "app")
	l := h.list("apm", "instances")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	i := l[0]
	if i["id"] != "101071000000059011" || i["app_id"] != "101071000000059001" || i["app"] != "plus.site24x7" || i["type"] != "java" ||
		i["agent_version"] != "1.8" || i["availability"] != "available" || i["response_ms"] != 30.7 || i["requests"] != 106915.0 {
		t.Errorf("instance %v", i)
	}
	if r := h.lastReq(); r.URL != "/apminsight/ins/H" || r.Accept != v20 {
		t.Errorf("req %+v", r)
	}
	if l := h.list("apm", "instances", "--app", "101071000000034002"); len(l) != 1 || l[0]["type"] != "dotnet" {
		t.Errorf("--app: %v", l)
	}
	checkEmpty(t, h, "apm", "instances", "--app", "1")
	checkLimit(t, h, "apm", "instances")
	checkTable(t, h, "apm", "instances")
}

func TestAPMRUMBadWindow(t *testing.T) {
	h := t8Harness(t)
	before := len(h.requests())
	for _, args := range [][]string{
		{"apm", "apps", "--window", "X"}, {"apm", "apps", "--window", "h"}, {"apm", "apps", "--date", "01.12.2026"},
		{"apm", "app", "101071000000034001", "--window", "../x"}, {"apm", "instances", "--window", "H/../x"}, {"apm", "instances", "--app", "a/b"},
		{"rum", "apps", "--window", "7d"}, {"rum", "app", "1000000005003", "--date", "yesterday"},
	} {
		if code := h.run(args...); code != 2 {
			t.Errorf("%v: exit %d", args, code)
		}
	}
	if len(h.requests()) != before {
		t.Error("a bad window still reached the API")
	}
}

func TestRUMApps(t *testing.T) {
	h := t8Harness(t)
	l := h.list("rum", "apps")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	a := l[0]
	if a["id"] != "1000000013001" || a["name"] != "rumApplication" || a["type"] != "web" || a["apdex_threshold_ms"] != 2000.0 ||
		a["users"] != 134.0 || a["sessions"] != 1.0 || a["errors"] != 268.0 || a["response_ms"] != 58972.0 ||
		a["satisfied"] != 72.0 || a["tolerated"] != 62.0 || a["frustrated"] != 0.0 {
		t.Errorf("first %v", a)
	}
	for _, leak := range []string{"application_key", "license_key", "rum_config", "REDACTED"} {
		if strings.Contains(h.stdout.String(), leak) {
			t.Errorf("compact output contains %q", leak)
		}
	}
	if r := h.lastReq(); r.URL != "/rum/web/view/userapps/H" || r.Accept != v20 {
		t.Errorf("req %+v", r)
	}
	if l := h.list("rum", "apps", "--type", "ANDROID"); len(l) != 1 || l[0]["name"] != "mobileApplication" {
		t.Errorf("--type: %v", l)
	}
	if l := h.list("rum", "apps", "--name", "rumapp"); len(l) != 1 {
		t.Errorf("--name: %v", l)
	}
	h.routes["/rum/web/view/userapps/D"] = h.routes["/rum/web/view/userapps/H"]
	h.mustRun("rum", "apps", "--full", "--window", "D")
	if out := h.stdout.String(); !strings.Contains(out, "app_info") || !strings.Contains(out, "REDACTED") {
		t.Errorf("--full: %s", out)
	}
	if r := h.lastReq(); r.URL != "/rum/web/view/userapps/D" {
		t.Errorf("--window D: %s", r.URL)
	}
	checkLimit(t, h, "rum", "apps")
	checkTable(t, h, "rum", "apps")
	checkTable(t, h, "rum", "apps", "--full")
}

func TestRUMApp(t *testing.T) {
	h := t8Harness(t)
	d := h.object("rum", "app", "1000000005003", "--window", "H")
	if d["name"] != "rum-sim" || d["users"] != 47.0 || d["page_views"] != 1062336.0 || d["min_response_ms"] != 100.0 ||
		d["max_response_ms"] != 5240.0 || d["apdex_threshold_ms"] != 450.0 {
		t.Errorf("%v", d)
	}
	if strings.Contains(h.stdout.String(), "application_key") || strings.Contains(h.stdout.String(), "license_key") {
		t.Error("keys in compact output")
	}
	if r := h.lastReq(); r.URL != "/rum/web/view/1000000005003/H" {
		t.Errorf("req %+v", r)
	}
	checkTable(t, h, "rum", "app", "1000000005003")
	checkNotFound(t, h, "rum", "app", "999")
	checkBadIDs(t, h, "rum", "app")
}

func TestAPMWindowEnumMatchesCode(t *testing.T) {
	o, err := ontology.Load()
	if err != nil {
		t.Fatal(err)
	}
	e, _ := o.Element("apm_time_window_code").(*ontology.Enum)
	if e == nil || len(e.Values) != 5 {
		t.Fatalf("enum: %+v", e)
	}
	for _, v := range e.Values {
		if got, err := apmWindow(v.Code, ""); err != nil || got != v.Code {
			t.Errorf("window %s: %q, %v", v.Code, got, err)
		}
	}
	if _, err := apmWindow("h", ""); err == nil {
		t.Error("lower case h must be refused")
	}
}
