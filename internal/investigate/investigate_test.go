package investigate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fake serves "data" bodies by path; unknown paths fail like a 404.
type fake struct {
	mu       sync.Mutex
	routes   map[string]string
	fail     map[string]bool
	calls    []string
	inFlight atomic.Int32
	maxSeen  atomic.Int32
}

var errNotFound = errors.New("not found")

func (f *fake) Get(_ context.Context, path string, q url.Values, version string) (json.RawMessage, error) {
	n := f.inFlight.Add(1)
	defer f.inFlight.Add(-1)
	for {
		m := f.maxSeen.Load()
		if n <= m || f.maxSeen.CompareAndSwap(m, n) {
			break
		}
	}
	time.Sleep(2 * time.Millisecond) // let concurrent calls overlap
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, version+" "+path+"?"+q.Encode())
	if f.fail[path] {
		return nil, errors.New("temporary: 500")
	}
	body, ok := f.routes[path]
	if !ok {
		return nil, errNotFound
	}
	return json.RawMessage(body), nil
}

// docData returns the "data" of a docs fixture.
func docData(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "docs", name))
	if err != nil {
		t.Fatal(err)
	}
	var env struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(b, &env); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return string(env.Data)
}

func outages(id, name string, os ...string) string {
	return `{"info":{"resource_id":"` + id + `","resource_name":"` + name + `"},"outage_details":[{"monitor_id":"` + id + `","display_name":"` + name + `","outages":[` + strings.Join(os, ",") + `]}]}`
}

func outage(typ int, start, end, reason string) string {
	b, _ := json.Marshal(map[string]any{"outage_id": start, "type": typ, "start_time": start, "end_time": end, "reason": reason})
	return string(b)
}

var now = time.Date(2026, 12, 9, 12, 0, 0, 0, time.FixedZone("IST", 5*3600+1800))

// scenario: web (1001, URL) depends on dns (2001); api (1003) depends on
// web; web and app (1004) share group "prod". dns went down at 10:00 on
// Monday 7 Dec, web at 10:05. A threshold profile change 15 min before.
func scenario(t *testing.T) *fake {
	target := `{"monitor_id":"1001","display_name":"web","type":"URL","check_frequency":"1",
		"dependency_resource_ids":["2001"],"monitor_groups":["9001"],
		"threshold_profile_id":"3001","notification_profile_id":"4001","user_group_ids":["5001"],
		"third_party_services":["6001"],"action_ids":[{"action_id":"7001","alert_type":0}]}`
	return &fake{routes: map[string]string{
		"/monitors/1001":     target,
		"/monitors/name/web": target,
		"/monitors": `[` + target + `,
			{"monitor_id":"2001","display_name":"dns","type":"DNS"},
			{"monitor_id":"1003","display_name":"api","type":"RESTAPI","dependency_resource_ids":["1001"]},
			{"monitor_id":"1004","display_name":"app","type":"URL"}]`,
		"/monitor_groups": `[{"group_id":"9001","display_name":"prod","monitors":["1001","1004"]}]`,
		"/current_status": `{"monitors":[
			{"monitor_id":"1001","name":"web","monitor_type":"URL","status":0},
			{"monitor_id":"2001","name":"dns","monitor_type":"DNS","status":0},
			{"monitor_id":"1003","name":"api","monitor_type":"RESTAPI","status":1},
			{"monitor_id":"1004","name":"app","monitor_type":"URL","status":0}]}`,
		"/reports/outage/1001": outages("1001", "web",
			outage(0, "2026-12-07T10:05:00+0530", "2026-12-07T10:35:00+0530", "Connection timed out"),
			outage(7, "2026-12-03T02:00:00+0530", "2026-12-03T03:00:00+0530", ""),
			outage(0, "2026-11-30T10:10:00+0530", "2026-11-30T10:20:00+0530", "Connection timed out"),
			outage(0, "2026-11-23T10:15:00+0530", "2026-11-23T10:25:00+0530", "Unable to connect")),
		"/reports/outage/2001":        outages("2001", "dns", outage(0, "2026-12-07T10:00:00+0530", "2026-12-07T10:40:00+0530", "DNS failure")),
		"/reports/outage/1003":        outages("1003", "api"),
		"/reports/outage/1004":        outages("1004", "app", outage(0, "2026-12-07T10:03:00+0530", "2026-12-07T10:30:00+0530", "")),
		"/threshold_profiles/3001":    `{"profile_id":"3001","profile_name":"tight","cpu_utilization":{"trouble":5,"comparison_operator":1},"response_time_threshold":{"primary":[{"severity":2,"comparison_operator":1,"value":2}]}}`,
		"/notification_profiles/4001": docData(t, "notification_profile.json"),
		"/user_groups/5001":           `{"user_group_id":"5001","display_name":"ops","users":[]}`,
		"/third_party_services":       docData(t, "third_party_services.json"),
		"/mute_alerts":                docData(t, "mute_alerts.json"),
		"/audit_logs": `[
			{"resource_type":"Threshold Profile","modified_by":"someone","remarks":"Updated","time":"2026-12-07T09:50:00+0530","params":"cpu=5, name=tight","previous_params":"cpu=95, name=tight","resource_name":"tight","resource_id":"3001"},
			{"resource_type":"Users","modified_by":"someone","remarks":"Login","time":"2026-12-07T09:00:00+0530","params":"none","resource_name":"x","resource_id":"1"},
			{"resource_type":"Monitors","modified_by":"someone","remarks":"Created","time":"2026-12-07T08:00:00+0530","params":"a=1","resource_name":"other","resource_id":"999"}]`,
		"/it_automation": `[{"action_id":"7001","action_name":"hook","action_type":1,"action_url":"https://hooks.example.com/x","password":"p"},
			{"action_id":"7002","action_name":"spare","action_type":2}]`,
		"/it_automation/log_report": `[{"action_id":"7001","action_name":"hook","action_status":0,"action_type":1,"monitor_name":"web","incident_reason":"Execute on Down","action_reason":"Request URI does not exist.","executed_time":"2026-12-07T10:06:00+0530"}]`,
		"/maintenance": `[{"maintenance_id":"8001","display_name":"old","maintenance_type":3,"maintenance_status":"C","monitor_groups":["9001"],"perform_monitoring":false,"start_date":"2026-01-01","start_time":"01:00","end_time":"02:00"},
			{"maintenance_id":"8002","display_name":"elsewhere","maintenance_type":1,"maintenance_status":"V","monitors":["5555"]}]`,
	}}
}

func run(t *testing.T, f *fake, opt Options) *Report {
	t.Helper()
	if opt.Now.IsZero() {
		opt.Now = now
	}
	if opt.Target == "" {
		opt.Target = "1001"
	}
	rep, err := Run(context.Background(), f, opt)
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func TestScenario(t *testing.T) {
	f := scenario(t)
	rep := run(t, f, Options{})

	if rep.Target.Name != "web" || rep.Target.Status != "down" {
		t.Errorf("target %+v", rep.Target)
	}
	if rep.Window.IncidentFrom != "latest_outage" || !strings.HasPrefix(rep.Window.IncidentAt, "2026-12-07T10:05:00") {
		t.Errorf("window %+v", rep.Window)
	}

	d := rep.Sections.Dependencies
	if d.Status != StatusOK || len(d.Upstream) != 1 || d.Upstream[0].ID != "2001" || d.Upstream[0].Edge != "depends_on" {
		t.Errorf("upstream %+v", d)
	}
	if len(d.Downstream) != 1 || d.Downstream[0].ID != "1003" || len(d.Peers) != 1 || d.Peers[0].Via != "prod" {
		t.Errorf("downstream/peers %+v %+v", d.Downstream, d.Peers)
	}
	if d.PeersByType["URL"] != 1 || len(d.Relevant) != 2 || d.Relevant[0].Why == "" {
		t.Errorf("relevant %+v by type %v", d.Relevant, d.PeersByType)
	}
	if len(d.Affected) != 2 {
		t.Errorf("affected %+v", d.Affected)
	}

	h := rep.Sections.History
	if h.Patterns.Outages != 3 || h.Patterns.Maintenance != 1 || !strings.HasPrefix(h.Patterns.Recurring, "Mon 10:00 (3 of 3") {
		t.Errorf("patterns %+v", h.Patterns)
	}
	if len(h.ProbableCauses) == 0 || h.ProbableCauses[0].Confidence != "likely" || !strings.Contains(h.ProbableCauses[0].Cause, "dns") {
		t.Fatalf("causes %+v", h.ProbableCauses)
	}
	var change bool
	for _, c := range h.ProbableCauses {
		change = change || strings.Contains(c.Cause, "configuration change")
	}
	if !change {
		t.Errorf("config change not offered as a cause: %+v", h.ProbableCauses)
	}

	al := rep.Sections.Alerting
	rules := map[string]bool{}
	for _, g := range al.Gaps {
		rules[g.Rule] = true
	}
	for _, want := range []string{"threshold_too_low", "empty_user_group", "missing_integration", "notification_delay", "dependency_suppression"} {
		if !rules[want] {
			t.Errorf("alerting lacks %s: %+v", want, al.Gaps)
		}
	}
	for _, g := range al.Gaps {
		if g.Rule == "threshold_too_low" && strings.Contains(g.Finding, "response_time") {
			t.Errorf("response time in ms flagged as percent: %+v", g)
		}
	}
	if al.Gaps[0].Severity != "high" {
		t.Errorf("gaps not sorted by severity: %+v", al.Gaps)
	}

	ac := rep.Sections.Activity
	if ac.Closest == nil || ac.Closest.MinutesBefore != 15 || ac.Closest.ResourceID != "3001" {
		t.Errorf("closest %+v", ac.Closest)
	}
	if ac.OtherChanges != 1 {
		t.Errorf("other changes %d (logins must be ignored)", ac.OtherChanges)
	}
	if len(ac.Closest.Changed) != 1 || ac.Closest.Changed[0] != "cpu" {
		t.Errorf("changed %v", ac.Closest.Changed)
	}

	m := rep.Sections.Maintenance
	if len(m.Covering) != 1 || m.Covering[0].Via != "group" || m.Total != 2 || m.OutagesAsMaint != 1 {
		t.Errorf("maintenance %+v", m)
	}
	au := rep.Sections.Automation
	if len(au.Mapped) != 1 || au.Mapped[0].On != "down" || au.UnmappedTotal != 1 || len(au.Failing) != 1 || au.Failing[0].Failures != 1 {
		t.Errorf("automation %+v", au)
	}

	if len(rep.Recommendations) != 2 || rep.Recommendations[0].ID != "rec-1" || rep.Recommendations[0].Action != "delete" ||
		rep.Recommendations[1].Action != "modify" || m.Recommendations[0].ID != "rec-1" || au.Recommendations[0].ID != "rec-2" {
		t.Errorf("recommendations %+v", rep.Recommendations)
	}
	gaps := map[string]bool{}
	for _, g := range rep.Gaps {
		gaps[g.What] = true
	}
	for _, want := range []string{"dependency_tree", "service_map", "layer2_map", "addm", "alert_logs", "infrastructure_events"} {
		if !gaps[want] {
			t.Errorf("gap %s missing", want)
		}
	}
	if gaps["azure_activity_logs"] {
		t.Error("azure gap for a URL monitor")
	}

	b, _ := json.Marshal(rep)
	for _, secret := range []string{"someone", "password", "hooks.example.com", "service_key", "REDACTED"} {
		if strings.Contains(string(b), secret) {
			t.Errorf("report leaks %q", secret)
		}
	}
	if f.maxSeen.Load() > 3 {
		t.Errorf("%d calls in flight, want at most 3", f.maxSeen.Load())
	}
	seen := map[string]int{}
	for _, c := range f.calls {
		seen[c]++
		if seen[c] > 1 {
			t.Errorf("duplicate call %s", c)
		}
	}
	if rep.Stats.Calls != len(f.calls) {
		t.Errorf("stats %d calls, fake saw %d", rep.Stats.Calls, len(f.calls))
	}
}

func TestVersionsAndWindow(t *testing.T) {
	f := scenario(t)
	run(t, f, Options{Days: 90})
	want := map[string]string{"/monitors/1001": "2.1", "/monitor_groups": "2.1", "/threshold_profiles/3001": "2.1", "/audit_logs": "2.0", "/maintenance": "2.0"}
	for _, c := range f.calls {
		ver, rest, _ := strings.Cut(c, " ")
		path, q, _ := strings.Cut(rest, "?")
		if w, ok := want[path]; ok && w != ver {
			t.Errorf("%s sent version %s, want %s", path, ver, w)
		}
		if path == "/reports/outage/1001" && (!strings.Contains(q, "period=50") || !strings.Contains(q, "start_date=2026-09-10")) {
			t.Errorf("outage query %s", q)
		}
		if path == "/audit_logs" && !strings.Contains(q, "time_greater_than=2026-12-06T10%3A05") {
			t.Errorf("audit query %s", q)
		}
	}
}

func TestSectionFailureIsPartial(t *testing.T) {
	f := scenario(t)
	f.fail = map[string]bool{"/audit_logs": true, "/maintenance": true, "/reports/outage/2001": true}
	rep := run(t, f, Options{})
	if s := rep.Sections.Activity.Status; s != StatusPartial {
		t.Errorf("activity %s", s)
	}
	if s := rep.Sections.Maintenance.Status; s != StatusFailed {
		t.Errorf("maintenance %s", s)
	}
	h := rep.Sections.History
	if h.Status != StatusPartial || len(h.Related) == 0 {
		t.Errorf("history %+v", h)
	}
	if rep.Stats.Errors != 3 {
		t.Errorf("errors %d", rep.Stats.Errors)
	}
}

func TestTargetByNameAndNotFound(t *testing.T) {
	f := scenario(t)
	if rep := run(t, f, Options{Target: "web", Sections: []string{SecDeps}}); rep.Target.ID != "1001" || rep.Sections.History != nil {
		t.Errorf("%+v", rep)
	}
	if _, err := Run(context.Background(), f, Options{Target: "404404", Now: now}); !errors.Is(err, errNotFound) {
		t.Errorf("err %v", err)
	}
}

func TestAtFlagAndNoOutages(t *testing.T) {
	f := scenario(t)
	f.routes["/reports/outage/1001"] = outages("1001", "web")
	rep := run(t, f, Options{})
	if rep.Window.IncidentFrom != "now" || rep.Sections.History.Patterns.Outages != 0 {
		t.Errorf("%+v", rep.Window)
	}
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	rep = run(t, f, Options{At: at})
	if rep.Window.IncidentFrom != "flag" {
		t.Errorf("%+v", rep.Window)
	}
}

func TestMaxRelated(t *testing.T) {
	f := scenario(t)
	rep := run(t, f, Options{MaxRelated: 1})
	for _, c := range f.calls {
		if strings.Contains(c, "/reports/outage/1003") || strings.Contains(c, "/reports/outage/1004") {
			t.Errorf("fetched beyond --max-related: %s", c)
		}
	}
	if h := rep.Sections.History; h.Status != StatusOK || h.RelatedChecked != 1 || h.RelatedTotal != 3 {
		t.Errorf("history %s %d/%d", h.Status, h.RelatedChecked, h.RelatedTotal)
	}
}

func TestThresholdChecks(t *testing.T) {
	tp := map[string]any{
		"cpu_utilization":  map[string]any{"trouble": 5.0, "comparison_operator": 1.0},
		"memory_used":      map[string]any{"trouble": 95.0, "comparison_operator": 1.0},
		"disk_usage":       []any{map[string]any{"value": 3.0, "comparison_operator": 2.0}}, // "<": fine
		"response_time":    map[string]any{"value": 5.0, "comparison_operator": 1.0},
		"cpu_core_count":   map[string]any{"value": 2.0, "comparison_operator": 1.0},
		"swap_utilization": map[string]any{"critical": "10", "comparison_operator": "3"},
	}
	got := thresholdChecks(tp)
	if len(got) != 2 {
		t.Fatalf("%+v", got)
	}
	if !strings.HasPrefix(got[0].Finding, "cpu_utilization") || !strings.HasPrefix(got[1].Finding, "swap_utilization") {
		t.Errorf("%+v", got)
	}
}

func TestChangedKeysAndReasons(t *testing.T) {
	got := changedKeys("a=1,  b=2, c=3", "a=1, b=9, d=4")
	if strings.Join(got, ",") != "b,c,d" {
		t.Errorf("%v", got)
	}
	if changedKeys("a=1", "none") != nil {
		t.Error("create entries have no diff")
	}
	for in, want := range map[string]string{"Connection timed out": "timeout", "SSL handshake failed": "ssl", "HTTP 503 Service Unavailable": "http_5xx", "ok": ""} {
		if got := reasonClass(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestDocsFixturesParse(t *testing.T) {
	// The docs samples for each endpoint decode into what the sections read.
	var list []rec
	for _, name := range []string{"maintenance.json", "it_automation.json", "it_automation_log_report.json", "audit_logs.json", "third_party_services.json"} {
		if err := json.Unmarshal([]byte(docData(t, name)), &list); err != nil || len(list) == 0 {
			t.Errorf("%s: %v", name, err)
		}
	}
	var one rec
	for _, name := range []string{"threshold_profile.json", "notification_profile.json", "user_group.json", "mute_alerts.json"} {
		if err := json.Unmarshal([]byte(docData(t, name)), &one); err != nil || len(one) == 0 {
			t.Errorf("%s: %v", name, err)
		}
	}
	if notificationDelay(mustRec(t, "notification_profile.json")) != 3 || escalationLevels(mustRec(t, "notification_profile.json")) != 1 {
		t.Error("notification profile fields")
	}
	if got := len(strs(mustRec(t, "user_group.json")["users"])); got != 2 {
		t.Errorf("users %d", got)
	}
	if thresholdChecks(mustRec(t, "threshold_profile.json")) != nil {
		t.Error("docs URL profile has no percent thresholds")
	}
	var ms []rec
	_ = json.Unmarshal([]byte(docData(t, "maintenance.json")), &ms)
	if s := schedule(ms[0]); s != "Wed,Fri 14:26 for 30 Mins IST" && !strings.HasPrefix(s, "Wed,Fri 14:26") {
		t.Errorf("schedule %q", s)
	}
}

func mustRec(t *testing.T, name string) rec {
	t.Helper()
	var r rec
	if err := json.Unmarshal([]byte(docData(t, name)), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// Empty lists must be [] in JSON, never null, so agents can iterate.
func TestNoNullLists(t *testing.T) {
	f := scenario(t)
	f.routes["/maintenance"] = `[]`
	f.routes["/it_automation"] = `[]`
	f.routes["/it_automation/log_report"] = `[]`
	f.routes["/audit_logs"] = `[]`
	f.routes["/reports/outage/1001"] = outages("1001", "web")
	f.routes["/monitors/1001"] = `{"monitor_id":"1001","display_name":"web","type":"URL"}`
	b, err := json.Marshal(run(t, f, Options{}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "null") {
		t.Errorf("null in %s", b)
	}
}

// homepage: a HOMEPAGE monitor for example.com, down now from every
// location with a timeout. Its group holds DNS, SSL and domain checks of
// the same domain, an unrelated BGP route and a suspended monitor. A group
// change was made 4 minutes AFTER the outage began.
func homepage(locDown int) *fake {
	target := `{"monitor_id":"1","display_name":"HomePage - example.com","type":"HOMEPAGE","website":"https://example.com","monitor_groups":["9"]}`
	locs := ""
	for i := range 7 {
		st := 1
		if i < locDown {
			st = 0
		}
		if i > 0 {
			locs += ","
		}
		locs += fmt.Sprintf(`{"location_name":"L%d","status":%d}`, i+1, st)
	}
	return &fake{routes: map[string]string{
		"/monitors/1": target,
		"/monitors": `[` + target + `,
			{"monitor_id":"2","display_name":"DNS - example.com - A","type":"DNS","domain_name":"example.com","state":0},
			{"monitor_id":"3","display_name":"SSL - www.example.com","type":"SSL_CERT","domain_name":"www.example.com","state":0},
			{"monitor_id":"4","display_name":"DomainExpiry - example.com","type":"DOMAINEXPIRY","domain_name":"example.com","state":0},
			{"monitor_id":"5","display_name":"BGP Route - 10.0.0.0/24","type":"BGP","prefix":"10.0.0.0/24","state":0},
			{"monitor_id":"6","display_name":"HomePage - other.org","type":"HOMEPAGE","website":"https://other.org","state":5},
			{"monitor_id":"7","display_name":"DNS - other.org","type":"DNS","domain_name":"other.org","state":0}]`,
		"/monitor_groups": `[{"group_id":"9","display_name":"example.com","monitors":["1","2","3","4","5","6"]}]`,
		"/current_status": `{"monitors":[
			{"monitor_id":"1","name":"HomePage - example.com","monitor_type":"HOMEPAGE","status":0,"locations":[` + locs + `]},
			{"monitor_id":"2","name":"DNS - example.com - A","monitor_type":"DNS","status":1},
			{"monitor_id":"3","name":"SSL - www.example.com","monitor_type":"SSL_CERT","status":1},
			{"monitor_id":"4","name":"DomainExpiry - example.com","monitor_type":"DOMAINEXPIRY","status":1},
			{"monitor_id":"5","name":"BGP Route - 10.0.0.0/24","monitor_type":"BGP","status":1},
			{"monitor_id":"7","name":"DNS - other.org","monitor_type":"DNS","status":0}]}`,
		"/reports/outage/1": outages("1", "home", outage(0, "2026-12-08T16:19:23+0530", "", "The site did not respond within 15 secs.")),
		// BGP: one outage 3 min after the incident start, one long one that
		// began a day before and was still going (overlaps, but not "near").
		"/reports/outage/5": outages("5", "bgp",
			outage(0, "2026-12-08T16:22:00+0530", "2026-12-08T16:30:00+0530", ""),
			outage(0, "2026-12-07T10:00:00+0530", "2026-12-08T18:00:00+0530", "")),
		"/reports/outage/2": outages("2", "dns"), "/reports/outage/3": outages("3", "ssl"), "/reports/outage/4": outages("4", "dom"),
		"/reports/outage/6": outages("6", "other"),
		"/audit_logs":       `[{"resource_type":"Monitor Groups","remarks":"Updated","time":"2026-12-08T16:23:23+0530","params":"a=1","previous_params":"a=2","resource_name":"example.com","resource_id":"9"}]`,
		"/it_automation":    `[]`, "/it_automation/log_report": `[]`, "/maintenance": `[]`,
		"/mute_alerts": `[]`, "/third_party_services": `[]`,
	}}
}

func TestConclusionAllLocations(t *testing.T) {
	rep := run(t, homepage(7), Options{Target: "1"})
	c := rep.Conclusion
	if c == nil {
		t.Fatal("no conclusion")
	}
	want := "site not responding: down from all 7 locations, DNS for example.com is up, SSL certificate for example.com is up, domain registration for example.com is up, no Site24x7 changes before it"
	if c.Text != want || c.Confidence != "likely" || !c.Inferred {
		t.Errorf("conclusion %+v\nwant %q", c, want)
	}
	if !strings.HasPrefix(rep.Summary[0], "Probable cause (inferred, likely): site not responding: down from all 7 locations") {
		t.Errorf("summary[0] %q", rep.Summary[0])
	}
	h := rep.Sections.History
	if h.Locations == nil || h.Locations.Down != 7 || h.Locations.Total != 7 {
		t.Errorf("locations %+v", h.Locations)
	}
	for _, x := range h.ProbableCauses {
		if !x.Inferred {
			t.Errorf("cause not marked inferred: %+v", x)
		}
	}
	if !strings.Contains(strings.Join(c.Evidence, "|"), "outage reason: The site did not respond") {
		t.Errorf("evidence %v", c.Evidence)
	}
}

func TestConclusionRegionalAndHostDown(t *testing.T) {
	rep := run(t, homepage(2), Options{Target: "1"})
	if c := rep.Conclusion; c == nil || !strings.HasPrefix(c.Text, "regional network problem") || !strings.Contains(c.Text, "down from 2 of 7 locations (L1, L2)") {
		t.Errorf("regional %+v", rep.Conclusion)
	}
	f := homepage(7)
	f.routes["/current_status"] = strings.Replace(f.routes["/current_status"], `"monitor_type":"DNS","status":1`, `"monitor_type":"DNS","status":0`, 1)
	rep = run(t, f, Options{Target: "1"})
	if c := rep.Conclusion; c == nil || c.Text[:len("DNS for example.com failing")] != "DNS for example.com failing" || c.Confidence != "likely" {
		t.Errorf("dns down %+v", rep.Conclusion)
	}
}

func TestActivityBeforeAfter(t *testing.T) {
	a := run(t, homepage(7), Options{Target: "1"}).Sections.Activity
	if len(a.Internal) != 1 {
		t.Fatalf("events %+v", a.Internal)
	}
	e := a.Internal[0]
	if e.When != "4 min after" || e.Relevant || !e.Touches || e.MinutesBefore != -4 || a.Closest != nil || a.ChangesBefore != 0 {
		t.Errorf("event %+v closest %+v", e, a.Closest)
	}
	if !strings.Contains(a.Verdict, "1 change after it (not a cause)") {
		t.Errorf("verdict %q", a.Verdict)
	}
	if got := relWhen(15 * time.Minute); got != "15 min before" {
		t.Error(got)
	}
}

func TestRelevantPeers(t *testing.T) {
	d := run(t, homepage(7), Options{Target: "1"}).Sections.Dependencies
	got := map[string]string{}
	for _, r := range d.Relevant {
		got[r.ID] = r.Why
	}
	for _, id := range []string{"2", "3", "4"} {
		if got[id] == "" {
			t.Errorf("monitor %s not relevant: %+v", id, d.Relevant)
		}
	}
	for _, id := range []string{"5", "6", "7"} {
		if _, ok := got[id]; ok {
			t.Errorf("monitor %s should not be relevant", id)
		}
	}
	if len(d.Peers) != 5 || d.PeersByType["BGP"] != 1 || d.PeersByType["DNS"] != 1 || d.PeersByType["HOMEPAGE"] != 1 {
		t.Errorf("peers %d by type %v", len(d.Peers), d.PeersByType)
	}
	if d.StatusLegend[statusSuspended] == "" {
		t.Errorf("legend %v", d.StatusLegend)
	}
	for _, r := range d.Peers {
		if r.ID == "6" && r.Status != statusSuspended {
			t.Errorf("suspended peer status %q", r.Status)
		}
	}
	if hostOf(rec{"website": "https://WWW.Example.com:8443/x"}) != "www.example.com" || domainOf("a.b.example.co.uk") != "example.co.uk" {
		t.Error("hostOf/domainOf")
	}
}

func TestOverlapNearStartOnly(t *testing.T) {
	h := run(t, homepage(7), Options{Target: "1"}).Sections.History
	for _, r := range h.Related {
		if r.ID == "5" && (r.Outages != 2 || r.Overlap != 1) {
			t.Errorf("bgp %+v", r)
		}
	}
	f := homepage(7)
	f.routes["/reports/outage/5"] = outages("5", "bgp", outage(0, "2026-12-08T16:35:00+0530", "2026-12-08T18:00:00+0530", ""))
	for _, r := range run(t, f, Options{Target: "1"}).Sections.History.Related {
		if r.ID == "5" && r.Overlap != 0 {
			t.Errorf("outage 16 min later counted: %+v", r)
		}
	}
}

func TestPlural(t *testing.T) {
	if Plural(1, "outage") != "1 outage" || Plural(0, "day") != "0 days" || Plural(2, "change") != "2 changes" {
		t.Error(Plural(1, "outage"))
	}
}

// The live API reports an open outage with end = report end, not empty.
// Locations count only while the incident is ongoing.
func TestLocationsOnlyWhileOngoing(t *testing.T) {
	f := homepage(7)
	f.routes["/reports/outage/1"] = outages("1", "home", outage(0, "2026-12-08T16:19:23+0530", "2026-12-09T12:00:00+0530", "The site did not respond within 15 secs."))
	if h := run(t, f, Options{Target: "1"}).Sections.History; h.Locations == nil || h.Locations.Down != 7 {
		t.Errorf("open outage: locations %+v", h.Locations)
	}
	f.routes["/reports/outage/1"] = outages("1", "home", outage(0, "2026-12-08T16:19:23+0530", "2026-12-08T17:00:00+0530", "The site did not respond within 15 secs."))
	rep := run(t, f, Options{Target: "1"})
	if rep.Sections.History.Locations != nil || strings.Contains(rep.Conclusion.Text, "locations") || rep.Conclusion.Confidence != "possible" {
		t.Errorf("ended outage: %+v %+v", rep.Sections.History.Locations, rep.Conclusion)
	}
}

// The percent check reads every rule shape through the shared parser.
func TestThresholdChecksShapes(t *testing.T) {
	got := thresholdChecks(mustRec(t, "threshold_profile_shapes.json"))
	if len(got) != 1 || !strings.HasPrefix(got[0].Finding, "cpu_utilization alerts when above 5%") {
		t.Fatalf("shapes fixture: %+v", got)
	}
	tp := map[string]any{
		"memory_used": map[string]any{"primary": []any{map[string]any{"severity": 2.0, "comparison_operator": 1.0, "value": 7.0}}},
		"disk_used":   map[string]any{"severity": 2.0, "value": true}, // state limit: no operator
		"swap_usage":  []any{map[string]any{"severity": 2.0, "value": "Warning", "comparison_operator": 1.0, "text_attribute": true}},
		"cpu_old":     map[string]any{"trouble": 4.0, "comparison_operator": 1.0, "polls_check": 3.0}, // older inline form
	}
	got = thresholdChecks(tp)
	if len(got) != 2 || !strings.HasPrefix(got[0].Finding, "cpu_old") || !strings.HasPrefix(got[1].Finding, "memory_used.primary") {
		t.Errorf("%+v", got)
	}
}

func TestSlim(t *testing.T) {
	rel := Related{ID: "1", Name: "DNS - a.test", Type: "DNS", Status: "down", Edge: "same_host", Why: "dns"}
	peer := Related{ID: "2", Name: "peer", Type: "BGP", Status: "down", Edge: "same_group", Via: "g"}
	rep := &Report{Sections: Sections{
		Dependencies: &Dependencies{Relevant: []Related{rel}, Peers: []Related{peer}, PeersByType: map[string]int{"BGP": 1},
			Affected: []Related{rel, peer}},
		History: &History{Related: []RelatedHistory{{ID: "1", Name: "DNS - a.test", Edge: "same_host"}, {ID: "2", Name: "peer", Edge: "same_group"}}},
	}}
	s := Slim(rep, false)
	d := s.Sections.Dependencies
	if d.Peers != nil || d.PeersByType["BGP"] != 1 || len(d.Relevant) != 1 || d.Relevant[0].Name == "" {
		t.Errorf("deps %+v", d)
	}
	if a := d.Affected[0]; a.ID != "1" || a.Name != "" || a.Why != "" || a.Status != "down" || a.Edge != "same_host" {
		t.Errorf("relevant affected not reduced to a reference: %+v", a)
	}
	if d.Affected[1] != peer {
		t.Errorf("peer affected changed: %+v", d.Affected[1])
	}
	if h := s.Sections.History.Related; h[0].Name != "" || h[1].Name != "peer" {
		t.Errorf("history related %+v", h)
	}
	// The original keeps everything for the human renderers.
	if len(rep.Sections.Dependencies.Peers) != 1 || rep.Sections.Dependencies.Affected[0].Name == "" || rep.Sections.History.Related[0].Name == "" {
		t.Error("Slim modified the original")
	}
	if Slim(rep, true) != rep {
		t.Error("full should return the report unchanged")
	}
}
