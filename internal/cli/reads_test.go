package cli

import (
	"strings"
	"testing"

	"github.com/JoanathanPS/s247cli/internal/output"
)

const notFoundBody = `HTTP 404 {"code":1150,"message":"Resource not found"}`

// addT8Routes routes every path of the read command groups to its docs
// fixture; an ID of 999 answers 404 on each.
func addT8Routes(t *testing.T, h *harness) {
	t.Helper()
	f := func(name string) string { return docFixture(t, name) }
	for path, body := range map[string]string{
		"/tags":                                                     f("tags.json"),
		"/tags/113770000041271035":                                  f("tag.json"),
		"/tags/113770000041271035/monitors":                         f("tag_monitors.json"),
		"/threshold_profiles":                                       f("threshold_profiles.json"),
		"/threshold_profiles/113770000041195208":                    f("threshold_profile.json"),
		"/notification_profiles":                                    f("notification_profiles.json"),
		"/notification_profiles/113770000041409003":                 f("notification_profile.json"),
		"/location_profiles":                                        f("location_profiles.json"),
		"/location_profiles/726000000002465":                        f("location_profile.json"),
		"/location_template":                                        f("location_template.json"),
		"/users":                                                    f("users.json"),
		"/users/113770000041267039":                                 f("user.json"),
		"/user_groups":                                              f("user_groups.json"),
		"/user_groups/113770000041195204":                           f("user_group.json"),
		"/maintenance":                                              f("maintenance.json"),
		"/maintenance/113770000041409009":                           f("maintenance_one.json"),
		"/it_automation":                                            f("it_automation.json"),
		"/it_automation/25000001020037":                             f("it_automation_one.json"),
		"/it_automation/log_report":                                 f("it_automation_log_report.json"),
		"/audit_logs":                                               f("audit_logs.json"),
		"/on_call_schedules":                                        f("on_call_schedules.json"),
		"/on_call_schedules/113770000041197744":                     f("on_call_schedule.json"),
		"/status_dashboards":                                        f("status_dashboards.json"),
		"/status_dashboards/113770000041403071":                     f("status_dashboard.json"),
		"/announcement/113770000041403071":                          f("announcements.json"),
		"/monitor_group_view/165519000011756001":                    f("monitor_group_view.json"),
		"/reports/sla_reports/availability":                         f("sla_availability.json"),
		"/reports/sla_reports/response":                             f("sla_response.json"),
		"/reports/sla_reports/composite":                            f("sla_composite.json"),
		"/reports/sla_reports/executive_summary/165519000011756001": f("sla_executive_summary.json"),
		"/reports/anomaly":                                          f("anomaly_dashboard.json"),
		"/reports/anomaly/monitors/type":                            f("anomaly_monitor.json"),
		"/reports/anomaly/monitor_groups":                           f("anomaly_group.json"),
		"/apminsight/app/H":                                         f("apm_apps.json"),
		"/apminsight/app/SD/01.12.2026":                             f("apm_apps.json"),
		"/apminsight/app/101071000000034001/H":                      f("apm_app.json"),
		"/apminsight/ins/H":                                         f("apm_instances.json"),
		"/rum/web/view/userapps/H":                                  f("rum_apps.json"),
		"/rum/web/view/1000000005003/H":                             f("rum_app.json"),
		"/short/msp/customers":                                      f("msp_customers.json"),
		"/msp/monitors/status":                                      f("msp_monitors_status.json"),
		"/msp/customers/monitors/status":                            f("msp_customers_status.json"),
		"/msp/customers/monitors/status/count":                      f("msp_customers_count.json"),
	} {
		h.routes[path] = body
	}
	for _, p := range []string{
		"/tags/999", "/tags/999/monitors", "/threshold_profiles/999", "/notification_profiles/999",
		"/location_profiles/999", "/users/999", "/user_groups/999", "/maintenance/999",
		"/it_automation/999", "/on_call_schedules/999", "/status_dashboards/999", "/announcement/999",
		"/monitor_group_view/999", "/reports/sla_reports/executive_summary/999",
		"/apminsight/app/999/H", "/rum/web/view/999/H",
	} {
		h.routes[p] = notFoundBody
	}
}

// t8Harness is a logged-in agent harness with the read-group routes.
func t8Harness(t *testing.T) *harness {
	t.Helper()
	h := loggedIn(t)
	h.env["S247_AGENT"] = "1"
	addT8Routes(t, h)
	h.reqs = nil
	return h
}

func (h *harness) mustRun(args ...string) {
	h.t.Helper()
	if code := h.run(args...); code != 0 {
		h.t.Fatalf("%v: exit %d: %s", args, code, h.stderr.String())
	}
}

// list runs a list command and returns data as a slice of objects.
func (h *harness) list(args ...string) []map[string]any {
	h.t.Helper()
	h.mustRun(args...)
	arr, ok := h.json()["data"].([]any)
	if !ok {
		h.t.Fatalf("%v: data is not a list: %s", args, h.stdout.String())
	}
	out := make([]map[string]any, len(arr))
	for i, x := range arr {
		out[i], _ = x.(map[string]any)
	}
	return out
}

// object runs a get command and returns data as an object.
func (h *harness) object(args ...string) map[string]any {
	h.t.Helper()
	h.mustRun(args...)
	d, ok := h.json()["data"].(map[string]any)
	if !ok {
		h.t.Fatalf("%v: data is not an object: %s", args, h.stdout.String())
	}
	return d
}

func (h *harness) meta() map[string]any {
	h.t.Helper()
	m, _ := h.json()["meta"].(map[string]any)
	return m
}

func (h *harness) lastReq() apiReq {
	h.t.Helper()
	r := h.requests()
	if len(r) == 0 {
		h.t.Fatal("no API request was made")
	}
	return r[len(r)-1]
}

// checkNotFound runs args (a get of the ID 999) and wants exit 4.
func checkNotFound(t *testing.T, h *harness, args ...string) {
	t.Helper()
	if code := h.run(args...); code != output.ExitNotFound {
		t.Errorf("%v: exit %d, want 4: %s", args, code, h.stderr.String())
	}
}

// checkBadIDs runs prefix + each bad ID: exit 2 and no API request.
func checkBadIDs(t *testing.T, h *harness, prefix ...string) {
	t.Helper()
	before := len(h.requests())
	for _, bad := range []string{"../x", "12a", "1/2"} {
		if code := h.run(append(append([]string{}, prefix...), bad)...); code != output.ExitUsage {
			t.Errorf("%v %q: exit %d, want 2", prefix, bad, code)
		}
	}
	if len(h.requests()) != before {
		t.Errorf("%v: a rejected ID still reached the API", prefix)
	}
}

// checkTable runs args with -o table and wants exit 0 and some output.
func checkTable(t *testing.T, h *harness, args ...string) {
	t.Helper()
	if code := h.run(append(args, "-o", "table")...); code != 0 || strings.TrimSpace(h.stdout.String()) == "" {
		t.Errorf("%v -o table: exit %d: %s", args, code, h.stderr.String())
	}
}

// checkLimit runs a list with --limit 1 and wants a truncated meta.
func checkLimit(t *testing.T, h *harness, args ...string) {
	t.Helper()
	h.mustRun(append(args, "--limit", "1")...)
	if m := h.meta(); m["truncated"] != true || m["count"] != 1.0 {
		t.Errorf("%v --limit 1: meta %v", args, m)
	}
}

// checkEmpty runs a list that matches nothing and wants "data":[].
func checkEmpty(t *testing.T, h *harness, args ...string) {
	t.Helper()
	h.mustRun(args...)
	if l, ok := h.json()["data"].([]any); !ok || len(l) != 0 {
		t.Errorf("%v: no match should give [], got %s", args, h.stdout.String())
	}
}

func accept(h *harness) string { return h.lastReq().Accept }

const (
	v20 = "application/json; version=2.0"
	v21 = "application/json; version=2.1"
)

// t8Runs is the GET-only run list of the read command groups (TestEveryCommandIsGETOnly).
func t8Runs() [][]string {
	return [][]string{
		{"tags", "list"}, {"tags", "get", "113770000041271035"}, {"tags", "monitors", "113770000041271035"},
		{"monitor-profiles", "threshold", "list"}, {"monitor-profiles", "threshold", "get", "113770000041195208"},
		{"monitor-profiles", "notification", "list"}, {"monitor-profiles", "notification", "get", "113770000041409003"},
		{"monitor-profiles", "location", "list"}, {"monitor-profiles", "location", "get", "726000000002465"},
		{"users", "list"}, {"users", "get", "113770000041267039"},
		{"users", "groups", "list"}, {"users", "groups", "get", "113770000041195204"},
		{"maintenance", "list"}, {"maintenance", "get", "113770000041409009"},
		{"automations", "list"}, {"automations", "get", "25000001020037"}, {"automations", "logs", "--date", "2026-12-01"},
		{"audit", "list"},
		{"monitors", "groups", "view", "165519000011756001"},
		{"reports", "sla", "availability"}, {"reports", "sla", "response"}, {"reports", "sla", "composite"},
		{"reports", "sla", "summary", "165519000011756001"},
		{"anomalies", "list"}, {"anomalies", "monitor", "113770000055242275"}, {"anomalies", "group", "113770000055242217"},
		{"apm", "apps"}, {"apm", "app", "101071000000034001"}, {"apm", "instances"},
		{"rum", "apps"}, {"rum", "app", "1000000005003"},
		{"msp", "customers"}, {"msp", "monitors"}, {"msp", "status"}, {"msp", "counts"},
		{"status-pages", "list"}, {"status-pages", "get", "113770000041403071"}, {"status-pages", "announcements", "113770000041403071"},
		{"oncall", "list"}, {"oncall", "get", "113770000041197744"},
	}
}
