package site24x7

import (
	"sort"
	"strings"
)

// AuditEntry is the compact form of an audit log entry. Who made the change
// (modified_by) and the parameter values are left out: values can hold
// names and addresses. --full has them.
type AuditEntry struct {
	Time         string   `json:"time" yaml:"time"`
	ResourceType string   `json:"resource_type" yaml:"resource_type"`
	ResourceID   string   `json:"resource_id,omitempty" yaml:"resource_id,omitempty"`
	Resource     string   `json:"resource,omitempty" yaml:"resource,omitempty"`
	Action       string   `json:"action" yaml:"action"`
	ChangedKeys  []string `json:"changed_keys,omitempty" yaml:"changed_keys,omitempty"`
}

// AuditColumns is the table column order for AuditEntry lists.
var AuditColumns = []string{"time", "resource_type", "resource", "action", "changed_keys"}

// AuditFrom converts one /audit_logs record.
func AuditFrom(r record) AuditEntry {
	return AuditEntry{
		Time:         str(r["time"]),
		ResourceType: normSpaces(str(r["resource_type"])),
		ResourceID:   str(r["resource_id"]),
		Resource:     str(r["resource_name"]),
		Action:       strings.TrimSpace(str(r["remarks"])),
		ChangedKeys:  ChangedKeys(str(r["params"]), str(r["previous_params"])),
	}
}

// normSpaces trims s and removes the space the API puts before commas
// ("Monitors , Url").
func normSpaces(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(s, " ,", ","))
}

// ChangedKeys compares audit log "k=v, k=v" strings and returns the keys
// whose value changed. Values are not returned: they may hold names.
func ChangedKeys(params, prev string) []string {
	if prev == "" || prev == "none" {
		return nil
	}
	p, q := kvPairs(params), kvPairs(prev)
	var out []string
	for k, v := range p {
		if q[k] != v {
			out = append(out, k)
		}
	}
	for k := range q {
		if _, ok := p[k]; !ok {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func kvPairs(s string) map[string]string {
	m := map[string]string{}
	for _, part := range strings.Split(s, ",") {
		k, v, ok := strings.Cut(part, "=")
		if ok {
			m[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return m
}
