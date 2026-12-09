package site24x7

// TagTypeName names a tag_type: 1 user defined, 2 AWS system generated
// (API reference, Tags).
func TagTypeName(id int) string {
	switch id {
	case 1:
		return "user"
	case 2:
		return "aws"
	}
	return "unknown"
}

// Tag is the compact form of a tag (GET /tags, /tags/{id}). The color is
// left out.
type Tag struct {
	ID    string `json:"id" yaml:"id"`
	Name  string `json:"name" yaml:"name"`
	Value string `json:"value,omitempty" yaml:"value,omitempty"`
	Type  string `json:"type" yaml:"type"`
}

// TagColumns is the table column order for Tag lists.
var TagColumns = []string{"id", "name", "value", "type"}

// TagFrom converts one tag record.
func TagFrom(r record) Tag {
	return Tag{
		ID:    str(r["tag_id"]),
		Name:  str(r["tag_name"]),
		Value: str(r["tag_value"]),
		Type:  TagTypeName(toInt(r["tag_type"])),
	}
}

// TagMonitors is a tag with the monitors it is attached to
// (GET /tags/{id}/monitors).
type TagMonitors struct {
	ID         string   `json:"id" yaml:"id"`
	Name       string   `json:"name" yaml:"name"`
	Value      string   `json:"value,omitempty" yaml:"value,omitempty"`
	MonitorIDs []string `json:"monitor_ids" yaml:"monitor_ids"`
}

// TagMonitorsFrom converts a /tags/{id}/monitors record.
func TagMonitorsFrom(r record) TagMonitors {
	ids := strs(r["monitors"])
	if ids == nil {
		ids = []string{}
	}
	return TagMonitors{ID: str(r["id"]), Name: str(r["name"]), Value: str(r["value"]), MonitorIDs: ids}
}
