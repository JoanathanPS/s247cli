package cli

import (
	"github.com/JoanathanPS/s247cli/internal/investigate"
	"github.com/JoanathanPS/s247cli/internal/site24x7"
	"github.com/JoanathanPS/s247cli/ontology"
)

// anyOf marks a command whose data has more than one shape (for example
// "status" with or without an argument). Each value is a sample of one shape.
type anyOf []any

// Wrapper shapes that the commands build as maps; the fields inside come from
// the typed compact models.
type (
	statusOverview struct {
		Counts   site24x7.Counts          `json:"counts"`
		Monitors []site24x7.MonitorStatus `json:"monitors"`
	}
	statusByType struct {
		Type     string                   `json:"type"`
		Counts   site24x7.Counts          `json:"counts"`
		Monitors []site24x7.MonitorStatus `json:"monitors"`
	}
	doctorData struct {
		OK      bool          `json:"ok"`
		Profile string        `json:"profile"`
		DC      string        `json:"dc"`
		Checks  []doctorCheck `json:"checks"`
	}
	versionData struct {
		Version         string `json:"version"`
		Commit          string `json:"commit"`
		Date            string `json:"date"`
		Latest          string `json:"latest,omitempty"`
		UpdateAvailable *bool  `json:"update_available,omitempty"`
		ReleaseURL      string `json:"release_url,omitempty"`
		Note            string `json:"note,omitempty"`
		CheckError      string `json:"check_error,omitempty"`
	}
	profileRow struct {
		Name     string `json:"name"`
		Current  bool   `json:"current"`
		LoggedIn bool   `json:"logged_in"`
		DC       string `json:"dc,omitempty"`
		Flow     string `json:"flow,omitempty"`
	}
	logoutData struct {
		LoggedOut   bool   `json:"logged_out"`
		WasLoggedIn bool   `json:"was_logged_in"`
		Revoked     bool   `json:"revoked"`
		RevokeError string `json:"revoke_error,omitempty"`
	}
)

// pathResponseTypes holds a sample of the output type of each command that is
// not built from the list and get kits. The schema is derived from the type by
// reflection.
var pathResponseTypes = map[string]any{
	"anomalies list":       site24x7.AnomalySummary{},
	"anomalies group":      []site24x7.Anomaly{},
	"anomalies monitor":    []site24x7.Anomaly{},
	"apply":                planView{},
	"auth login":           statusOut{},
	"auth refresh":         statusOut{},
	"auth status":          statusOut{},
	"auth logout":          logoutData{},
	"automations create":   planView{},
	"automations update":   planView{},
	"dashboards get":       site24x7.Dashboard{},
	"dashboards list":      []site24x7.Dashboard{},
	"doctor":               doctorData{},
	"explain":              anyOf{ontology.Card{}, []ontology.Entry{}},
	"investigate":          investigate.Report{},
	"logs monitor":         anyOf{[]site24x7.PollGroup{}, []site24x7.PollLog{}},
	"logs search":          site24x7.LogSearch{},
	"maintenance create":   planView{},
	"maintenance delete":   planView{},
	"maintenance update":   planView{},
	"monitors get":         site24x7.Monitor{},
	"monitors groups get":  site24x7.Group{},
	"monitors groups list": []site24x7.Group{},
	"monitors groups view": site24x7.GroupView{},
	"monitors list":        []site24x7.Monitor{},
	"msp status":           []site24x7.MSPMonitor{},
	"profiles list":        []profileRow{},
	"reports alarms":       site24x7.OutageReport{},
	"reports availability": site24x7.AvailabilityReport{},
	"reports outages":      site24x7.OutageReport{},
	"reports performance":  site24x7.PerformanceReport{},
	"status":               anyOf{statusOverview{}, site24x7.MonitorStatus{}, site24x7.GroupStatus{}, statusByType{}},
	"version":              versionData{},
}

// textResponses describes commands whose stdout is not a {"data"} document, or
// whose data is not fixed by a Go type.
var textResponses = map[string]map[string]any{
	"api":    {"description": "the API response data, unchanged"},
	"mcp":    {"type": "string", "description": "JSON-RPC 2.0 messages on stdout (MCP over stdio); not a {\"data\"} document"},
	"watch":  {"type": "string", "description": "a refreshing table on a terminal; refuses in agent mode and when piped"},
	"schema": {"type": "object", "description": "this document", "required": []string{"name", "version", "schema_version", "commands"}},
}
