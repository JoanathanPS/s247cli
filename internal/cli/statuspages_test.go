package cli

import (
	"strings"
	"testing"
)

func TestStatusPagesListHidesLinks(t *testing.T) {
	h := t8Harness(t)
	l := h.list("status-pages", "list")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	p := l[0]
	if p["id"] != "113770000041403071" || p["name"] != "Service Status Dashboard" || p["selection"] != "all_monitors" ||
		p["custom_domain"] != "http://www.mydomain.com/ns/myservice" {
		t.Errorf("first %v", p)
	}
	if _, has := p["monitor_group_ids"]; has {
		t.Errorf("monitor_groups \"0\" means none: %v", p)
	}
	groups, _ := l[1]["monitor_group_ids"].([]any)
	if l[1]["selection"] != "monitor_groups" || len(groups) != 2 {
		t.Errorf("second %v", l[1])
	}
	for _, leak := range []string{"dv.do", "REDACTED", "permalink", "embed_code", "domain_verification"} {
		if strings.Contains(h.stdout.String(), leak) {
			t.Errorf("compact output contains %q: %s", leak, h.stdout.String())
		}
	}
	if r := h.lastReq(); r.URL != "/status_dashboards" || r.Accept != v20 {
		t.Errorf("req %+v", r)
	}
	h.mustRun("status-pages", "list", "--full")
	if out := h.stdout.String(); !strings.Contains(out, "domain_verification") || !strings.Contains(out, "REDACTED") {
		t.Errorf("--full should keep the record, key redacted: %s", out)
	}
}

func TestStatusPagesFilters(t *testing.T) {
	h := t8Harness(t)
	if l := h.list("sp", "list", "--name", "api"); len(l) != 1 {
		t.Errorf("--name: %v", l)
	}
	checkEmpty(t, h, "statuspages", "list", "--name", "zzz")
	checkLimit(t, h, "status-pages", "list")
	checkTable(t, h, "status-pages", "list")
	checkTable(t, h, "status-pages", "list", "--full")
}

func TestStatusPagesGet(t *testing.T) {
	h := t8Harness(t)
	d := h.object("status-pages", "get", "113770000041403071")
	if d["name"] != "Service Status Dashboard" {
		t.Errorf("%v", d)
	}
	if strings.Contains(h.stdout.String(), "dv.do") {
		t.Error("share link in compact output")
	}
	checkTable(t, h, "status-pages", "get", "113770000041403071")
	checkNotFound(t, h, "status-pages", "get", "999")
	checkBadIDs(t, h, "status-pages", "get")
}

func TestStatusPagesAnnouncements(t *testing.T) {
	h := t8Harness(t)
	l := h.list("status-pages", "announcements", "113770000041403071")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	if l[0]["id"] != "1509439440000" || l[0]["title"] != "Heading Text" || l[0]["description"] != "Description Text" || l[0]["show_on_top"] != true {
		t.Errorf("first %v", l[0])
	}
	if l[1]["show_on_top"] != false {
		t.Errorf("second %v", l[1])
	}
	if r := h.lastReq(); r.URL != "/announcement/113770000041403071" || r.Accept != v20 {
		t.Errorf("req %+v", r)
	}
	if l := h.list("sp", "announcements", "113770000041403071", "--title", "of the"); len(l) != 1 {
		t.Errorf("--title: %v", l)
	}
	checkLimit(t, h, "sp", "announcements", "113770000041403071")
	checkTable(t, h, "sp", "announcements", "113770000041403071")
	checkNotFound(t, h, "sp", "announcements", "999")
	checkBadIDs(t, h, "sp", "announcements")
}
