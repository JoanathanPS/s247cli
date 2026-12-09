package site24x7

// RUMApp is the compact form of a Real User Monitoring application. The
// application key, license key and rum_config are never included. The API
// sends most numbers as strings; they are converted here.
type RUMApp struct {
	ID               string   `json:"id" yaml:"id"`
	Name             string   `json:"name" yaml:"name"`
	Type             string   `json:"type,omitempty" yaml:"type,omitempty"`
	ApdexThresholdMs int      `json:"apdex_threshold_ms,omitempty" yaml:"apdex_threshold_ms,omitempty"`
	Users            int      `json:"users" yaml:"users"`
	Sessions         int      `json:"sessions,omitempty" yaml:"sessions,omitempty"`
	PageViews        int      `json:"page_views,omitempty" yaml:"page_views,omitempty"`
	Errors           int      `json:"errors" yaml:"errors"`
	ResponseMs       *float64 `json:"response_ms,omitempty" yaml:"response_ms,omitempty"`
	MinResponseMs    *float64 `json:"min_response_ms,omitempty" yaml:"min_response_ms,omitempty"`
	MaxResponseMs    *float64 `json:"max_response_ms,omitempty" yaml:"max_response_ms,omitempty"`
	Satisfied        int      `json:"satisfied" yaml:"satisfied"`
	Tolerated        int      `json:"tolerated" yaml:"tolerated"`
	Frustrated       int      `json:"frustrated" yaml:"frustrated"`
}

// RUMAppColumns is the table column order for RUMApp lists.
var RUMAppColumns = []string{"id", "name", "type", "apdex_threshold_ms", "users", "sessions", "errors", "response_ms", "satisfied", "tolerated", "frustrated"}

// RUMAppFrom converts one application record.
func RUMAppFrom(r record) RUMApp {
	info, _ := r["app_info"].(map[string]any)
	d, _ := r["app_data"].(map[string]any)
	a := RUMApp{
		ID: str(info["application_id"]), Name: str(info["application_name"]), Type: str(info["type"]),
		ApdexThresholdMs: toInt(info["apdex_threshold"]),
		Users:            toInt(r["uniq_users"]), Sessions: toInt(r["sessions_count"]),
		Errors: toInt(d["error_count"]), ResponseMs: optFloat(d["total_response_time"]),
		MinResponseMs: optFloat(d["min_rt"]), MaxResponseMs: optFloat(d["max_rt"]),
		Satisfied: toInt(d["satisfied_users"]), Tolerated: toInt(d["tolerated_users"]), Frustrated: toInt(d["frustrated_users"]),
	}
	return a
}

// RUMAppDetailFrom converts an application record for "get".
func RUMAppDetailFrom(r record) RUMApp {
	a := RUMAppFrom(r)
	a.PageViews = toInt(r["page_views"])
	return a
}
