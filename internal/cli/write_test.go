package cli

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/internal/s247test"
)

// Docs sample IDs (testdata/fixtures/docs), not from any account.
const (
	wMaint   = "113770000041409009"
	wAction  = "25000000139280"
	wMonitor = "123412341234123411"
)

// writeHarness has a read login, a write login and the stateful fake.
// Nothing here can reach Site24x7: the API URL is the local test server.
func writeHarness(t *testing.T) (*harness, *s247test.Server) {
	t.Helper()
	h := loggedIn(t)
	if code := h.run("auth", "login", "--write"); code != 0 {
		t.Fatalf("write login: exit %d: %s", code, h.stderr.String())
	}
	f := s247test.New(h.zoho.Scope)
	f.Seed(s247test.Maintenance, wMaint, map[string]any{
		"maintenance_id": wMaint, "display_name": "Weekly by days", "description": "BI-WEEKLY", "maintenance_type": 8,
		"maintenance_status": "V", "timezone": "IST", "week_days": []int{3, 5}, "start_time": "14:26", "duration": 30,
		"execute_every": 2, "maintenance_start_on": "2022-08-03", "maintenance_end_type": 0, "selection_type": 2,
		"monitors": []string{wMonitor}, "maintenance_start_time": "2022-08-03T15:22:10+0530", "zuid": "65478659",
		"perform_monitoring": true,
	})
	f.Seed(s247test.Automation, wAction, map[string]any{
		"action_id": wAction, "action_name": "Updated Actions", "action_type": 1, "action_method": "P",
		"action_url": "http://192.168.223.94:8090/manager/status", "action_timeout": 15, "send_incident_parameters": true,
		"send_in_json_format": true,
	})
	f.Seed(s247test.Monitor, wMonitor, map[string]any{
		"monitor_id": wMonitor, "display_name": "DNS", "type": "DNS", "dns_host": "site-centos-64-1", "dns_port": "53",
		"domain_name": "site24x7.com", "lookup_type": 2, "check_frequency": "5", "timeout": 15, "state": 0,
		"threshold_profile_id": "123412341234123414", "notification_profile_id": "123412341234123413",
		"location_profile_id": "123412341234123412", "user_group_ids": []string{"123412341234123415"},
	})
	h.mu.Lock()
	h.fake = f
	h.mu.Unlock()
	return h, f
}

func errCode(t *testing.T, h *harness) string {
	t.Helper()
	var e struct {
		Error struct{ Code, Hint string } `json:"error"`
	}
	lines := strings.Split(strings.TrimSpace(h.stderr.String()), "\n")
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &e); err != nil {
		t.Fatalf("stderr is not an error document: %s", h.stderr.String())
	}
	return e.Error.Code
}

func planHashOf(t *testing.T, h *harness) string {
	t.Helper()
	d := h.json()["data"].(map[string]any)
	ph, _ := d["plan_hash"].(string)
	if ph == "" {
		t.Fatalf("no plan_hash: %s", h.stdout.String())
	}
	return ph
}

var createOnce = []string{"maintenance", "create", "--name", "DB patch", "--monitor", wMonitor, "--type", "once",
	"--start-date", "2026-12-20", "--start-time", "22:00", "--end-date", "2026-12-20", "--end-time", "23:00"}

// Every write command without --yes sends no write and exits 6.
func TestWriteCommandsDryRunByDefault(t *testing.T) {
	h, f := writeHarness(t)
	runs := map[string][]string{
		"maintenance create": createOnce,
		"maintenance update": {"maintenance", "update", wMaint, "--duration", "45"},
		"maintenance delete": {"maintenance", "delete", wMaint, "--confirm-name", "Weekly by days"},
		"automations create": {"automations", "create", "--name", "Page on-call", "--url", "https://hooks.example.com/x"},
		"automations update": {"automations", "update", wAction, "--timeout", "30"},
	}
	for name := range writeCommands {
		// "automations map" is not enabled: see TestAutomationsMapNotEnabled.
		if name != "apply" && name != "automations map" && runs[name] == nil {
			t.Errorf("no dry-run case for %q", name)
		}
	}
	for name, args := range runs {
		if code := h.run(args...); code != output.ExitConfirm {
			t.Errorf("%s: exit %d, want 6: %s", name, code, h.stderr.String())
			continue
		}
		if c := errCode(t, h); c != "needs_confirmation" {
			t.Errorf("%s: error code %q", name, c)
		}
		d := h.json()["data"].(map[string]any)
		ch := d["changes"].([]any)[0].(map[string]any)
		diff, _ := ch["diff"].([]any)
		if ch["action"] == "create" {
			if ch["after"] == nil || ch["diff"] != nil || ch["payload"] != nil {
				t.Errorf("%s: a create shows only after: %v", name, ch)
			}
		} else if len(diff) == 0 {
			t.Errorf("%s: no diff", name)
		}
		if d["dry_run"] != true || ch["command"] != name || ch["hash"] == "" {
			t.Errorf("%s: plan %v", name, d)
		}
	}
	if w := f.Writes(); len(w) != 0 {
		t.Fatalf("dry runs sent %d writes: %+v", len(w), w)
	}
	for _, r := range f.Requests() {
		if !strings.Contains(r.Scope, ".Read") {
			t.Errorf("dry-run read %s used scope %q", r.Path, r.Scope)
		}
	}
}

func TestMaintenanceCreateApplyVerifyAndLog(t *testing.T) {
	h, f := writeHarness(t)
	if code := h.run(createOnce...); code != output.ExitConfirm {
		t.Fatalf("dry run exit %d", code)
	}
	ph := planHashOf(t, h)
	if code := h.run(append(createOnce, "--yes", "--expect", ph)...); code != 0 {
		t.Fatalf("apply exit %d: %s", code, h.stderr.String())
	}
	d := h.json()["data"].(map[string]any)
	ch := d["changes"].([]any)[0].(map[string]any)
	id, _ := ch["result_id"].(string)
	if d["dry_run"] != false || ch["applied"] != true || ch["verified"] != true || id == "" {
		t.Fatalf("result %v", d)
	}
	rec := f.Record(s247test.Maintenance, id)
	if rec["display_name"] != "DB patch" || rec["maintenance_type"] != 3.0 || rec["selection_type"] != 2.0 ||
		!strings.HasPrefix(rec["description"].(string), "created by s247cli") {
		t.Errorf("created %v", rec)
	}
	w := f.Writes()
	if len(w) != 1 || w[0].Method != http.MethodPost || w[0].Path != "/maintenance" || w[0].Accept != "application/json; version=2.0" {
		t.Fatalf("writes %+v", w)
	}
	if !strings.Contains(w[0].Scope, "Site24x7.Operations.Create") || strings.Contains(w[0].Scope, ".Read") {
		t.Errorf("write used scope %q, want the write login", w[0].Scope)
	}
	reqs := f.Requests()
	if last := reqs[len(reqs)-1]; last.Method != http.MethodGet || last.Path != "/maintenance/"+id {
		t.Errorf("no read-back after the write: %+v", last)
	}
	b, err := os.ReadFile(filepath.Join(h.env["S247_CONFIG_DIR"], "writes.log"))
	if err != nil {
		t.Fatal(err)
	}
	var entry map[string]any
	if err := json.Unmarshal(b, &entry); err != nil || entry["result"] != "ok" || entry["plan_hash"] != ph ||
		entry["endpoint"] != "POST /maintenance" || entry["result_id"] != id {
		t.Errorf("log %s (%v)", b, err)
	}
	if strings.Contains(string(b), "access-") || strings.Contains(string(b), "refresh-") {
		t.Error("write log holds a token")
	}
}

func TestExpectRefusesChangedState(t *testing.T) {
	h, f := writeHarness(t)
	// With the response cache on, plans must still read live state.
	h.env["S247_CACHE"] = "1"
	h.env["S247_CACHE_DIR"] = t.TempDir()
	args := []string{"maintenance", "update", wMaint, "--duration", "45"}
	h.run(args...)
	ph := planHashOf(t, h)
	rec := f.Record(s247test.Maintenance, wMaint)
	rec["start_time"] = "15:00" // someone else changes it
	f.Seed(s247test.Maintenance, wMaint, rec)
	if code := h.run(append(args, "--yes", "--expect", ph)...); code != output.ExitConfirm || errCode(t, h) != "plan_changed" {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	if len(f.Writes()) != 0 {
		t.Fatal("a stale plan was sent")
	}
}

func TestMaintenanceUpdateSendsFullBody(t *testing.T) {
	h, f := writeHarness(t)
	args := []string{"maintenance", "update", wMaint, "--duration", "45"}
	h.run(args...)
	d := h.json()["data"].(map[string]any)
	diff := d["changes"].([]any)[0].(map[string]any)["diff"].([]any)
	if len(diff) != 1 || diff[0].(map[string]any)["key"] != "duration" {
		t.Errorf("diff %v", diff)
	}
	if code := h.run(append(args, "--yes")...); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	w := f.Writes()[0]
	if w.Method != http.MethodPut || w.Path != "/maintenance/"+wMaint || w.Body["display_name"] != "Weekly by days" ||
		w.Body["duration"] != 45.0 || w.Body["week_days"] == nil {
		t.Errorf("PUT %+v", w)
	}
	for _, k := range []string{"maintenance_id", "zuid", "maintenance_status", "maintenance_start_time"} {
		if _, ok := w.Body[k]; ok {
			t.Errorf("read-only key %s sent", k)
		}
	}
	if code := h.run(args...); code != output.ExitUsage || errCode(t, h) != "no_change" {
		t.Errorf("unchanged update: exit %d", code)
	}
}

func TestWriteNeedsTheWriteLogin(t *testing.T) {
	h, f := writeHarness(t)
	if code := h.run("auth", "logout", "--write"); code != 0 {
		t.Fatalf("logout --write exit %d", code)
	}
	if code := h.run("auth", "status"); code != 0 {
		t.Fatalf("read login gone after logout --write: %s", h.stderr.String())
	}
	if w := h.json()["data"].(map[string]any)["write"].(map[string]any); w["logged_in"] != false {
		t.Errorf("write status %v", w)
	}
	if code := h.run(append(createOnce, "--yes")...); code != output.ExitAuth || errCode(t, h) != "write_login_required" {
		t.Errorf("exit %d: %s", code, h.stderr.String())
	}
	// The read env token never authorizes a write.
	h.env["S247_ACCESS_TOKEN"] = "anything"
	if code := h.run(append(createOnce, "--yes")...); code != output.ExitAuth {
		t.Errorf("env read token: exit %d", code)
	}
	if len(f.Writes()) != 0 {
		t.Fatal("a write was sent without the write login")
	}
}

func TestWriteChecksTheNeededScope(t *testing.T) {
	h, f := writeHarness(t)
	key := "default#write"
	tok, err := h.store.Load(key)
	if err != nil {
		t.Fatal(err)
	}
	tok.Scopes = []string{"Site24x7.Operations.Create"}
	if err := h.store.Save(key, tok); err != nil {
		t.Fatal(err)
	}
	if code := h.run("maintenance", "update", wMaint, "--duration", "45", "--yes"); code != output.ExitAuth || errCode(t, h) != "missing_write_scope" {
		t.Errorf("exit %d: %s", code, h.stderr.String())
	}
	if len(f.Writes()) != 0 {
		t.Fatal("sent without the scope")
	}
}

func TestAuthStatusShowsBothLogins(t *testing.T) {
	h, _ := writeHarness(t)
	if code := h.run("auth", "status"); code != 0 {
		t.Fatal(h.stderr.String())
	}
	out := h.stdout.String()
	if strings.Contains(out, "access-") || strings.Contains(out, "refresh-") {
		t.Fatalf("status leaked a token: %s", out)
	}
	d := h.json()["data"].(map[string]any)
	w := d["write"].(map[string]any)
	if w["logged_in"] != true || !strings.Contains(strings.Join(toStrings(w["scopes"]), ","), "Site24x7.Admin.Update") {
		t.Errorf("write %v", w)
	}
	if strings.Contains(strings.Join(toStrings(d["scopes"]), ","), ".Update") {
		t.Errorf("read login has write scopes: %v", d["scopes"])
	}
	if code := h.run("auth", "login", "--write", "--scopes", "x"); code != output.ExitUsage {
		t.Errorf("--write --scopes: exit %d", code)
	}
}

func toStrings(v any) []string {
	var out []string
	l, _ := v.([]any)
	for _, x := range l {
		s, _ := x.(string)
		out = append(out, s)
	}
	return out
}

func TestDeleteNeedsTheExactName(t *testing.T) {
	h, f := writeHarness(t)
	for _, name := range []string{"", "weekly by days", "Weekly by days "} {
		args := []string{"maintenance", "delete", wMaint, "--yes"}
		if name != "" {
			args = append(args, "--confirm-name", name)
		}
		if code := h.run(args...); code != output.ExitUsage || errCode(t, h) != "name_mismatch" {
			t.Errorf("name %q: exit %d: %s", name, code, h.stderr.String())
		}
	}
	if len(f.Writes()) != 0 {
		t.Fatal("deleted without the exact name")
	}
	if code := h.run("maintenance", "delete", wMaint, "--confirm-name", "Weekly by days", "--yes"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	if f.Record(s247test.Maintenance, wMaint) != nil {
		t.Error("not deleted")
	}
	if w := f.Writes(); len(w) != 1 || w[0].Method != http.MethodDelete || w[0].Body != nil {
		t.Errorf("writes %+v", w)
	}
}

func TestAgentsMustPassExpect(t *testing.T) {
	h, f := writeHarness(t)
	h.env["S247_AGENT"] = "1"
	if code := h.run(append(createOnce, "--yes")...); code != output.ExitUsage || errCode(t, h) != "expect_required" {
		t.Errorf("exit %d: %s", code, h.stderr.String())
	}
	if len(f.Writes()) != 0 {
		t.Fatal("sent without --expect")
	}
}

func TestVerifyFailureIsReportedAndLogged(t *testing.T) {
	h, f := writeHarness(t)
	f.DropOnWrite = []string{"end_time"}
	if code := h.run(append(createOnce, "--yes")...); code != output.ExitAPI || errCode(t, h) != "verify_failed" {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	b, _ := os.ReadFile(filepath.Join(h.env["S247_CONFIG_DIR"], "writes.log"))
	if !strings.Contains(string(b), `"result":"verify_failed"`) {
		t.Errorf("log %s", b)
	}
}

func TestMaintenanceInputChecks(t *testing.T) {
	h, f := writeHarness(t)
	bad := [][]string{
		{"maintenance", "create", "--name", "x", "--type", "once", "--start-date", "2026-12-20", "--start-time", "22:00", "--end-date", "2026-12-20", "--end-time", "23:00"}, // no selection
		{"maintenance", "create", "--name", "x", "--monitor", "1", "--group", "2", "--type", "daily", "--start-time", "01:00", "--end-time", "02:00"},
		{"maintenance", "create", "--name", "x", "--monitor", "../1", "--type", "daily", "--start-time", "01:00", "--end-time", "02:00"},
		{"maintenance", "create", "--name", "x", "--monitor", "1", "--type", "daily", "--start-time", "1am", "--end-time", "02:00"},
		{"maintenance", "create", "--name", "x", "--monitor", "1", "--type", "weekly", "--days", "sun", "--start-time", "01:00", "--duration", "2000"},
		{"maintenance", "create", "--name", "x", "--monitor", "1", "--type", "once", "--start-date", "2026-12-20", "--start-time", "23:00", "--end-date", "2026-12-20", "--end-time", "22:00"},
		{"maintenance", "update", "1/2", "--duration", "5"},
		{"maintenance", "update", wMaint},
	}
	for _, args := range bad {
		if code := h.run(args...); code != output.ExitUsage {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
	if len(f.Writes()) != 0 {
		t.Fatal("bad input was sent")
	}
}

func TestApplyPlanFile(t *testing.T) {
	h, f := writeHarness(t)
	dir := t.TempDir()
	plan := filepath.Join(dir, "plan.json")
	if code := h.run(append(createOnce, "--plan-out", plan)...); code != output.ExitConfirm {
		t.Fatalf("exit %d", code)
	}
	if code := h.run("apply", plan); code != output.ExitConfirm || errCode(t, h) != "needs_confirmation" {
		t.Fatalf("apply dry run exit %d: %s", code, h.stderr.String())
	}
	if code := h.run("apply", plan, "--only", "chg-9"); code != output.ExitUsage {
		t.Errorf("--only unknown: exit %d", code)
	}
	if code := h.run("apply", plan, "--yes"); code != 0 {
		t.Fatalf("apply exit %d: %s", code, h.stderr.String())
	}
	if f.Count(s247test.Maintenance) != 2 {
		t.Errorf("maintenances %d", f.Count(s247test.Maintenance))
	}

	// A plan made before someone else changed the object is refused.
	upd := filepath.Join(dir, "upd.json")
	h.run("maintenance", "update", wMaint, "--duration", "45", "--plan-out", upd)
	rec := f.Record(s247test.Maintenance, wMaint)
	rec["timezone"] = "UTC"
	f.Seed(s247test.Maintenance, wMaint, rec)
	n := len(f.Writes())
	if code := h.run("apply", upd, "--yes"); code != output.ExitConfirm || errCode(t, h) != "plan_changed" {
		t.Errorf("stale plan: exit %d: %s", code, h.stderr.String())
	}
	if len(f.Writes()) != n {
		t.Error("stale plan was sent")
	}

	// More than 5 changes, or a hand-edited all-monitors maintenance, are refused.
	var pf planFile
	b, _ := os.ReadFile(plan)
	if err := json.Unmarshal(b, &pf); err != nil {
		t.Fatal(err)
	}
	one := pf.Changes[0]
	pf.Changes = nil
	for i := 0; i < 6; i++ {
		c := one
		c.Ref = "chg-" + string(rune('1'+i))
		pf.Changes = append(pf.Changes, c)
	}
	writeJSON(t, plan, pf)
	if code := h.run("apply", plan); code != output.ExitUsage || errCode(t, h) != "too_many_changes" {
		t.Errorf("6 changes: exit %d: %s", code, h.stderr.String())
	}
	if code := h.run("apply", plan, "--max-changes", "9"); code != output.ExitUsage {
		t.Errorf("--max-changes 9: exit %d", code)
	}
	one.Spec.Fields["selection_type"] = 0
	pf.Changes = []planFileEntry{one}
	writeJSON(t, plan, pf)
	if code := h.run("apply", plan, "--yes"); code != output.ExitUsage || errCode(t, h) != "selection_required" {
		t.Errorf("all monitors: exit %d: %s", code, h.stderr.String())
	}
	if len(f.Writes()) != n {
		t.Error("a refused plan was sent")
	}
}

func writeJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, _ := json.Marshal(v)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestAutomationsCreateUpdate(t *testing.T) {
	h, f := writeHarness(t)
	args := []string{"automations", "create", "--name", "Page on-call", "--url", "https://hooks.example.com/x"}
	if code := h.run(append(args, "--yes")...); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	w := f.Writes()[0]
	if w.Path != "/it_automation" || w.Body["action_type"] != 1.0 || w.Body["action_method"] != "P" || w.Body["action_timeout"] != 15.0 {
		t.Errorf("create %+v", w)
	}
	for _, bad := range [][]string{
		{"automations", "create", "--name", "x", "--url", "ftp://h/x"},
		{"automations", "create", "--name", "x", "--url", "https://u:p@h/x"},
		{"automations", "create", "--name", "x", "--url", "https://h/x", "--timeout", "120"},
	} {
		if code := h.run(bad...); code != output.ExitUsage {
			t.Errorf("%v: exit %d", bad, code)
		}
	}
	if code := h.run("automations", "update", wAction, "--timeout", "30", "--yes"); code != 0 {
		t.Fatalf("update exit %d: %s", code, h.stderr.String())
	}
	if r := f.Record(s247test.Automation, wAction); r["action_timeout"] != 30.0 || r["action_url"] == nil {
		t.Errorf("updated %v", r)
	}
	// An automation with credentials is never sent back.
	r := f.Record(s247test.Automation, wAction)
	r["username"], r["password"], r["auth_method"] = "u", "masked", "B"
	f.Seed(s247test.Automation, wAction, r)
	n := len(f.Writes())
	if code := h.run("automations", "update", wAction, "--timeout", "40"); code != output.ExitUsage || errCode(t, h) != "unsafe_full_body" {
		t.Errorf("credentials: exit %d: %s", code, h.stderr.String())
	}
	if strings.Contains(h.stdout.String()+h.stderr.String(), "masked") {
		t.Error("a password was printed")
	}
	if len(f.Writes()) != n {
		t.Error("sent")
	}
}

// enableMap turns on "automations map" for one test.
func enableMap(t *testing.T) {
	t.Helper()
	automationsMapEnabled = true
	t.Cleanup(func() { automationsMapEnabled = false })
}

// While the guard is off, the command and plan files with a map change are
// refused before any request (no reads, no writes).
func TestAutomationsMapNotEnabled(t *testing.T) {
	h, f := writeHarness(t)
	n := len(f.Requests())
	for _, args := range [][]string{
		{"automations", "map", wAction, "--monitor", wMonitor, "--on", "down"},
		{"automations", "map", wAction, "--monitor", wMonitor, "--yes"},
	} {
		if code := h.run(args...); code != output.ExitUsage || errCode(t, h) != "not_enabled" {
			t.Errorf("%v: exit %d: %s", args, code, h.stderr.String())
		}
	}
	plan := filepath.Join(t.TempDir(), "plan.json")
	body := `{"version":1,"created":"2026-12-10T00:00:00Z","plan_hash":"x","changes":[{"ref":"chg-1","command":"automations map","hash":"x","spec":{"kind":"automation.map","id":"` + wAction + `","monitor":"` + wMonitor + `","on":["down"]}}]}`
	if err := os.WriteFile(plan, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := h.run("apply", plan); code != output.ExitUsage || errCode(t, h) != "not_enabled" {
		t.Errorf("apply: exit %d: %s", code, h.stderr.String())
	}
	if len(f.Requests()) != n || len(f.Writes()) != 0 {
		t.Error("a request was sent")
	}
}

func TestAutomationsMap(t *testing.T) {
	enableMap(t)
	h, f := writeHarness(t)
	args := []string{"automations", "map", wAction, "--monitor", wMonitor, "--on", "down", "--on", "trouble"}
	h.run(args...)
	diff := h.json()["data"].(map[string]any)["changes"].([]any)[0].(map[string]any)["diff"].([]any)
	if len(diff) != 1 || diff[0].(map[string]any)["key"] != "action_ids" {
		t.Errorf("diff %v", diff)
	}
	if code := h.run(append(args, "--yes")...); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	w := f.Writes()[0]
	if w.Method != http.MethodPut || w.Path != "/monitors/"+wMonitor || w.Accept != "application/json; version=2.1" ||
		!strings.Contains(w.Scope, "Site24x7.Admin.Update") {
		t.Errorf("write %+v", w)
	}
	if w.Body["display_name"] != "DNS" || w.Body["type"] != "DNS" || w.Body["threshold_profile_id"] == nil {
		t.Errorf("not the full body: %v", w.Body)
	}
	for _, k := range []string{"monitor_id", "state"} {
		if _, ok := w.Body[k]; ok {
			t.Errorf("read-only %s sent", k)
		}
	}
	if acts := f.Record(s247test.Monitor, wMonitor)["action_ids"].([]any); len(acts) != 2 {
		t.Errorf("action_ids %v", acts)
	}
	if code := h.run(args...); code != output.ExitUsage || errCode(t, h) != "no_change" {
		t.Errorf("mapped twice: exit %d", code)
	}
	if code := h.run("automations", "map", wAction, "--monitor", wMonitor, "--on", "critical"); code != output.ExitUsage {
		t.Errorf("--on critical: exit %d", code)
	}
	m := f.Record(s247test.Monitor, wMonitor)
	m["auth_pass"] = "masked"
	f.Seed(s247test.Monitor, wMonitor, m)
	if code := h.run("automations", "map", wAction, "--monitor", wMonitor, "--on", "up"); code != output.ExitUsage || errCode(t, h) != "unsafe_full_body" {
		t.Errorf("credentials: exit %d: %s", code, h.stderr.String())
	}
}

// TestOnlyWriteCommandsImportApiwrite keeps the write client out of every
// read path: only internal/cli/write_*.go and *_write.go may import it.
func TestOnlyWriteCommandsImportApiwrite(t *testing.T) {
	root := filepath.Join("..", "..")
	const pkg = "github.com/JoanathanPS/s247cli/internal/apiwrite"
	found := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "testdata" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		for _, imp := range f.Imports {
			if strings.Trim(imp.Path.Value, `"`) != pkg {
				continue
			}
			found++
			base := filepath.Base(rel)
			ok := strings.HasPrefix(rel, "internal/cli/") && !strings.Contains(strings.TrimPrefix(rel, "internal/cli/"), "/") &&
				(strings.HasPrefix(base, "write_") || strings.HasSuffix(base, "_write.go") || strings.HasSuffix(base, "_write_test.go"))
			if !ok {
				t.Errorf("%s imports internal/apiwrite; only internal/cli/write_*.go and *_write.go may", rel)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found == 0 {
		t.Error("no write command imports apiwrite; the scan is broken")
	}
}

// A dry run followed by --yes --expect must match even when time has passed:
// nothing generated (no timestamp) may enter the plan.
func TestPlanHashSurvivesTimeAndCatchesRealChanges(t *testing.T) {
	cases := map[string][]string{
		"maintenance create": createOnce,
		"maintenance update": {"maintenance", "update", wMaint, "--duration", "45"},
		"automations create": {"automations", "create", "--name", "Page on-call", "--url", "https://hooks.example.com/x"},
		"automations update": {"automations", "update", wAction, "--timeout", "30"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			h, f := writeHarness(t)
			if code := h.run(args...); code != output.ExitConfirm {
				t.Fatalf("dry run exit %d: %s", code, h.stderr.String())
			}
			ph := planHashOf(t, h)
			h.clockSkew = 90 * time.Second
			if code := h.run(args...); code != output.ExitConfirm || planHashOf(t, h) != ph {
				t.Fatalf("plan_hash moved with the clock: exit %d, %s", code, h.stdout.String())
			}
			if code := h.run(append(append([]string{}, args...), "--yes", "--expect", ph)...); code != 0 {
				t.Fatalf("apply after 90s: exit %d: %s", code, h.stderr.String())
			}
			if len(f.Writes()) != 1 {
				t.Errorf("writes %d", len(f.Writes()))
			}
		})
	}
}

func TestExpectCatchesChangedInput(t *testing.T) {
	h, f := writeHarness(t)
	h.run(createOnce...)
	ph := planHashOf(t, h)
	edited := append([]string{}, createOnce...)
	edited[3] = "DB patch 2" // --name value
	if code := h.run(append(edited, "--yes", "--expect", ph)...); code != output.ExitConfirm || errCode(t, h) != "plan_changed" {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	h.run("maintenance", "update", wMaint, "--duration", "45")
	ph = planHashOf(t, h)
	if code := h.run("maintenance", "update", wMaint, "--duration", "50", "--yes", "--expect", ph); code != output.ExitConfirm || errCode(t, h) != "plan_changed" {
		t.Fatalf("update: exit %d: %s", code, h.stderr.String())
	}
	if len(f.Writes()) != 0 {
		t.Error("a changed plan was sent")
	}
}

func TestPlanFileSurvivesTime(t *testing.T) {
	h, f := writeHarness(t)
	plan := filepath.Join(t.TempDir(), "plan.json")
	h.run(append(createOnce, "--plan-out", plan)...)
	h.clockSkew = 5 * time.Minute
	if code := h.run("apply", plan, "--yes"); code != 0 {
		t.Fatalf("apply exit %d: %s", code, h.stderr.String())
	}
	if len(f.Writes()) != 1 {
		t.Errorf("writes %d", len(f.Writes()))
	}
}

func firstChange(h *harness) map[string]any {
	return h.json()["data"].(map[string]any)["changes"].([]any)[0].(map[string]any)
}

func TestCreateOutputHasOnlyAfter(t *testing.T) {
	h, _ := writeHarness(t)
	h.run(createOnce...)
	ch := firstChange(h)
	for _, k := range []string{"diff", "payload", "before"} {
		if _, ok := ch[k]; ok {
			t.Errorf("create output has %q", k)
		}
	}
	if ch["after"].(map[string]any)["display_name"] != "DB patch" || ch["hash"] == "" || ch["target"] != nil && ch["target"] != "" {
		t.Errorf("create %v", ch)
	}
	ph := planHashOf(t, h)
	// --full prints the payload too; the hash is the same either way.
	h.run(append(createOnce, "--full")...)
	if _, ok := firstChange(h)["payload"]; !ok || planHashOf(t, h) != ph {
		t.Errorf("--full: %s", h.stdout.String())
	}
}

func TestUpdateOutputHasOnlyChangedKeys(t *testing.T) {
	h, f := writeHarness(t)
	h.run("maintenance", "update", wMaint, "--duration", "45", "--name", "Renamed")
	ch := firstChange(h)
	for _, k := range []string{"before", "after", "payload"} {
		if _, ok := ch[k]; ok {
			t.Errorf("update output has %q", k)
		}
	}
	diff := ch["diff"].([]any)
	if len(diff) != 2 || diff[0].(map[string]any)["key"] != "display_name" || diff[1].(map[string]any)["key"] != "duration" ||
		diff[1].(map[string]any)["before"] != 30.0 || diff[1].(map[string]any)["after"] != 45.0 {
		t.Errorf("diff %v", diff)
	}
	if ch["target"] != wMaint || ch["name"] != "Weekly by days" {
		t.Errorf("identity %v", ch)
	}
	ph := planHashOf(t, h)
	h.run("maintenance", "update", wMaint, "--duration", "45", "--name", "Renamed", "--full")
	full := firstChange(h)
	if full["before"] == nil || full["after"] == nil || full["payload"] == nil || planHashOf(t, h) != ph {
		t.Errorf("--full: %v", full)
	}
	// The applied output has the same shape and the hash still matches.
	if code := h.run("maintenance", "update", wMaint, "--duration", "45", "--name", "Renamed", "--yes", "--expect", ph); code != 0 {
		t.Fatalf("apply exit %d: %s", code, h.stderr.String())
	}
	if c := firstChange(h); c["applied"] != true || c["payload"] != nil {
		t.Errorf("applied %v", c)
	}
	if len(f.Writes()) != 1 {
		t.Errorf("writes %d", len(f.Writes()))
	}
}

func TestDiffLeavesWalksNestedMaps(t *testing.T) {
	before := map[string]any{"a": map[string]any{"x": 1, "y": map[string]any{"z": "old"}}, "same": "s", "list": []any{"1", "2"}}
	after := map[string]any{"a": map[string]any{"x": 1, "y": map[string]any{"z": "new"}}, "same": "s", "list": []any{"2", "1", "3"}, "added": true}
	got := diffLeaves(before, after)
	var keys []string
	for _, d := range got {
		keys = append(keys, d.Key)
	}
	if strings.Join(keys, ",") != "added,a.y.z,list" && strings.Join(keys, ",") != "a.y.z,added,list" {
		t.Errorf("keys %v", keys)
	}
	for _, d := range got {
		if d.Key == "a.y.z" && (d.Before != "old" || d.After != "new") {
			t.Errorf("leaf %+v", d)
		}
	}
}

func TestTimezoneIsCheckedBeforeAnyRequest(t *testing.T) {
	h, f := writeHarness(t)
	n := len(f.Requests())
	args := append([]string{}, createOnce...)
	if code := h.run(append(args, "--tz", "Asia/Kolkatta")...); code != output.ExitUsage || errCode(t, h) != "bad_timezone" {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	if !strings.Contains(h.stderr.String(), "Asia/Kolkata") || !strings.Contains(h.stderr.String(), "explain timezone") {
		t.Errorf("no suggestions: %s", h.stderr.String())
	}
	if code := h.run("maintenance", "update", wMaint, "--tz", "Mars/Base"); code != output.ExitUsage || errCode(t, h) != "bad_timezone" {
		t.Errorf("update: exit %d", code)
	}
	if len(f.Requests()) != n {
		t.Errorf("a request was sent before the time zone check")
	}
	if code := h.run(append(args, "--tz", "IST")...); code != output.ExitConfirm {
		t.Fatalf("IST: exit %d: %s", code, h.stderr.String())
	}
	if tz := firstChange(h)["after"].(map[string]any)["timezone"]; tz != "Asia/Kolkata" {
		t.Errorf("IST became %v", tz)
	}
	h.run(append(args, "--tz", "pst")...)
	if tz := firstChange(h)["after"].(map[string]any)["timezone"]; tz != "America/Los_Angeles" {
		t.Errorf("pst became %v", tz)
	}
}
