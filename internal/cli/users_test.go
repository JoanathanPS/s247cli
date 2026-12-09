package cli

import (
	"strings"
	"testing"
)

func TestUsersListHidesPersonalData(t *testing.T) {
	h := t8Harness(t)
	l := h.list("users", "list")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	u := l[0]
	notify, _ := u["notify_by"].([]any)
	groups, _ := u["user_groups"].([]any)
	if u["id"] != "113770000041267039" || u["name"] != "user name" || u["role"] != "super_admin" ||
		len(groups) != 1 || len(notify) != 3 || notify[0] != "email" || notify[1] != "sms" || notify[2] != "voice_call" ||
		u["is_contact"] != false || u["invited"] != false {
		t.Errorf("first %v", u)
	}
	for _, leak := range []string{"example@abc.com", `"email":`, "email_address", "mobile", "3547658910", "second@example.org", "5550100"} {
		if strings.Contains(h.stdout.String(), leak) {
			t.Errorf("compact output contains %q: %s", leak, h.stdout.String())
		}
	}
	if l[1]["role"] != "operator" || l[1]["is_contact"] != true || l[1]["invited"] != true {
		t.Errorf("second %v", l[1])
	}
	r := h.lastReq()
	if r.URL != "/users" || r.Accept != v20 || h.meta()["count"] != 2.0 {
		t.Errorf("req %+v meta %v", r, h.meta())
	}
}

func TestUsersListFilters(t *testing.T) {
	h := t8Harness(t)
	if l := h.list("users", "list", "--email"); l[0]["email"] != "example@abc.com" || l[1]["email"] != "second@example.org" {
		t.Errorf("--email: %v", l)
	}
	if strings.Contains(h.stdout.String(), "mobile") || strings.Contains(h.stdout.String(), "3547658910") {
		t.Error("the mobile number must never be printed")
	}
	if l := h.list("users", "list", "--role", "OPERATOR"); len(l) != 1 || l[0]["id"] != "113770000041267040" {
		t.Errorf("--role: %v", l)
	}
	if l := h.list("users", "list", "--group", "113770000014101150"); len(l) != 1 || l[0]["role"] != "operator" {
		t.Errorf("--group: %v", l)
	}
	if l := h.list("users", "list", "--name", "SECOND"); len(l) != 1 {
		t.Errorf("--name: %v", l)
	}
	checkEmpty(t, h, "users", "list", "--role", "billing_contact")
	checkEmpty(t, h, "users", "list", "--group", "1")
	if code := h.run("users", "list", "--role", "boss"); code != 2 {
		t.Errorf("bad --role: exit %d", code)
	}
	if code := h.run("users", "list", "--group", "a/b"); code != 2 {
		t.Errorf("bad --group: exit %d", code)
	}
	checkLimit(t, h, "users", "list")
	checkTable(t, h, "users", "list")
	h.mustRun("users", "list", "--full")
	out := h.stdout.String()
	if !strings.Contains(out, "alert_settings") || strings.Contains(out, "3547658910") || strings.Contains(out, "5550100") || !strings.Contains(out, "REDACTED") {
		t.Errorf("--full should keep the record but redact mobile numbers: %s", out)
	}
}

func TestUsersGet(t *testing.T) {
	h := t8Harness(t)
	u := h.object("users", "get", "113770000041267039")
	if u["name"] != "user name" || u["role"] != "super_admin" {
		t.Errorf("%v", u)
	}
	if _, has := u["email"]; has {
		t.Error("email only with --email")
	}
	if u := h.object("users", "get", "113770000041267039", "--email"); u["email"] != "example@abc.com" {
		t.Errorf("--email: %v", u)
	}
	checkTable(t, h, "users", "get", "113770000041267039")
	checkNotFound(t, h, "users", "get", "999")
	checkBadIDs(t, h, "users", "get")
}

func TestUserGroups(t *testing.T) {
	h := t8Harness(t)
	l := h.list("users", "groups", "list")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	g := l[0]
	ids, _ := g["user_ids"].([]any)
	if g["id"] != "726000000002465" || g["name"] != "Manager" || g["product"] != "site24x7" || len(ids) != 2 || g["user_count"] != 2.0 ||
		g["attribute_group_id"] != "113770000041197709" {
		t.Errorf("first %v", g)
	}
	if l[1]["product"] != "statusiq" {
		t.Errorf("second %v", l[1])
	}
	if h.lastReq().URL != "/user_groups" || h.lastReq().Accept != v20 {
		t.Errorf("req %+v", h.lastReq())
	}
	if l := h.list("users", "groups", "list", "--name", "OPER"); len(l) != 1 {
		t.Errorf("--name: %v", l)
	}
	checkEmpty(t, h, "users", "groups", "list", "--name", "zzz")
	checkLimit(t, h, "users", "groups", "list")
	checkTable(t, h, "users", "groups", "list")
	checkTable(t, h, "users", "groups", "list", "--full")
	h.mustRun("users", "groups", "list", "--full")
	if !strings.Contains(h.stdout.String(), "product_id") {
		t.Error("--full should keep the API records")
	}
	d := h.object("users", "groups", "get", "113770000041195204")
	if d["name"] != "Manager" || d["user_count"] != 2.0 {
		t.Errorf("get %v", d)
	}
	checkNotFound(t, h, "users", "groups", "get", "999")
	checkBadIDs(t, h, "users", "groups", "get")
}
