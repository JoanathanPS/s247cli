package cli

import (
	"net/url"
	"strings"
	"testing"
)

func TestAnomaliesList(t *testing.T) {
	h := t8Harness(t)
	d := h.object("anomalies", "list", "--period", "7d", "--type", "url")
	mons, _ := d["monitors"].([]any)
	groups, _ := d["groups"].([]any)
	if len(mons) != 3 || len(groups) != 4 {
		t.Fatalf("%v", d)
	}
	m := mons[0].(map[string]any)
	if m["id"] != "113770000055242275" || m["name"] != "sample anomaly" || m["count"] != 1.0 || m["severity"] != "likely" {
		t.Errorf("monitor %v", m)
	}
	if g := groups[3].(map[string]any); g["id"] != "113770000055242217" || g["severity"] != "likely" {
		t.Errorf("group %v", g)
	}
	if _, has := h.meta()["count"]; has {
		t.Error("not a flat list: no meta.count")
	}
	u, _ := url.Parse(h.lastReq().URL)
	if u.Path != "/reports/anomaly" || u.Query().Get("period") != "2" || u.Query().Get("monitor_type") != "URL" || h.lastReq().Accept != v20 {
		t.Errorf("req %+v", h.lastReq())
	}
	if _, has := d["truncated"]; has {
		t.Error("nothing was cut")
	}
	d = h.object("anomalies", "list", "--limit", "1")
	if mons, _ := d["monitors"].([]any); len(mons) != 1 || d["truncated"] != true {
		t.Errorf("--limit 1: %v", d)
	}
	if groups, _ := d["groups"].([]any); len(groups) != 1 {
		t.Errorf("--limit 1 groups: %v", d)
	}
	h.mustRun("anomalies", "list", "-o", "table")
	out := h.stdout.String()
	for _, want := range []string{"KIND", "sample anomaly", "anomaly_group", "likely"} {
		if !strings.Contains(out, want) {
			t.Errorf("table lacks %q:\n%s", want, out)
		}
	}
	h.mustRun("anomalies", "list", "--full")
	if !strings.Contains(h.stdout.String(), "anomaly_summary") {
		t.Error("--full should keep the API record")
	}
	if u, _ := url.Parse(h.lastReq().URL); u.Query().Get("period") != "1" {
		t.Errorf("default period 24h: %s", h.lastReq().URL)
	}
}

func TestAnomalyEvents(t *testing.T) {
	h := t8Harness(t)
	l := h.list("anomalies", "monitor", "113770000055242275", "--severity", "confirmed,Likely")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	e := l[0]
	locs, _ := e["locations"].([]any)
	if e["time"] != "2018-12-19T06:37:14Z" || e["severity"] != "info" || e["monitor"] != "sample anomaly" || e["monitor_id"] != "113770000055242275" ||
		e["type"] != "DNS" || len(locs) != 1 {
		t.Fatalf("first %v", e)
	}
	loc := locs[0].(map[string]any)
	comment, _ := loc["comment"].(string)
	if loc["location"] != "Brussels" || loc["attribute"] != "Response Time" || loc["value"] != 10.0 || loc["baseline"] != 7.0 || loc["unit"] != "ms" {
		t.Errorf("location %v", loc)
	}
	if strings.Contains(comment, "<") || strings.Contains(comment, "  ") || !strings.HasPrefix(comment, "The Response Time has surged to 10.5 ms in Brussels.") {
		t.Errorf("comment not cleaned: %q", comment)
	}
	u, _ := url.Parse(h.lastReq().URL)
	if u.Path != "/reports/anomaly/monitors/type" || u.Query().Get("monitor_id") != "113770000055242275" ||
		u.Query().Get("severity") != "CONFIRMED,LIKELY" || u.Query().Get("period") != "1" || h.lastReq().Accept != v20 {
		t.Errorf("req %+v", h.lastReq())
	}
	h.mustRun("anomalies", "monitor", "113770000055242275")
	if u, _ := url.Parse(h.lastReq().URL); u.Query().Get("severity") != "CONFIRMED,LIKELY" {
		t.Errorf("default severity: %s", h.lastReq().URL)
	}
	h.mustRun("anomalies", "monitor", "113770000055242275", "--severity", "info", "--period", "30d")
	if u, _ := url.Parse(h.lastReq().URL); u.Query().Get("severity") != "INFO" || u.Query().Get("period") != "5" {
		t.Errorf("--severity info: %s", h.lastReq().URL)
	}
	checkLimit(t, h, "anomalies", "monitor", "113770000055242275")
	checkTable(t, h, "anomalies", "monitor", "113770000055242275")
	checkTable(t, h, "anomalies", "monitor", "113770000055242275", "--full")
	checkBadIDs(t, h, "anomalies", "monitor")
	before := len(h.requests())
	for _, args := range [][]string{{"--severity", "bad"}, {"--severity", "likely,"}, {"--period", "x"}} {
		if code := h.run(append([]string{"anomalies", "monitor", "113770000055242275"}, args...)...); code != 2 {
			t.Errorf("%v: exit %d", args, code)
		}
	}
	if len(h.requests()) != before {
		t.Error("a bad flag still reached the API")
	}
}

func TestAnomalyGroup(t *testing.T) {
	h := t8Harness(t)
	l := h.list("anomalies", "group", "113770000055242217")
	if len(l) != 1 || l[0]["severity"] != "likely" || l[0]["type"] != "URL" {
		t.Fatalf("%v", l)
	}
	u, _ := url.Parse(h.lastReq().URL)
	if u.Path != "/reports/anomaly/monitor_groups" || u.Query().Get("group_id") != "113770000055242217" {
		t.Errorf("req %+v", h.lastReq())
	}
	checkBadIDs(t, h, "anomalies", "group")
	h.routes["/reports/anomaly/monitor_groups"] = notFoundBody
	checkNotFound(t, h, "anomalies", "group", "113770000099999999")
}
