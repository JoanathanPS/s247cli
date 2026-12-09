package cli

import (
	"strings"
	"testing"
)

func TestMaintenanceList(t *testing.T) {
	h := t8Harness(t)
	l := h.list("maintenance", "list")
	if len(l) != 3 {
		t.Fatalf("%v", l)
	}
	m := l[0]
	mons, _ := m["monitor_ids"].([]any)
	if m["id"] != "113770000041409009" || m["name"] != "Weekly by days" || m["type"] != "weekly_by_day" || m["status"] != "scheduled" ||
		m["timezone"] != "IST" || m["starts_on"] != "2022-08-03" || m["perform_monitoring"] != true || len(mons) != 1 {
		t.Errorf("first %v", m)
	}
	if s, _ := m["schedule"].(string); !strings.Contains(s, "Wed,Fri") || !strings.Contains(s, "14:26") || !strings.Contains(s, "for 30 Mins") {
		t.Errorf("schedule %q", s)
	}
	if l[1]["type"] != "monthly_by_day" || l[2]["type"] != "yearly" {
		t.Errorf("types %v %v", l[1]["type"], l[2]["type"])
	}
	if r := h.lastReq(); r.URL != "/maintenance" || r.Accept != v20 || h.meta()["count"] != 3.0 {
		t.Errorf("req %+v", r)
	}
}

func TestMaintenanceListFilters(t *testing.T) {
	h := t8Harness(t)
	if l := h.list("maintenance", "list", "--status", "scheduled"); len(l) != 3 {
		t.Errorf("--status: %v", l)
	}
	checkEmpty(t, h, "maintenance", "list", "--status", "completed")
	if l := h.list("maintenance", "list", "--monitor", "113770000039133011"); len(l) != 3 {
		t.Errorf("--monitor: %v", l)
	}
	checkEmpty(t, h, "maintenance", "list", "--monitor", "1")
	if l := h.list("maintenance", "list", "--name", "yearly"); len(l) != 1 {
		t.Errorf("--name: %v", l)
	}
	checkEmpty(t, h, "maintenance", "list", "--name", "zzz")
	if code := h.run("maintenance", "list", "--status", "weird"); code != 2 {
		t.Errorf("bad status: exit %d", code)
	}
	if code := h.run("maintenance", "list", "--monitor", "a/b"); code != 2 {
		t.Errorf("bad monitor: exit %d", code)
	}
	checkLimit(t, h, "maintenance", "list")
	checkTable(t, h, "maintenance", "list")
	checkTable(t, h, "maintenance", "list", "--full")
	h.mustRun("maintenance", "list", "--full")
	if !strings.Contains(h.stdout.String(), "maintenance_start_time") {
		t.Error("--full should keep the API records")
	}
}

func TestMaintenanceGet(t *testing.T) {
	h := t8Harness(t)
	d := h.object("maintenance", "get", "113770000041409009")
	if d["name"] != "Weekly by days" || d["type"] != "weekly_by_day" {
		t.Errorf("%v", d)
	}
	checkTable(t, h, "maintenance", "get", "113770000041409009")
	checkNotFound(t, h, "maintenance", "get", "999")
	checkBadIDs(t, h, "maintenance", "get")
}
