package site24x7

import "encoding/json"

// MSPCustomer is a customer account of an MSP (GET /short/msp/customers).
type MSPCustomer struct {
	Name  string `json:"name" yaml:"name"`
	ZAAID string `json:"zaaid" yaml:"zaaid"`
}

// MSPCustomerColumns is the table column order for MSPCustomer lists.
var MSPCustomerColumns = []string{"name", "zaaid"}

// MSPCustomerFrom converts one customer record.
func MSPCustomerFrom(r record) MSPCustomer {
	return MSPCustomer{Name: str(r["name"]), ZAAID: str(r["zaaid"])}
}

// MSPMonitor is one monitor's status in a customer account.
type MSPMonitor struct {
	Customer   string `json:"customer" yaml:"customer"`
	ZAAID      string `json:"zaaid,omitempty" yaml:"zaaid,omitempty"`
	MonitorID  string `json:"monitor_id" yaml:"monitor_id"`
	Monitor    string `json:"monitor" yaml:"monitor"`
	Type       string `json:"type,omitempty" yaml:"type,omitempty"`
	Status     string `json:"status" yaml:"status"`
	StatusID   int    `json:"-" yaml:"-"`
	LastPolled string `json:"last_polled,omitempty" yaml:"last_polled,omitempty"`
	Reason     string `json:"reason,omitempty" yaml:"reason,omitempty"`
}

// MSPMonitorColumns is the table column order for MSPMonitor lists.
var MSPMonitorColumns = []string{"customer", "monitor", "type", "status", "last_polled", "reason"}

func mspMonitor(customer, zaaid string, m map[string]any) MSPMonitor {
	id := toIntDefault(m["status"], -1)
	return MSPMonitor{
		Customer: customer, ZAAID: zaaid,
		MonitorID: str(m["monitor_id"]), Monitor: str(m["monitor_name"]), Type: str(m["monitor_type"]),
		Status: StatusName(id), StatusID: id, LastPolled: str(m["last_polled_time"]), Reason: str(m["reason"]),
	}
}

// MSPMonitorFrom converts one flat record of GET /msp/monitors/status.
func MSPMonitorFrom(r record) MSPMonitor {
	return mspMonitor(str(r["customer_name"]), str(r["zaaid"]), r)
}

// MSPCustomerMonitors flattens one record of GET /msp/customers/monitors/status,
// a customer with its list of monitors, into one row per monitor.
func MSPCustomerMonitors(r record) []MSPMonitor {
	var out []MSPMonitor
	for _, x := range anyList(r["monitors"]) {
		if m, ok := x.(map[string]any); ok {
			out = append(out, mspMonitor(str(r["customer_name"]), str(r["zaaid"]), m))
		}
	}
	return out
}

// MSPCount is one customer's monitor counts by status.
type MSPCount struct {
	Customer           string `json:"customer" yaml:"customer"`
	ZAAID              string `json:"zaaid" yaml:"zaaid"`
	Total              int    `json:"total" yaml:"total"`
	Up                 int    `json:"up" yaml:"up"`
	Down               int    `json:"down" yaml:"down"`
	Trouble            int    `json:"trouble" yaml:"trouble"`
	Critical           int    `json:"critical" yaml:"critical"`
	Maintenance        int    `json:"maintenance" yaml:"maintenance"`
	Suspended          int    `json:"suspended" yaml:"suspended"`
	Discovery          int    `json:"discovery" yaml:"discovery"`
	ConfigurationError int    `json:"configuration_error" yaml:"configuration_error"`
}

// MSPCountColumns is the table column order for MSPCount lists.
var MSPCountColumns = []string{"customer", "zaaid", "total", "up", "down", "trouble", "critical", "maintenance", "suspended"}

// MSPCountFrom converts one customer record of the count report.
func MSPCountFrom(r record) MSPCount {
	raw, _ := json.Marshal(r)
	c, _ := ParseCounts(raw)
	return MSPCount{
		Customer: str(r["customer_name"]), ZAAID: str(r["zaaid"]),
		Total: c.Total, Up: c.Up, Down: c.Down, Trouble: c.Trouble, Critical: c.Critical,
		Maintenance: c.Maintenance, Suspended: c.Suspended, Discovery: c.Discovery, ConfigurationError: c.ConfigurationError,
	}
}
