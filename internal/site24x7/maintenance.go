package site24x7

import (
	"strconv"
	"strings"
	"time"
)

// MaintenanceTypeName names a maintenance_type (Constants > Schedule
// Maintenance Constants).
func MaintenanceTypeName(code int) string {
	switch code {
	case 1:
		return "daily"
	case 2:
		return "weekly_by_time"
	case 3:
		return "once"
	case 5:
		return "monthly_by_date"
	case 6:
		return "monthly_by_day"
	case 8:
		return "weekly_by_day"
	case 9:
		return "yearly"
	}
	return strconv.Itoa(code)
}

// MaintenanceStatusName names a maintenance_status letter: I in progress,
// C completed, V scheduled (a recurring window waiting for its next run).
func MaintenanceStatusName(code string) string {
	switch code {
	case "I":
		return "in_progress"
	case "C":
		return "completed"
	case "V":
		return "scheduled"
	}
	return code
}

// MaintenanceStatusNames lists the status names, for --status help.
func MaintenanceStatusNames() []string { return []string{"in_progress", "completed", "scheduled"} }

var dayNames = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

// Maintenance is the compact form of a scheduled maintenance window.
type Maintenance struct {
	ID                string   `json:"id" yaml:"id"`
	Name              string   `json:"name" yaml:"name"`
	Type              string   `json:"type" yaml:"type"`
	Status            string   `json:"status" yaml:"status"`
	Schedule          string   `json:"schedule,omitempty" yaml:"schedule,omitempty"`
	Timezone          string   `json:"timezone,omitempty" yaml:"timezone,omitempty"`
	StartsOn          string   `json:"starts_on,omitempty" yaml:"starts_on,omitempty"`
	EndsOn            string   `json:"ends_on,omitempty" yaml:"ends_on,omitempty"`
	PerformMonitoring bool     `json:"perform_monitoring" yaml:"perform_monitoring"`
	MonitorIDs        []string `json:"monitor_ids,omitempty" yaml:"monitor_ids,omitempty"`
	GroupIDs          []string `json:"group_ids,omitempty" yaml:"group_ids,omitempty"`
	TagIDs            []string `json:"tag_ids,omitempty" yaml:"tag_ids,omitempty"`
}

// MaintenanceColumns is the table column order for Maintenance lists.
var MaintenanceColumns = []string{"id", "name", "type", "status", "schedule", "timezone", "starts_on"}

// MaintenanceSchedule describes when a window runs, from its week days,
// start date and time, and duration or end time. The timezone is a
// separate field.
func MaintenanceSchedule(r record) string {
	var parts []string
	if d := anyList(r["week_days"]); len(d) > 0 {
		var ns []string
		for _, x := range d {
			if i := toIntDefault(x, -1); i >= 0 && i < len(dayNames) {
				ns = append(ns, dayNames[i])
			}
		}
		parts = append(parts, strings.Join(ns, ","))
	}
	if v := str(r["start_date"]); v != "" {
		parts = append(parts, v)
	} else if v := str(r["maintenance_start_on"]); v != "" {
		parts = append(parts, v)
	}
	if v := str(r["start_time"]); v != "" {
		parts = append(parts, v)
	}
	if d := toInt(r["duration"]); d > 0 {
		parts = append(parts, "for "+FormatDuration(time.Duration(d)*time.Minute))
	} else if v := str(r["end_time"]); v != "" {
		parts = append(parts, "to "+v)
	}
	return strings.Join(parts, " ")
}

// MaintenanceFrom converts one maintenance record.
func MaintenanceFrom(r record) Maintenance {
	m := Maintenance{
		ID: str(r["maintenance_id"]), Name: str(r["display_name"]),
		Type:     MaintenanceTypeName(toInt(r["maintenance_type"])),
		Status:   MaintenanceStatusName(str(r["maintenance_status"])),
		Timezone: str(r["timezone"]), StartsOn: str(r["maintenance_start_on"]), EndsOn: str(r["maintenance_end_on"]),
		Schedule:   MaintenanceSchedule(r),
		MonitorIDs: strs(r["monitors"]), GroupIDs: strs(r["monitor_groups"]), TagIDs: strs(r["tags"]),
	}
	m.PerformMonitoring, _ = r["perform_monitoring"].(bool)
	return m
}
