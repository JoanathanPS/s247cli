package cli

import (
	"strings"
	"testing"
)

func TestThresholdProfilesList(t *testing.T) {
	h := t8Harness(t)
	l := h.list("monitor-profiles", "threshold", "list")
	if len(l) != 2 {
		t.Fatalf("want 2 profiles, got %v", l)
	}
	p := l[0]
	if p["id"] != "4000000176014" || p["name"] != "URL Threshold and Availability Profile" || p["type"] != "URL" ||
		p["profile_type"] != "static" || p["attribute_count"] != 3.0 {
		t.Errorf("first %v", p)
	}
	if _, has := p["thresholds"]; has {
		t.Error("list should not carry the rules")
	}
	if l[1]["profile_type"] != "zia_based" || l[1]["type"] != "SERVER" {
		t.Errorf("second %v", l[1])
	}
	if h.meta()["count"] != 2.0 || accept(h) != v21 || h.lastReq().URL != "/threshold_profiles" {
		t.Errorf("meta %v req %+v", h.meta(), h.lastReq())
	}
}

func TestThresholdProfilesListFilters(t *testing.T) {
	h := t8Harness(t)
	if l := h.list("monitor-profiles", "threshold", "list", "--name", "ai profile"); len(l) != 1 || l[0]["type"] != "SERVER" {
		t.Errorf("--name: %v", l)
	}
	if l := h.list("mprofiles", "threshold", "list", "--type", "url"); len(l) != 1 || l[0]["type"] != "URL" {
		t.Errorf("--type: %v", l)
	}
	checkEmpty(t, h, "monitor-profiles", "threshold", "list", "--type", "DNS")
	checkLimit(t, h, "monitor-profiles", "threshold", "list")
	h.mustRun("monitor-profiles", "threshold", "list", "--full")
	if !strings.Contains(h.stdout.String(), "response_time_threshold") {
		t.Error("--full should keep the API records")
	}
	checkTable(t, h, "monitor-profiles", "threshold", "list")
	checkTable(t, h, "monitor-profiles", "threshold", "list", "--full")
}

func TestThresholdProfileGetFlattensRules(t *testing.T) {
	h := t8Harness(t)
	d := h.object("monitor-profiles", "threshold", "get", "113770000041195208")
	rules, _ := d["thresholds"].([]any)
	if d["profile_type"] != "static" || len(rules) != 6 {
		t.Fatalf("profile %v", d)
	}
	var found bool
	for _, x := range rules {
		r := x.(map[string]any)
		if r["attribute"] == "response_time_threshold" && r["scope"] == "primary" && r["severity"] == "critical" {
			found = true
			if r["operator"] != ">" || r["value"] != 2000.0 || r["strategy"] != "time_range" || r["polls"] != 5.0 {
				t.Errorf("rule %v", r)
			}
		}
	}
	if !found {
		t.Errorf("no primary critical response time rule in %v", rules)
	}
	if accept(h) != v21 {
		t.Errorf("accept %q", accept(h))
	}
	checkNotFound(t, h, "monitor-profiles", "threshold", "get", "999")
	checkBadIDs(t, h, "monitor-profiles", "threshold", "get")
	checkTable(t, h, "monitor-profiles", "threshold", "get", "113770000041195208")
	h.mustRun("monitor-profiles", "threshold", "get", "113770000041195208", "--full")
	if !strings.Contains(h.stdout.String(), "comparison_operator") {
		t.Error("--full should print the API record")
	}
}

func TestNotificationProfiles(t *testing.T) {
	h := t8Harness(t)
	l := h.list("monitor-profiles", "notification", "list")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	p := l[0]
	mediums, _ := p["alert_mediums"].([]any)
	if p["id"] != "113770000041409003" || p["rca_needed"] != true || p["suppress_automation"] != true ||
		p["notify_after_actions"] != true || p["template_id"] != "1137700012039021005" ||
		len(mediums) != 3 || mediums[0] != "email" || mediums[1] != "voice_call" || mediums[2] != "im" {
		t.Errorf("first %v", p)
	}
	if m, _ := l[1]["alert_mediums"].([]any); len(m) != 2 || m[1] != "sms" {
		t.Errorf("second %v", l[1])
	}
	if h.lastReq().Accept != v20 {
		t.Errorf("accept %q", h.lastReq().Accept)
	}
	if l := h.list("monitor-profiles", "notification", "list", "--name", "email only"); len(l) != 1 {
		t.Errorf("--name %v", l)
	}
	checkEmpty(t, h, "monitor-profiles", "notification", "list", "--name", "zzz")
	checkLimit(t, h, "monitor-profiles", "notification", "list")
	checkTable(t, h, "monitor-profiles", "notification", "list")
	checkTable(t, h, "monitor-profiles", "notification", "list", "--full")
	h.mustRun("monitor-profiles", "notification", "list", "--full")
	if !strings.Contains(h.stdout.String(), "escalation_configuration") {
		t.Error("--full should keep delays and escalations")
	}

	g := h.object("monitor-profiles", "notification", "get", "113770000041409003")
	if g["name"] != "Notification Profile" {
		t.Errorf("get %v", g)
	}
	checkNotFound(t, h, "monitor-profiles", "notification", "get", "999")
	checkBadIDs(t, h, "monitor-profiles", "notification", "get")
}

func TestLocationProfilesUseNames(t *testing.T) {
	h := t8Harness(t)
	h.routes["/location_template"] = `{"code":0,"message":"success","data":{"locations":[{"location_id":"15","display_name":"Frankfurt - DE"},{"location_id":"3","display_name":"London - UK"}]}}`
	l := h.list("monitor-profiles", "location", "list")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	p := l[0]
	sec, _ := p["secondary_locations"].([]any)
	if p["id"] != "726000000002465" || p["primary_location"] != "Frankfurt - DE" || len(sec) != 6 ||
		sec[0] != "London - UK" || sec[1] != "21" || p["restrict_alt_loc"] != false || p["secondary_check_frequency"] != "1800000" {
		t.Errorf("first %v", p)
	}
	reqs := h.requests()
	if len(reqs) != 2 || reqs[1].URL != "/location_template" {
		t.Errorf("requests %+v", reqs)
	}
	g := h.object("monitor-profiles", "location", "get", "726000000002465")
	if g["primary_location"] != "Frankfurt - DE" {
		t.Errorf("get %v", g)
	}
	if l := h.list("monitor-profiles", "location", "list", "--name", "asia"); len(l) != 1 || l[0]["restrict_alt_loc"] != true {
		t.Errorf("--name %v", l)
	}
	checkEmpty(t, h, "monitor-profiles", "location", "list", "--name", "zzz")
	checkLimit(t, h, "monitor-profiles", "location", "list")
	checkTable(t, h, "monitor-profiles", "location", "list")
	h.mustRun("monitor-profiles", "location", "list", "--full")
	if !strings.Contains(h.stdout.String(), "secondary_locations") || strings.Contains(h.stdout.String(), "Frankfurt") {
		t.Errorf("--full should print raw ids: %s", h.stdout.String())
	}
	checkNotFound(t, h, "monitor-profiles", "location", "get", "999")
	checkBadIDs(t, h, "monitor-profiles", "location", "get")
}

func TestLocationProfilesFallBackToIDs(t *testing.T) {
	h := t8Harness(t)
	h.routes["/location_template"] = `HTTP 500 {"code":500,"message":"boom"}`
	l := h.list("monitor-profiles", "location", "list")
	if l[0]["primary_location"] != "15" {
		t.Errorf("want the ID when the name lookup fails: %v", l[0])
	}
}

func TestThresholdProfileGetEveryShape(t *testing.T) {
	h := t8Harness(t)
	h.routes["/threshold_profiles/100000000000000001"] = docFixture(t, "threshold_profile_shapes.json")
	d := h.object("monitor-profiles", "threshold", "get", "100000000000000001")
	rules, _ := d["thresholds"].([]any)
	if d["attribute_count"] != 7.0 || len(rules) != 10 {
		t.Fatalf("profile %v", d)
	}
	for _, x := range rules {
		r := x.(map[string]any)
		if r["attribute"] == "agent_alert" {
			if _, has := r["operator"]; has || r["value"] != true || r["severity"] != "trouble" {
				t.Errorf("state rule %v", r)
			}
		}
	}
}
