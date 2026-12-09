package site24x7

import "strings"

// StatusPage is the compact form of a status page (GET /status_dashboards).
// The share links (permalink, embed_code) and the domain verification key
// are left out.
type StatusPage struct {
	ID              string   `json:"id" yaml:"id"`
	Name            string   `json:"name" yaml:"name"`
	Description     string   `json:"description,omitempty" yaml:"description,omitempty"`
	Selection       string   `json:"selection" yaml:"selection"`
	MonitorGroupIDs []string `json:"monitor_group_ids,omitempty" yaml:"monitor_group_ids,omitempty"`
	MonitorIDs      []string `json:"monitor_ids,omitempty" yaml:"monitor_ids,omitempty"`
	CustomDomain    string   `json:"custom_domain,omitempty" yaml:"custom_domain,omitempty"`
	ReportPeriod    int      `json:"report_period" yaml:"report_period"`
}

// StatusPageColumns is the table column order for StatusPage lists.
var StatusPageColumns = []string{"id", "name", "selection", "monitor_group_ids", "custom_domain"}

// StatusPageFrom converts a status page record. monitor_groups is a string
// in the docs ("0" for none, or comma-separated IDs) and may be an array.
func StatusPageFrom(r record) StatusPage {
	sel := toIntDefault(r["selection_type"], -1)
	name, ok := selectionNames[sel]
	if !ok {
		name = "unknown"
	}
	p := StatusPage{
		ID: str(r["status_viewid"]), Name: str(r["display_name"]), Description: str(r["description"]), Selection: name,
		MonitorIDs: uniq(strs(r["monitors"])), CustomDomain: str(r["custom_domain"]), ReportPeriod: toInt(r["report_period"]),
	}
	if arr := strs(r["monitor_groups"]); arr != nil {
		p.MonitorGroupIDs = uniq(arr)
	} else if s := str(r["monitor_groups"]); s != "" && s != "0" {
		for _, x := range strings.Split(s, ",") {
			if x = strings.TrimSpace(x); x != "" {
				p.MonitorGroupIDs = append(p.MonitorGroupIDs, x)
			}
		}
	}
	return p
}

// Announcement is a status page announcement (GET /announcement/{id}).
type Announcement struct {
	ID          string `json:"id" yaml:"id"`
	Title       string `json:"title" yaml:"title"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	Time        string `json:"time,omitempty" yaml:"time,omitempty"`
	ExpiryTime  string `json:"expiry_time,omitempty" yaml:"expiry_time,omitempty"`
	ShowOnTop   bool   `json:"show_on_top" yaml:"show_on_top"`
}

// AnnouncementColumns is the table column order for Announcement lists.
var AnnouncementColumns = []string{"id", "title", "time", "show_on_top"}

// AnnouncementFrom converts one announcement record.
func AnnouncementFrom(r record) Announcement {
	a := Announcement{
		ID: str(r["id"]), Title: str(r["heading"]), Description: str(r["description"]),
		Time: str(r["time"]), ExpiryTime: str(r["expiry_time"]),
	}
	a.ShowOnTop, _ = r["show_on_top"].(bool)
	return a
}
