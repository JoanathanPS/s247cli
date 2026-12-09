package site24x7

import "strings"

// APMApp is the compact form of an APM Insight application. Instance IDs
// appear only in the detail form ("app"). The RUM link (rum_info, with its
// key) and the report URLs are left out.
type APMApp struct {
	ID            string   `json:"id" yaml:"id"`
	Name          string   `json:"name" yaml:"name"`
	Availability  string   `json:"availability,omitempty" yaml:"availability,omitempty"`
	ResponseMs    *float64 `json:"response_ms,omitempty" yaml:"response_ms,omitempty"`
	Throughput    *float64 `json:"throughput,omitempty" yaml:"throughput,omitempty"`
	Requests      int      `json:"requests" yaml:"requests"`
	Errors        int      `json:"errors" yaml:"errors"`
	Apdex         *float64 `json:"apdex,omitempty" yaml:"apdex,omitempty"`
	InstanceCount int      `json:"instance_count" yaml:"instance_count"`
	HostCount     int      `json:"host_count" yaml:"host_count"`
	InstanceIDs   []string `json:"instance_ids,omitempty" yaml:"instance_ids,omitempty"`
}

// APMAppColumns is the table column order for APMApp lists.
var APMAppColumns = []string{"id", "name", "availability", "response_ms", "throughput", "requests", "errors", "apdex", "instance_count"}

// APMAppFrom converts an application record for a list.
func APMAppFrom(r record) APMApp {
	info, _ := r["application_info"].(map[string]any)
	rt, _ := r["response_time_data"].(map[string]any)
	av, _ := r["availability_health_info"].(map[string]any)
	ap, _ := r["apdex_data"].(map[string]any)
	return APMApp{
		ID: str(info["application_id"]), Name: str(info["application_name"]),
		Availability: strings.ToLower(str(av["availability"])),
		ResponseMs:   optFloat(rt["response_time"]), Throughput: optFloat(rt["throughput"]),
		Requests: toInt(rt["request_count"]), Errors: toInt(rt["error_count"]),
		Apdex:         optFloat(ap["apdex"]),
		InstanceCount: toInt(info["instance_count"]), HostCount: toInt(info["host_count"]),
	}
}

// APMAppDetailFrom converts an application record for "get": with its instance IDs.
func APMAppDetailFrom(r record) APMApp {
	a := APMAppFrom(r)
	info, _ := r["application_info"].(map[string]any)
	a.InstanceIDs = strs(info["instance_ids"])
	return a
}

// APMInstance is the compact form of an APM Insight instance. The host
// name is part of Name ("host:port").
type APMInstance struct {
	ID           string   `json:"id" yaml:"id"`
	Name         string   `json:"name" yaml:"name"`
	AppID        string   `json:"app_id" yaml:"app_id"`
	App          string   `json:"app" yaml:"app"`
	Type         string   `json:"type,omitempty" yaml:"type,omitempty"`
	AgentVersion string   `json:"agent_version,omitempty" yaml:"agent_version,omitempty"`
	Availability string   `json:"availability,omitempty" yaml:"availability,omitempty"`
	ResponseMs   *float64 `json:"response_ms,omitempty" yaml:"response_ms,omitempty"`
	Requests     int      `json:"requests" yaml:"requests"`
	Errors       int      `json:"errors" yaml:"errors"`
	CPUTime      *float64 `json:"cpu_time,omitempty" yaml:"cpu_time,omitempty"`
}

// APMInstanceColumns is the table column order for APMInstance lists.
var APMInstanceColumns = []string{"id", "name", "app", "type", "agent_version", "availability", "response_ms", "requests", "errors"}

// APMInstanceFrom converts one instance record.
func APMInstanceFrom(r record) APMInstance {
	info, _ := r["instance_info"].(map[string]any)
	rt, _ := r["response_time_data"].(map[string]any)
	av, _ := r["availability_health_info"].(map[string]any)
	return APMInstance{
		ID: str(info["instance_id"]), Name: str(info["instance_name"]),
		AppID: str(info["application_id"]), App: str(info["application_name"]),
		Type: strings.ToLower(str(info["ins_type"])), AgentVersion: str(info["agent_version"]),
		Availability: strings.ToLower(str(av["availability"])),
		ResponseMs:   optFloat(rt["response_time"]),
		Requests:     toInt(rt["request_count"]), Errors: toInt(rt["error_count"]),
		CPUTime: optFloat(r["cpu_time"]),
	}
}
