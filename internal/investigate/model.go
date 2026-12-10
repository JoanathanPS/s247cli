package investigate

// Section status values.
const (
	StatusOK      = "ok"
	StatusPartial = "partial" // some calls failed; Errors says which
	StatusSkipped = "skipped" // not applicable to this monitor
	StatusFailed  = "failed"
)

// Section names, as accepted by --sections.
const (
	SecDeps        = "deps"
	SecHistory     = "history"
	SecAlerting    = "alerting"
	SecActivity    = "activity"
	SecMaintenance = "maintenance"
	SecAutomation  = "automation"
)

// AllSections lists the sections in report order.
var AllSections = []string{SecDeps, SecHistory, SecAlerting, SecActivity, SecMaintenance, SecAutomation}

// Report is the whole investigation.
type Report struct {
	Target          Target           `json:"target" yaml:"target"`
	Window          Window           `json:"window" yaml:"window"`
	Summary         []string         `json:"summary" yaml:"summary"`
	Conclusion      *Conclusion      `json:"conclusion,omitempty" yaml:"conclusion,omitempty"`
	Sections        Sections         `json:"sections" yaml:"sections"`
	Recommendations []Recommendation `json:"recommendations" yaml:"recommendations"`
	Gaps            []Gap            `json:"gaps" yaml:"gaps"`
	Terms           []string         `json:"terms,omitempty" yaml:"terms,omitempty"`
	Stats           Stats            `json:"stats" yaml:"stats"`
}

// Target is the investigated monitor.
type Target struct {
	ID     string `json:"id" yaml:"id"`
	Name   string `json:"name" yaml:"name"`
	Type   string `json:"type" yaml:"type"`
	Status string `json:"status,omitempty" yaml:"status,omitempty"`
}

// Window is the time range looked at.
type Window struct {
	From       string `json:"from" yaml:"from"`
	To         string `json:"to" yaml:"to"`
	Days       int    `json:"days" yaml:"days"`
	IncidentAt string `json:"incident_at" yaml:"incident_at"`
	// IncidentFrom says how incident_at was chosen: "flag" (--at),
	// "latest_outage" or "now" (no outage in the window).
	IncidentFrom string `json:"incident_from" yaml:"incident_from"`
}

// Stats counts API calls.
type Stats struct {
	Calls  int `json:"calls" yaml:"calls"`
	Errors int `json:"errors" yaml:"errors"`
}

// Sections holds one entry per selected section.
type Sections struct {
	Dependencies *Dependencies `json:"dependencies,omitempty" yaml:"dependencies,omitempty"`
	History      *History      `json:"history,omitempty" yaml:"history,omitempty"`
	Alerting     *Alerting     `json:"alerting,omitempty" yaml:"alerting,omitempty"`
	Activity     *Activity     `json:"activity,omitempty" yaml:"activity,omitempty"`
	Maintenance  *Maintenance  `json:"maintenance,omitempty" yaml:"maintenance,omitempty"`
	Automation   *Automation   `json:"automation,omitempty" yaml:"automation,omitempty"`
}

// Base is shared by every section.
type Base struct {
	Status string   `json:"status" yaml:"status"`
	Errors []string `json:"errors,omitempty" yaml:"errors,omitempty"`
}

func (b *Base) fail(err error) {
	if err == nil {
		return
	}
	b.Errors = append(b.Errors, err.Error())
}

// finish sets Status from the errors seen (unless already skipped/failed).
func (b *Base) finish() {
	if b.Status != "" {
		return
	}
	if len(b.Errors) > 0 {
		b.Status = StatusPartial
		return
	}
	b.Status = StatusOK
}

// Related is a monitor linked to the target.
type Related struct {
	ID     string `json:"id" yaml:"id"`
	Name   string `json:"name,omitempty" yaml:"name,omitempty"`
	Type   string `json:"type,omitempty" yaml:"type,omitempty"`
	Status string `json:"status,omitempty" yaml:"status,omitempty"`
	// Edge: depends_on (target suppresses alerts when this is down),
	// dependent (this suppresses its alerts when the target is down),
	// group_dependency, same_group.
	Edge string `json:"edge" yaml:"edge"`
	Via  string `json:"via,omitempty" yaml:"via,omitempty"` // group name for group edges
	// Why says why this monitor matters for the target.
	Why string `json:"why,omitempty" yaml:"why,omitempty"`
}

// Dependencies is section 1.
type Dependencies struct {
	Base       `yaml:",inline"`
	Upstream   []Related `json:"upstream" yaml:"upstream"`
	Downstream []Related `json:"downstream" yaml:"downstream"`
	// Relevant: upstream, downstream and monitors of the same host or
	// domain (DNS, SSL certificate, domain expiry, other checks of the host),
	// each with why it matters.
	Relevant []Related `json:"relevant" yaml:"relevant"`
	// Peers: every monitor in the target's groups. Output only with --full
	// (see Slim); peers_by_type always has the counts.
	Peers       []Related      `json:"peers,omitempty" yaml:"peers,omitempty"`
	PeersByType map[string]int `json:"peers_by_type" yaml:"peers_by_type"`
	Affected    []Related      `json:"affected" yaml:"affected"`
	Groups      []string       `json:"groups,omitempty" yaml:"groups,omitempty"`
	// StatusLegend explains statuses that are not poll results
	// (suspended, not_polled), for those present.
	StatusLegend map[string]string `json:"status_legend,omitempty" yaml:"status_legend,omitempty"`
}

// Outage is one outage in the history section.
type Outage struct {
	Type     string `json:"type" yaml:"type"`
	Start    string `json:"start" yaml:"start"`
	End      string `json:"end,omitempty" yaml:"end,omitempty"`
	Duration string `json:"duration,omitempty" yaml:"duration,omitempty"`
	Reason   string `json:"reason,omitempty" yaml:"reason,omitempty"`
}

// RelatedHistory is the outage count of a related monitor.
type RelatedHistory struct {
	ID       string `json:"id" yaml:"id"`
	Name     string `json:"name,omitempty" yaml:"name,omitempty"`
	Edge     string `json:"edge" yaml:"edge"`
	Outages  int    `json:"outages" yaml:"outages"`
	Downtime string `json:"downtime,omitempty" yaml:"downtime,omitempty"`
	// Overlap is how many target outages had an outage of this monitor
	// starting within 10 minutes of their start.
	Overlap int    `json:"overlap,omitempty" yaml:"overlap,omitempty"`
	Error   string `json:"error,omitempty" yaml:"error,omitempty"`
}

// Patterns describes the target's outages (maintenance excluded).
type Patterns struct {
	Outages      int            `json:"outages" yaml:"outages"`
	Maintenance  int            `json:"maintenance" yaml:"maintenance"`
	Downtime     string         `json:"downtime,omitempty" yaml:"downtime,omitempty"`
	MTTR         string         `json:"mttr,omitempty" yaml:"mttr,omitempty"`
	Longest      string         `json:"longest,omitempty" yaml:"longest,omitempty"`
	Flaps        int            `json:"flaps" yaml:"flaps"`
	ByWeekday    map[string]int `json:"by_weekday,omitempty" yaml:"by_weekday,omitempty"`
	ByHour       map[string]int `json:"by_hour,omitempty" yaml:"by_hour,omitempty"`
	Recurring    string         `json:"recurring,omitempty" yaml:"recurring,omitempty"`
	TopReasons   []string       `json:"top_reasons,omitempty" yaml:"top_reasons,omitempty"`
	TimezoneNote string         `json:"timezone_note,omitempty" yaml:"timezone_note,omitempty"`
}

// Cause is a probable root cause. Never a certainty.
type Cause struct {
	Cause      string   `json:"cause" yaml:"cause"`
	Confidence string   `json:"confidence" yaml:"confidence"` // likely, possible
	Evidence   []string `json:"evidence" yaml:"evidence"`
	// Inferred is always true: s247cli derives causes from rules over the
	// data, not from a Site24x7 root cause analysis.
	Inferred bool `json:"inferred" yaml:"inferred"`
}

// Conclusion is the one-line answer: the top probable cause with its evidence.
type Conclusion struct {
	Text       string   `json:"text" yaml:"text"`
	Confidence string   `json:"confidence" yaml:"confidence"`
	Inferred   bool     `json:"inferred" yaml:"inferred"`
	Evidence   []string `json:"evidence" yaml:"evidence"`
}

// Locations is how many monitoring locations report the target down now.
type Locations struct {
	Down  int      `json:"down" yaml:"down"`
	Total int      `json:"total" yaml:"total"`
	Names []string `json:"down_names,omitempty" yaml:"down_names,omitempty"`
}

// History is section 2.
type History struct {
	Base      `yaml:",inline"`
	Outages   []Outage         `json:"outages" yaml:"outages"`
	Truncated bool             `json:"truncated,omitempty" yaml:"truncated,omitempty"`
	Patterns  Patterns         `json:"patterns" yaml:"patterns"`
	Related   []RelatedHistory `json:"related" yaml:"related"`
	// RelatedChecked of RelatedTotal related monitors had their outages
	// fetched (--max-related caps it; upstream first).
	RelatedChecked int `json:"related_checked" yaml:"related_checked"`
	RelatedTotal   int `json:"related_total" yaml:"related_total"`
	// Locations comes from the current status. Set only while the incident
	// is ongoing, since it says nothing about a past outage.
	Locations      *Locations `json:"locations,omitempty" yaml:"locations,omitempty"`
	ProbableCauses []Cause    `json:"probable_causes" yaml:"probable_causes"`
}

// Finding is one alerting gap or other rule hit.
type Finding struct {
	Rule     string `json:"rule" yaml:"rule"`
	Severity string `json:"severity" yaml:"severity"` // high, medium, low, info
	Finding  string `json:"finding" yaml:"finding"`
	Evidence string `json:"evidence,omitempty" yaml:"evidence,omitempty"`
	FixHint  string `json:"fix_hint,omitempty" yaml:"fix_hint,omitempty"`
}

// Ref names a configuration object.
type Ref struct {
	ID   string `json:"id" yaml:"id"`
	Name string `json:"name,omitempty" yaml:"name,omitempty"`
}

// UserGroup is a user group with its member count (no names or emails).
type UserGroup struct {
	Ref     `yaml:",inline"`
	Members int `json:"members" yaml:"members"`
}

// Integration is a third-party service, without keys or URLs.
type Integration struct {
	Ref    `yaml:",inline"`
	Type   int  `json:"type" yaml:"type"`
	Mapped bool `json:"mapped" yaml:"mapped"`
}

// Alerting is section 3.
type Alerting struct {
	Base                `yaml:",inline"`
	ThresholdProfile    *Ref          `json:"threshold_profile,omitempty" yaml:"threshold_profile,omitempty"`
	NotificationProfile *Ref          `json:"notification_profile,omitempty" yaml:"notification_profile,omitempty"`
	UserGroups          []UserGroup   `json:"user_groups" yaml:"user_groups"`
	Integrations        []Integration `json:"integrations" yaml:"integrations"`
	Muted               bool          `json:"muted" yaml:"muted"`
	Gaps                []Finding     `json:"gaps" yaml:"gaps"`
	PossibleMissed      []Finding     `json:"possible_missed_alerts" yaml:"possible_missed_alerts"`
}

// Event is a change or action near the incident.
type Event struct {
	Time          string   `json:"time" yaml:"time"`
	Source        string   `json:"source" yaml:"source"` // audit_log, it_automation
	Action        string   `json:"action" yaml:"action"`
	ResourceType  string   `json:"resource_type,omitempty" yaml:"resource_type,omitempty"`
	Resource      string   `json:"resource,omitempty" yaml:"resource,omitempty"`
	ResourceID    string   `json:"resource_id,omitempty" yaml:"resource_id,omitempty"`
	Changed       []string `json:"changed,omitempty" yaml:"changed,omitempty"`
	MinutesBefore int      `json:"minutes_before" yaml:"minutes_before"` // negative: after the incident
	When          string   `json:"when" yaml:"when"`                     // "15 min before", "4 min after"
	// Touches: the event changed the target or one of its related objects.
	Touches bool `json:"touches_target" yaml:"touches_target"`
	// Relevant: touches the target AND happened before the incident, so it
	// could have caused it.
	Relevant bool `json:"relevant" yaml:"relevant"`
}

// Activity is section 4.
type Activity struct {
	Base     `yaml:",inline"`
	From     string  `json:"from" yaml:"from"`
	To       string  `json:"to" yaml:"to"`
	Internal []Event `json:"internal" yaml:"internal"`
	External []Event `json:"external" yaml:"external"`
	// OtherChanges counts audit entries in the window that touch none of
	// the target's related objects.
	OtherChanges int `json:"other_changes" yaml:"other_changes"`
	// ChangesBefore counts relevant audit changes before the incident;
	// -1 when the audit log could not be read.
	ChangesBefore int    `json:"changes_before" yaml:"changes_before"`
	Closest       *Event `json:"closest,omitempty" yaml:"closest,omitempty"`
	Verdict       string `json:"verdict" yaml:"verdict"`
}

// MaintenanceWindow is a maintenance that covers the target.
type MaintenanceWindow struct {
	Ref               `yaml:",inline"`
	Type              string `json:"type" yaml:"type"`
	Status            string `json:"status" yaml:"status"`
	Schedule          string `json:"schedule,omitempty" yaml:"schedule,omitempty"`
	Via               string `json:"via" yaml:"via"` // monitor, group, tag
	PerformMonitoring bool   `json:"perform_monitoring" yaml:"perform_monitoring"`
	EndsOn            string `json:"ends_on,omitempty" yaml:"ends_on,omitempty"`
}

// Maintenance is section 5.
type Maintenance struct {
	Base             `yaml:",inline"`
	Covering         []MaintenanceWindow `json:"covering" yaml:"covering"`
	Total            int                 `json:"total" yaml:"total"`
	OutagesAsMaint   int                 `json:"outages_in_maintenance" yaml:"outages_in_maintenance"`
	MissedAlerts     []Finding           `json:"missed_alerts" yaml:"missed_alerts"`
	Recommendations  []Recommendation    `json:"recommendations" yaml:"recommendations"`
	ScheduleExpanded bool                `json:"schedule_expanded" yaml:"schedule_expanded"`
}

// AutomationRef is one IT automation, without credentials, URLs or scripts.
type AutomationRef struct {
	Ref          `yaml:",inline"`
	Type         string `json:"type" yaml:"type"`
	On           string `json:"on,omitempty" yaml:"on,omitempty"`
	LastExecuted string `json:"last_executed,omitempty" yaml:"last_executed,omitempty"`
	Failures     int    `json:"failures,omitempty" yaml:"failures,omitempty"`
	LastError    string `json:"last_error,omitempty" yaml:"last_error,omitempty"`
}

// AutomationSection is section 6.
type AutomationSection struct {
	Base            `yaml:",inline"`
	Mapped          []AutomationRef  `json:"mapped" yaml:"mapped"`
	Unmapped        []AutomationRef  `json:"unmapped" yaml:"unmapped"`
	UnmappedTotal   int              `json:"unmapped_total" yaml:"unmapped_total"`
	Failing         []AutomationRef  `json:"failing" yaml:"failing"`
	Recommendations []Recommendation `json:"recommendations" yaml:"recommendations"`
}

// Automation is section 6 (alias kept short in Sections).
type Automation = AutomationSection

// Recommendation is a suggested change. v1 never applies it.
type Recommendation struct {
	ID      string `json:"id" yaml:"id"`
	Section string `json:"section" yaml:"section"`
	Action  string `json:"action" yaml:"action"` // create, modify, delete, reuse
	Object  string `json:"object" yaml:"object"` // maintenance, it_automation
	Why     string `json:"why" yaml:"why"`
	How     string `json:"how" yaml:"how"`
	Ref     string `json:"ref,omitempty" yaml:"ref,omitempty"` // existing object ID, for modify/delete/reuse
}

// Gap is something the public API cannot answer.
type Gap struct {
	What        string `json:"what" yaml:"what"`
	Section     string `json:"section" yaml:"section"`
	Reason      string `json:"reason" yaml:"reason"`
	Instead     string `json:"instead" yaml:"instead"`
	ConsolePath string `json:"console_path,omitempty" yaml:"console_path,omitempty"`
}
