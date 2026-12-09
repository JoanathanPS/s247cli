package cli

import (
	"strings"
	"testing"
)

func TestGroupView(t *testing.T) {
	h := t8Harness(t)
	d := h.object("monitors", "groups", "view", "165519000011756001")
	if d["id"] != "165519000011756001" || d["name"] != "Group 1" || d["status"] != "down" {
		t.Fatalf("%v", d)
	}
	mons, _ := d["monitors"].([]any)
	subs, _ := d["subgroups"].([]any)
	if len(mons) != 3 || len(subs) != 2 {
		t.Fatalf("monitors %d, subgroups %d", len(mons), len(subs))
	}
	m := mons[1].(map[string]any)
	if m["id"] != "165519000002035011" || m["name"] != "Website-site24x7.com" || m["type"] != "URL" || m["status"] != "up" {
		t.Errorf("monitor %v", m)
	}
	// three levels deep: subgroup 1 > subgroup 2 > subgroup 3
	s1 := subs[0].(map[string]any)
	s2 := s1["subgroups"].([]any)[0].(map[string]any)
	s3 := s2["subgroups"].([]any)[0].(map[string]any)
	if s1["name"] != "subgroup 1" || s2["status"] != "trouble" || s3["name"] != "subgroup 3" {
		t.Errorf("tree %v / %v / %v", s1["name"], s2["status"], s3["name"])
	}
	if r := h.lastReq(); r.URL != "/monitor_group_view/165519000011756001" || r.Accept != v20 {
		t.Errorf("req %+v", r)
	}
	if _, has := h.meta()["count"]; has {
		t.Error("a tree has no count")
	}
}

func TestGroupViewTableFlattens(t *testing.T) {
	h := t8Harness(t)
	h.mustRun("monitors", "groups", "view", "165519000011756001", "-o", "table")
	out := h.stdout.String()
	for _, want := range []string{"PATH", "Group 1 / subgroup 1 / subgroup 2 / subgroup 3", "Group 1 / subgroup 11 / subgroup 33", "group", "monitor", "POP monitoring"} {
		if !strings.Contains(out, want) {
			t.Errorf("table lacks %q:\n%s", want, out)
		}
	}
	h.mustRun("monitors", "groups", "view", "165519000011756001", "--full")
	if !strings.Contains(h.stdout.String(), "group_status") {
		t.Error("--full should keep the API record")
	}
	checkNotFound(t, h, "monitors", "groups", "view", "999")
	checkBadIDs(t, h, "monitors", "groups", "view")
}
