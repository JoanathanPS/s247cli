package site24x7

import (
	"encoding/json"
	"reflect"
	"testing"
)

func rec(t *testing.T, s string) record {
	t.Helper()
	var r record
	if err := json.Unmarshal([]byte(s), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestThresholdRulesFlatten(t *testing.T) {
	r := rec(t, `{
	  "profile_id":"1","profile_name":"p","type":"URL","profile_type":1,
	  "down_location_threshold":3,
	  "website_content_modified":{"severity":2,"value":false},
	  "website_content_changes":[{"severity":2,"comparison_operator":1,"value":20,"strategy":1,"polls_check":1}],
	  "response_time_threshold":{"primary":[{"severity":3,"comparison_operator":3,"value":3000,"strategy":3,"polls_check":5}],
	                             "secondary":[{"severity":2,"comparison_operator":4,"value":2000,"strategy":1,"polls_check":2}]},
	  "cpu_utilization":{"trouble":80,"critical":95,"comparison_operator":1,"polls_check":3},
	  "disk":{"severity":0,"comparison_operator":2,"value":1,"strategy":12}
	}`)
	rules := ThresholdRules(r)
	if len(rules) != 7 {
		t.Fatalf("want 7 rules, got %d: %+v", len(rules), rules)
	}
	want := map[string]ThresholdRule{
		"cpu_utilization/trouble":           {Attribute: "cpu_utilization", Severity: "trouble", Operator: ">", Value: 80.0, Polls: 3},
		"response_time_threshold/secondary": {Attribute: "response_time_threshold", Scope: "secondary", Severity: "trouble", Operator: "<=", Value: 2000.0, Strategy: "poll_count", Polls: 2},
		"disk/down":                         {Attribute: "disk", Severity: "down", Operator: "<", Value: 1.0, Strategy: "p95_time"},
	}
	got := map[string]ThresholdRule{}
	for _, x := range rules {
		k := x.Attribute + "/" + x.Severity
		if x.Scope == "secondary" {
			k = x.Attribute + "/secondary"
		}
		got[k] = x
	}
	for k, w := range want {
		if !reflect.DeepEqual(got[k], w) {
			t.Errorf("%s: got %+v want %+v", k, got[k], w)
		}
	}
	p := ThresholdProfileFrom(r)
	if p.AttributeCount != 5 || p.Thresholds != nil || p.ProfileType != "static" {
		t.Errorf("list form %+v", p)
	}
	if d := ThresholdProfileDetailFrom(r); len(d.Thresholds) != 7 {
		t.Errorf("detail form %+v", d)
	}
}

func TestCodeNames(t *testing.T) {
	for code, want := range map[int]string{1: ">", 2: "<", 3: ">=", 4: "<=", 5: "=", 6: "!=", 9: "9"} {
		if got := ThresholdOperatorSymbol(code); got != want {
			t.Errorf("operator %d: %q", code, got)
		}
	}
	if ThresholdSeverityName(0) != "down" || ThresholdSeverityName(2) != "trouble" || ThresholdSeverityName(3) != "critical" {
		t.Error("severity names")
	}
	if TagTypeName(1) != "user" || TagTypeName(2) != "aws" || TagTypeName(7) != "unknown" {
		t.Error("tag types")
	}
}

func TestNotificationMediumsAreSortedUnion(t *testing.T) {
	r := rec(t, `{"profile_id":"1","profile_name":"n","alert_configuration":[{"notification_medium":[4,1]},{"notification_medium":[1,2]}]}`)
	got := NotificationProfileFrom(r).AlertMediums
	if !reflect.DeepEqual(got, []string{"email", "sms", "im"}) {
		t.Errorf("mediums %v", got)
	}
	if m := NotificationProfileFrom(rec(t, `{"profile_id":"2"}`)).AlertMediums; m == nil || len(m) != 0 {
		t.Errorf("no config should give an empty list, got %v", m)
	}
}

func TestMaintenanceSchedule(t *testing.T) {
	r := rec(t, `{"maintenance_id":"1","display_name":"w","maintenance_type":8,"maintenance_status":"V","week_days":[3,5],"start_time":"14:26","duration":90,"maintenance_start_on":"2022-08-03"}`)
	m := MaintenanceFrom(r)
	if m.Schedule != "Wed,Fri 2022-08-03 14:26 for 1 Hrs 30 Mins" || m.Type != "weekly_by_day" || m.Status != "scheduled" {
		t.Errorf("%+v", m)
	}
	once := rec(t, `{"maintenance_type":3,"maintenance_status":"C","start_date":"2026-12-20","start_time":"22:00","end_time":"23:00"}`)
	if s := MaintenanceSchedule(once); s != "2026-12-20 22:00 to 23:00" {
		t.Errorf("once %q", s)
	}
	if MaintenanceTypeName(4) != "4" || MaintenanceStatusName("X") != "X" {
		t.Error("unknown codes should pass through")
	}
}

func TestGroupViewFlatten(t *testing.T) {
	r := rec(t, `{"group_id":"1","group_name":"A","group_status":1,"monitors":[{"monitor_id":"9","monitor_name":"m","monitor_type":"URL","status":0}],"subgroups":[{"group_id":"2","group_name":"B","group_status":2,"monitors":[]}]}`)
	rows := GroupViewFrom(r).Flatten()
	if len(rows) != 3 || rows[1].Kind != "monitor" || rows[1].Status != "down" || rows[2].Path != "A / B" || rows[2].Status != "trouble" {
		t.Errorf("%+v", rows)
	}
}

func TestAnomalyFrom(t *testing.T) {
	r := rec(t, `{"display_name":"m","anomaly_data":{"occurred_time":"1545201434604","severity":"Info","monitor_type":"DNS","monitor_id":"1","comment":[{"location_name":"Oslo","location_comments":[{"formatted_attribute":"Response Time","anomaly_comment":"The <b>Response   Time</b>\n has &amp; surged","present_value":10,"base_value":7,"attribute_unit":"ms"}]}]}}`)
	a := AnomalyFrom(r)
	if a.Time != "2018-12-19T06:37:14Z" || a.Severity != "info" || len(a.Locations) != 1 || a.Locations[0].Comment != "The Response Time has & surged" {
		t.Errorf("%+v", a)
	}
	if AnomalySeverityName(1) != "confirmed" || AnomalySeverityName(2) != "likely" || AnomalySeverityName(3) != "info" || AnomalySeverityName(9) != "9" {
		t.Error("severity names")
	}
}

func TestAPMRUMStringsAndGaps(t *testing.T) {
	a := RUMAppFrom(rec(t, `{"uniq_users":"7","sessions_count":"3","app_info":{"application_id":"9","application_name":"x","apdex_threshold":"500","application_key":"K"},"app_data":{"error_count":"2","satisfied_users":"4","total_response_time":120}}`))
	if a.Users != 7 || a.Sessions != 3 || a.ApdexThresholdMs != 500 || a.Errors != 2 || a.Satisfied != 4 || a.ResponseMs == nil || *a.ResponseMs != 120 || a.MinResponseMs != nil {
		t.Errorf("%+v", a)
	}
	p := APMAppFrom(rec(t, `{"application_info":{"application_id":"1","application_name":"n","instance_count":2},"response_time_data":{"response_time":"12.5"}}`))
	if p.ResponseMs == nil || *p.ResponseMs != 12.5 || p.Apdex != nil || p.Availability != "" || p.InstanceCount != 2 {
		t.Errorf("%+v", p)
	}
}

// threshold_profile_shapes.json is a synthetic profile with one attribute for
// every value shape live threshold profiles carry.
func TestThresholdRulesEveryShape(t *testing.T) {
	var r record
	if err := json.Unmarshal(fixture(t, "threshold_profile_shapes.json"), &r); err != nil {
		t.Fatal(err)
	}
	rules := ThresholdRules(r)
	by := map[string][]ThresholdRule{}
	for _, x := range rules {
		by[x.Attribute] = append(by[x.Attribute], x)
	}
	if len(rules) != 10 || len(by) != 7 {
		t.Fatalf("want 10 rules on 7 attributes, got %d on %d: %+v", len(rules), len(by), rules)
	}
	// Plain list directly as the attribute value.
	if got := by["cpu_utilization"]; len(got) != 2 || got[0].Operator != ">=" || got[0].Value != 5.0 || got[0].Severity != "trouble" ||
		got[0].Strategy != "poll_count" || got[0].Polls != 3 || got[1].Severity != "critical" || got[1].Strategy != "poll_avg" {
		t.Errorf("list shape %+v", got)
	}
	// primary and secondary lists.
	if got := by["response_time_threshold"]; len(got) != 2 || got[0].Scope != "primary" || got[1].Scope != "secondary" || got[1].Severity != "critical" {
		t.Errorf("primary/secondary shape %+v", got)
	}
	// State limits carry no operator: {severity, value} and with strategy and polls.
	want := map[string]ThresholdRule{
		"agent_alert":        {Attribute: "agent_alert", Severity: "trouble", Value: true},
		"read_timeout_alert": {Attribute: "read_timeout_alert", Severity: "critical", Value: false, Strategy: "poll_count", Polls: 2},
		"queue_depth_alert":  {Attribute: "queue_depth_alert", Severity: "trouble", Value: 10.0, Strategy: "poll_count", Polls: 1},
		// Older form: the limit sits under the severity key.
		"hb_availability1": {Attribute: "hb_availability1", Severity: "trouble", Operator: ">", Value: 15.0, Strategy: "poll_count", Polls: 1},
	}
	for k, w := range want {
		if len(by[k]) != 1 || !reflect.DeepEqual(by[k][0], w) {
			t.Errorf("%s: got %+v want %+v", k, by[k], w)
		}
	}
	// Text rules use the text conditions.
	if got := by["service_state"]; len(got) != 2 || !got[0].TextAttribute || got[0].Operator != "equals" || got[0].Value != "Warning" || got[1].Operator != "contains" {
		t.Errorf("text shape %+v", got)
	}
	// A setting like {"notify": "true"} and plain numbers are not rules.
	if len(by["health_check_settings"]) != 0 || len(by["down_location_threshold"]) != 0 {
		t.Error("settings counted as rules")
	}
	if d := ThresholdProfileDetailFrom(r); d.AttributeCount != 7 || len(d.Thresholds) != 10 {
		t.Errorf("detail %+v", d)
	}
	if p := ThresholdProfileFrom(r); p.AttributeCount != 7 || p.Thresholds != nil {
		t.Errorf("list %+v", p)
	}
	b, _ := json.Marshal(by["agent_alert"][0])
	if string(b) != `{"attribute":"agent_alert","severity":"trouble","value":true}` {
		t.Errorf("compact json %s", b)
	}
}
