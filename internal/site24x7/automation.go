package site24x7

import "strconv"

// actionTypeNames are the IT automation action_type codes, from the "action_type"
// row of each section in the API reference's IT Automation Parameters.
var actionTypeNames = map[int]string{
	1: "invoke_url", 2: "server_script", 3: "server_command", 4: "windows_service", 5: "server_reboot",
	6: "hyper_v", 7: "iis", 8: "mark_as_maintenance", 9: "ec2_action", 10: "rds_action", 11: "lambda",
	12: "sns_publish", 13: "elasticache_memcached_node_reboot", 14: "elasticache_memcached_cluster_reboot",
	15: "elasticache_redis_node_reboot", 16: "sqs_send_message", 17: "kinesis_analytics", 19: "elastic_beanstalk",
	20: "api_gateway_url", 21: "redshift_reboot", 22: "ses_send_email", 23: "kinesis_put_record",
	24: "step_function", 25: "emr_add_step", 26: "workspace_action", 27: "neptune_reboot",
	28: "lightsail_instance", 29: "amazon_mq_reboot", 30: "lightsail_database", 32: "dms_task",
	33: "fsx_action", 34: "lambda_edge", 35: "sftp_server", 39: "ddb_cluster", 40: "ddb_instance_reboot",
	41: "appstream", 42: "invoke_api_url", 46: "batch_job", 48: "rotate_secret",
}

// ActionTypeName names an automation action_type; unknown codes are returned as numbers.
func ActionTypeName(code int) string {
	if n, ok := actionTypeNames[code]; ok {
		return n
	}
	return strconv.Itoa(code)
}

// ActionTypeCodes returns every known code, for tests.
func ActionTypeCodes() []int {
	out := make([]int, 0, len(actionTypeNames))
	for c := range actionTypeNames {
		out = append(out, c)
	}
	return out
}

// Automation is the compact form of an IT automation. Credentials and the
// action URL are never included.
type Automation struct {
	ID         string   `json:"id" yaml:"id"`
	Name       string   `json:"name" yaml:"name"`
	Type       string   `json:"type,omitempty" yaml:"type,omitempty"`
	TimeoutSec int      `json:"timeout_sec,omitempty" yaml:"timeout_sec,omitempty"`
	MonitorIDs []string `json:"monitor_ids,omitempty" yaml:"monitor_ids,omitempty"`
}

// AutomationColumns is the table column order for Automation lists.
var AutomationColumns = []string{"id", "name", "type", "timeout_sec", "monitor_ids"}

// AutomationFrom converts one automation record.
func AutomationFrom(r record) Automation {
	a := Automation{
		ID: str(r["action_id"]), Name: str(r["action_name"]),
		TimeoutSec: toInt(r["action_timeout"]), MonitorIDs: strs(r["monitors"]),
	}
	if _, ok := r["action_type"]; ok {
		a.Type = ActionTypeName(toInt(r["action_type"]))
	}
	return a
}

// AutomationRun is one execution of an automation (GET /it_automation/log_report).
type AutomationRun struct {
	Time     string `json:"time" yaml:"time"`
	ActionID string `json:"action_id" yaml:"action_id"`
	Action   string `json:"action" yaml:"action"`
	Type     string `json:"type,omitempty" yaml:"type,omitempty"`
	Monitor  string `json:"monitor,omitempty" yaml:"monitor,omitempty"`
	Status   string `json:"status" yaml:"status"`
	Reason   string `json:"reason,omitempty" yaml:"reason,omitempty"`     // why it ran (incident_reason)
	Response string `json:"response,omitempty" yaml:"response,omitempty"` // what came back (action_reason)
}

// AutomationRunColumns is the table column order for AutomationRun lists.
var AutomationRunColumns = []string{"time", "action", "monitor", "status", "reason", "response"}

// AutomationRunFrom converts one log record. action_status 1 is success, 0 failed.
func AutomationRunFrom(r record) AutomationRun {
	st := "failed"
	if toIntDefault(r["action_status"], 0) == 1 {
		st = "success"
	}
	run := AutomationRun{
		Time: str(r["executed_time"]), ActionID: str(r["action_id"]), Action: str(r["action_name"]),
		Monitor: str(r["monitor_name"]), Status: st, Reason: str(r["incident_reason"]), Response: str(r["action_reason"]),
	}
	if _, ok := r["action_type"]; ok {
		run.Type = ActionTypeName(toInt(r["action_type"]))
	}
	return run
}
