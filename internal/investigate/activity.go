package investigate

import (
	"context"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/JoanathanPS/s247cli/internal/timeutil"
)

// activity builds section 4: changes made in Site24x7 (audit log) and
// automation runs around the incident. Who made a change is left out on
// purpose; the audit log in the console has it.
func (s *state) activity(ctx context.Context, deps *Dependencies) *Activity {
	from := s.at.Add(-s.opt.Lookback)
	to := s.at.Add(time.Hour)
	if to.After(s.opt.Now) {
		to = s.opt.Now
	}
	a := &Activity{From: timeutil.FormatDate(from), To: timeutil.FormatDate(to), Internal: []Event{}, External: []Event{}}

	// Objects that matter for this monitor.
	t := s.target
	relevant := set([]string{s.tgt.ID}, strs(t["monitor_groups"]), strs(t["user_group_ids"]), strs(t["third_party_services"]),
		strs(t["dependency_resource_ids"]), strs(t["tag_ids"]),
		[]string{str(t["threshold_profile_id"]), str(t["notification_profile_id"]), str(t["location_profile_id"])})
	names := map[string]bool{strings.ToLower(s.tgt.Name): true}
	if deps != nil {
		for _, l := range [][]Related{deps.Upstream, deps.Downstream} {
			for _, r := range l {
				relevant[r.ID] = true
				names[strings.ToLower(r.Name)] = true
			}
		}
	}

	q := url.Values{}
	q.Set("time_greater_than", timeutil.FormatDate(from))
	q.Set("time_less_than", timeutil.FormatDate(to))
	var audit []rec
	if err := s.f.get(ctx, "/audit_logs", q, v20, &audit); err != nil {
		a.fail(err)
	}
	var events []Event
	for _, e := range audit {
		ev := Event{
			Time: str(e["time"]), Source: "audit_log", Action: strings.TrimSpace(str(e["remarks"])),
			ResourceType: strings.TrimSpace(str(e["resource_type"])), Resource: str(e["resource_name"]),
			ResourceID: str(e["resource_id"]), Changed: changedKeys(str(e["params"]), str(e["previous_params"])),
		}
		ev.Touches = relevant[ev.ResourceID]
		if strings.EqualFold(ev.Action, "login") || strings.EqualFold(ev.Action, "logout") {
			continue
		}
		if !ev.Touches {
			a.OtherChanges++
			continue
		}
		events = append(events, ev)
	}

	var runs []rec
	if err := s.f.get(ctx, "/it_automation/log_report", nil, v20, &runs); err != nil {
		a.fail(err)
	}
	for _, r := range runs {
		tm, ok := parseTime(str(r["executed_time"]))
		if !ok || tm.Before(from) || tm.After(to) || !names[strings.ToLower(str(r["monitor_name"]))] {
			continue
		}
		status := "failed"
		if toInt(r["action_status"], 0) == 1 {
			status = "succeeded"
		}
		events = append(events, Event{
			Time: str(r["executed_time"]), Source: "it_automation", Action: str(r["incident_reason"]) + " (" + status + ")",
			ResourceType: "IT automation", Resource: str(r["action_name"]), ResourceID: str(r["action_id"]), Touches: true,
		})
	}

	// Only a change made before the incident can have caused it.
	for i := range events {
		e := &events[i]
		if tm, ok := parseTime(e.Time); ok {
			d := s.at.Sub(tm)
			e.MinutesBefore = int(math.Round(d.Minutes()))
			e.When = relWhen(d)
			e.Relevant = e.Touches && d >= 0
		}
	}
	sort.SliceStable(events, func(i, j int) bool { return events[i].MinutesBefore < events[j].MinutesBefore })
	for i := range events {
		e := events[i]
		if e.Relevant && e.Source == "audit_log" && (a.Closest == nil || e.MinutesBefore < a.Closest.MinutesBefore) {
			a.Closest = &e
		}
	}
	if len(events) > s.opt.ListLimit {
		events = events[:s.opt.ListLimit]
	}
	a.Internal = append(a.Internal, events...)

	before, after := 0, 0
	for _, e := range a.Internal {
		if e.Source != "audit_log" {
			continue
		}
		if e.Relevant {
			before++
		} else {
			after++
		}
	}
	a.ChangesBefore = before
	afterNote := ""
	if after > 0 {
		afterNote = fmt.Sprintf(" %s after it (not a cause).", plural(after, "change"))
	}
	switch {
	case len(a.Errors) > 0 && len(audit) == 0:
		a.Verdict = "Activity: the audit log could not be read, so changes on our side are unknown."
		a.ChangesBefore = -1
	case before > 0:
		a.Verdict = fmt.Sprintf("Activity: %s to this monitor or its profiles in Site24x7 before the incident; closest %s.%s", plural(before, "change"), a.Closest.When, afterNote)
	default:
		a.Verdict = "Activity: no change to this monitor or its profiles in Site24x7 before the incident; the cause is more likely outside Site24x7 (external events are not in the API)." + afterNote
	}
	a.finish()
	return a
}

// changedKeys compares audit log "k=v, k=v" strings and returns the keys
// whose value changed. Values are not returned: they may hold names.
func changedKeys(params, prev string) []string {
	if prev == "" || prev == "none" {
		return nil
	}
	p, q := kv(params), kv(prev)
	var out []string
	for k, v := range p {
		if q[k] != v {
			out = append(out, k)
		}
	}
	for k := range q {
		if _, ok := p[k]; !ok {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func kv(s string) map[string]string {
	m := map[string]string{}
	for _, part := range strings.Split(s, ",") {
		k, v, ok := strings.Cut(part, "=")
		if ok {
			m[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return m
}

// relWhen writes d (incident time minus event time) as "15 min before" or
// "4 min after".
func relWhen(d time.Duration) string {
	m := int(math.Round(d.Minutes()))
	switch {
	case d < 0:
		return fmt.Sprintf("%d min after", -m)
	case m == 0:
		return "at the incident start"
	default:
		return fmt.Sprintf("%d min before", m)
	}
}
