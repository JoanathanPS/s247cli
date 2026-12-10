package investigate

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/JoanathanPS/s247cli/internal/site24x7"
	"github.com/JoanathanPS/s247cli/internal/timeutil"
)

// Options configure a run.
type Options struct {
	Target      string        // numeric monitor ID or exact display name
	Now         time.Time     // end of the window
	Days        int           // window length, 1 to 90
	At          time.Time     // incident time; zero = latest outage in the window
	Lookback    time.Duration // activity window before the incident
	MaxRelated  int           // related monitors whose outages are fetched
	Sections    []string      // nil = all
	Concurrency int           // calls in flight, default 3
	ListLimit   int           // max items per list in a section, default 20
}

// Limits for Options.
const (
	MaxDays           = 90
	DefaultDays       = 30
	DefaultMaxRelated = 20
	DefaultLookback   = 24 * time.Hour
	DefaultListLimit  = 20
)

var idRe = regexp.MustCompile(`^[0-9]{1,30}$`)

// IsID reports whether s is a numeric Site24x7 ID.
func IsID(s string) bool { return idRe.MatchString(s) }

// state is shared by the sections of one run.
type state struct {
	opt    Options
	f      *fetcher
	target rec       // raw Retrieve Monitor record
	tgt    Target    // compact target
	from   time.Time // window start
	at     time.Time // incident time

	once     sync.Once
	monitors []rec
	monErr   error

	gOnce  sync.Once
	groups []rec
	gErr   error

	sOnce  sync.Once
	status map[string]site24x7.MonitorStatus
	sErr   error

	oMu     sync.Mutex
	outages map[string]outageResult

	host string // host the target checks (set by dependencies)
	inc  *span  // the incident outage (set by history)
}

type outageResult struct {
	list []site24x7.Outage
	err  error
}

// Run builds the report. The returned error is only for the target lookup;
// section failures are recorded in the sections.
func Run(ctx context.Context, g Getter, opt Options) (*Report, error) {
	if opt.Days <= 0 {
		opt.Days = DefaultDays
	}
	if opt.Days > MaxDays {
		opt.Days = MaxDays
	}
	if opt.MaxRelated <= 0 {
		opt.MaxRelated = DefaultMaxRelated
	}
	if opt.Lookback <= 0 {
		opt.Lookback = DefaultLookback
	}
	if opt.ListLimit <= 0 {
		opt.ListLimit = DefaultListLimit
	}
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	want := map[string]bool{}
	for _, s := range opt.Sections {
		want[s] = true
	}
	if len(want) == 0 {
		for _, s := range AllSections {
			want[s] = true
		}
	}

	st := &state{opt: opt, f: newFetcher(g, opt.Concurrency), outages: map[string]outageResult{}}
	st.from = opt.Now.Add(-time.Duration(opt.Days) * 24 * time.Hour)

	path := "/monitors/" + opt.Target
	if !IsID(opt.Target) {
		path = "/monitors/name/" + url.PathEscape(opt.Target)
	}
	if err := st.f.get(ctx, path, nil, v21, &st.target); err != nil {
		return nil, err
	}
	m := site24x7.MonitorFrom(st.target)
	st.tgt = Target{ID: m.ID, Name: m.Name, Type: m.Type}
	if sm, err := st.statusMap(ctx); err == nil {
		st.tgt.Status = sm[m.ID].Status
	}

	// Incident time.
	rep := &Report{Target: st.tgt, Recommendations: []Recommendation{}, Gaps: []Gap{}, Summary: []string{}}
	rep.Window = Window{From: timeutil.FormatDate(st.from), To: timeutil.FormatDate(opt.Now), Days: opt.Days}
	switch {
	case !opt.At.IsZero():
		st.at, rep.Window.IncidentFrom = opt.At, "flag"
	default:
		st.at, rep.Window.IncidentFrom = opt.Now, "now"
		if outs, err := st.outagesOf(ctx, m.ID); err == nil {
			for _, o := range outs {
				if o.Type == "maintenance" {
					continue
				}
				if t, ok := parseTime(o.Start); ok {
					st.at, rep.Window.IncidentFrom = t, "latest_outage"
					break // newest first
				}
			}
		}
	}
	rep.Window.IncidentAt = timeutil.FormatDate(st.at)

	// Section 1 first: the others use its graph.
	deps := st.dependencies(ctx)
	if want[SecDeps] {
		rep.Sections.Dependencies = deps
	}
	var wg sync.WaitGroup
	run := func(name string, fn func()) {
		if !want[name] {
			return
		}
		wg.Add(1)
		go func() { defer wg.Done(); fn() }()
	}
	run(SecHistory, func() { rep.Sections.History = st.history(ctx, deps) })
	run(SecAlerting, func() { rep.Sections.Alerting = st.alerting(ctx) })
	run(SecActivity, func() { rep.Sections.Activity = st.activity(ctx, deps) })
	run(SecMaintenance, func() { rep.Sections.Maintenance = st.maintenance(ctx) })
	run(SecAutomation, func() { rep.Sections.Automation = st.automation(ctx) })
	wg.Wait()

	st.combine(ctx, rep, deps)
	rep.Stats = Stats{Calls: int(st.f.calls.Load()), Errors: int(st.f.fails.Load())}
	return rep, nil
}

// monitorList is GET /monitors (raw records), once per run.
func (s *state) monitorList(ctx context.Context) ([]rec, error) {
	s.once.Do(func() { s.monErr = s.f.get(ctx, "/monitors", nil, v20, &s.monitors) })
	return s.monitors, s.monErr
}

// groupList is GET /monitor_groups (raw records), once per run.
func (s *state) groupList(ctx context.Context) ([]rec, error) {
	s.gOnce.Do(func() { s.gErr = s.f.get(ctx, "/monitor_groups", nil, v21, &s.groups) })
	return s.groups, s.gErr
}

// statusMap is GET /current_status keyed by monitor ID, once per run.
func (s *state) statusMap(ctx context.Context) (map[string]site24x7.MonitorStatus, error) {
	s.sOnce.Do(func() {
		raw, err := s.f.raw(ctx, "/current_status", nil, v20)
		if err != nil {
			s.sErr = err
			return
		}
		cs, err := site24x7.ParseCurrentStatus(raw)
		if err != nil {
			s.sErr = err
			return
		}
		s.status = map[string]site24x7.MonitorStatus{}
		for _, m := range cs.Monitors {
			s.status[m.ID] = m
		}
	})
	return s.status, s.sErr
}

// windowQuery is the custom report period for the run's window.
func (s *state) windowQuery() url.Values {
	q := url.Values{}
	q.Set("period", fmt.Sprint(timeutil.CustomPeriodID))
	q.Set("start_date", timeutil.FormatDate(s.from))
	q.Set("end_date", timeutil.FormatDate(s.opt.Now))
	return q
}

// outagesOf returns one monitor's outages in the window, newest first.
func (s *state) outagesOf(ctx context.Context, id string) ([]site24x7.Outage, error) {
	s.oMu.Lock()
	r, ok := s.outages[id]
	s.oMu.Unlock()
	if ok {
		return r.list, r.err
	}
	raw, err := s.f.raw(ctx, "/reports/outage/"+id, s.windowQuery(), v20)
	if err == nil {
		var rep site24x7.OutageReport
		rep, err = site24x7.ParseOutages(raw)
		r.list = rep.Outages
	}
	r.err = err
	s.oMu.Lock()
	s.outages[id] = r
	s.oMu.Unlock()
	return r.list, r.err
}

// monitorByID indexes the monitor list.
func (s *state) monitorByID(ctx context.Context) map[string]rec {
	ms, _ := s.monitorList(ctx)
	out := make(map[string]rec, len(ms))
	for _, m := range ms {
		out[str(m["monitor_id"])] = m
	}
	return out
}

// combine adds the cross-section summary, causes, gaps and recommendations.
func (s *state) combine(ctx context.Context, rep *Report, deps *Dependencies) {
	sec := rep.Sections
	if h := sec.History; h != nil {
		if a := sec.Activity; a != nil && a.Closest != nil && a.Closest.Relevant {
			c := a.Closest
			h.ProbableCauses = append(h.ProbableCauses, Cause{
				Cause:      "a configuration change shortly before the incident",
				Confidence: "possible",
				Evidence:   []string{fmt.Sprintf("%s %s on %s %s, %s", c.Source, c.Action, c.ResourceType, c.Resource, c.When)},
			})
		}
		if al := sec.Alerting; al != nil {
			for _, g := range al.Gaps {
				if g.Rule == "dependency_suppression" {
					h.ProbableCauses = append(h.ProbableCauses, Cause{Cause: "alerts for this monitor were suppressed because a monitor it depends on was down", Confidence: "possible", Evidence: []string{g.Evidence}})
				}
			}
		}
		sortCauses(h.ProbableCauses)
	}
	s.conclude(ctx, rep, deps)

	// Summary lines; the conclusion comes first.
	t := rep.Target
	if c := rep.Conclusion; c != nil {
		rep.Summary = append(rep.Summary, fmt.Sprintf("Probable cause (inferred, %s): %s.", c.Confidence, c.Text))
	}
	rep.Summary = append(rep.Summary, fmt.Sprintf("%s (%s) is %s.", t.Name, t.Type, orDash(t.Status)))
	if h := sec.History; h != nil {
		p := h.Patterns
		line := fmt.Sprintf("%s in %s", plural(p.Outages, "outage"), plural(rep.Window.Days, "day"))
		if p.Downtime != "" {
			line += ", " + p.Downtime + " down, MTTR " + orDash(p.MTTR)
		}
		if p.Recurring != "" {
			line += "; recurring " + p.Recurring
		}
		rep.Summary = append(rep.Summary, line+".")
	}
	if deps != nil && sec.Dependencies != nil && len(deps.Affected) > 0 {
		rep.Summary = append(rep.Summary, fmt.Sprintf("%s not up now.", plural(len(deps.Affected), "related monitor")))
	}
	if al := sec.Alerting; al != nil {
		high := 0
		for _, g := range al.Gaps {
			if g.Severity == "high" {
				high++
			}
		}
		if high > 0 {
			rep.Summary = append(rep.Summary, fmt.Sprintf("%s.", plural(high, "high-severity alerting gap")))
		}
	}
	if a := sec.Activity; a != nil && a.Verdict != "" {
		rep.Summary = append(rep.Summary, a.Verdict)
	}

	// Recommendations, numbered across sections.
	recs := []Recommendation{}
	if m := sec.Maintenance; m != nil {
		recs = append(recs, m.Recommendations...)
	}
	if a := sec.Automation; a != nil {
		recs = append(recs, a.Recommendations...)
	}
	for i := range recs {
		recs[i].ID = fmt.Sprintf("rec-%d", i+1)
	}
	if m := sec.Maintenance; m != nil {
		m.Recommendations = recs[:len(m.Recommendations)]
	}
	if a := sec.Automation; a != nil {
		a.Recommendations = recs[len(recs)-len(a.Recommendations):]
	}
	rep.Recommendations = append(rep.Recommendations, recs...)
	if len(recs) > 0 {
		rep.Summary = append(rep.Summary, fmt.Sprintf("%s (not applied; investigate is read-only).", plural(len(recs), "recommendation")))
	}

	want := map[string]bool{}
	for _, name := range AllSections {
		want[name] = false
	}
	if sec.Dependencies != nil {
		want[SecDeps] = true
	}
	if sec.History != nil {
		want[SecHistory] = true
	}
	if sec.Alerting != nil {
		want[SecAlerting] = true
	}
	if sec.Activity != nil {
		want[SecActivity] = true
	}
	for _, g := range apiGaps(t.Type) {
		if want[g.Section] {
			rep.Gaps = append(rep.Gaps, g)
		}
	}
	if rep.Window.Days > maxLogDays && (sec.Activity != nil || sec.Automation != nil) {
		rep.Gaps = append(rep.Gaps, Gap{What: "automation_log_older_days", Section: SecAutomation,
			Reason:  fmt.Sprintf("the automation log takes one date per call, so only the last %d days of the window are read", maxLogDays),
			Instead: "automation runs and failures older than that are not counted; use --days 7 or less to cover the whole window", ConsolePath: "Admin > IT Automation > Automation Logs"})
	}
}

func sortCauses(cs []Cause) {
	rank := map[string]int{"likely": 0, "possible": 1}
	sort.SliceStable(cs, func(i, j int) bool { return rank[cs[i].Confidence] < rank[cs[j].Confidence] })
}

// apiGaps are the questions the public API cannot answer (crawl/INDEX.md,
// "UI features with no API"), with what the report does instead.
func apiGaps(monitorType string) []Gap {
	gaps := []Gap{
		{What: "dependency_tree", Section: SecDeps, Reason: "no public API for the dependency tree view (cloud, Kubernetes, server)",
			Instead: "graph built from dependency_resource_ids (both directions) and monitor group membership", ConsolePath: "the monitor's Dependency Tree tab"},
		{What: "service_map", Section: SecDeps, Reason: "no public API for APM service maps (flow map)",
			Instead: "not inferred in v1; check the APM application linked to this monitor", ConsolePath: "APM > Applications > Flow Map"},
		{What: "layer2_map", Section: SecDeps, Reason: "no public API for Layer 2 maps",
			Instead: "group peers only", ConsolePath: "Network > Layer 2 Maps"},
		{What: "addm", Section: SecDeps, Reason: "no public API for ADDM (application discovery and dependency mapping)",
			Instead: "out of scope in v1", ConsolePath: "AIOps > ADDM"},
		{What: "alert_logs", Section: SecAlerting, Reason: "no public API for alert logs (which notifications were sent and delivered)",
			Instead: "possible_missed_alerts inferred from alarms and the notification setup", ConsolePath: "Admin > Operations > Alert Logs"},
		{What: "infrastructure_events", Section: SecActivity, Reason: "no documented endpoint; the help page says they are stored in AppLogs",
			Instead: "not queried in v1; s247cli logs search (EXPERIMENTAL) can query AppLogs once the log type is known", ConsolePath: "Alarms > Infrastructure Events"},
	}
	if strings.Contains(strings.ToUpper(monitorType), "AZURE") {
		gaps = append(gaps, Gap{What: "azure_activity_logs", Section: SecActivity, Reason: "no documented endpoint; collected into AppLogs when enabled",
			Instead: "not queried in v1; s247cli logs search (EXPERIMENTAL)", ConsolePath: "Azure > the Azure monitor > Activity Logs"})
	}
	return gaps
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// parseTime reads Site24x7 report times.
func parseTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, l := range []string{timeutil.DateLayout, time.RFC3339, "2006-01-02T15:04:05Z0700", "2006-01-02 15:04:05"} {
		if t, err := time.Parse(l, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func fmtDur(d time.Duration) string {
	if d <= 0 {
		return ""
	}
	return site24x7.FormatDuration(d)
}
