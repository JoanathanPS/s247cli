package investigate

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// IT automation action types (API reference, IT Automation Parameters).
var actionTypes = map[int]string{
	1: "invoke_url", 2: "server_script", 3: "server_command", 4: "windows_service", 5: "server_reboot",
	6: "hyper_v", 7: "iis", 8: "mark_as_maintenance", 9: "ec2_action", 10: "rds_action",
	11: "lambda", 12: "sns_publish", 19: "elastic_beanstalk", 20: "api_gateway_url", 42: "invoke_api_url",
}

// alertTypes are the action rule constants used in a monitor's action_ids.
var alertTypes = map[int]string{0: "down", 1: "up", 2: "trouble", -1: "any_status_change", 20: "attribute_change"}

// recommendedActions maps a monitor type (substring of the type code) to
// automations that commonly fit it. A starting table, flagged as such in
// the report; it should be reviewed against the help/KB pages.
var recommendedActions = []struct {
	match  []string
	action int
	why    string
}{
	{[]string{"URL", "HOMEPAGE", "RESTAPI", "REALBROWSER", "SOAP", "GRAPHQL"}, 1, "call a webhook (runbook, chat or incident tool) when the site goes down"},
	{[]string{"SERVER"}, 2, "run a diagnostic or recovery script on the server when it goes down or into trouble"},
	{[]string{"WINDOWS", "SERVER"}, 4, "restart the failed Windows service automatically"},
	{[]string{"IIS"}, 7, "restart the IIS site or app pool"},
	{[]string{"HYPERV"}, 6, "restart the Hyper-V VM"},
	{[]string{"EC2"}, 9, "reboot or start the EC2 instance"},
	{[]string{"RDS"}, 10, "reboot the RDS instance"},
}

// automation builds section 6. "reuse" stays a recommendation in v1:
// mapping an automation to a monitor needs Site24x7.Admin.Update.
func (s *state) automation(ctx context.Context) *Automation {
	a := &Automation{Mapped: []AutomationRef{}, Unmapped: []AutomationRef{}, Failing: []AutomationRef{}, Recommendations: []Recommendation{}}
	var list []rec
	if err := s.f.get(ctx, "/it_automation", nil, v20, &list); err != nil {
		a.fail(err)
		a.Status = StatusFailed
		return a
	}
	byID := map[string]rec{}
	for _, r := range list {
		byID[str(r["action_id"])] = r
	}
	ref := func(r rec) AutomationRef {
		t := toInt(r["action_type"], -1)
		return AutomationRef{
			Ref:          Ref{ID: str(r["action_id"]), Name: str(r["action_name"])},
			Type:         nameOr(actionTypes[t], fmt.Sprint(t)),
			LastExecuted: str(r["last_executed_time"]),
		}
	}

	// Mapped to the target.
	mine := map[string]bool{}
	for _, x := range actionIDs(s.target) {
		mine[x.id] = true
		r, ok := byID[x.id]
		ar := AutomationRef{Ref: Ref{ID: x.id}, Type: "unknown"}
		if ok {
			ar = ref(r)
		} else {
			a.fail(fmt.Errorf("mapped automation %s is not in the automation list", x.id))
		}
		ar.On = x.on
		a.Mapped = append(a.Mapped, ar)
	}

	// Mapped anywhere (monitor records and the automation's own list).
	used := map[string]bool{}
	ms, err := s.monitorList(ctx)
	if err != nil {
		a.fail(err)
	}
	for _, m := range ms {
		for _, x := range actionIDs(m) {
			used[x.id] = true
		}
	}
	for _, r := range list {
		id := str(r["action_id"])
		if len(strs(r["monitors"])) > 0 {
			used[id] = true
		}
		if !used[id] && err == nil {
			a.UnmappedTotal++
			if len(a.Unmapped) < s.opt.ListLimit {
				a.Unmapped = append(a.Unmapped, ref(r))
			}
		}
	}

	// Failures of the target's automations in the window.
	var runs []rec
	if err := s.f.get(ctx, "/it_automation/log_report", nil, v20, &runs); err != nil {
		a.fail(err)
	}
	fails := map[string]*AutomationRef{}
	for _, r := range runs {
		id := str(r["action_id"])
		tm, ok := parseTime(str(r["executed_time"]))
		if !mine[id] || toInt(r["action_status"], 1) != 0 || !ok || tm.Before(s.from) {
			continue
		}
		f, ok := fails[id]
		if !ok {
			ar := AutomationRef{Ref: Ref{ID: id, Name: str(r["action_name"])}, Type: nameOr(actionTypes[toInt(r["action_type"], -1)], str(r["action_type"]))}
			f = &ar
			fails[id] = f
		}
		f.Failures++
		if f.LastExecuted == "" || str(r["executed_time"]) > f.LastExecuted {
			f.LastExecuted, f.LastError = str(r["executed_time"]), str(r["action_reason"])
		}
	}
	for _, f := range fails {
		a.Failing = append(a.Failing, *f)
	}
	sort.Slice(a.Failing, func(i, j int) bool { return a.Failing[i].Failures > a.Failing[j].Failures })

	recm := func(action, why, how, refID string) {
		a.Recommendations = append(a.Recommendations, Recommendation{Section: SecAutomation, Action: action, Object: "it_automation", Why: why, How: how, Ref: refID})
	}
	for _, f := range a.Failing {
		recm("modify", fmt.Sprintf("automation %q failed %d times in the window (last: %s)", f.Name, f.Failures, f.LastError),
			"fix its target or credentials in Admin > IT Automation, then test it there", f.ID)
	}
	mappedTypes := map[string]bool{}
	for _, m := range a.Mapped {
		mappedTypes[m.Type] = true
	}
	typ := strings.ToUpper(s.tgt.Type)
	for _, r := range recommendedActions {
		if !matchesAll(typ, r.match) || mappedTypes[actionTypes[r.action]] {
			continue
		}
		var reuse *AutomationRef
		for _, x := range list {
			if toInt(x["action_type"], -1) == r.action {
				ar := ref(x)
				reuse = &ar
				break
			}
		}
		why := fmt.Sprintf("no %s automation is mapped to this %s monitor: %s (suggested by a starting rule table, review it)", actionTypes[r.action], s.tgt.Type, r.why)
		if reuse != nil {
			recm("reuse", why, fmt.Sprintf("map the existing automation %q to this monitor in its IT Automation settings (s247cli v1 does not change monitors)", reuse.Name), reuse.ID)
		} else {
			recm("create", why, "Admin > IT Automation > Add, type "+actionTypes[r.action]+", then map it to this monitor", "")
		}
	}
	a.finish()
	return a
}

type actionMap struct{ id, on string }

// actionIDs reads a monitor's action_ids ([{action_id, alert_type}]).
func actionIDs(m rec) []actionMap {
	var out []actionMap
	l, _ := m["action_ids"].([]any)
	for _, x := range l {
		switch v := x.(type) {
		case map[string]any:
			out = append(out, actionMap{id: str(v["action_id"]), on: nameOr(alertTypes[toInt(v["alert_type"], -99)], str(v["alert_type"]))})
		case string:
			out = append(out, actionMap{id: v})
		}
	}
	return out
}

// matchesAll reports whether typ contains one of words; a rule that starts
// with WINDOWS needs WINDOWS in the type.
func matchesAll(typ string, words []string) bool {
	if len(words) > 1 && words[0] == "WINDOWS" {
		return strings.Contains(typ, "WINDOWS")
	}
	for _, w := range words {
		if strings.Contains(typ, w) {
			return true
		}
	}
	return false
}
