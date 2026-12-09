package investigate

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// alerting builds section 3: who would be told, how fast, and what looks
// misconfigured. It reads the profiles linked from the monitor record.
func (s *state) alerting(ctx context.Context) *Alerting {
	a := &Alerting{UserGroups: []UserGroup{}, Integrations: []Integration{}, Gaps: []Finding{}, PossibleMissed: []Finding{}}
	t := s.target
	tpID, npID := str(t["threshold_profile_id"]), str(t["notification_profile_id"])
	ugIDs := strs(t["user_group_ids"])
	tpIDs := strs(t["third_party_services"])

	var (
		wg              sync.WaitGroup
		mu              sync.Mutex
		tp, np          rec
		tpErr, npErr    error
		groups          = map[string]rec{}
		services        []rec
		svcErr, muteErr error
		mute            rec
	)
	if tpID != "" && IsID(tpID) {
		wg.Add(1)
		go func() { defer wg.Done(); tpErr = s.f.get(ctx, "/threshold_profiles/"+tpID, nil, v21, &tp) }()
	}
	if npID != "" && IsID(npID) {
		wg.Add(1)
		go func() { defer wg.Done(); npErr = s.f.get(ctx, "/notification_profiles/"+npID, nil, v20, &np) }()
	}
	for _, id := range ugIDs {
		if !IsID(id) {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			var g rec
			err := s.f.get(ctx, "/user_groups/"+id, nil, v20, &g)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				a.fail(fmt.Errorf("user group %s: %w", id, err))
				return
			}
			groups[id] = g
		}()
	}
	wg.Add(2)
	go func() { defer wg.Done(); svcErr = s.f.get(ctx, "/third_party_services", nil, v20, &services) }()
	go func() { defer wg.Done(); muteErr = s.f.get(ctx, "/mute_alerts", nil, v20, &mute) }()
	wg.Wait()
	a.fail(tpErr)
	a.fail(npErr)
	a.fail(svcErr)
	a.fail(muteErr)

	add := func(rule, sev, finding, evidence, fix string) {
		a.Gaps = append(a.Gaps, Finding{Rule: rule, Severity: sev, Finding: finding, Evidence: evidence, FixHint: fix})
	}

	// Threshold profile.
	if tpID == "" {
		add("no_threshold_profile", "medium", "the monitor has no threshold profile", "threshold_profile_id is empty", "assign a threshold profile in the monitor's settings")
	} else if tp != nil {
		a.ThresholdProfile = &Ref{ID: tpID, Name: str(tp["profile_name"])}
		a.Gaps = append(a.Gaps, thresholdChecks(tp)...)
	}

	// Notification profile.
	var delayPolls int
	if npID == "" {
		add("no_notification_profile", "high", "the monitor has no notification profile", "notification_profile_id is empty", "assign a notification profile")
	} else if np != nil {
		a.NotificationProfile = &Ref{ID: npID, Name: str(np["profile_name"])}
		delayPolls = notificationDelay(np)
		if delayPolls > 0 {
			add("notification_delay", "low", fmt.Sprintf("alerts wait for %s before they are sent", plural(delayPolls, "more failed poll")),
				"notification_delay in notification_delay_configuration", "lower the delay if outages shorter than that matter")
		}
		if b, ok := np["suppress_automation"].(bool); ok && b {
			add("automation_suppressed", "low", "IT automations are suppressed while a dependent monitor is down", "suppress_automation is true", "")
		}
		if lvl := escalationLevels(np); lvl == 0 && s.longestOutage(ctx) > time.Hour {
			add("no_escalation", "low", "no escalation level, yet outages longer than 1 hour happened", "escalation_configuration has no levels", "add an escalation level to a second user group")
		}
	}

	// Recipients.
	known := map[string]rec{}
	for _, svc := range services {
		known[str(svc["service_id"])] = svc
	}
	mapped := set(tpIDs)
	for _, id := range tpIDs {
		svc, ok := known[id]
		in := Integration{Ref: Ref{ID: id}, Mapped: true}
		if ok {
			in.Name, in.Type = str(svc["name"]), toInt(svc["type"], 0)
		} else if svcErr == nil {
			add("missing_integration", "medium", "the monitor names a third-party integration that does not exist", "third_party_services: "+id, "remove or replace it")
		}
		a.Integrations = append(a.Integrations, in)
	}
	unmapped := 0
	for _, svc := range services {
		if !mapped[str(svc["service_id"])] {
			unmapped++
		}
	}
	if unmapped > 0 && len(tpIDs) == 0 {
		add("integration_not_mapped", "info", fmt.Sprintf("%d third-party integrations exist but none is mapped to this monitor", unmapped), "", "map one (PagerDuty, Slack, ...) if this monitor should page someone")
	}
	members := 0
	for _, id := range ugIDs {
		g, ok := groups[id]
		if !ok {
			a.UserGroups = append(a.UserGroups, UserGroup{Ref: Ref{ID: id}})
			continue
		}
		n := len(strs(g["users"]))
		members += n
		a.UserGroups = append(a.UserGroups, UserGroup{Ref: Ref{ID: id, Name: str(g["display_name"])}, Members: n})
		if n == 0 {
			add("empty_user_group", "high", "user group "+str(g["display_name"])+" has no members", "users is empty", "add members or replace the group")
		}
	}
	sort.Slice(a.UserGroups, func(i, j int) bool { return a.UserGroups[i].ID < a.UserGroups[j].ID })
	noRecipients := len(ugIDs) == 0 && len(tpIDs) == 0
	if noRecipients {
		add("no_recipients", "high", "nobody is alerted: no user group and no third-party integration", "user_group_ids and third_party_services are empty", "add a user group")
	}

	// Muted now.
	if mute != nil {
		res := set(strs(mute["muted_resource_list"]), strs(mute["resource_group_list"]))
		groupsOf := set(strs(t["monitor_groups"]))
		hit := str(mute["category"]) == "A" || res[s.tgt.ID]
		for g := range groupsOf {
			hit = hit || res[g]
		}
		if hit {
			a.Muted = true
			add("muted", "high", "alerts for this monitor are muted", "mute_alerts since "+str(mute["mute_time_iso"]), "unmute when the work is done")
		}
	}

	// Dependency suppression.
	if ups := strs(t["dependency_resource_ids"]); len(ups) > 0 {
		add("dependency_suppression", "info", "alerts are suppressed while a monitor this one depends on is down (by design)",
			"dependency_resource_ids: "+strings.Join(ups, ", "), "")
	}

	// Possible missed alerts.
	if outs, err := s.outagesOf(ctx, s.tgt.ID); err == nil {
		freq := time.Duration(toInt(t["check_frequency"], 0)) * time.Minute
		for _, x := range spans(outs, s.opt.Now, false) {
			var why []string
			if noRecipients {
				why = append(why, "no recipients")
			}
			if a.Muted {
				why = append(why, "alerts muted (now; past mutes are not in the API)")
			}
			if delayPolls > 0 && freq > 0 && x.dur() < time.Duration(delayPolls)*freq {
				why = append(why, fmt.Sprintf("shorter than the notification delay (%d polls of %s)", delayPolls, fmtDur(freq)))
			}
			if len(why) == 0 {
				continue
			}
			if len(a.PossibleMissed) == s.opt.ListLimit {
				break
			}
			a.PossibleMissed = append(a.PossibleMissed, Finding{
				Rule: "possible_missed_alert", Severity: "medium",
				Finding:  fmt.Sprintf("%s outage at %s (%s) may not have been notified", x.o.Type, x.o.Start, fmtDur(x.dur())),
				Evidence: strings.Join(why, "; "),
				FixHint:  "confirm in Admin > Operations > Alert Logs",
			})
		}
	}
	sortFindings(a.Gaps)
	a.finish()
	return a
}

func (s *state) longestOutage(ctx context.Context) time.Duration {
	outs, err := s.outagesOf(ctx, s.tgt.ID)
	if err != nil {
		return 0
	}
	var d time.Duration
	for _, x := range spans(outs, s.opt.Now, false) {
		if x.dur() > d {
			d = x.dur()
		}
	}
	return d
}

func sortFindings(fs []Finding) {
	rank := map[string]int{"high": 0, "medium": 1, "low": 2, "info": 3}
	sort.SliceStable(fs, func(i, j int) bool { return rank[fs[i].Severity] < rank[fs[j].Severity] })
}

// notificationDelay is the largest notification_delay (in polls).
func notificationDelay(np rec) int {
	most := 0
	if l, ok := np["notification_delay_configuration"].([]any); ok {
		for _, x := range l {
			if r, ok := x.(map[string]any); ok {
				if d := toInt(r["notification_delay"], 0); d > most {
					most = d
				}
			}
		}
	}
	if d := toInt(np["notification_delay"], 0); d > most {
		most = d
	}
	return most
}

func escalationLevels(np rec) int {
	ec, _ := np["escalation_configuration"].(map[string]any)
	l, _ := ec["escalation_levels"].([]any)
	n := 0
	for _, x := range l {
		if r, ok := x.(map[string]any); ok && len(r) > 0 {
			n++
		}
	}
	return n
}

// percentKeys are threshold attributes measured in percent.
var percentKeys = []string{"cpu", "memory", "mem_", "disk", "swap", "utilization", "percent", "usage"}

// thresholdChecks flags percent thresholds that are set so low they
// fire on normal load (e.g. cpu > 5 instead of 95). It walks the profile
// generically: Site24x7 has many shapes per monitor type.
//
// comparison_operator 1 is read as ">" and 3 as ">=". Inferred: the API
// reference has no constant table and the UI crawl did not capture the
// threshold form. Checked 2026-12-09 against 72 live threshold profiles
// (read-only): 1 goes with response_time 2000 and sku_util_high 80 (">"),
// 3 with no_of_critical 1 (">= 1"), and 2 with DAYS_TO_EXPIRE 30 and
// apdex 0.5 ("<"). Consistent, but still a reading, so findings say "inferred".
func thresholdChecks(tp rec) []Finding {
	var out []Finding
	var walk func(key string, v any)
	walk = func(key string, v any) {
		switch x := v.(type) {
		case []any:
			for _, e := range x {
				walk(key, e)
			}
		case map[string]any:
			op := toInt(x["comparison_operator"], 0)
			for _, vk := range []string{"value", "trouble", "critical"} {
				val, ok := num(x[vk])
				if !ok || !isPercentKey(key) || (op != 1 && op != 3) {
					continue
				}
				if val > 0 && val < 20 {
					out = append(out, Finding{
						Rule: "threshold_too_low", Severity: "high",
						Finding:  fmt.Sprintf("%s alerts when above %g%%, which normal load reaches", key, val),
						Evidence: fmt.Sprintf("%s: %s %g (comparison_operator %d, read as greater than; inferred)", key, vk, val, op),
						FixHint:  "check the value: thresholds like this are usually 80 to 95",
					})
				}
			}
			for k, e := range x {
				switch e.(type) {
				case map[string]any, []any:
					walk(key+"."+k, e)
				}
			}
		}
	}
	for k, v := range tp {
		walk(k, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Finding < out[j].Finding })
	return out
}

func isPercentKey(k string) bool {
	k = strings.ToLower(k)
	if strings.Contains(k, "time") || strings.Contains(k, "count") || strings.Contains(k, "size") {
		return false
	}
	for _, p := range percentKeys {
		if strings.Contains(k, p) {
			return true
		}
	}
	return false
}
