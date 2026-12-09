package site24x7

import "strings"

// SLATarget is one outcome of a response time SLA and the share of time it
// was reached (for example Success 22.22, Failed 77.78).
type SLATarget struct {
	Name        string  `json:"name" yaml:"name"`
	AchievedPct float64 `json:"achieved_pct" yaml:"achieved_pct"`
}

// SLARow is one monitor's result for one SLA, from the availability,
// response or composite SLA report.
type SLARow struct {
	SLAID       string      `json:"sla_id" yaml:"sla_id"`
	SLA         string      `json:"sla" yaml:"sla"`
	MonitorID   string      `json:"monitor_id" yaml:"monitor_id"`
	Monitor     string      `json:"monitor" yaml:"monitor"`
	Type        string      `json:"type,omitempty" yaml:"type,omitempty"`
	ExpectedPct *float64    `json:"expected_pct,omitempty" yaml:"expected_pct,omitempty"`
	AchievedPct *float64    `json:"achieved_pct,omitempty" yaml:"achieved_pct,omitempty"`
	Result      string      `json:"result,omitempty" yaml:"result,omitempty"`
	Downtime    string      `json:"downtime,omitempty" yaml:"downtime,omitempty"`
	Targets     []SLATarget `json:"targets,omitempty" yaml:"targets,omitempty"`
	GroupIDs    []string    `json:"group_ids,omitempty" yaml:"group_ids,omitempty"`
}

// SLAColumns is the table column order for SLARow lists.
var SLAColumns = []string{"sla", "monitor", "type", "expected_pct", "achieved_pct", "result", "downtime"}

// SLAKey names the array inside data for each SLA report kind.
var SLAKey = map[string]string{
	"availability": "availabilityslareport",
	"response":     "responsetimeslareport",
	"composite":    "compositeslareport",
}

// SLARowFrom converts one record of the availability or composite SLA report.
func SLARowFrom(r record) SLARow {
	row := slaBase(r)
	row.ExpectedPct = optFloat(r["expected"])
	row.AchievedPct = optFloat(r["achieved"])
	row.Result = str(r["targetname"])
	row.Downtime = str(r["TotalDownTime"])
	return row
}

// SLAResponseRowFrom converts one record of the response time SLA report.
// Its result is the outcome with the largest share of time.
func SLAResponseRowFrom(r record) SLARow {
	row := slaBase(r)
	best := -1.0
	for _, x := range anyList(r["overalltargets"]) {
		m, _ := x.(map[string]any)
		t := SLATarget{Name: str(m["name"]), AchievedPct: toFloat(m["achieved"])}
		row.Targets = append(row.Targets, t)
		if t.AchievedPct > best {
			best, row.Result = t.AchievedPct, t.Name
		}
	}
	return row
}

func slaBase(r record) SLARow {
	row := SLARow{
		SLAID: str(r["sla_id"]), SLA: str(r["sla_name"]), MonitorID: str(r["monitor_id"]),
		Monitor: str(r["monitor_name"]), Type: str(r["monitor_type"]),
	}
	for _, x := range anyList(r["monitor_groups"]) {
		if m, ok := x.(map[string]any); ok {
			if id := str(m["group_id"]); id != "" {
				row.GroupIDs = append(row.GroupIDs, id)
			}
		}
	}
	return row
}

// SLAMissed reports whether a row did not reach its SLA: a result that
// is not Success. A row with no result is not counted as missed.
func SLAMissed(r SLARow) bool {
	return r.Result != "" && !strings.EqualFold(r.Result, "Success")
}

// SLAMonitor is one monitor line of the executive summary.
type SLAMonitor struct {
	ID                string      `json:"id" yaml:"id"`
	Name              string      `json:"name" yaml:"name"`
	AvailabilityPct   *float64    `json:"availability_pct,omitempty" yaml:"availability_pct,omitempty"`
	AvailabilitySLA   string      `json:"availability_sla,omitempty" yaml:"availability_sla,omitempty"`
	AvailabilityGoal  *float64    `json:"availability_expected_pct,omitempty" yaml:"availability_expected_pct,omitempty"`
	AvailabilityValue string      `json:"availability_result,omitempty" yaml:"availability_result,omitempty"`
	ResponseTimeMs    *float64    `json:"response_time_ms,omitempty" yaml:"response_time_ms,omitempty"`
	ResponseSLA       string      `json:"response_sla,omitempty" yaml:"response_sla,omitempty"`
	ResponseTargets   []SLATarget `json:"response_targets,omitempty" yaml:"response_targets,omitempty"`
}

// SLASummary is the executive summary SLA report of a monitor group.
type SLASummary struct {
	AvailabilityPct *float64     `json:"sla_availability_pct,omitempty" yaml:"sla_availability_pct,omitempty"`
	ResponsePct     *float64     `json:"sla_response_time_pct,omitempty" yaml:"sla_response_time_pct,omitempty"`
	Monitors        []SLAMonitor `json:"monitors" yaml:"monitors"`
}

// SLAMonitorColumns is the table column order for the summary's monitors.
var SLAMonitorColumns = []string{"id", "name", "availability_pct", "availability_sla", "availability_result", "response_time_ms", "response_sla"}

// SLASummaryFrom converts the executive summary record.
func SLASummaryFrom(r record) SLASummary {
	s := SLASummary{Monitors: []SLAMonitor{}}
	sum, _ := r["summary"].(map[string]any)
	s.AvailabilityPct = optFloat(sum["sla_availability_percentage"])
	s.ResponsePct = optFloat(sum["sla_response_time_percentage"])
	for _, x := range anyList(r["sla_details"]) {
		d, _ := x.(map[string]any)
		m := SLAMonitor{ID: str(d["id"]), Name: str(d["name"])}
		if av, ok := d["availability"].(map[string]any); ok {
			m.AvailabilityPct = optFloat(av["availability"])
			m.AvailabilitySLA = str(av["sla_name"])
			m.AvailabilityGoal = optFloat(av["sla_expected"])
			m.AvailabilityValue = str(av["sla_targetname"])
		}
		if rt, ok := d["response_time"].(map[string]any); ok {
			m.ResponseTimeMs = optFloat(rt["response_time"])
			m.ResponseSLA = str(rt["sla_name"])
			for _, y := range anyList(rt["overalltargets"]) {
				t, _ := y.(map[string]any)
				m.ResponseTargets = append(m.ResponseTargets, SLATarget{Name: str(t["name"]), AchievedPct: toFloat(t["achieved"])})
			}
		}
		s.Monitors = append(s.Monitors, m)
	}
	return s
}
