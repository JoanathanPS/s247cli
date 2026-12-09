package investigate

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Schedule Maintenance constants (API reference, Constants).
var (
	maintTypes  = map[int]string{1: "daily", 2: "weekly_by_time", 3: "once", 5: "monthly_by_date", 6: "monthly_by_day", 8: "weekly_by_day", 9: "yearly"}
	maintStatus = map[string]string{"I": "in_progress", "C": "completed", "V": "scheduled"}
	dayNames    = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
)

// maintenance builds section 5. It recommends; it never changes anything.
func (s *state) maintenance(ctx context.Context) *Maintenance {
	m := &Maintenance{Covering: []MaintenanceWindow{}, MissedAlerts: []Finding{}, Recommendations: []Recommendation{}}
	var list []rec
	if err := s.f.get(ctx, "/maintenance", nil, v20, &list); err != nil {
		m.fail(err)
		m.Status = StatusFailed
		return m
	}
	m.Total = len(list)
	groups := set(strs(s.target["monitor_groups"]))
	tags := set(strs(s.target["tag_ids"]))
	for _, r := range list {
		via := ""
		switch {
		case contains(strs(r["monitors"]), s.tgt.ID):
			via = "monitor"
		case intersects(strs(r["monitor_groups"]), groups):
			via = "group"
		case intersects(strs(r["tags"]), tags):
			via = "tag"
		}
		if via == "" {
			continue
		}
		perform, _ := r["perform_monitoring"].(bool)
		m.Covering = append(m.Covering, MaintenanceWindow{
			Ref:               Ref{ID: str(r["maintenance_id"]), Name: str(r["display_name"])},
			Type:              nameOr(maintTypes[toInt(r["maintenance_type"], -1)], str(r["maintenance_type"])),
			Status:            nameOr(maintStatus[str(r["maintenance_status"])], str(r["maintenance_status"])),
			Schedule:          schedule(r),
			Via:               via,
			PerformMonitoring: perform,
			EndsOn:            str(r["maintenance_end_on"]),
		})
	}
	sort.Slice(m.Covering, func(i, j int) bool { return m.Covering[i].Name < m.Covering[j].Name })

	add := func(action, why, how, ref string) {
		m.Recommendations = append(m.Recommendations, Recommendation{Section: SecMaintenance, Action: action, Object: "maintenance", Why: why, How: how, Ref: ref})
	}
	today := s.opt.Now.Format("2006-01-02")
	for _, w := range m.Covering {
		switch {
		case w.Status == "completed" && w.Type == "once":
			add("delete", fmt.Sprintf("one-time maintenance %q is completed but still listed", w.Name),
				"Admin > Scheduled Maintenance: delete it", w.ID)
		case w.EndsOn != "" && w.EndsOn < today:
			add("delete", fmt.Sprintf("maintenance %q ended on %s", w.Name, w.EndsOn), "Admin > Scheduled Maintenance: delete it", w.ID)
		case !w.PerformMonitoring:
			add("modify", fmt.Sprintf("maintenance %q stops monitoring during the window, so problems in it are never seen", w.Name),
				"enable \"Perform monitoring during maintenance\" on it", w.ID)
		}
	}

	outs, err := s.outagesOf(ctx, s.tgt.ID)
	if err != nil {
		m.fail(err)
	}
	maint := spans(outs, s.opt.Now, true)
	m.OutagesAsMaint = len(maint)
	for _, x := range maint {
		if len(m.MissedAlerts) == s.opt.ListLimit {
			break
		}
		m.MissedAlerts = append(m.MissedAlerts, Finding{
			Rule: "alert_suppressed_by_maintenance", Severity: "info",
			Finding:  fmt.Sprintf("no alert for %s at %s: the monitor was in maintenance", fmtDur(x.dur()), x.o.Start),
			Evidence: "outage type maintenance",
		})
	}
	if own := spans(outs, s.opt.Now, false); len(own) >= 3 {
		if p := patterns(own, 0); p.Recurring != "" && len(m.Covering) == 0 {
			add("create", "outages recur at the same time ("+p.Recurring+") and no maintenance covers this monitor",
				"if this is planned work (backups, deploys, patching), schedule a recurring maintenance for that slot; otherwise investigate the job that runs then", "")
		}
	}
	m.finish()
	return m
}

func schedule(r rec) string {
	var parts []string
	if d := strs(r["week_days"]); len(d) > 0 {
		var ns []string
		for _, x := range d {
			if i := toInt(x, -1); i >= 0 && i < len(dayNames) {
				ns = append(ns, dayNames[i])
			}
		}
		parts = append(parts, strings.Join(ns, ","))
	}
	if v := str(r["start_date"]); v != "" {
		parts = append(parts, v)
	}
	if v := str(r["start_time"]); v != "" {
		parts = append(parts, v)
	}
	if d := toInt(r["duration"], 0); d > 0 {
		parts = append(parts, "for "+fmtDur(time.Duration(d)*time.Minute))
	} else if v := str(r["end_time"]); v != "" {
		parts = append(parts, "to "+v)
	}
	if tz := str(r["timezone"]); tz != "" {
		parts = append(parts, tz)
	}
	return strings.Join(parts, " ")
}

func nameOr(name, raw string) string {
	if name != "" {
		return name
	}
	return raw
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func intersects(l []string, m map[string]bool) bool {
	for _, x := range l {
		if m[x] {
			return true
		}
	}
	return false
}
