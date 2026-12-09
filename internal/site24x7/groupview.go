package site24x7

// GroupViewMonitor is a monitor in a group view.
type GroupViewMonitor struct {
	ID     string `json:"id" yaml:"id"`
	Name   string `json:"name" yaml:"name"`
	Type   string `json:"type,omitempty" yaml:"type,omitempty"`
	Status string `json:"status" yaml:"status"`
}

// GroupView is the group tree from GET /monitor_group_view/{id}: the group's
// status, its monitors with their status, and its subgroups.
type GroupView struct {
	ID          string             `json:"id" yaml:"id"`
	Name        string             `json:"name" yaml:"name"`
	Description string             `json:"description,omitempty" yaml:"description,omitempty"`
	Status      string             `json:"status" yaml:"status"`
	Monitors    []GroupViewMonitor `json:"monitors" yaml:"monitors"`
	Subgroups   []GroupView        `json:"subgroups,omitempty" yaml:"subgroups,omitempty"`
}

// GroupViewFrom converts a group view record, with its subgroups.
func GroupViewFrom(r record) GroupView {
	g := GroupView{
		ID: str(r["group_id"]), Name: str(r["group_name"]), Description: str(r["description"]),
		Status: StatusName(toIntDefault(r["group_status"], -1)), Monitors: []GroupViewMonitor{},
	}
	for _, x := range anyList(r["monitors"]) {
		m, _ := x.(map[string]any)
		g.Monitors = append(g.Monitors, GroupViewMonitor{
			ID: str(m["monitor_id"]), Name: str(m["monitor_name"]), Type: str(m["monitor_type"]),
			Status: StatusName(toIntDefault(m["status"], -1)),
		})
	}
	for _, x := range anyList(r["subgroups"]) {
		if m, ok := x.(map[string]any); ok {
			g.Subgroups = append(g.Subgroups, GroupViewFrom(m))
		}
	}
	return g
}

// GroupViewRow is one line of the flattened tree, for tables.
type GroupViewRow struct {
	Path   string `json:"path" yaml:"path"`
	Kind   string `json:"kind" yaml:"kind"` // group or monitor
	ID     string `json:"id" yaml:"id"`
	Name   string `json:"name" yaml:"name"`
	Type   string `json:"type,omitempty" yaml:"type,omitempty"`
	Status string `json:"status" yaml:"status"`
}

// GroupViewColumns is the table column order for GroupViewRow.
var GroupViewColumns = []string{"path", "kind", "id", "name", "type", "status"}

// Flatten walks the tree, parents before children, and returns one row
// per group and per monitor. path joins group names with " / ".
func (g GroupView) Flatten() []GroupViewRow {
	var rows []GroupViewRow
	var walk func(g GroupView, prefix string)
	walk = func(g GroupView, prefix string) {
		path := g.Name
		if prefix != "" {
			path = prefix + " / " + g.Name
		}
		rows = append(rows, GroupViewRow{Path: path, Kind: "group", ID: g.ID, Name: g.Name, Status: g.Status})
		for _, m := range g.Monitors {
			rows = append(rows, GroupViewRow{Path: path, Kind: "monitor", ID: m.ID, Name: m.Name, Type: m.Type, Status: m.Status})
		}
		for _, s := range g.Subgroups {
			walk(s, path)
		}
	}
	walk(g, "")
	return rows
}
