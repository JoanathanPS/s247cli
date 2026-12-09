package site24x7

// OnCallShift is one shift of an on-call schedule. Duration is in hours.
type OnCallShift struct {
	Name         string   `json:"name" yaml:"name"`
	Start        string   `json:"start" yaml:"start"`
	DurationH    int      `json:"duration_h" yaml:"duration_h"`
	UserGroupIDs []string `json:"user_group_ids" yaml:"user_group_ids"`
}

// OnCall is the compact form of an on-call schedule. Shifts, Rotation and
// ExcludedDays appear only in the detail form ("get").
type OnCall struct {
	ID           string         `json:"id" yaml:"id"`
	Name         string         `json:"name" yaml:"name"`
	Timezone     string         `json:"timezone,omitempty" yaml:"timezone,omitempty"`
	ShiftCount   int            `json:"shift_count" yaml:"shift_count"`
	UserGroupIDs []string       `json:"user_group_ids" yaml:"user_group_ids"`
	Shifts       []OnCallShift  `json:"shifts,omitempty" yaml:"shifts,omitempty"`
	Rotation     map[string]any `json:"rotation,omitempty" yaml:"rotation,omitempty"`
	ExcludedDays map[string]any `json:"excluded_days,omitempty" yaml:"excluded_days,omitempty"`
}

// OnCallColumns is the table column order for OnCall lists.
var OnCallColumns = []string{"id", "name", "timezone", "shift_count", "user_group_ids"}

func onCallShifts(r record) ([]OnCallShift, []string) {
	var shifts []OnCallShift
	var all []string
	for _, x := range anyList(r["shifts"]) {
		m, _ := x.(map[string]any)
		ids := strs(m["user_group_ids"])
		if ids == nil {
			ids = []string{}
		}
		shifts = append(shifts, OnCallShift{Name: str(m["shift_name"]), Start: str(m["start_time"]), DurationH: toInt(m["duration"]), UserGroupIDs: ids})
		all = append(all, ids...)
	}
	return shifts, uniq(all)
}

// OnCallFrom converts a schedule record for a list.
func OnCallFrom(r record) OnCall {
	shifts, ids := onCallShifts(r)
	if ids == nil {
		ids = []string{}
	}
	return OnCall{ID: str(r["on_call_schedule_id"]), Name: str(r["schedule_name"]), Timezone: str(r["timezone"]), ShiftCount: len(shifts), UserGroupIDs: ids}
}

// OnCallDetailFrom converts a schedule record for "get": with shifts,
// rotation and excluded days.
func OnCallDetailFrom(r record) OnCall {
	o := OnCallFrom(r)
	o.Shifts, _ = onCallShifts(r)
	o.Rotation, _ = r["rotation"].(map[string]any)
	o.ExcludedDays, _ = r["excluded_days"].(map[string]any)
	return o
}
