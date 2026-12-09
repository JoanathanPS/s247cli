package cli

import (
	"strings"
	"testing"
)

func TestOnCallList(t *testing.T) {
	h := t8Harness(t)
	l := h.list("oncall", "list")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	o := l[0]
	groups, _ := o["user_group_ids"].([]any)
	if o["id"] != "113770000041197744" || o["name"] != "On Call DevOps" || o["timezone"] != "Asia/Calcutta" || o["shift_count"] != 2.0 || len(groups) != 2 {
		t.Errorf("first %v", o)
	}
	if _, has := o["shifts"]; has {
		t.Error("list should not carry shifts")
	}
	if l[1]["shift_count"] != 1.0 || l[1]["timezone"] != "UTC" {
		t.Errorf("second %v", l[1])
	}
	if r := h.lastReq(); r.URL != "/on_call_schedules" || r.Accept != v20 || h.meta()["count"] != 2.0 {
		t.Errorf("req %+v", r)
	}
	if l := h.list("oncall", "list", "--name", "WEEKEND"); len(l) != 1 {
		t.Errorf("--name: %v", l)
	}
	checkEmpty(t, h, "on-call", "list", "--name", "zzz")
	checkLimit(t, h, "oncall", "list")
	checkTable(t, h, "oncall", "list")
	checkTable(t, h, "oncall", "list", "--full")
	h.mustRun("oncall", "list", "--full")
	if !strings.Contains(h.stdout.String(), "excluded_days") {
		t.Error("--full should keep the API records")
	}
}

func TestOnCallGet(t *testing.T) {
	h := t8Harness(t)
	d := h.object("oncall", "get", "113770000041197744")
	shifts, _ := d["shifts"].([]any)
	if len(shifts) != 2 {
		t.Fatalf("%v", d)
	}
	s := shifts[1].(map[string]any)
	if s["name"] != "Night shift" || s["start"] != "20:00" || s["duration_h"] != 9.0 {
		t.Errorf("shift %v", s)
	}
	rot, _ := d["rotation"].(map[string]any)
	ex, _ := d["excluded_days"].(map[string]any)
	if rot["rotate"] != 2.0 || ex["frequency"] != 1.0 {
		t.Errorf("rotation %v excluded %v", rot, ex)
	}
	checkTable(t, h, "oncall", "get", "113770000041197744")
	checkNotFound(t, h, "oncall", "get", "999")
	checkBadIDs(t, h, "oncall", "get")
}
