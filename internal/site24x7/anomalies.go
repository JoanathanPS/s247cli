package site24x7

import (
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Anomaly severity constants (Constants > Anomaly Severity Constants).
var anomalySeverities = map[int]string{1: "confirmed", 2: "likely", 3: "info"}

// AnomalySeverityName names an anomaly severity ID.
func AnomalySeverityName(id int) string {
	if n, ok := anomalySeverities[id]; ok {
		return n
	}
	return strconv.Itoa(id)
}

// AnomalySeverityNames lists the severity names in ID order.
func AnomalySeverityNames() []string { return []string{"confirmed", "likely", "info"} }

// AnomalyCount is a monitor or monitor group with anomalies in the window.
type AnomalyCount struct {
	ID       string `json:"id" yaml:"id"`
	Name     string `json:"name" yaml:"name"`
	Count    int    `json:"count" yaml:"count"`
	Severity string `json:"severity,omitempty" yaml:"severity,omitempty"`
}

// AnomalySummary is the anomaly dashboard: monitors and monitor groups
// that had anomalies, with the highest severity of each.
type AnomalySummary struct {
	Monitors  []AnomalyCount `json:"monitors" yaml:"monitors"`
	Groups    []AnomalyCount `json:"groups" yaml:"groups"`
	Truncated bool           `json:"truncated,omitempty" yaml:"truncated,omitempty"`
}

// AnomalySummaryFrom converts the anomaly dashboard record.
func AnomalySummaryFrom(r record) AnomalySummary {
	s := AnomalySummary{Monitors: []AnomalyCount{}, Groups: []AnomalyCount{}}
	sum, _ := r["anomaly_summary"].(map[string]any)
	for _, x := range anyList(sum["monitors"]) {
		m, _ := x.(map[string]any)
		info, _ := m["anomaly_info"].(map[string]any)
		s.Monitors = append(s.Monitors, AnomalyCount{
			ID: str(m["monitor_id"]), Name: str(m["display_name"]),
			Count: toInt(info["anomaly_count"]), Severity: strings.ToLower(str(info["severity"])),
		})
	}
	for _, x := range anyList(sum["monitor_groups"]) {
		g, _ := x.(map[string]any)
		s.Groups = append(s.Groups, AnomalyCount{
			ID: str(g["group_id"]), Name: str(g["display_name"]),
			Count: toInt(g["anomaly_count"]), Severity: strings.ToLower(str(g["severity"])),
		})
	}
	return s
}

// AnomalyRow is one line of the summary for a table.
type AnomalyRow struct {
	Kind string `json:"kind" yaml:"kind"`
	AnomalyCount
}

// AnomalyRows flattens the summary: monitors first, then groups.
func (s AnomalySummary) AnomalyRows() []AnomalyRow {
	var rows []AnomalyRow
	for _, m := range s.Monitors {
		rows = append(rows, AnomalyRow{"monitor", m})
	}
	for _, g := range s.Groups {
		rows = append(rows, AnomalyRow{"group", g})
	}
	return rows
}

// AnomalyRowColumns is the table column order for AnomalyRow.
var AnomalyRowColumns = []string{"kind", "id", "name", "count", "severity"}

// AnomalyLocation is what was unusual at one location. Value and
// Baseline are rounded by the API to whole numbers.
type AnomalyLocation struct {
	Location  string  `json:"location" yaml:"location"`
	Attribute string  `json:"attribute" yaml:"attribute"`
	Value     float64 `json:"value" yaml:"value"`
	Baseline  float64 `json:"baseline" yaml:"baseline"`
	Unit      string  `json:"unit,omitempty" yaml:"unit,omitempty"`
	Comment   string  `json:"comment,omitempty" yaml:"comment,omitempty"`
}

// Anomaly is one detected anomaly event.
type Anomaly struct {
	Time      string            `json:"time" yaml:"time"`
	Severity  string            `json:"severity" yaml:"severity"`
	MonitorID string            `json:"monitor_id" yaml:"monitor_id"`
	Monitor   string            `json:"monitor" yaml:"monitor"`
	Type      string            `json:"type,omitempty" yaml:"type,omitempty"`
	Locations []AnomalyLocation `json:"locations,omitempty" yaml:"locations,omitempty"`
}

// AnomalyColumns is the table column order for Anomaly lists.
var AnomalyColumns = []string{"time", "severity", "monitor", "type", "locations"}

var (
	htmlTag    = regexp.MustCompile(`<[^>]*>`)
	whitespace = regexp.MustCompile(`\s+`)
)

// StripHTML removes tags and entities and collapses runs of white space.
func StripHTML(s string) string {
	s = htmlTag.ReplaceAllString(s, "")
	return strings.TrimSpace(whitespace.ReplaceAllString(html.UnescapeString(s), " "))
}

// AnomalyFrom converts one anomaly_table_data record.
func AnomalyFrom(r record) Anomaly {
	d, _ := r["anomaly_data"].(map[string]any)
	a := Anomaly{
		Severity: strings.ToLower(str(d["severity"])), MonitorID: str(d["monitor_id"]),
		Monitor: str(r["display_name"]), Type: str(d["monitor_type"]),
	}
	if ms := toInt(d["occurred_time"]); ms > 0 {
		a.Time = time.UnixMilli(int64(ms)).UTC().Format(time.RFC3339)
	} else {
		a.Time = str(d["time"])
	}
	for _, x := range anyList(d["comment"]) {
		loc, _ := x.(map[string]any)
		for _, y := range anyList(loc["location_comments"]) {
			c, _ := y.(map[string]any)
			attr := str(c["formatted_attribute"])
			if attr == "" {
				attr = str(c["attribute_name"])
			}
			a.Locations = append(a.Locations, AnomalyLocation{
				Location: str(loc["location_name"]), Attribute: attr,
				Value: toFloat(c["present_value"]), Baseline: toFloat(c["base_value"]),
				Unit: str(c["attribute_unit"]), Comment: StripHTML(str(c["anomaly_comment"])),
			})
		}
	}
	return a
}
