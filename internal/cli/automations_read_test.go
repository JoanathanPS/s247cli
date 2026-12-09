package cli

import (
	"strings"
	"testing"
	"time"
)

func TestAutomationsListNeverPrintsSecrets(t *testing.T) {
	h := t8Harness(t)
	h.routes["/it_automation"] = strings.ReplaceAll(h.routes["/it_automation"], `"password": "REDACTED"`, `"password": "s3cr3t-pass"`)
	h.routes["/it_automation"] = strings.ReplaceAll(h.routes["/it_automation"], `"username": "REDACTED"`, `"username": "svc-user"`)
	l := h.list("automations", "list")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	if l[0]["id"] != "25000000139280" || l[0]["name"] != "Updated Actions" || l[0]["type"] != "invoke_url" || l[0]["timeout_sec"] != 15.0 {
		t.Errorf("first %v", l[0])
	}
	if l[1]["type"] != "server_script" || l[1]["timeout_sec"] != 30.0 {
		t.Errorf("second %v", l[1])
	}
	for _, leak := range []string{"s3cr3t-pass", "svc-user", "password", "username", "action_url", "192.168.223.94"} {
		if strings.Contains(h.stdout.String(), leak) {
			t.Errorf("compact output contains %q: %s", leak, h.stdout.String())
		}
	}
	h.mustRun("automations", "list", "--full")
	out := h.stdout.String()
	if strings.Contains(out, "s3cr3t-pass") || strings.Contains(out, "svc-user") || !strings.Contains(out, "REDACTED") || !strings.Contains(out, "action_url") {
		t.Errorf("--full should keep the record with secrets redacted: %s", out)
	}
	if r := h.lastReq(); r.URL != "/it_automation" || r.Accept != v20 {
		t.Errorf("req %+v", r)
	}
}

func TestAutomationsListFilters(t *testing.T) {
	h := t8Harness(t)
	if l := h.list("automations", "list", "--type", "SERVER_SCRIPT"); len(l) != 1 || l[0]["id"] != "25000000941003" {
		t.Errorf("--type: %v", l)
	}
	if l := h.list("automations", "list", "--name", "updated"); len(l) != 1 {
		t.Errorf("--name: %v", l)
	}
	checkEmpty(t, h, "automations", "list", "--type", "lambda")
	checkLimit(t, h, "automations", "list")
	checkTable(t, h, "automations", "list")
	checkTable(t, h, "automations", "list", "--full")
}

func TestAutomationsGet(t *testing.T) {
	h := t8Harness(t)
	d := h.object("automations", "get", "25000001020037")
	if d["name"] != "api script" || d["timeout_sec"] != 30.0 {
		t.Errorf("%v", d)
	}
	checkTable(t, h, "automations", "get", "25000001020037")
	h.mustRun("automations", "get", "25000001020037", "--full")
	checkNotFound(t, h, "automations", "get", "999")
	checkBadIDs(t, h, "automations", "get")
}

func TestAutomationsLogs(t *testing.T) {
	h := t8Harness(t)
	l := h.list("automations", "logs", "--date", "2026-12-01")
	if len(l) != 2 {
		t.Fatalf("%v", l)
	}
	if l[0]["status"] != "success" || l[0]["action"] != "webhook.site" || l[0]["type"] != "invoke_url" || l[0]["reason"] != "Execute on Trouble" || l[0]["monitor"] != "monitor_name" {
		t.Errorf("first %v", l[0])
	}
	if l[1]["status"] != "failed" || l[1]["response"] != "Request URI does not exist." {
		t.Errorf("second %v", l[1])
	}
	if r := h.lastReq(); r.URL != "/it_automation/log_report?date=2026-12-01" || r.Accept != v20 {
		t.Errorf("req %+v", r)
	}
	if l := h.list("automations", "logs", "--date", "2026-12-01", "--failed"); len(l) != 1 || l[0]["status"] != "failed" {
		t.Errorf("--failed: %v", l)
	}
	if l := h.list("automations", "logs", "--date", "2026-12-01", "--action", "2999531111001750068"); len(l) != 1 || l[0]["status"] != "success" {
		t.Errorf("--action: %v", l)
	}
	checkEmpty(t, h, "automations", "logs", "--date", "2026-12-01", "--action", "1")
	checkLimit(t, h, "automations", "logs", "--date", "2026-12-01")
	checkTable(t, h, "automations", "logs", "--date", "2026-12-01")
	h.mustRun("automations", "logs")
	if want := "/it_automation/log_report?date=" + time.Now().Format("2006-01-02"); h.lastReq().URL != want {
		t.Errorf("default date: %s, want %s", h.lastReq().URL, want)
	}
	before := len(h.requests())
	for _, args := range [][]string{{"--date", "01-12-2026"}, {"--date", "tomorrow"}, {"--action", "a/b"}} {
		if code := h.run(append([]string{"automations", "logs"}, args...)...); code != 2 {
			t.Errorf("%v: exit %d", args, code)
		}
	}
	if len(h.requests()) != before {
		t.Error("a bad flag still reached the API")
	}
}
