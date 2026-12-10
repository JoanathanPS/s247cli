package cli

import (
	"context"
	"encoding/json"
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
var investigateTerms = []string{"outage", "open_outage", "alarm", "outage_type", "outage_reason", "mttr", "downtime",
	"maintenance_time", "monitor_group", "threshold_profile", "notification_profile", "user_group", "monitor_status"}

func newInvestigateCmd(a *app) *cobra.Command {
	var (
		days, maxRelated, limit int
		at, lookback            string
		sections                []string
		full                    bool
	)
	cmd := &cobra.Command{
		Use:   "investigate <monitor_id | name>",
		Short: "Incident report for one monitor: dependencies, outages, alerting, changes, maintenance, automation",
		Long: `Investigate an incident on one monitor. Read-only: it never changes Site24x7;
recommendations are text only.

Sections (--sections picks some; default all):
  deps         monitors this one depends on (dependency_resource_ids), monitors
               that depend on it, and monitors of the same host or domain (DNS,
               SSL certificate, domain expiry), each with why it matters; group
               peers counted by type (the list is in JSON with --full); which are not up now
  history      outages over --days (30 by default, at most 90), patterns
               (MTTR, recurrence, flapping), related monitors' outages (overlap:
               started within 10 min of one of this monitor's) and probable root
               causes, inferred by rules: "likely" or "possible", never certain
  alerting     threshold and notification profiles, user groups, third-party
               integrations and mutes: gaps and possible missed alerts
  activity     Site24x7 audit log and IT automation runs from --lookback before
               the incident to one hour after: was it a change on our side?
               Only changes before the incident count as possible causes.
  maintenance  maintenances covering the monitor, alerts they suppressed, and
               recommendations (create, modify, delete)
  automation   IT automations mapped, unmapped and failing, and recommendations
               (create, reuse)

"conclusion" is the top probable cause in one line, built from the number of
locations down (all = not regional), DNS, SSL and domain checks of the same
host, changes before the incident and the outage reason. It is inferred and
also leads "summary".

-o markdown writes the human report as Markdown (for sharing); -o table as text.

The incident time is --at, else the start of the latest outage in the window,
else now. "gaps" lists what the public API cannot answer (dependency tree,
service maps, Layer 2 maps, ADDM, alert logs, infrastructure events, Azure
activity logs) and where to look in the console instead.

A section whose calls fail has status "partial" or "failed" with "errors";
the command still exits 0 when the monitor was found.

--full adds the list of every group peer (dependencies.peers) to the JSON and YAML
output. By default only the counts by type are given (peers_by_type), and a monitor
that is in dependencies.relevant appears elsewhere by ID only (in affected with its
status and edge, in history.related without its name). -o table and -o markdown are not affected.

Output (JSON):
  {"data":{"target","window","summary":[...],"conclusion","sections":{"dependencies",
   "history","alerting","activity","maintenance","automation"},
   "recommendations":[...],"gaps":[...],"terms":[...],"stats":{"calls","errors"}}}
Who made a change, user names, emails, integration keys, automation URLs and
credentials are never included.`,
		Example: `  s247cli investigate 355000002275036
  s247cli investigate "Checkout API" --days 90 -o table
  s247cli investigate 355000002275036 --sections deps,history
  s247cli investigate 355000002275036 -o markdown > incident.md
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
			if r.Format == output.Table || r.Format == output.Markdown {
				writeInvestigation(r.Out, rep, r.Format == output.Markdown)
				return nil
			}
			return r.Write(investigate.Slim(rep, full), nil)
		},
	}
	f := cmd.Flags()
	f.IntVar(&days, "days", investigate.DefaultDays, "history window in days, up to now (1 to 90)")
	f.StringVar(&at, "at", "", "incident time: RFC3339, YYYY-MM-DD or relative (2h); default the latest outage")
	f.StringVar(&lookback, "lookback", "24h", "how far before the incident to look for changes")
	f.IntVar(&maxRelated, "max-related", investigate.DefaultMaxRelated, "at most this many related monitors get their outages checked")
	f.StringSliceVar(&sections, "sections", nil, "only these sections: "+strings.Join(investigate.AllSections, ","))
	f.IntVar(&limit, "limit", investigate.DefaultListLimit, "at most this many items per list in a section")
	f.BoolVar(&full, "full", false, "JSON/YAML: also list every group peer (dependencies.peers)")
	cmd.Annotations = map[string]string{output.MarkdownAnnotation: "yes"}
	note(cmd, "read-only; needs Site24x7.Admin.Read, Reports.Read and Operations.Read (all in the default login); recommendations are never applied")
	return apiDoc(cmd, scopeAdmin+", "+scopeReports+", "+scopeOperations, "2.0 (2.1 for /monitors/{id}, /monitor_groups, /threshold_profiles)",
		`{"data":{"target":{"id","name","type","status"},"window":{"from","to","days","incident_at","incident_from"},"summary":[string],`+
			`"conclusion":{"text","confidence","inferred","evidence"},`+
			`"sections":{"dependencies":{"status","errors","upstream","downstream","relevant":[{"id","name","type","status","edge","why"}],"peers_by_type","affected":[{"id","name","type","status","edge","why"}],"groups","status_legend","peers (--full only)"},`+
			`"history":{"status","outages","patterns","related":[{"id","name","edge","outages","downtime","overlap"}],"related_checked","related_total","locations","probable_causes":[{"cause","confidence","evidence","inferred"}]},`+
			`"alerting":{"status","threshold_profile","notification_profile","user_groups","integrations","muted","gaps","possible_missed_alerts"},`+
			`"activity":{"status","from","to","internal":[{"time","source","action","resource_type","resource","minutes_before","when","touches_target","relevant"}],"external","other_changes","changes_before","closest","verdict"},`+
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
