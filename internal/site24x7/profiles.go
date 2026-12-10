package site24x7

import (
	"sort"
	"strconv"
)

// ThresholdOperatorSymbol is the symbol for a comparison_operator code
// (API reference, Constants > Threshold Condition Constants).
func ThresholdOperatorSymbol(code int) string {
	switch code {
	case 1:
		return ">"
	case 2:
		return "<"
	case 3:
		return ">="
	case 4:
		return "<="
	case 5:
		return "="
	case 6:
		return "!="
	}
	return strconv.Itoa(code)
}

// ThresholdSeverityName names a threshold severity: 0 down, 2 trouble,
// 3 critical (Constants > Threshold Severity Constants).
func ThresholdSeverityName(code int) string {
	switch code {
	case 0:
		return "down"
	case 2:
		return "trouble"
	case 3:
		return "critical"
	}
	return strconv.Itoa(code)
}

// thresholdStrategyNames are the Threshold Strategy Constants.
var thresholdStrategyNames = map[int]string{
	1: "poll_count", 2: "poll_avg", 3: "time_range", 4: "avg_time", 5: "poll_sum", 6: "time_sum",
	7: "min_poll", 8: "min_time", 9: "max_poll", 10: "max_time", 11: "p95_poll", 12: "p95_time",
}

// ThresholdStrategyName names a threshold strategy code.
func ThresholdStrategyName(code int) string {
	if n, ok := thresholdStrategyNames[code]; ok {
		return n
	}
	return strconv.Itoa(code)
}

// ThresholdProfileTypeName names profile_type: 1 static, 2 Zia based,
// 3 time based.
func ThresholdProfileTypeName(code int) string {
	switch code {
	case 1:
		return "static"
	case 2:
		return "zia_based"
	case 3:
		return "time_based"
	}
	return ""
}

// AlertMediumName names a notification_medium: 1 email, 2 sms, 3 voice call,
// 4 IM, 5 Twitter (Constants > Alerting Constants).
func AlertMediumName(code int) string {
	switch code {
	case 1:
		return "email"
	case 2:
		return "sms"
	case 3:
		return "voice_call"
	case 4:
		return "im"
	case 5:
		return "twitter"
	}
	return strconv.Itoa(code)
}

// textOperatorNames are the Text Threshold Condition Constants, used when a
// rule has text_attribute set (the value is compared as text).
var textOperatorNames = map[int]string{
	1: "equals", 2: "not_equals", 3: "contains", 4: "not_contains",
	5: "on_change", 6: "matches", 7: "starts_with", 8: "ends_with",
}

// ThresholdRule is one limit of a threshold profile: when Attribute's value
// is Operator Value for Polls polls (Strategy), the monitor goes Severity.
// Operator is empty for state limits ({severity, value}, for example "notify
// when the site is down: true"), which carry no comparison_operator.
// TextAttribute is true when the value is compared as text, so Operator is one
// of the text conditions (equals, contains ...).
type ThresholdRule struct {
	Attribute     string `json:"attribute" yaml:"attribute"`
	Scope         string `json:"scope,omitempty" yaml:"scope,omitempty"` // primary or secondary check
	Severity      string `json:"severity" yaml:"severity"`
	Operator      string `json:"operator,omitempty" yaml:"operator,omitempty"`
	Value         any    `json:"value" yaml:"value"`
	Strategy      string `json:"strategy,omitempty" yaml:"strategy,omitempty"`
	Polls         int    `json:"polls,omitempty" yaml:"polls,omitempty"`
	TextAttribute bool   `json:"text_attribute,omitempty" yaml:"text_attribute,omitempty"`
}

// ThresholdProfile is the compact form of a threshold profile.
type ThresholdProfile struct {
	ID             string          `json:"id" yaml:"id"`
	Name           string          `json:"name" yaml:"name"`
	Type           string          `json:"type,omitempty" yaml:"type,omitempty"`
	ProfileType    string          `json:"profile_type,omitempty" yaml:"profile_type,omitempty"`
	AttributeCount int             `json:"attribute_count" yaml:"attribute_count"`
	Thresholds     []ThresholdRule `json:"thresholds,omitempty" yaml:"thresholds,omitempty"`
}

// ThresholdProfileColumns is the table column order for threshold profile lists.
var ThresholdProfileColumns = []string{"id", "name", "type", "profile_type", "attribute_count"}

var inlineSeverityKeys = []string{"down", "trouble", "critical"}

// isRule reports whether m is one threshold rule or a state limit. A rule has
// a comparison_operator, or a severity with a value (state limits), or the
// older form with the limit under a "trouble", "critical" or "down" key next
// to polls_check or strategy. Objects like {"notify": "true"} are settings,
// not rules.
func isRule(m map[string]any) bool {
	if _, ok := m["comparison_operator"]; ok {
		return true
	}
	if _, ok := m["severity"]; ok {
		_, hasValue := m["value"]
		return hasValue
	}
	for _, sev := range inlineSeverityKeys {
		if _, ok := m[sev]; ok {
			_, polls := m["polls_check"]
			_, hasStrategy := m["strategy"]
			return polls || hasStrategy
		}
	}
	return false
}

// rulesFrom turns one rule object into rules. Besides the documented form
// (severity and value), older profiles carry the limit inline under a
// "trouble", "critical" or "down" key (the API reference: "trouble ... Supported
// until version 2.0"); each becomes a rule of that severity.
func rulesFrom(attr, scope string, m map[string]any) []ThresholdRule {
	if _, ok := m["severity"]; !ok {
		var out []ThresholdRule
		for _, sev := range inlineSeverityKeys {
			if v, ok := m[sev]; ok {
				r := ruleFrom(attr, scope, m)
				r.Severity, r.Value = sev, v
				out = append(out, r)
			}
		}
		if out != nil {
			return out
		}
	}
	return []ThresholdRule{ruleFrom(attr, scope, m)}
}

func ruleFrom(attr, scope string, m map[string]any) ThresholdRule {
	r := ThresholdRule{Attribute: attr, Scope: scope, Value: m["value"], Polls: toInt(m["polls_check"])}
	if _, ok := m["severity"]; ok {
		r.Severity = ThresholdSeverityName(toIntDefault(m["severity"], -1))
	}
	if _, ok := m["strategy"]; ok {
		r.Strategy = ThresholdStrategyName(toInt(m["strategy"]))
	}
	if t, ok := m["text_attribute"].(bool); ok && t {
		r.TextAttribute = true
	}
	if _, ok := m["comparison_operator"]; ok {
		code := toInt(m["comparison_operator"])
		if n, ok := textOperatorNames[code]; ok && r.TextAttribute {
			r.Operator = n
		} else {
			r.Operator = ThresholdOperatorSymbol(code)
		}
	}
	return r
}

// ThresholdRules flattens a profile record into rules. A threshold attribute
// is a top-level key whose value is one of:
//   - a rule object: {comparison_operator, severity, value, strategy, polls_check}
//     or the older {comparison_operator, trouble|critical|down, ...};
//   - a state limit without an operator: {severity, value} or
//     {polls_check, severity, strategy, value}, where value is a bool or number;
//   - a list of rule objects, directly as the attribute value;
//   - an object with "primary" and/or "secondary" lists of rules.
//
// Other keys (names, ids, {"notify": ...} settings) are not rules.
func ThresholdRules(r record) []ThresholdRule {
	keys := make([]string, 0, len(r))
	for k := range r {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []ThresholdRule
	for _, k := range keys {
		switch v := r[k].(type) {
		case map[string]any:
			if isRule(v) {
				out = append(out, rulesFrom(k, "", v)...)
				continue
			}
			for _, scope := range []string{"primary", "secondary"} {
				for _, x := range anyList(v[scope]) {
					if m, ok := x.(map[string]any); ok && isRule(m) {
						out = append(out, rulesFrom(k, scope, m)...)
					}
				}
			}
		case []any:
			for _, x := range v {
				if m, ok := x.(map[string]any); ok && isRule(m) {
					out = append(out, rulesFrom(k, "", m)...)
				}
			}
		}
	}
	return out
}

func anyList(v any) []any {
	l, _ := v.([]any)
	return l
}

// attributeCount counts the distinct attributes that have a rule.
func attributeCount(rules []ThresholdRule) int {
	seen := map[string]bool{}
	for _, r := range rules {
		seen[r.Attribute] = true
	}
	return len(seen)
}

// ThresholdProfileFrom converts a profile record for a list (no rules).
func ThresholdProfileFrom(r record) ThresholdProfile {
	p := thresholdProfileBase(r)
	p.AttributeCount = attributeCount(ThresholdRules(r))
	return p
}

// ThresholdProfileDetailFrom converts a profile record for "get": with rules.
func ThresholdProfileDetailFrom(r record) ThresholdProfile {
	p := thresholdProfileBase(r)
	p.Thresholds = ThresholdRules(r)
	p.AttributeCount = attributeCount(p.Thresholds)
	return p
}

func thresholdProfileBase(r record) ThresholdProfile {
	return ThresholdProfile{
		ID: str(r["profile_id"]), Name: str(r["profile_name"]), Type: str(r["type"]),
		ProfileType: ThresholdProfileTypeName(toInt(r["profile_type"])),
	}
}

// NotificationProfile is the compact form of a notification profile.
type NotificationProfile struct {
	ID                 string   `json:"id" yaml:"id"`
	Name               string   `json:"name" yaml:"name"`
	RCANeeded          bool     `json:"rca_needed" yaml:"rca_needed"`
	SuppressAutomation bool     `json:"suppress_automation" yaml:"suppress_automation"`
	NotifyAfterActions bool     `json:"notify_after_actions" yaml:"notify_after_actions"`
	TemplateID         string   `json:"template_id,omitempty" yaml:"template_id,omitempty"`
	AlertMediums       []string `json:"alert_mediums" yaml:"alert_mediums"`
}

// NotificationProfileColumns is the table column order for notification profile lists.
var NotificationProfileColumns = []string{"id", "name", "rca_needed", "suppress_automation", "alert_mediums"}

// NotificationProfileFrom converts a notification profile record. The alert
// mediums are the union over all alert_configuration entries.
func NotificationProfileFrom(r record) NotificationProfile {
	set := map[int]bool{}
	for _, c := range anyList(r["alert_configuration"]) {
		m, _ := c.(map[string]any)
		for _, x := range anyList(m["notification_medium"]) {
			if f, ok := x.(float64); ok {
				set[int(f)] = true
			}
		}
	}
	codes := make([]int, 0, len(set))
	for c := range set {
		codes = append(codes, c)
	}
	sort.Ints(codes)
	mediums := make([]string, 0, len(codes))
	for _, c := range codes {
		mediums = append(mediums, AlertMediumName(c))
	}
	b := func(k string) bool { v, _ := r[k].(bool); return v }
	return NotificationProfile{
		ID: str(r["profile_id"]), Name: str(r["profile_name"]),
		RCANeeded: b("rca_needed"), SuppressAutomation: b("suppress_automation"), NotifyAfterActions: b("notify_after_executing_actions"),
		TemplateID: str(r["template_id"]), AlertMediums: mediums,
	}
}

// LocationProfile is the compact form of a location profile. Locations are
// names when the name lookup worked, IDs otherwise.
type LocationProfile struct {
	ID                      string   `json:"id" yaml:"id"`
	Name                    string   `json:"name" yaml:"name"`
	PrimaryLocation         string   `json:"primary_location" yaml:"primary_location"`
	SecondaryLocations      []string `json:"secondary_locations,omitempty" yaml:"secondary_locations,omitempty"`
	RestrictAltLoc          bool     `json:"restrict_alt_loc" yaml:"restrict_alt_loc"`
	SecondaryCheckFrequency string   `json:"secondary_check_frequency,omitempty" yaml:"secondary_check_frequency,omitempty"`
}

// LocationProfileColumns is the table column order for location profile lists.
var LocationProfileColumns = []string{"id", "name", "primary_location", "secondary_locations"}

// LocationProfileFrom converts a location profile record; names maps
// location IDs to display names (may be nil).
func LocationProfileFrom(r record, names map[string]string) LocationProfile {
	name := func(id string) string {
		if n := names[id]; n != "" {
			return n
		}
		return id
	}
	p := LocationProfile{
		ID: str(r["profile_id"]), Name: str(r["profile_name"]), PrimaryLocation: name(str(r["primary_location"])),
		SecondaryCheckFrequency: str(r["secondary_check_frequency"]),
	}
	p.RestrictAltLoc, _ = r["restrict_alt_loc"].(bool)
	for _, id := range strs(r["secondary_locations"]) {
		p.SecondaryLocations = append(p.SecondaryLocations, name(id))
	}
	return p
}
