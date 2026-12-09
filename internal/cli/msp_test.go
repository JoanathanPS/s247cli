package cli

import (
	"net/url"
	"strings"
	"testing"
)

func TestMSPCustomers(t *testing.T) {
	h := t8Harness(t)
	l := h.list("msp", "customers")
	if len(l) != 2 || l[0]["name"] != "Customer 1" || l[0]["zaaid"] != "657637305" {
		t.Fatalf("%v", l)
	}
	if r := h.lastReq(); r.URL != "/short/msp/customers" || r.Accept != v20 {
		t.Errorf("req %+v", r)
	}
	if l := h.list("msp", "customers", "--name", "customer 2"); len(l) != 1 {
		t.Errorf("--name: %v", l)
	}
	checkEmpty(t, h, "msp", "customers", "--name", "zzz")
	checkLimit(t, h, "msp", "customers")
	checkTable(t, h, "msp", "customers")
}

func TestMSPMonitors(t *testing.T) {
	h := t8Harness(t)
	l := h.list("msp", "monitors")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	m := l[0]
	if m["customer"] != "Zylker" || m["monitor_id"] != "5850000000007010" || m["monitor"] != "Website-zylker.com" || m["type"] != "URL" ||
		m["status"] != "down" || m["last_polled"] != "2017-10-20T11:14:00+0530" || !strings.Contains(m["reason"].(string), "random") {
		t.Errorf("first %v", m)
	}
	if l[1]["status"] != "trouble" {
		t.Errorf("second %v", l[1])
	}
	if r := h.lastReq(); r.URL != "/msp/monitors/status" || r.Accept != v20 {
		t.Errorf("req %+v", r)
	}
	if l := h.list("msp", "monitors", "--status", "down"); len(l) != 1 || l[0]["customer"] != "Zylker" {
		t.Errorf("--status down: %v", l)
	}
	if l := h.list("msp", "monitors", "--status", "down,trouble"); len(l) != 2 {
		t.Errorf("--status down,trouble: %v", l)
	}
	if l := h.list("msp", "monitors", "--customer", "ACME"); len(l) != 1 || l[0]["status"] != "trouble" {
		t.Errorf("--customer: %v", l)
	}
	checkEmpty(t, h, "msp", "monitors", "--status", "up")
	if code := h.run("msp", "monitors", "--status", "sideways"); code != 2 {
		t.Errorf("bad --status: exit %d", code)
	}
	checkLimit(t, h, "msp", "monitors")
	checkTable(t, h, "msp", "monitors")
	checkTable(t, h, "msp", "monitors", "--full")
}

func TestMSPStatus(t *testing.T) {
	h := t8Harness(t)
	l := h.list("msp", "status")
	if len(l) != 2 || l[0]["zaaid"] != "54289191" || l[0]["customer"] != "Zylker" || l[0]["status"] != "down" || l[1]["zaaid"] != "54289192" {
		t.Fatalf("%v", l)
	}
	if r := h.lastReq(); r.URL != "/msp/customers/monitors/status" || r.Accept != v20 {
		t.Errorf("req %+v", r)
	}
	if l := h.list("msp", "status", "--customer", "54289192"); len(l) != 1 || l[0]["customer"] != "Acme" {
		t.Errorf("--customer zaaid: %v", l)
	}
	if l := h.list("msp", "status", "--customer", "zylk"); len(l) != 1 {
		t.Errorf("--customer partial name should match: %v", l)
	}
	if l := h.list("msp", "status", "--customer", "zylker", "--status", "down"); len(l) != 1 {
		t.Errorf("--customer and --status: %v", l)
	}
	h.mustRun("msp", "status", "--full", "--status", "trouble")
	if out := h.stdout.String(); !strings.Contains(out, `"monitors":[`) || strings.Contains(out, "Zylker") {
		t.Errorf("--full keeps one record per customer, only the kept ones: %s", out)
	}
	checkLimit(t, h, "msp", "status")
	checkTable(t, h, "msp", "status")
}

func TestMSPCounts(t *testing.T) {
	h := t8Harness(t)
	l := h.list("msp", "counts")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	c := l[0]
	if c["customer"] != "Zylker" || c["zaaid"] != "54289191" || c["total"] != 4.0 || c["up"] != 4.0 || c["down"] != 0.0 {
		t.Errorf("first %v", c)
	}
	r := h.lastReq()
	u, _ := url.Parse(r.URL)
	if u.Path != "/msp/customers/monitors/status/count" || u.Query().Get("from") != "0" || u.Query().Get("limit") != "100" || r.Accept != v21 {
		t.Errorf("req %+v", r)
	}
	h.mustRun("msp", "counts", "--from", "100", "--search", "Zy", "--group", "55")
	u, _ = url.Parse(h.lastReq().URL)
	if u.Query().Get("from") != "100" || u.Query().Get("search") != "Zy" || u.Query().Get("group_id") != "55" {
		t.Errorf("flags: %s", h.lastReq().URL)
	}
	before := len(h.requests())
	for _, args := range [][]string{{"--from", "-1"}, {"--group", "a/b"}} {
		if code := h.run(append([]string{"msp", "counts"}, args...)...); code != 2 {
			t.Errorf("%v: exit %d", args, code)
		}
	}
	if len(h.requests()) != before {
		t.Error("a bad flag still reached the API")
	}
	checkLimit(t, h, "msp", "counts")
	checkTable(t, h, "msp", "counts")
}

func TestMSPSchemaScope(t *testing.T) {
	h := newHarness(t)
	doc := schemaOf(t, h, "msp")
	if len(doc.Commands) != 4 {
		t.Fatalf("%d msp commands", len(doc.Commands))
	}
	for _, c := range doc.Commands {
		if c.API == nil || c.API.Scope != "Site24x7.Msp.Read" {
			t.Errorf("%s scope %+v", c.Command, c.API)
		}
		if !strings.Contains(c.Note, "--scopes") {
			t.Errorf("%s note lacks the login hint: %q", c.Command, c.Note)
		}
	}
}
