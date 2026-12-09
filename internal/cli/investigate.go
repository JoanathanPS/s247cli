package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/investigate"
	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/internal/timeutil"
	"github.com/JoanathanPS/s247cli/ontology"
)

const scopeOperations = "Site24x7.Operations.Read"

// investigateTerms are ontology terms the report uses; only those that
// exist in the built-in ontology are listed in the output.
var investigateTerms = []string{"outage", "alarm", "outage_type", "outage_reason", "mttr", "downtime",
	"maintenance_time", "monitor_group", "threshold_profile", "notification_profile", "user_group", "monitor_status"}

func newInvestigateCmd(a *app) *cobra.Command {
	var (
		days, maxRelated, limit int
		at, lookback            string
		sections                []string
	)
	cmd := &cobra.Command{
		Use:   "investigate <monitor_id | name>",
		Short: "Incident report for one monitor: dependencies, outages, alerting, changes, maintenance, automation",
		Long: `Investigate an incident on one monitor. Read-only: it never changes Site24x7;
recommendations are text only.

Sections (--sections picks some; default all):
  deps         monitors this one depends on (dependency_resource_ids), monitors
               that depend on it, and group peers; which of them are not up now
  history      outages over --days (30 by default, at most 90), patterns
               (MTTR, recurrence, flapping), related monitors' outages and
               probable root causes (always "likely" or "possible", never certain)
  alerting     threshold and notification profiles, user groups, third-party
               integrations and mutes: gaps and possible missed alerts
  activity     Site24x7 audit log and IT automation runs from --lookback before
               the incident to one hour after: was it a change on our side?
  maintenance  maintenances covering the monitor, alerts they suppressed, and
               recommendations (create, modify, delete)
  automation   IT automations mapped, unmapped and failing, and recommendations
               (create, reuse)

The incident time is --at, else the start of the latest outage in the window,
else now. "gaps" lists what the public API cannot answer (dependency tree,
service maps, Layer 2 maps, ADDM, alert logs, infrastructure events, Azure
activity logs) and where to look in the console instead.

A section whose calls fail has status "partial" or "failed" with "errors";
the command still exits 0 when the monitor was found.

Output (JSON):
  {"data":{"target","window","summary":[...],"sections":{"dependencies",
   "history","alerting","activity","maintenance","automation"},
   "recommendations":[...],"gaps":[...],"terms":[...],"stats":{"calls","errors"}}}
Who made a change, user names, emails, integration keys, automation URLs and
credentials are never included.`,
		Example: `  s247cli investigate 355000002275036
  s247cli investigate "Checkout API" --days 90 -o table
  s247cli investigate 355000002275036 --sections deps,history
  s247cli investigate 355000002275036 --at 2026-12-08T10:15:00+05:30 --lookback 6h`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := strings.TrimSpace(args[0])
			if target == "" {
				return output.Usage("monitor name is empty")
			}
			if days < 1 || days > investigate.MaxDays {
				return output.Usage("--days must be 1 to %d, got %d", investigate.MaxDays, days)
			}
			if maxRelated < 1 {
				return output.Usage("--max-related must be at least 1")
			}
			if limit < 1 {
				return output.Usage("--limit must be at least 1")
			}
			now := a.deps.Now()
			opt := investigate.Options{Target: target, Now: now, Days: days, MaxRelated: maxRelated, ListLimit: limit}
			for _, s := range sections {
				for _, p := range strings.Split(s, ",") {
					p = strings.TrimSpace(p)
					if p == "" {
						continue
					}
					if !validSection(p) {
						return output.Usage("unknown section %q: want %s", p, strings.Join(investigate.AllSections, ", "))
					}
					opt.Sections = append(opt.Sections, p)
				}
			}
			if at != "" {
				t, err := timeutil.ParseTime(at, now)
				if err != nil {
					return output.Usage("--at: %s", err.Error())
				}
				opt.At = t
			}
			if lookback != "" {
				d, err := time.ParseDuration(lookback)
				if err != nil || d <= 0 || d > 7*24*time.Hour {
					return output.Usage("--lookback must be a duration such as 6h or 48h, at most 168h")
				}
				opt.Lookback = d
			}
			c, err := a.client()
			if err != nil {
				return err
			}
			g := investigate.GetterFunc(func(ctx context.Context, path string, q url.Values, version string) (json.RawMessage, error) {
				raw, err := c.GetVersion(ctx, path, q, version)
				if err != nil {
					return nil, apiError(err)
				}
				return raw, nil
			})
			rep, err := investigate.Run(cmd.Context(), g, opt)
			if err != nil {
				return err
			}
			rep.Terms = knownTerms(investigateTerms)
			r := a.renderer(cmd)
			if r.Format == output.Table {
				writeInvestigation(r.Out, rep)
				return nil
			}
			return r.Write(rep, nil)
		},
	}
	f := cmd.Flags()
	f.IntVar(&days, "days", investigate.DefaultDays, "history window in days, up to now (1 to 90)")
	f.StringVar(&at, "at", "", "incident time: RFC3339, YYYY-MM-DD or relative (2h); default the latest outage")
	f.StringVar(&lookback, "lookback", "24h", "how far before the incident to look for changes")
	f.IntVar(&maxRelated, "max-related", investigate.DefaultMaxRelated, "at most this many related monitors get their outages checked")
	f.StringSliceVar(&sections, "sections", nil, "only these sections: "+strings.Join(investigate.AllSections, ","))
	f.IntVar(&limit, "limit", investigate.DefaultListLimit, "at most this many items per list in a section")
	note(cmd, "read-only; needs Site24x7.Admin.Read, Reports.Read and Operations.Read (all in the default login); recommendations are never applied")
	return apiDoc(cmd, scopeAdmin+", "+scopeReports+", "+scopeOperations, "2.0 (2.1 for /monitors/{id}, /monitor_groups, /threshold_profiles)",
		`{"data":{"target":{"id","name","type","status"},"window":{"from","to","days","incident_at","incident_from"},"summary":[string],`+
			`"sections":{"dependencies":{"status","errors","upstream","downstream","downstream_total","peers","peers_total","affected","groups"},`+
			`"history":{"status","outages","patterns","related","related_checked","related_total","probable_causes"},`+
			`"alerting":{"status","threshold_profile","notification_profile","user_groups","integrations","muted","gaps","possible_missed_alerts"},`+
			`"activity":{"status","from","to","internal","external","other_changes","closest","verdict"},`+
			`"maintenance":{"status","covering","total","outages_in_maintenance","missed_alerts","recommendations"},`+
			`"automation":{"status","mapped","unmapped","unmapped_total","failing","recommendations"}},`+
			`"recommendations":[{"id","section","action","object","why","how","ref"}],"gaps":[{"what","section","reason","instead","console_path"}],"terms","stats":{"calls","errors"}}}`,
		"GET /monitors/{id}", "GET /monitors/name/{name}", "GET /monitors", "GET /monitor_groups", "GET /current_status",
		"GET /reports/outage/{id}", "GET /threshold_profiles/{id}", "GET /notification_profiles/{id}", "GET /user_groups/{id}",
		"GET /third_party_services", "GET /mute_alerts", "GET /audit_logs", "GET /it_automation", "GET /it_automation/log_report",
		"GET /maintenance")
}

func validSection(s string) bool {
	for _, x := range investigate.AllSections {
		if x == s {
			return true
		}
	}
	return false
}

func knownTerms(terms []string) []string {
	o, err := ontology.Load()
	if err != nil {
		return nil
	}
	var out []string
	for _, t := range terms {
		if o.Kind(t) != "" {
			out = append(out, t)
		}
	}
	return out
}

// writeInvestigation prints the human form of the report.
func writeInvestigation(w io.Writer, rep *investigate.Report) {
	p := func(format string, args ...any) { fmt.Fprintf(w, format+"\n", args...) }
	t := rep.Target
	p("Investigation: %s (%s, %s)  status %s", t.Name, t.ID, t.Type, dash(t.Status))
	p("Window: %s to %s (%d days)  incident at %s (%s)", rep.Window.From, rep.Window.To, rep.Window.Days, rep.Window.IncidentAt, rep.Window.IncidentFrom)
	p("")
	for _, s := range rep.Summary {
		p("  %s", s)
	}
	sec := rep.Sections
	head := func(title string, b investigate.Base) {
		p("")
		p("== %s [%s]", title, b.Status)
		for _, e := range b.Errors {
			p("  ! %s", e)
		}
	}
	rel := func(label string, l []investigate.Related) {
		if len(l) == 0 {
			return
		}
		p("  %s:", label)
		for _, r := range l {
			via := ""
			if r.Via != "" {
				via = " via " + r.Via
			}
			p("    %-8s %s (%s, %s)%s", dash(r.Status), dash(r.Name), r.ID, r.Edge, via)
		}
	}
	if d := sec.Dependencies; d != nil {
		head("1. Dependencies", d.Base)
		rel("depends on", d.Upstream)
		rel("depend on it", d.Downstream)
		rel("group peers", d.Peers)
		if d.PeersTotal > len(d.Peers) || d.DownstreamTotal > len(d.Downstream) {
			p("  showing %d of %d dependents and %d of %d peers (--limit)", len(d.Downstream), d.DownstreamTotal, len(d.Peers), d.PeersTotal)
		}
		p("  not up now: %d", len(d.Affected))
	}
	if h := sec.History; h != nil {
		head("2. Outage history", h.Base)
		pt := h.Patterns
		p("  outages %d  maintenance %d  downtime %s  mttr %s  longest %s  flaps %d", pt.Outages, pt.Maintenance, dash(pt.Downtime), dash(pt.MTTR), dash(pt.Longest), pt.Flaps)
		if pt.Recurring != "" {
			p("  recurring: %s", pt.Recurring)
		}
		for _, o := range h.Outages {
			p("    %-11s %s  %-12s %s", o.Type, o.Start, dash(o.Duration), o.Reason)
		}
		if h.RelatedChecked < h.RelatedTotal {
			p("  outages checked for %d of %d related monitors (--max-related)", h.RelatedChecked, h.RelatedTotal)
		}
		for _, r := range h.Related {
			p("  related %s (%s): %d outages, %d overlapping", dash(r.Name), r.Edge, r.Outages, r.Overlap)
		}
		for _, c := range h.ProbableCauses {
			p("  probable cause (%s): %s", c.Confidence, c.Cause)
			for _, e := range c.Evidence {
				p("      - %s", e)
			}
		}
	}
	findings := func(l []investigate.Finding) {
		for _, f := range l {
			p("  [%s] %s", f.Severity, f.Finding)
			if f.FixHint != "" {
				p("      fix: %s", f.FixHint)
			}
		}
	}
	if al := sec.Alerting; al != nil {
		head("3. Alerting", al.Base)
		if al.ThresholdProfile != nil {
			p("  threshold profile: %s", dash(al.ThresholdProfile.Name))
		}
		if al.NotificationProfile != nil {
			p("  notification profile: %s", dash(al.NotificationProfile.Name))
		}
		for _, g := range al.UserGroups {
			p("  user group: %s (%d members)", dash(g.Name), g.Members)
		}
		for _, i := range al.Integrations {
			p("  integration: %s", dash(i.Name))
		}
		findings(al.Gaps)
		findings(al.PossibleMissed)
	}
	if ac := sec.Activity; ac != nil {
		head("4. Activity", ac.Base)
		p("  %s to %s; other changes in the account: %d", ac.From, ac.To, ac.OtherChanges)
		for _, e := range ac.Internal {
			p("    %4d min before  %s %s %s %s", e.MinutesBefore, e.Source, e.Action, e.ResourceType, e.Resource)
		}
		p("  %s", ac.Verdict)
	}
	recs := func(l []investigate.Recommendation) {
		for _, r := range l {
			p("  %s %s %s: %s", r.ID, r.Action, r.Object, r.Why)
			p("      how: %s", r.How)
		}
	}
	if m := sec.Maintenance; m != nil {
		head("5. Maintenance", m.Base)
		p("  %d maintenances in the account, %d cover this monitor; %d outages were in maintenance", m.Total, len(m.Covering), m.OutagesAsMaint)
		for _, c := range m.Covering {
			p("    %s (%s, %s, via %s) %s", c.Name, c.Type, c.Status, c.Via, c.Schedule)
		}
		recs(m.Recommendations)
	}
	if au := sec.Automation; au != nil {
		head("6. IT automation", au.Base)
		for _, m := range au.Mapped {
			p("  mapped: %s (%s, on %s)", dash(m.Name), m.Type, dash(m.On))
		}
		for _, f := range au.Failing {
			p("  failing: %s, %d failures, last: %s", dash(f.Name), f.Failures, f.LastError)
		}
		p("  unmapped automations in the account: %d", au.UnmappedTotal)
		recs(au.Recommendations)
	}
	if len(rep.Gaps) > 0 {
		p("")
		p("== Not covered by the API")
		for _, g := range rep.Gaps {
			p("  %s: %s. Instead: %s. Console: %s", g.What, g.Reason, g.Instead, dash(g.ConsolePath))
		}
	}
	p("")
	p("%d API calls, %d failed. Recommendations are not applied: s247cli is read-only.", rep.Stats.Calls, rep.Stats.Errors)
}
