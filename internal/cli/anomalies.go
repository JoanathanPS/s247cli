package cli

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/internal/site24x7"
	"github.com/JoanathanPS/s247cli/internal/timeutil"
)

const (
	anomalySummaryShape = `{"monitors":[{"id","name","count","severity"}],"groups":[{"id","name","count","severity"}],"truncated"}`
	anomalyShape        = `{"time","severity","monitor_id","monitor","type","locations":[{"location","attribute","value","baseline","unit","comment"}]}`
)

func newAnomaliesCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "anomalies",
		Aliases: []string{"anomaly"},
		Short:   "AI-detected anomalies in monitors and monitor groups",
		Long: `Anomalies are unusual readings Site24x7's baseline model found, such as a response
time far above its usual value for that hour.

API: GET /reports/anomaly, /reports/anomaly/monitors/type,
/reports/anomaly/monitor_groups (scope Site24x7.Reports.Read).`,
		Example: `  s247cli anomalies list --from 7d
  s247cli anomalies monitor 113770000055242275 --severity confirmed,likely
  s247cli anomalies group 113770000055242217 --period 30d`,
	}
	cmd.AddCommand(newAnomaliesListCmd(a), newAnomalyEventsCmd(a, "monitor"), newAnomalyEventsCmd(a, "group"))
	return cmd
}

func newAnomaliesListCmd(a *app) *cobra.Command {
	var (
		pf    periodFlags
		typ   string
		limit int
		full  bool
	)
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "Monitors and groups with anomalies in a period",
		Long: fmt.Sprintf(`Anomaly dashboard: the monitors and the monitor groups that had anomalies in the
period, each with its number of anomalies at the highest severity and that severity.

Output (JSON):
  {"data":%s}
This is not a flat list, so there is no meta.count. --limit cuts each of the two
arrays and sets "truncated" when it cut something. In -o table the rows are
monitors, then groups.

--type keeps one monitor type, e.g. URL (sent to the API).
%s`, anomalySummaryShape, fmt.Sprintf(periodHelp, "24h", strings.Join(timeutil.Names(), ", "))),
		Example: `  s247cli anomalies list
  s247cli anomalies list --from 7d --type URL -o table`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			q, err := pf.query(a, "24h")
			if err != nil {
				return err
			}
			if typ != "" {
				q.Set("monitor_type", strings.ToUpper(typ))
			}
			raw, err := a.getV(cmd.Context(), "/reports/anomaly", q, "2.0")
			if err != nil {
				return err
			}
			rec, err := decodeRecord(raw)
			if err != nil {
				return err
			}
			r := a.renderer(cmd)
			if full {
				return r.Write(rec, nil)
			}
			s := site24x7.AnomalySummaryFrom(rec)
			if limit > 0 {
				if len(s.Monitors) > limit {
					s.Monitors, s.Truncated = s.Monitors[:limit], true
				}
				if len(s.Groups) > limit {
					s.Groups, s.Truncated = s.Groups[:limit], true
				}
			}
			if r.Format == output.Table {
				return r.Write(s.AnomalyRows(), nil, site24x7.AnomalyRowColumns...)
			}
			return r.Write(s, nil)
		},
	}
	pf.add(cmd, "24h")
	cmd.Flags().StringVar(&typ, "type", "", "only this monitor type, e.g. URL")
	cmd.Flags().IntVar(&limit, "limit", 100, "at most this many monitors and this many groups (0 = no limit)")
	cmd.Flags().BoolVar(&full, "full", false, "print the API's record unchanged")
	return apiDoc(cmd, scopeReports, "2.0", `{"data":`+anomalySummaryShape+`}; --full: the API record`, "GET /reports/anomaly")
}

func newAnomalyEventsCmd(a *app, kind string) *cobra.Command {
	var (
		pf       periodFlags
		severity string
	)
	path, param, ep, idName := "/reports/anomaly/monitors/type", "monitor_id", "GET /reports/anomaly/monitors/type", "monitor_id"
	what, exists, existsEp := "monitor", "/monitors/%s", "GET /monitors/{id}"
	if kind == "group" {
		path, param, ep, idName, what = "/reports/anomaly/monitor_groups", "group_id", "GET /reports/anomaly/monitor_groups", "group_id", "monitor group"
		exists, existsEp = "/monitor_groups/%s", "GET /monitor_groups/{id}"
	}
	return listCmd[site24x7.Anomaly]{
		Use:   kind + " <" + idName + ">",
		Short: "Anomaly events of one " + what,
		Long: fmt.Sprintf(`Anomaly events of one %s in the period, newest as the API returns them.

Output (JSON):
  {"data":[%s],"meta":{"count":N,"truncated":false}}
"time" is when it occurred (UTC). Each location says what was unusual: the
"value", the "baseline" it was compared with, and a "comment" in plain text.
Values are whole numbers, as the API rounds them.

Exit code 4 if the %s does not exist. The anomaly endpoint answers an unknown
ID with an empty list, so when the list is empty one more call (%s) tells
an unknown ID from a %s with no anomalies.

--severity is one or more of %s, comma separated
(default confirmed,likely). The API's documented example asks for CONFIRMED,LIKELY
yet also returned an Info row, so a result may hold more than you asked for.
%s`, what, anomalyShape, what, existsEp, what, strings.Join(site24x7.AnomalySeverityNames(), ", "), fmt.Sprintf(periodHelp, "24h", strings.Join(timeutil.Names(), ", "))),
		Example: fmt.Sprintf(`  s247cli anomalies %s 113770000055242275
  s247cli anomalies %s 113770000055242275 --from 7d --severity confirmed -o table`, kind, kind),
		Noun: "anomalies", Path: path, Key: "anomaly_table_data",
		IDName: idName, IDParam: param,
		Scope: scopeReports, Endpoints: []string{ep, existsEp + " (only when the list is empty, to tell an unknown ID from no anomalies; needs Site24x7.Admin.Read)"},
		Exists:   existsVia(a, exists, apiV21),
		Shape:    `{"data":[` + anomalyShape + `],"meta":{"count","truncated"}}; --full: the API records`,
		Cols:     site24x7.AnomalyColumns,
		FullCols: []string{"display_name", "anomaly_data"},
		Conv:     site24x7.AnomalyFrom,
		Query: func() (url.Values, error) {
			q, err := pf.query(a, "24h")
			if err != nil {
				return nil, err
			}
			sev := severity
			if sev == "" {
				sev = "confirmed,likely"
			}
			var out []string
			for _, s := range strings.Split(sev, ",") {
				s = strings.ToLower(strings.TrimSpace(s))
				if !containsString(site24x7.AnomalySeverityNames(), s) {
					return nil, output.Usage("bad --severity %q: want %s", s, strings.Join(site24x7.AnomalySeverityNames(), ", "))
				}
				out = append(out, strings.ToUpper(s))
			}
			q.Set("severity", strings.Join(out, ","))
			return q, nil
		},
		Flags: func(cmd *cobra.Command) {
			pf.add(cmd, "24h")
			cmd.Flags().StringVar(&severity, "severity", "", "severities to include, comma separated: confirmed, likely, info (default confirmed,likely)")
		},
	}.build(a)
}
