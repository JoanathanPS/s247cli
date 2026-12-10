package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/JoanathanPS/s247cli/internal/output"
)

// Response shapes seen live from Site24x7 for an ID that does not exist.
const (
	live404        = `HTTP 404 {"error_code":1001,"message":"Resource not found."}`
	live500Invalid = `HTTP 500 {"error_code":1000,"message":"Invalid data provided for the resource - /api/it_automation/1."}`
	live400Monitor = `HTTP 400 {"error_code":2009,"message":"Invalid Monitor ID."}`
	live401NoAuth  = `HTTP 401 {"error_code":1100,"message":"You are not authorized to perform this operation."}`
	liveEmptyList  = `{"code":0,"message":"success","data":[]}`
	liveNoAnnounce = `{"code":0,"message":"success","data":{"announcements":[]}}`
	liveNoAnomaly  = `{"code":0,"message":"success","data":{"anomaly_table_data":[]}}`
)

func liveErrCode(t *testing.T, h *harness) string {
	t.Helper()
	var m struct {
		Error struct{ Code string }
	}
	if err := json.Unmarshal(h.stderr.Bytes(), &m); err != nil {
		t.Fatalf("stderr is not one JSON error: %v\n%s", err, h.stderr.String())
	}
	return m.Error.Code
}

func TestUnknownIDExitsNotFound(t *testing.T) {
	cases := []struct {
		name   string
		routes map[string]string
		args   []string
		reqs   int // API requests the command may make
	}{
		{"automations get 500 invalid data", map[string]string{"/it_automation/1": live500Invalid}, []string{"automations", "get", "1"}, 1},
		{"users get 500 invalid data", map[string]string{"/users/1": live500Invalid}, []string{"users", "get", "1"}, 1},
		{"logs monitor 400 invalid id", map[string]string{"/reports/log_reports/1": live400Monitor}, []string{"logs", "monitor", "1"}, 1},
		{"status-pages announcements empty list", map[string]string{"/announcement/1": liveNoAnnounce, "/status_dashboards/1": live404}, []string{"status-pages", "announcements", "1"}, 2},
		{"anomalies monitor empty list", map[string]string{"/reports/anomaly/monitors/type": liveNoAnomaly, "/monitors/1": live404}, []string{"anomalies", "monitor", "1"}, 2},
		{"anomalies group empty list", map[string]string{"/reports/anomaly/monitor_groups": liveNoAnomaly, "/monitor_groups/1": live404}, []string{"anomalies", "group", "1"}, 2},
		{"tags monitors empty list", map[string]string{"/tags/1/monitors": liveEmptyList, "/tags/1": live404}, []string{"tags", "monitors", "1"}, 2},
		{"tags get 404", map[string]string{"/tags/1": live404}, []string{"tags", "get", "1"}, 1},
		{"oncall get 404", map[string]string{"/on_call_schedules/1": live404}, []string{"oncall", "get", "1"}, 1},
		{"maintenance get 404", map[string]string{"/maintenance/1": live404}, []string{"maintenance", "get", "1"}, 1},
		{"users groups get 404", map[string]string{"/user_groups/1": live404}, []string{"users", "groups", "get", "1"}, 1},
		{"monitors groups view 404", map[string]string{"/monitor_group_view/1": live404}, []string{"monitors", "groups", "view", "1"}, 1},
		{"reports sla summary 404", map[string]string{"/reports/sla_reports/executive_summary/1": live404}, []string{"reports", "sla", "summary", "1"}, 1},
		{"apm app 404", map[string]string{"/apminsight/app/1/H": `HTTP 404 {"error_code":6000,"message":"invalid apminsight monitor id"}`}, []string{"apm", "app", "1"}, 1},
		{"rum app 404", map[string]string{"/rum/web/view/1/H": `HTTP 404 {"error_code":1009,"message":"Invalid URL - '/api/rum/web/view/1/H'."}`}, []string{"rum", "app", "1"}, 1},
		{"notification profile 404", map[string]string{"/notification_profiles/1": `HTTP 404 {"error_code":1001,"message":"Resource not found.","error_info":{"Resource Id:":"profile_id : 1"}}`}, []string{"monitor-profiles", "notification", "get", "1"}, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := t8Harness(t)
			for p, b := range c.routes {
				h.routes[p] = b
			}
			h.reqs = nil
			if code := h.run(c.args...); code != output.ExitNotFound {
				t.Fatalf("exit %d, want 4: out=%s err=%s", code, h.stdout.String(), h.stderr.String())
			}
			if got := liveErrCode(t, h); got != "not_found" {
				t.Errorf("code %q, want not_found", got)
			}
			if h.stdout.Len() != 0 {
				t.Errorf("stdout must stay empty on an error: %s", h.stdout.String())
			}
			if n := len(h.requests()); n != c.reqs {
				t.Errorf("%d API requests, want %d (an invalid-data answer is not retried)", n, c.reqs)
			}
		})
	}
}

// A record that exists but has nothing to list is not an error.
func TestEmptyResultForRealIDStaysOK(t *testing.T) {
	cases := []struct {
		name   string
		routes map[string]string
		args   []string
	}{
		{"announcements", map[string]string{"/announcement/1": liveNoAnnounce, "/status_dashboards/1": `{"code":0,"data":{}}`}, []string{"status-pages", "announcements", "1"}},
		{"anomalies monitor", map[string]string{"/reports/anomaly/monitors/type": liveNoAnomaly, "/monitors/1": `{"code":0,"data":{}}`}, []string{"anomalies", "monitor", "1"}},
		{"anomalies group", map[string]string{"/reports/anomaly/monitor_groups": liveNoAnomaly, "/monitor_groups/1": `{"code":0,"data":{}}`}, []string{"anomalies", "group", "1"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := t8Harness(t)
			for p, b := range c.routes {
				h.routes[p] = b
			}
			if l := h.list(c.args...); len(l) != 0 {
				t.Errorf("want an empty list: %v", l)
			}
			if n := len(h.requests()); n != 2 {
				t.Errorf("%d requests, want the list plus one existence check", n)
			}
		})
	}
}

// A list with rows never pays for the existence check.
func TestNonEmptyListSkipsExistenceCheck(t *testing.T) {
	h := t8Harness(t)
	h.mustRun("status-pages", "announcements", "113770000041403071")
	if n := len(h.requests()); n != 1 {
		t.Errorf("%d requests, want 1", n)
	}
}

// When the existence check itself fails for another reason (a missing scope),
// the empty result is reported as it came: nothing says the ID is wrong.
func TestExistenceCheckFailureKeepsEmptyList(t *testing.T) {
	h := t8Harness(t)
	h.routes["/announcement/1"] = liveNoAnnounce
	h.routes["/status_dashboards/1"] = live401NoAuth
	if l := h.list("status-pages", "announcements", "1"); len(l) != 0 {
		t.Errorf("%v", l)
	}
}

// The invalid-data answer maps to not_found only for a command that takes an
// ID. Anywhere else it is still a server failure (exit 5).
func TestInvalidDataOnListIsNotNotFound(t *testing.T) {
	h := t8Harness(t)
	h.routes["/users"] = live500Invalid
	if code := h.run("users", "list"); code != output.ExitRetry {
		t.Errorf("exit %d, want 5: %s", code, h.stderr.String())
	}
	h.routes["/users/1"] = `HTTP 500 {"error_code":9999,"message":"Internal error"}`
	if code := h.run("users", "get", "1"); code != output.ExitRetry {
		t.Errorf("a genuine 500 must stay exit 5, got %d: %s", code, h.stderr.String())
	}
	if !strings.Contains(h.stderr.String(), "temporary") {
		t.Errorf("%s", h.stderr.String())
	}
}

// RUM application details answers an unknown ID with an empty object and
// status 200. A record that exists always has fields.
func TestEmptyRecordIsNotFound(t *testing.T) {
	h := t8Harness(t)
	h.routes["/rum/web/view/1/H"] = `{"code":0,"message":"success","data":{}}`
	if code := h.run("rum", "app", "1"); code != output.ExitNotFound {
		t.Fatalf("exit %d, want 4: %s", code, h.stderr.String())
	}
	// An existing tag with no monitors answers an empty list and stays exit 0.
	h.routes["/tags/2/monitors"] = liveEmptyList
	h.routes["/tags/2"] = `{"code":0,"data":{"id":"2"}}`
	if code := h.run("tags", "monitors", "2"); code != 0 {
		t.Errorf("tags monitors for a real tag: exit %d: %s", code, h.stderr.String())
	}
}

// An ID that belongs to no record of the account can come back as 401 with
// code 1100. It cannot be told from a missing scope, so it stays an auth error
// (exit 3), access_denied, with a hint that names the causes.
func TestUnauthorizedIDStaysAuthError(t *testing.T) {
	h := t8Harness(t)
	h.routes["/tags/1"] = live401NoAuth
	if code := h.run("tags", "get", "1"); code != output.ExitAuth {
		t.Fatalf("exit %d, want 3: %s", code, h.stderr.String())
	}
	if !strings.Contains(h.stderr.String(), `"access_denied"`) || !strings.Contains(h.stderr.String(), "wrong account, wrong data center, or missing scope") {
		t.Errorf("hint: %s", h.stderr.String())
	}
}

// current_status/group answers an unknown group with status 200 and no group_id.
func TestStatusUnknownGroupIsNotFound(t *testing.T) {
	h := t8Harness(t)
	h.routes["/current_status/group/1"] = `{"code":0,"message":"success","data":{"monitors":[]}}`
	if code := h.run("status", "--group", "1"); code != output.ExitNotFound {
		t.Fatalf("exit %d, want 4: %s", code, h.stderr.String())
	}
}
